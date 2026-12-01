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
	eventTypeFlight       = "flight"
	eventTypeHealthValue  = "health_value"

	sourceSwarm     = "swarm"
	sourceJetLovers = "jetlovers"

	// eventSwarmMax bounds the Swarm check-ins of one span, far above six weeks of use.
	eventSwarmMax = 10_000
	// eventFlightMax bounds the flights of one span, far above six weeks of travel.
	eventFlightMax = 10_000
	// eventHealthMax bounds the Health values of one span, far above six weeks of metrics.
	eventHealthMax = 10_000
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
	AllDay   bool                `json:"all_day,omitempty"`
	Date     string              `json:"date,omitempty"`

	SwarmCheckin *swarmCheckinResponse `json:"swarm_checkin,omitempty"`
	Flight       *flightResponse       `json:"flight,omitempty"`
	HealthValue  *healthValueResponse  `json:"health_value,omitempty"`
}

// healthValueResponse is the members of an event of a Health value.
type healthValueResponse struct {
	QuestionID string  `json:"question_id"`
	Number     float64 `json:"number"`
	Unit       string  `json:"unit,omitempty"`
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

// newFlightEventResponse places a flight on its day, from the midnight that starts the
// day in the zone of the person.
func newFlightEventResponse(row model.JetLoversItem, zone *time.Location) eventResponse {
	flight := newFlightResponse(row)
	day := row.FlownOn

	return eventResponse{
		ID:       row.ID,
		Type:     eventTypeFlight,
		Source:   sourceJetLovers,
		StartsAt: time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, zone).UTC(),
		Title:    flight.title(),
		AllDay:   true,
		Date:     flight.Date,
		Flight:   flight,
	}
}

// newHealthEventResponse places a Health value on its date, from the midnight that
// starts the date in the zone of the person, as a flight.
func newHealthEventResponse(row model.HealthEvent, zone *time.Location) eventResponse {
	day := row.OccurredAt.UTC()

	return eventResponse{
		ID:       row.ID,
		Type:     eventTypeHealthValue,
		Source:   model.SourceAppleHealth,
		StartsAt: time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, zone).UTC(),
		Title:    row.Prompt,
		AllDay:   true,
		Date:     row.Date(),
		HealthValue: &healthValueResponse{
			QuestionID: row.QuestionID,
			Number:     row.Number,
			Unit:       row.Unit(),
		},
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

			if txErr = h.addSwarm(ctx, tx, days, &answer); txErr != nil {
				return txErr
			}

			if txErr = h.addFlights(ctx, tx, days, &answer); txErr != nil {
				return txErr
			}

			return h.addHealth(ctx, tx, days, &answer)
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

func (h *EventHandler) addFlights(
	ctx context.Context,
	tx *sqlx.Tx,
	days dayRange,
	answer *eventListResponse,
) error {
	flights := repository.NewJetLoversFlight(tx)

	rows, err := flights.ListRange(ctx, days.from, days.to, eventFlightMax)
	if err != nil {
		return fmt.Errorf("reading the events of the flights: %w", err)
	}

	zone := pluginapi.ActingTimeZone(ctx)
	for _, row := range slices.Backward(rows) {
		answer.Items = append(answer.Items, newFlightEventResponse(row, zone))
	}

	found, err := flights.HasAny(ctx)
	if err != nil {
		return fmt.Errorf("reading the source of the flights: %w", err)
	}

	if found {
		answer.Sources = append(answer.Sources, sourceJetLovers)
	}

	return nil
}

func (h *EventHandler) addHealth(
	ctx context.Context,
	tx *sqlx.Tx,
	days dayRange,
	answer *eventListResponse,
) error {
	values := repository.NewValue(tx)

	rows, err := values.ListHealthRange(ctx, days.from, days.to, eventHealthMax)
	if err != nil {
		return fmt.Errorf("reading the events of the Health values: %w", err)
	}

	zone := pluginapi.ActingTimeZone(ctx)
	for _, row := range slices.Backward(rows) {
		answer.Items = append(answer.Items, newHealthEventResponse(row, zone))
	}

	found, err := values.HasHealth(ctx)
	if err != nil {
		return fmt.Errorf("reading the source of the Health values: %w", err)
	}

	if found {
		answer.Sources = append(answer.Sources, model.SourceAppleHealth)
	}

	return nil
}
