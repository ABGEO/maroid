package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jmoiron/sqlx"
	"golang.org/x/time/rate"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
	"github.com/abgeo/maroid/plugins/pulse/service"
	"github.com/abgeo/maroid/plugins/pulse/zone"
)

const (
	// LookupID names the job.
	LookupID = "lookup"

	swarmWeatherLimit = 100

	adoptLimit   = 500
	placeLimit   = 20
	weatherLimit = 100

	// weatherReach is how far back the weather source answers a day.
	weatherReach = 90 * 24 * time.Hour

	sourcePlace   = "place"
	sourceWeather = "weather"
)

// ZoneFinder answers the time zone of a coordinate.
type ZoneFinder interface {
	Zone(latitude float64, longitude float64) *time.Location
}

// Waiter holds a request until the limit of its source allows it.
type Waiter interface {
	Wait(ctx context.Context) error
}

// Lookup records the place and the day weather of each location value of the acting
// user whose local day ended.
type Lookup struct {
	logger   *slog.Logger
	db       pluginapi.PluginDB
	zones    ZoneFinder
	places   service.PlaceSource
	weathers service.WeatherSource
	limiter  Waiter
	now      func() time.Time
}

var _ pluginapi.CronJob = (*Lookup)(nil)

// LookupDeps holds what a Lookup reads and calls.
type LookupDeps struct {
	Logger   *slog.Logger
	DB       pluginapi.PluginDB
	Zones    ZoneFinder
	Places   service.PlaceSource
	Weathers service.WeatherSource
	// Limiter serves every place request of the process.
	Limiter Waiter
	Now     func() time.Time
}

// placeInterval spaces the place requests of the process. The usage policy of the
// default place source allows a periodic script 4 requests a minute.
const placeInterval = 15 * time.Second

// NewPlaceLimiter builds the limiter that every place request of the process waits on.
func NewPlaceLimiter() *rate.Limiter {
	return rate.NewLimiter(rate.Every(placeInterval), 1)
}

// NewLookup creates a Lookup.
func NewLookup(deps LookupDeps) *Lookup {
	return &Lookup{
		logger: deps.Logger.With(
			slog.String("component", "worker"),
			slog.String("worker", LookupID),
		),
		db:       deps.DB,
		zones:    deps.Zones,
		places:   deps.Places,
		weathers: deps.Weathers,
		limiter:  deps.Limiter,
		now:      deps.Now,
	}
}

// Meta runs the lookup at minute 5 of every hour for each active user, so each zone
// reaches the job within the hour after its midnight.
func (l *Lookup) Meta() pluginapi.CronJobMeta {
	return pluginapi.CronJobMeta{
		ID:       LookupID,
		Schedule: "5 * * * *",
		Scope:    pluginapi.CronScopePerUser,
	}
}

// Run adopts the location values whose local day ended, then looks up the due
// places and day weathers. It does the same for the Swarm check-ins, which need no
// place. A failed lookup is no error of the run.
func (l *Lookup) Run(ctx context.Context) error {
	now := l.now()

	enabled, err := l.enabled(ctx)
	if err != nil || !enabled {
		return err
	}

	if err = l.adopt(ctx, now); err != nil {
		return err
	}

	if err = l.lookUpPlaces(ctx, now); err != nil {
		return err
	}

	if err = l.lookUpWeathers(ctx, now); err != nil {
		return err
	}

	if err = l.adoptSwarm(ctx, now); err != nil {
		return err
	}

	return l.lookUpSwarmWeathers(ctx, now)
}

func (l *Lookup) enabled(ctx context.Context) (bool, error) {
	enabled := false

	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		current, err := repository.NewSettings(tx).Get(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("reading the settings: %w", err)
		}

		enabled = current.Enabled

		return nil
	})
	if err != nil {
		return false, fmt.Errorf("reading the settings of the lookup: %w", err)
	}

	return enabled, nil
}

