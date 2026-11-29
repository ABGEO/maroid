package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/render"
	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/libs/rest/problem"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/permission"
	"github.com/abgeo/maroid/plugins/pulse/repository"
	"github.com/abgeo/maroid/plugins/pulse/swarm"
)

const (
	pathSwarmConnection    = "/swarm/connection"
	pathSwarmAuthorization = "/swarm/authorization"
	pathSwarmCallback      = "/swarm/callback"
	pathSwarmCheckins      = "/swarm/checkins"

	typeSwarmUnavailable = "/problems/dev.maroid.pulse/swarm-unavailable"

	stateNotConnected = "not_connected"
)

// SwarmHandler serves the Swarm connection and the Swarm check-ins of the acting
// user.
type SwarmHandler struct {
	logger *slog.Logger
	db     pluginapi.PluginDB
	swarm  *swarm.Service
}

// NewSwarmHandler creates a SwarmHandler.
func NewSwarmHandler(
	logger *slog.Logger,
	db pluginapi.PluginDB,
	service *swarm.Service,
) *SwarmHandler {
	return &SwarmHandler{logger: logger, db: db, swarm: service}
}

// Routes returns the routes of the Swarm connection and the Swarm check-ins.
func (h *SwarmHandler) Routes() []pluginapi.Route {
	return []pluginapi.Route{
		{
			Method:     http.MethodGet,
			Pattern:    pathSwarmConnection,
			Handler:    h.GetConnection,
			Permission: permission.CheckinsUse,
		},
		{
			Method:     http.MethodDelete,
			Pattern:    pathSwarmConnection,
			Handler:    h.DeleteConnection,
			Permission: permission.CheckinsUse,
		},
		{
			Method:     http.MethodPost,
			Pattern:    pathSwarmAuthorization,
			Handler:    h.StartAuthorization,
			Permission: permission.CheckinsUse,
		},
		{
			Method:     http.MethodGet,
			Pattern:    pathSwarmCallback,
			Handler:    h.FinishAuthorization,
			Permission: permission.CheckinsUse,
		},
		{
			Method:     http.MethodGet,
			Pattern:    pathSwarmCheckins,
			Handler:    h.ListCheckins,
			Permission: permission.CheckinsUse,
		},
	}
}

// swarmCheckinResponse is one Swarm check-in on the wire. The list, a location, and an
// event share it.
//
// PULSE-FR-118, PULSE-FR-123, PULSE-DD-062: the moment in UTC with the offset at the
// venue, the venue and its category, the place of the venue, and the day weather.
type swarmCheckinResponse struct {
	ID            string             `json:"id"`
	OccurredAt    time.Time          `json:"occurred_at"`
	OffsetMinutes int                `json:"offset_minutes"`
	Shout         *string            `json:"shout,omitempty"`
	Venue         swarmVenueResponse `json:"venue"`
	Place         *placeResponse     `json:"place"`
	Weather       *weatherResponse   `json:"weather"`
}

