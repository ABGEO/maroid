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
//
// PULSE-FR-125.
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
// local days from and to, newest first, in one answer. The two share the bound.
func (h *LocationHandler) List(w http.ResponseWriter, r *http.Request) {
	days, ok := readSpan(w, r, daysMax)
	if !ok {
		return
	}

	rows, swarms, err := h.read(r.Context(), days)
	if err != nil {
		failRead(w, r, h.logger, "failed to read the locations", err)

		return
	}

	if len(rows)+len(swarms) > locationsMax {
		writeField(
			w,
			r,
			paramTo,
			fmt.Sprintf("must end sooner, the range holds more than %d locations", locationsMax),
		)

		return
	}

	items := make([]locationResponse, 0, len(rows)+len(swarms))
	for _, row := range rows {
		items = append(items, newLocationResponse(row))
	}

	for _, row := range swarms {
		items = append(items, newSwarmLocationResponse(row))
	}

	slices.SortStableFunc(items, func(a, b locationResponse) int {
		return b.OccurredAt.Compare(a.OccurredAt)
	})

	render.Status(r, http.StatusOK)
	render.JSON(w, r, map[string]any{"items": items})
}

// read answers at most one more row than the bound, so the caller sees a range that
// holds too many.
func (h *LocationHandler) read(
	ctx context.Context,
	days dayRange,
) ([]model.Mapped, []model.SwarmItem, error) {
	var (
		rows   []model.Mapped
		swarms []model.SwarmItem
	)

	end := days.to.AddDate(0, 0, 1)

	err := inTx(ctx, h.db, "reading the locations", func(ctx context.Context, tx *sqlx.Tx) error {
		var txErr error

		rows, txErr = repository.NewValue(tx).ListLocations(ctx, days.from, end, locationsMax+1)
		if txErr != nil {
			return fmt.Errorf("reading the locations: %w", txErr)
		}

		if len(rows) > locationsMax {
			return nil
		}

		swarms, txErr = repository.NewSwarmCheckin(tx).ListRange(
			ctx, days.from, end, locationsMax+1-len(rows))
		if txErr != nil {
			return fmt.Errorf("reading the Swarm check-ins: %w", txErr)
		}

		return nil
	})

	return rows, swarms, err
}
