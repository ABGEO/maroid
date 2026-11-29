package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

// adoptSwarm gives a lookup to each Swarm check-in whose local day at the venue ended.
//
// PULSE-FR-119, PULSE-DD-057: the local day comes from the offset of the Swarm
// check-in, and the zone of the request from the venue.
func (l *Lookup) adoptSwarm(ctx context.Context, now time.Time) error {
	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		lookups := repository.NewSwarmLookup(tx)

		checkins, err := lookups.ListUnadopted(ctx, adoptLimit)
		if err != nil {
			return fmt.Errorf("listing the Swarm check-ins to adopt: %w", err)
		}

		for _, checkin := range checkins {
			dayEnd := checkin.DayEnd()
			if dayEnd.After(now) {
				continue
			}

			weatherState := model.LookupPending
			if now.Sub(dayEnd) > weatherReach {
				weatherState = model.LookupUnknown
			}

			lookup := model.SwarmLookup{
				Cell:      model.CellOf(checkin.Venue.Latitude, checkin.Venue.Longitude),
				CheckinID: checkin.ID,
				Zone: l.zones.Zone(checkin.Venue.Latitude, checkin.Venue.Longitude).
					String(),
				LocalDate:     checkin.LocalDate(),
				WeatherState:  weatherState,
				WeatherNextAt: now,
			}

			if err = lookups.Insert(ctx, &lookup); err != nil {
				return fmt.Errorf("adopting the Swarm check-in %s: %w", checkin.ID, err)
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("adopting the Swarm check-ins: %w", err)
	}

	return nil
}

func (l *Lookup) lookUpSwarmWeathers(ctx context.Context, now time.Time) error {
	var due []model.SwarmLookup

	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		var err error

		due, err = repository.NewSwarmLookup(tx).ListDue(ctx, now, swarmWeatherLimit)
		if err != nil {
			return fmt.Errorf("listing: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("listing the due Swarm lookups: %w", err)
	}

	for _, lookup := range due {
		if err = l.lookUpSwarmWeather(ctx, lookup, now); err != nil {
			return err
		}
	}

	return nil
}

// lookUpSwarmWeather records the day weather that pulse holds for the cell and the day,
// and asks the weather source only when it holds none.
//
// PULSE-NFR-005: one cell and one day cost one request, for a value or a Swarm
// check-in.
func (l *Lookup) lookUpSwarmWeather(
	ctx context.Context,
	lookup model.SwarmLookup,
	now time.Time,
) error {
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

		return repository.NewSwarmLookup(tx).SetWeather(ctx, lookup.ID, weather.ID)
	})
	if err != nil || known {
		return wrapSwarm(err, "reading the known day weather", lookup)
	}

	weather, err := l.weathers.Day(ctx, lookup.Cell, lookup.Zone, lookup.LocalDate)
	if err != nil {
		return l.failSwarm(ctx, lookup, now, err)
	}

	err = l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		if txErr := repository.NewDayWeather(tx).Insert(ctx, &weather); txErr != nil {
			return fmt.Errorf("storing the day weather: %w", txErr)
		}

		return repository.NewSwarmLookup(tx).SetWeather(ctx, lookup.ID, weather.ID)
	})

	return wrapSwarm(err, "recording the day weather", lookup)
}

// failSwarm records the failed lookup and logs it, with no coordinate. A lookup that
// another run settled meanwhile keeps its state, with no log.
func (l *Lookup) failSwarm(
	ctx context.Context,
	lookup model.SwarmLookup,
	now time.Time,
	cause error,
) error {
	var failed *model.SwarmLookup

	err := l.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		var txErr error

		failed, txErr = repository.NewSwarmLookup(tx).FailWeather(ctx, lookup.ID, now)
		if errors.Is(txErr, sql.ErrNoRows) {
			failed = nil

			return nil
		}

		if txErr != nil {
			return fmt.Errorf("storing the failure: %w", txErr)
		}

		return nil
	})
	if err != nil || failed == nil {
		return wrapSwarm(err, "recording the failed weather", lookup)
	}

	attrs := []any{
		slog.String("user_id", pluginapi.ActingUserFromContext(ctx)),
		slog.String("swarm_checkin_id", lookup.CheckinID),
		slog.String("source", sourceWeather),
		slog.Int("failures", failed.WeatherFailures),
		slog.Any("error", cause),
	}

	if failed.WeatherState == model.LookupUnknown {
		l.logger.WarnContext(ctx, "a lookup failed for 7 days and is unknown", attrs...)

		return nil
	}

	l.logger.WarnContext(ctx, "a lookup failed and retries later", attrs...)

	return nil
}

func wrapSwarm(err error, action string, lookup model.SwarmLookup) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s of the Swarm check-in %s: %w", action, lookup.CheckinID, err)
}