func (l *Lookup) adopt(ctx context.Context, now time.Time) error {
	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		lookups := repository.NewLookup(tx)

		values, err := lookups.ListUnadopted(ctx, adoptLimit)
		if err != nil {
			return fmt.Errorf("listing the values to adopt: %w", err)
		}

		for _, value := range values {
			lookup, ended := l.lookupOf(value, now)
			if !ended {
				continue
			}

			if err = lookups.Insert(ctx, &lookup); err != nil {
				return fmt.Errorf("adopting the value %s: %w", value.ID, err)
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("adopting the location values: %w", err)
	}

	return nil
}

// lookupOf answers the lookup of the value, and whether its local day ended.
func (l *Lookup) lookupOf(value model.Value, now time.Time) (model.Lookup, bool) {
	latitude, longitude := *value.Latitude, *value.Longitude
	location := l.zones.Zone(latitude, longitude)
	day := zone.DayOf(value.OccurredAt, location)

	if day.End.After(now) {
		return model.Lookup{}, false
	}

	weatherState := model.LookupPending
	if now.Sub(day.End) > weatherReach {
		weatherState = model.LookupUnknown
	}

	return model.Lookup{
		Cell:          model.CellOf(latitude, longitude),
		ValueID:       value.ID,
		Zone:          location.String(),
		LocalDate:     day.Date,
		PlaceState:    model.LookupPending,
		PlaceNextAt:   now,
		WeatherState:  weatherState,
		WeatherNextAt: now,
	}, true
}

func (l *Lookup) lookUpPlaces(ctx context.Context, now time.Time) error {
	due, err := l.listDue(ctx, func(lookups *repository.Lookup) ([]model.Lookup, error) {
		return lookups.ListDuePlaces(ctx, now, placeLimit)
	})
	if err != nil {
		return err
	}

	for _, lookup := range due {
		if err = l.lookUpPlace(ctx, lookup, now); err != nil {
			return err
		}
	}

	return nil
}

func (l *Lookup) lookUpPlace(ctx context.Context, lookup model.Lookup, now time.Time) error {
	known, err := l.knownPlace(ctx, lookup)
	if err != nil || known {
		return err
	}

	if err = l.limiter.Wait(ctx); err != nil {
		return fmt.Errorf("waiting for the place source: %w", err)
	}

	place, err := l.places.Reverse(ctx, lookup.Cell)
	if errors.Is(err, errs.ErrNoPlace) {
		place, err = model.Place{Cell: lookup.Cell}, nil
	}

	if err != nil {
		return l.fail(ctx, lookup, sourcePlace, now, err)
	}

	err = l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		if txErr := repository.NewPlace(tx).Insert(ctx, &place); txErr != nil {
			return fmt.Errorf("storing the place: %w", txErr)
		}

		return repository.NewLookup(tx).SetPlace(ctx, lookup.ID, place.ID)
	})
	if err != nil {
		return fmt.Errorf("recording the place of the value %s: %w", lookup.ValueID, err)
	}

	return nil
}

// knownPlace records the place that pulse holds for the cell of the lookup, if any.
func (l *Lookup) knownPlace(ctx context.Context, lookup model.Lookup) (bool, error) {
	known := false

	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		place, err := repository.NewPlace(tx).GetByCell(ctx, lookup.Cell)
		if err != nil {
			return fmt.Errorf("reading the place of the cell: %w", err)
		}

		if place == nil {
			return nil
		}

		known = true

		return repository.NewLookup(tx).SetPlace(ctx, lookup.ID, place.ID)
	})
	if err != nil {
		return false, fmt.Errorf("reading the known place of the value %s: %w", lookup.ValueID, err)
	}

	return known, nil
}

func (l *Lookup) lookUpWeathers(ctx context.Context, now time.Time) error {
	due, err := l.listDue(ctx, func(lookups *repository.Lookup) ([]model.Lookup, error) {
		return lookups.ListDueWeathers(ctx, now, weatherLimit)
	})
	if err != nil {
		return err
	}

	for _, lookup := range due {
		if err = l.lookUpWeather(ctx, lookup, now); err != nil {
			return err
		}
	}

	return nil
}

