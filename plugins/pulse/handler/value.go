package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/libs/rest/problem"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/permission"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

const (
	pathValues = "/questions/{id}/values"
	pathDays   = "/questions/{id}/days"

	paramFrom = "from"
	paramTo   = "to"

	daysMax     = 366
	hoursPerDay = 24
)

// ValueHandler provides the routes that read the values of a question.
type ValueHandler struct {
	logger *slog.Logger
	db     pluginapi.PluginDB
}

// NewValueHandler creates a ValueHandler.
func NewValueHandler(logger *slog.Logger, db pluginapi.PluginDB) *ValueHandler {
	return &ValueHandler{logger: logger, db: db}
}

// Routes returns the routes of the values.
func (h *ValueHandler) Routes() []pluginapi.Route {
	return []pluginapi.Route{
		{
			Method:     http.MethodGet,
			Pattern:    pathValues,
			Handler:    h.List,
			Permission: permission.CheckinsUse,
		},
		{
			Method:     http.MethodGet,
			Pattern:    pathDays,
			Handler:    h.Days,
			Permission: permission.CheckinsUse,
		},
	}
}

// List handles GET /questions/{id}/values: the values of the local days from and to,
// newest first.
func (h *ValueHandler) List(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	asked, failure := page.ReadRequest(r, page.Options{Filters: []string{paramFrom, paramTo}})
	if failure != nil {
		problem.Write(w, r, failure)

		return
	}

	days, ok := readRange(w, r, asked.Filters[paramFrom], asked.Filters[paramTo])
	if !ok {
		return
	}

	if !h.questionExists(w, r, id) {
		return
	}

	end := days.to.AddDate(0, 0, 1)

	listPage(w, r, h.logger, h.db, asked,
		func(ctx context.Context, tx *sqlx.Tx, seek page.Seek) ([]model.Mapped, error) {
			return repository.NewValue(tx).List(ctx, id, days.from, end, seek)
		},
		func(row model.Mapped) string { return row.ID },
		func(_ context.Context, _ *sqlx.Tx, rows []model.Mapped) ([]valueResponse, error) {
			items := make([]valueResponse, 0, len(rows))
			for _, row := range rows {
				item := newValueResponse(row.Value)
				item.RoundID = row.RoundID
				items = append(items, item)
			}

			return items, nil
		},
	)
}

// Days handles GET /questions/{id}/days: one page of the local days that hold a value,
// oldest first, over at most 366 days.
func (h *ValueHandler) Days(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	asked, days, ok := readDayPage(w, r)
	if !ok {
		return
	}

	if !h.questionExists(w, r, id) {
		return
	}

	listPage(w, r, h.logger, h.db, asked,
		func(ctx context.Context, tx *sqlx.Tx, seek page.Seek) ([]model.Day, error) {
			return repository.NewValue(tx).Days(ctx, id, days.from, days.to,
				pluginapi.ActingTimeZone(ctx), seek)
		},
		func(row model.Day) string { return row.Date },
		func(ctx context.Context, tx *sqlx.Tx, rows []model.Day) ([]dayResponse, error) {
			question, err := repository.NewQuestion(tx).GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("reading the question %s: %w", id, err)
			}

			return presentDays(question.Type, rows), nil
		},
	)
}

func (h *ValueHandler) questionExists(w http.ResponseWriter, r *http.Request, id string) bool {
	err := inTx(
		r.Context(),
		h.db,
		"reading the question",
		func(ctx context.Context, tx *sqlx.Tx) error {
			if _, txErr := repository.NewQuestion(tx).GetByID(ctx, id); txErr != nil {
				return fmt.Errorf("reading the question %s: %w", id, txErr)
			}

			return nil
		},
	)
	if err != nil {
		failRead(w, r, h.logger, "failed to read the question", err)

		return false
	}

	return true
}