type swarmVenueResponse struct {
	Name      string  `json:"name"`
	Category  *string `json:"category,omitempty"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func newSwarmCheckinResponse(row model.SwarmItem) *swarmCheckinResponse {
	return &swarmCheckinResponse{
		ID:            row.ID,
		OccurredAt:    row.OccurredAt.UTC(),
		OffsetMinutes: row.OffsetMinutes,
		Shout:         row.Shout,
		Venue: swarmVenueResponse{
			Name:      row.VenueName,
			Category:  row.Category,
			Latitude:  row.Latitude,
			Longitude: row.Longitude,
		},
		Place:   newPlaceResponse(row.Located),
		Weather: newWeatherResponse(row.Located),
	}
}

// ListCheckins handles GET /swarm/checkins: the Swarm check-ins of the acting user,
// newest first.
//
// PULSE-FR-122.
func (h *SwarmHandler) ListCheckins(w http.ResponseWriter, r *http.Request) {
	asked, failure := page.ReadRequest(r, page.Options{})
	if failure != nil {
		problem.Write(w, r, failure)

		return
	}

	listPage(
		w,
		r,
		h.logger,
		h.db,
		asked,
		func(ctx context.Context, tx *sqlx.Tx, seek page.Seek) ([]model.SwarmItem, error) {
			return repository.NewSwarmCheckin(tx).List(ctx, seek)
		},
		func(row model.SwarmItem) string { return row.ID },
		func(_ context.Context, _ *sqlx.Tx, rows []model.SwarmItem) ([]*swarmCheckinResponse, error) {
			items := make([]*swarmCheckinResponse, 0, len(rows))
			for _, row := range rows {
				items = append(items, newSwarmCheckinResponse(row))
			}

			return items, nil
		},
	)
}

// swarmConnectionResponse is the Swarm connection on the wire. It never holds the
// token.
type swarmConnectionResponse struct {
	Available bool       `json:"available"`
	State     string     `json:"state"`
	SyncedAt  *time.Time `json:"synced_at,omitempty"`
	FailedAt  *time.Time `json:"failed_at,omitempty"`
	Failure   *string    `json:"failure,omitempty"`
}

// newSwarmConnectionResponse reads a disconnected row as not connected.
//
// PULSE-FR-109: the state, the last sync, and the last failure.
func newSwarmConnectionResponse(
	available bool,
	row *model.SwarmConnection,
) swarmConnectionResponse {
	if row == nil || row.State == model.ConnectionDisconnected {
		return swarmConnectionResponse{Available: available, State: stateNotConnected}
	}

	return swarmConnectionResponse{
		Available: available,
		State:     string(row.State),
		SyncedAt:  inUTC(row.SyncedAt),
		FailedAt:  inUTC(row.FailedAt),
		Failure:   row.Failure,
	}
}

// GetConnection answers the Swarm connection of the acting user.
func (h *SwarmHandler) GetConnection(w http.ResponseWriter, r *http.Request) {
	row, err := h.swarm.Connection(r.Context())
	if err != nil {
		failRead(w, r, h.logger, "failed to read the Swarm connection", err)

		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, newSwarmConnectionResponse(h.swarm.Available(), row))
}

// DeleteConnection disconnects Swarm for the acting user.
func (h *SwarmHandler) DeleteConnection(w http.ResponseWriter, r *http.Request) {
	if err := h.swarm.Disconnect(r.Context()); err != nil {
		failWrite(w, r, h.logger, "failed to disconnect Swarm", err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// StartAuthorization answers the address of Swarm that the deck opens.
func (h *SwarmHandler) StartAuthorization(w http.ResponseWriter, r *http.Request) {
	address, err := h.swarm.Start(r.Context())
	if errors.Is(err, errs.ErrSwarmUnavailable) {
		problem.Write(w, r, &problem.Problem{
			Type:   typeSwarmUnavailable,
			Title:  "Swarm is not available.",
			Status: http.StatusConflict,
			Detail: "The installation holds no credentials of Maroid at Swarm.",
		})

		return
	}

	if err != nil {
		failWrite(w, r, h.logger, "failed to start the Swarm connect", err)

		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, map[string]string{"url": address})
}

// FinishAuthorization takes the return from Swarm, and sends the browser back to
// Preferences with the outcome. A log line never holds the query, which carries the
// code and the state.
func (h *SwarmHandler) FinishAuthorization(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	outcome := h.swarm.Finish(r.Context(), swarm.Callback{
		State: query.Get("state"),
		Code:  query.Get("code"),
		Error: query.Get("error"),
	})

	address, err := h.swarm.ReturnURL(r.Context(), outcome)
	if err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"failed to build the address of Preferences",
			slog.Any("error", err),
		)
		problem.Write(w, r, problem.NewInternal())

		return
	}

	http.Redirect(w, r, address, http.StatusFound)
}