func (l *Lookup) lookUpWeather(ctx context.Context, lookup model.Lookup, now time.Time) error {
	known, err := l.knownWeather(ctx, lookup)
	if err != nil || known {
		return err
	}

	weather, err := l.weathers.Day(ctx, lookup.Cell, lookup.Zone, lookup.LocalDate)
	if err != nil {
		return l.fail(ctx, lookup, sourceWeather, now, err)
	}

	err = l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		if txErr := repository.NewDayWeather(tx).Insert(ctx, &weather); txErr != nil {
			return fmt.Errorf("storing the day weather: %w", txErr)
		}

		return repository.NewLookup(tx).SetWeather(ctx, lookup.ID, weather.ID)
	})
	if err != nil {
		return fmt.Errorf("recording the day weather of the value %s: %w", lookup.ValueID, err)
	}

	return nil
}

// knownWeather records the day weather that pulse holds for the cell and the day of
// the lookup, if any.
func (l *Lookup) knownWeather(ctx context.Context, lookup model.Lookup) (bool, error) {
	known := false

	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		weather, err := repository.NewDayWeather(tx).
			GetByCellDay(ctx, lookup.Cell, lookup.LocalDate)
		if err != nil {
			return fmt.Errorf("reading the day weather of the cell: %w", err)
		}

		if weather == nil {
			return nil
		}

		known = true

		return repository.NewLookup(tx).SetWeather(ctx, lookup.ID, weather.ID)
	})
	if err != nil {
		return false, fmt.Errorf(
			"reading the known day weather of the value %s: %w",
			lookup.ValueID,
			err,
		)
	}

	return known, nil
}

func (l *Lookup) listDue(
	ctx context.Context,
	list func(lookups *repository.Lookup) ([]model.Lookup, error),
) ([]model.Lookup, error) {
	var due []model.Lookup

	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		var err error

		due, err = list(repository.NewLookup(tx))

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("listing the due lookups: %w", err)
	}

	return due, nil
}

// fail records the failed lookup and logs it. The log names no coordinate and no
// place. A lookup that another run settled meanwhile keeps its state, with no log.
func (l *Lookup) fail(
	ctx context.Context,
	lookup model.Lookup,
	source string,
	now time.Time,
	cause error,
) error {
	failed, err := l.storeFailure(ctx, lookup, source, now)
	if err != nil || failed == nil {
		return err
	}

	state, failures := failed.PlaceState, failed.PlaceFailures
	if source == sourceWeather {
		state, failures = failed.WeatherState, failed.WeatherFailures
	}

	attrs := []any{
		slog.String("user_id", pluginapi.ActingUserFromContext(ctx)),
		slog.String("value_id", lookup.ValueID),
		slog.String("source", source),
		slog.Int("failures", failures),
		slog.Any("error", cause),
	}

	if state == model.LookupUnknown {
		l.logger.WarnContext(ctx, "a lookup failed for 7 days and is unknown", attrs...)

		return nil
	}

	l.logger.WarnContext(ctx, "a lookup failed and retries later", attrs...)

	return nil
}

// storeFailure records the failure, and answers nil when the lookup is no longer
// pending.
func (l *Lookup) storeFailure(
	ctx context.Context,
	lookup model.Lookup,
	source string,
	now time.Time,
) (*model.Lookup, error) {
	var failed *model.Lookup

	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		var txErr error

		lookups := repository.NewLookup(tx)
		if source == sourcePlace {
			failed, txErr = lookups.FailPlace(ctx, lookup.ID, now)
		} else {
			failed, txErr = lookups.FailWeather(ctx, lookup.ID, now)
		}

		if errors.Is(txErr, sql.ErrNoRows) {
			failed = nil

			return nil
		}

		if txErr != nil {
			return fmt.Errorf("storing the failure: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf(
			"recording the failed %s of the value %s: %w",
			source,
			lookup.ValueID,
			err,
		)
	}

	return failed, nil
}