// valueResponse is a value on the wire. The type of the question chooses the member
// that holds it.
type valueResponse struct {
	ID         string           `json:"id"`
	OccurredAt time.Time        `json:"occurred_at"`
	AnsweredAt time.Time        `json:"answered_at"`
	Source     string           `json:"source"`
	Date       string           `json:"date,omitempty"`
	Number     *float64         `json:"number,omitempty"`
	Boolean    *bool            `json:"boolean,omitempty"`
	ChoiceID   *string          `json:"choice_id,omitempty"`
	Text       *string          `json:"text,omitempty"`
	Latitude   *float64         `json:"latitude,omitempty"`
	Longitude  *float64         `json:"longitude,omitempty"`
	Place      *placeResponse   `json:"place,omitempty"`
	Weather    *weatherResponse `json:"weather,omitempty"`
	RoundID    *string          `json:"round_id,omitempty"`
}

func newValueResponse(value model.Value) valueResponse {
	response := valueResponse{
		ID:         value.ID,
		OccurredAt: value.OccurredAt.UTC(),
		AnsweredAt: value.AnsweredAt.UTC(),
		Source:     value.Source,
		Number:     value.Number,
		Boolean:    value.Boolean,
		ChoiceID:   value.ChoiceID,
		Text:       value.Text,
		Latitude:   value.Latitude,
		Longitude:  value.Longitude,
	}

	if value.Source == model.SourceAppleHealth {
		response.Date = value.OccurredAt.UTC().Format(time.DateOnly)
	}

	if value.Type == model.QuestionTypeLocation {
		response.Place = newPlaceResponse(value.Located)
		response.Weather = newWeatherResponse(value.Located)
	}

	return response
}

// The states of a place or a day weather on the wire.
const (
	stateNotYet  = "not_yet"
	stateKnown   = "known"
	stateNoPlace = "no_place"
	stateUnknown = "unknown"
)

// placeResponse is the place of a location value. The names hold when it is known.
type placeResponse struct {
	State       string  `json:"state"`
	City        *string `json:"city,omitempty"`
	Region      *string `json:"region,omitempty"`
	Country     *string `json:"country,omitempty"`
	CountryCode *string `json:"country_code,omitempty"`
}

func newPlaceResponse(located model.Located) *placeResponse {
	switch {
	case located.PlaceState == nil || *located.PlaceState == model.LookupPending:
		return &placeResponse{State: stateNotYet}
	case *located.PlaceState == model.LookupUnknown:
		return &placeResponse{State: stateUnknown}
	case located.PlaceFound == nil || !*located.PlaceFound:
		return &placeResponse{State: stateNoPlace}
	default:
		return &placeResponse{
			State:       stateKnown,
			City:        located.City,
			Region:      located.Region,
			Country:     located.Country,
			CountryCode: located.CountryCode,
		}
	}
}

// weatherResponse is the weather of the local day of a location value. Every value
// holds when it is known.
type weatherResponse struct {
	State           string           `json:"state"`
	Date            *string          `json:"date,omitempty"`
	Condition       *model.Condition `json:"condition,omitempty"`
	TemperatureMax  *float64         `json:"temperature_max,omitempty"`
	TemperatureMin  *float64         `json:"temperature_min,omitempty"`
	TemperatureMean *float64         `json:"temperature_mean,omitempty"`
	Precipitation   *float64         `json:"precipitation,omitempty"`
	Snowfall        *float64         `json:"snowfall,omitempty"`
	Sunshine        *float64         `json:"sunshine,omitempty"`
	WindSpeedMax    *float64         `json:"wind_speed_max,omitempty"`
}

func newWeatherResponse(located model.Located) *weatherResponse {
	switch {
	case located.WeatherState == nil || *located.WeatherState == model.LookupPending:
		return &weatherResponse{State: stateNotYet}
	case *located.WeatherState == model.LookupUnknown || located.WeatherDate == nil:
		return &weatherResponse{State: stateUnknown}
	default:
		date := located.WeatherDate.Format(time.DateOnly)

		return &weatherResponse{
			State:           stateKnown,
			Date:            &date,
			Condition:       located.Condition,
			TemperatureMax:  located.TemperatureMax,
			TemperatureMin:  located.TemperatureMin,
			TemperatureMean: located.TemperatureMean,
			Precipitation:   located.PrecipitationMM,
			Snowfall:        located.SnowfallCM,
			Sunshine:        located.SunshineHours,
			WindSpeedMax:    located.WindSpeedMaxKMH,
		}
	}
}

