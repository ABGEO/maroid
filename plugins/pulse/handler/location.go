package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/render"
	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/permission"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

const (
	pathLocations = "/locations"

	locationsMax = 10_000
)

// everyDay spans the dates that both PostgreSQL and Go hold, so the queries of a
// bounded range read every day.
func everyDay() dayRange {
	return dayRange{
		from: time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		to:   time.Date(9999, time.December, 31, 0, 0, 0, 0, time.UTC),
	}
}

// LocationHandler provides the route that reads the location values of a range for
// the map.
type LocationHandler struct {
	logger *slog.Logger
	db     pluginapi.PluginDB
}

// NewLocationHandler creates a LocationHandler.
func NewLocationHandler(logger *slog.Logger, db pluginapi.PluginDB) *LocationHandler {
	return &LocationHandler{logger: logger, db: db}
}

// Routes returns the route of the locations.
func (h *LocationHandler) Routes() []pluginapi.Route {
	return []pluginapi.Route{{
		Method:     http.MethodGet,
		Pattern:    pathLocations,
		Handler:    h.List,
		Permission: permission.CheckinsUse,
	}}
}

// locationResponse is a location value on the wire, with its round.
type locationResponse struct {
	ID          string           `json:"id"`
	OccurredAt  time.Time        `json:"occurred_at"`
	Source      string           `json:"source"`
	Latitude    *float64         `json:"latitude"`
	Longitude   *float64         `json:"longitude"`
	Place       *placeResponse   `json:"place"`
	Weather     *weatherResponse `json:"weather"`
	RoundID     *string          `json:"round_id,omitempty"`
	CheckinName *string          `json:"checkin_name,omitempty"`

	SwarmCheckin *swarmCheckinResponse `json:"swarm_checkin,omitempty"`
}

// newSwarmLocationResponse places a Swarm check-in at its venue.
func newSwarmLocationResponse(row model.SwarmItem) locationResponse {
	checkin := newSwarmCheckinResponse(row)

	return locationResponse{
		ID:           row.ID,
		OccurredAt:   checkin.OccurredAt,
		Source:       sourceSwarm,
		Latitude:     &checkin.Venue.Latitude,
		Longitude:    &checkin.Venue.Longitude,
		Place:        checkin.Place,
		Weather:      checkin.Weather,
		SwarmCheckin: checkin,
	}
}

func newLocationResponse(row model.Mapped) locationResponse {
	return locationResponse{
		ID:          row.ID,
		OccurredAt:  row.OccurredAt.UTC(),
		Source:      row.Source,
		Latitude:    row.Latitude,
		Longitude:   row.Longitude,
		Place:       newPlaceResponse(row.Located),
		Weather:     newWeatherResponse(row.Located),
		RoundID:     row.RoundID,
		CheckinName: row.CheckinName,
	}
}

// List handles GET /locations: every location value and every Swarm check-in of the
// local days from and to, newest first, and the flights of those dates, the latest
// first, in one answer. The three share the bound. Neither from nor to reads every day.
func (h *LocationHandler) List(w http.ResponseWriter, r *http.Request) {
	days, ok := readLocationRange(w, r)
	if !ok {
		return
	}

	found, err := h.read(r.Context(), days)
	if err != nil {
		failRead(w, r, h.logger, "failed to read the locations", err)

		return
	}

	if found.count() > locationsMax {
		writeField(
			w,
			r,
			paramTo,
			fmt.Sprintf("must end sooner, the range holds more than %d locations", locationsMax),
		)

		return
	}

	items := make([]locationResponse, 0, len(found.values)+len(found.swarms))
	for _, row := range found.values {
		items = append(items, newLocationResponse(row))
	}

	for _, row := range found.swarms {
		items = append(items, newSwarmLocationResponse(row))
	}

	flights := make([]*flightResponse, 0, len(found.flights))
	for _, row := range found.flights {
		flights = append(flights, newFlightResponse(row))
	}

	slices.SortStableFunc(items, func(a, b locationResponse) int {
		return b.OccurredAt.Compare(a.OccurredAt)
	})

	render.Status(r, http.StatusOK)
	render.JSON(w, r, map[string]any{"items": items, "flights": flights})
}

// readLocationRange reads the range of the query, of any count of days.
func readLocationRange(w http.ResponseWriter, r *http.Request) (dayRange, bool) {
	query := r.URL.Query()
	if !query.Has(paramFrom) && !query.Has(paramTo) {
		return everyDay(), true
	}

	return readRange(w, r, query.Get(paramFrom), query.Get(paramTo))
}

// locationRows holds the rows of one range, at most one more than the bound.
type locationRows struct {
	values  []model.Mapped
	swarms  []model.SwarmItem
	flights []model.JetLoversItem
}

func (l locationRows) count() int {
	return len(l.values) + len(l.swarms) + len(l.flights)
}

// read answers at most one more row than the bound, so the caller sees a range that
// holds too many.
func (h *LocationHandler) read(ctx context.Context, days dayRange) (locationRows, error) {
	var found locationRows

	end := days.to.AddDate(0, 0, 1)

	err := inTx(ctx, h.db, "reading the locations", func(ctx context.Context, tx *sqlx.Tx) error {
		var txErr error

		found.values, txErr = repository.NewValue(tx).
			ListLocations(ctx, days.from, end, locationsMax+1)
		if txErr != nil {
			return fmt.Errorf("reading the locations: %w", txErr)
		}

		if found.count() > locationsMax {
			return nil
		}

		found.swarms, txErr = repository.NewSwarmCheckin(tx).ListRange(
			ctx, days.from, end, locationsMax+1-found.count())
		if txErr != nil {
			return fmt.Errorf("reading the Swarm check-ins: %w", txErr)
		}

		if found.count() > locationsMax {
			return nil
		}

		found.flights, txErr = repository.NewJetLoversFlight(tx).ListRange(
			ctx, days.from, days.to, locationsMax+1-found.count())
		if txErr != nil {
			return fmt.Errorf("reading the flights: %w", txErr)
		}

		return nil
	})

	return found, err
}
