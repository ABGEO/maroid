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
	pathEvents = "/events"

	// eventDaysMax holds the six weeks of the grid of a month.
	eventDaysMax = 42

	eventTypeRound        = "round"
	eventTypeSwarmCheckin = "swarm_checkin"

	sourceSwarm = "swarm"

	// eventSwarmMax bounds the Swarm check-ins of one span, far above six weeks of use.
	eventSwarmMax = 10_000
)

// EventHandler provides the route that reads the events of a span for the calendar.
type EventHandler struct {
	logger *slog.Logger
	db     pluginapi.PluginDB
}

// NewEventHandler creates an EventHandler.
func NewEventHandler(logger *slog.Logger, db pluginapi.PluginDB) *EventHandler {
	return &EventHandler{logger: logger, db: db}
}

// Routes returns the route of the events.
func (h *EventHandler) Routes() []pluginapi.Route {
	return []pluginapi.Route{{
		Method:     http.MethodGet,
		Pattern:    pathEvents,
		Handler:    h.List,
		Permission: permission.EventsRead,
	}}
}

// eventResponse is one event on the wire: the members of every event, and the member
// that its type names.
type eventResponse struct {
	ID       string              `json:"id"`
	Type     string              `json:"type"`
	Source   string              `json:"source"`
	StartsAt time.Time           `json:"starts_at"`
	Title    string              `json:"title"`
	Round    *roundEventResponse `json:"round,omitempty"`

	SwarmCheckin *swarmCheckinResponse `json:"swarm_checkin,omitempty"`
}

type roundEventResponse struct {
	ID         string `json:"id"`
	ValueCount int    `json:"value_count"`
}

type eventListResponse struct {
	Items   []eventResponse `json:"items"`
	Sources []string        `json:"sources"`
}

func newRoundEventResponse(row model.RoundEvent) eventResponse {
	return eventResponse{
		ID:       row.ID,
		Type:     eventTypeRound,
		Source:   model.SourceTelegram,
		StartsAt: row.OccurrenceAt.UTC(),
		Title:    row.CheckinName,
		Round:    &roundEventResponse{ID: row.ID, ValueCount: row.ValueCount},
	}
}

// newSwarmEventResponse titles a Swarm check-in with its venue.
//
// PULSE-FR-126.
func newSwarmEventResponse(row model.SwarmItem) eventResponse {
	checkin := newSwarmCheckinResponse(row)

	return eventResponse{
		ID:           row.ID,
		Type:         eventTypeSwarmCheckin,
		Source:       sourceSwarm,
		StartsAt:     checkin.OccurredAt,
		Title:        checkin.Venue.Name,
		SwarmCheckin: checkin,
	}
}

// List handles GET /events: every event of the local days from and to, oldest first,
// and each source that holds an event at any time.
func (h *EventHandler) List(w http.ResponseWriter, r *http.Request) {
	days, ok := readSpan(w, r, eventDaysMax)
	if !ok {
		return
	}

	answer := eventListResponse{Items: []eventResponse{}, Sources: []string{}}

	err := inTx(
		r.Context(),
		h.db,
		"reading the events",
		func(ctx context.Context, tx *sqlx.Tx) error {
			rounds := repository.NewRound(tx)

			rows, txErr := rounds.ListEvents(ctx, days.from, days.to.AddDate(0, 0, 1))
			if txErr != nil {
				return fmt.Errorf("reading the events of the rounds: %w", txErr)
			}

			for _, row := range rows {
				answer.Items = append(answer.Items, newRoundEventResponse(row))
			}

			found, txErr := rounds.HasEvent(ctx)
			if txErr != nil {
				return fmt.Errorf("reading the sources of the events: %w", txErr)
			}

			if found {
				answer.Sources = append(answer.Sources, model.SourceTelegram)
			}

			return h.addSwarm(ctx, tx, days, &answer)
		},
	)
	if err != nil {
		failRead(w, r, h.logger, "failed to read the events", err)

		return
	}

	slices.SortStableFunc(answer.Items, func(a, b eventResponse) int {
		return a.StartsAt.Compare(b.StartsAt)
	})

	render.Status(r, http.StatusOK)
	render.JSON(w, r, answer)
}

func (h *EventHandler) addSwarm(
	ctx context.Context,
	tx *sqlx.Tx,
	days dayRange,
	answer *eventListResponse,
) error {
	checkins := repository.NewSwarmCheckin(tx)

	rows, err := checkins.ListRange(ctx, days.from, days.to.AddDate(0, 0, 1), eventSwarmMax)
	if err != nil {
		return fmt.Errorf("reading the events of the Swarm check-ins: %w", err)
	}

	for _, row := range rows {
		answer.Items = append(answer.Items, newSwarmEventResponse(row))
	}

	found, err := checkins.HasAny(ctx)
	if err != nil {
		return fmt.Errorf("reading the source of the Swarm check-ins: %w", err)
	}

	if found {
		answer.Sources = append(answer.Sources, sourceSwarm)
	}

	return nil
}