// dayRange is a range of local days, both included.
type dayRange struct {
	from time.Time
	to   time.Time
}

// count answers the count of local days in the range. The days are read in UTC, so a
// change of daylight saving time adds no hour.
func (d dayRange) count() int {
	day := func(moment time.Time) time.Time {
		return time.Date(moment.Year(), moment.Month(), moment.Day(), 0, 0, 0, 0, time.UTC)
	}

	return int(day(d.to).Sub(day(d.from)).Hours()/hoursPerDay) + 1
}

// readRange reads the local days from and to in the zone of the acting user.
func readRange(w http.ResponseWriter, r *http.Request, from string, to string) (dayRange, bool) {
	zone := pluginapi.ActingTimeZone(r.Context())

	first, err := time.ParseInLocation(time.DateOnly, from, zone)
	if err != nil {
		problem.Write(w, r, problem.NewRequestInvalid().
			WithDetail("The from parameter is not valid: it takes a date, 2026-11-24."))

		return dayRange{}, false
	}

	last, err := time.ParseInLocation(time.DateOnly, to, zone)
	if err != nil || last.Before(first) {
		problem.Write(w, r, problem.NewRequestInvalid().
			WithDetail("The to parameter is not valid: it takes a date that is from or later."))

		return dayRange{}, false
	}

	return dayRange{from: first, to: last}, true
}

// readSpan reads the range of the query, and refuses one over most days.
func readSpan(w http.ResponseWriter, r *http.Request, most int) (dayRange, bool) {
	query := r.URL.Query()

	days, ok := readRange(w, r, query.Get(paramFrom), query.Get(paramTo))
	if !ok {
		return dayRange{}, false
	}

	return days, withinSpan(w, r, days, most)
}

// readDayPage reads the page and the range of a list of days, and refuses a range
// over a year of days.
func readDayPage(w http.ResponseWriter, r *http.Request) (page.Request, dayRange, bool) {
	asked, failure := page.ReadRequest(r, page.Options{
		Filters: []string{paramFrom, paramTo},
		Key:     page.DateKey,
	})
	if failure != nil {
		problem.Write(w, r, failure)

		return page.Request{}, dayRange{}, false
	}

	days, ok := readRange(w, r, asked.Filters[paramFrom], asked.Filters[paramTo])
	if !ok || !withinSpan(w, r, days, daysMax) {
		return page.Request{}, dayRange{}, false
	}

	return asked, days, true
}

// withinSpan refuses a range over most days.
func withinSpan(w http.ResponseWriter, r *http.Request, days dayRange, most int) bool {
	if days.count() > most {
		writeField(w, r, paramTo, fmt.Sprintf("must lie at most %d days after from", most))

		return false
	}

	return true
}

// dayResponse is one local day of the values of a question.
type dayResponse struct {
	Date     string   `json:"date"`
	Count    int      `json:"count"`
	Mean     *float64 `json:"mean,omitempty"`
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
	YesCount *int     `json:"yes_count,omitempty"`
	ChoiceID *string  `json:"choice_id,omitempty"`
}

func presentDays(kind model.QuestionType, grouped []model.Day) []dayResponse {
	items := make([]dayResponse, 0, len(grouped))

	for _, day := range grouped {
		item := dayResponse{Date: day.Date, Count: day.Count}

		switch kind {
		case model.QuestionTypeScale, model.QuestionTypeNumber:
			item.Mean, item.Min, item.Max = day.Mean, day.Min, day.Max
		case model.QuestionTypeBoolean:
			yes := day.YesCount
			item.YesCount = &yes
		case model.QuestionTypeChoice:
			item.ChoiceID = day.ChoiceID
		case model.QuestionTypeText, model.QuestionTypeLocation:
		}

		items = append(items, item)
	}

	return items
}
