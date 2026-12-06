package handler_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const typeRound = "round"

type healthDay struct {
	Date  string   `json:"date"`
	Count int      `json:"count"`
	Mean  *float64 `json:"mean"`
}

// daysIn reads the days of the question for one date, in the zone.
func (app *api) daysIn(
	t *testing.T,
	location *time.Location,
	questionID, date string,
) []healthDay {
	t.Helper()

	recorder := app.sendIn(t, nina, location, http.MethodGet,
		"/questions/"+questionID+"/days?from="+date+"&to="+date, "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	return decode[struct {
		Items []healthDay `json:"items"`
	}](t, recorder).Items
}

func zoneOf(t *testing.T, name string) *time.Location {
	t.Helper()

	location, err := time.LoadLocation(name)
	require.NoError(t, err)

	return location
}

// PULSE-SC-174: a Health value stays on its date in every zone, and a Telegram value
// keeps its local day.
func TestAHealthValueKeepsItsDate(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	require.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", november30, 8421)).Code)

	for _, name := range []string{"Asia/Tbilisi", "America/Chicago", "Pacific/Kiritimati"} {
		days := app.daysIn(t, zoneOf(t, name), app.steps, november30)
		require.Len(t, days, 1, name)
		assert.Equal(t, november30, days[0].Date, name)
		require.NotNil(t, days[0].Mean, name)
		assert.InDelta(t, 8421, *days[0].Mean, 0, name)
	}

	energy := app.numberQuestion(t, nina, "Energy")
	app.insertNumber(t, energy, "number", "2026-11-30T21:00:00Z", 3)

	days := app.daysIn(t, pulsetest.Tbilisi(), energy, "2026-12-01")
	require.Len(t, days, 1)
	assert.Equal(t, "2026-12-01", days[0].Date)
}

// PULSE-SC-175: a Health value carries its date, and the sources name Apple Health.
func TestAHealthValueCarriesItsDate(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	require.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", november30, 8421)).Code)

	energy := app.numberQuestion(t, nina, "Energy")
	app.insertNumber(t, energy, "number", "2026-11-30T10:00:00Z", 3)

	type valueBody struct {
		Source string  `json:"source"`
		Date   *string `json:"date"`
	}

	read := func(questionID string) []valueBody {
		recorder := app.as(t, http.MethodGet,
			"/questions/"+questionID+"/values?from=2026-11-30&to=2026-11-30", "")
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

		return decode[page[valueBody]](t, recorder).Items
	}

	date := november30
	assert.Equal(t, []valueBody{{Source: sourceHealth, Date: &date}}, read(app.steps))
	assert.Equal(t, []valueBody{{Source: sourceTelegram}}, read(energy))

	sources := app.as(t, http.MethodGet, "/sources", "")
	require.Equal(t, http.StatusOK, sources.Code)
	assert.Equal(t, sourceBody{
		Attribution: "Data from Apple Health",
		URL:         "https://www.apple.com/health/",
	}, decode[map[string]sourceBody](t, sources)["apple_health"])
}

// PULSE-SC-176: GET /health answers the push address and each metric with its question
// and its last receipt, to its person alone.
func TestTheHealthStateNamesTheMetricAndTheReceipt(t *testing.T) {
	t.Parallel()

	app := newHealthApp(t)
	app.Clock.Set(time.Date(2026, time.November, 29, 10, 0, 0, 0, pulsetest.Tbilisi()))
	id := app.linkSteps(t, nina, app.steps)

	type state struct {
		PushURL string             `json:"push_url"`
		Metrics []healthMetricBody `json:"metrics"`
	}

	read := func(user string) state {
		recorder := app.send(t, user, http.MethodGet, "/health", "", "")
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

		return decode[state](t, recorder)
	}

	first := read(nina)
	assert.Equal(t, externalURL+"/health/values", first.PushURL)
	require.Len(t, first.Metrics, 1)
	assert.Equal(t, id, first.Metrics[0].ID)
	assert.Equal(t, "steps", first.Metrics[0].Key)
	assert.Equal(t, "Steps", first.Metrics[0].Question.Prompt)
	assert.True(t, app.Clock.Now().Equal(first.Metrics[0].LinkedAt))
	assert.Nil(t, first.Metrics[0].ReceivedAt)
	assert.False(t, first.Metrics[0].Stale)

	require.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", "2026-11-28", 8421)).Code)

	second := read(nina)
	require.NotNil(t, second.Metrics[0].ReceivedAt)
	assert.True(t, app.Clock.Now().Equal(*second.Metrics[0].ReceivedAt))
	assert.Empty(t, read(beka).Metrics)
}

// PULSE-SC-180: the calendar holds an all-day event for each Health value, under the
// source apple_health.
func TestTheCalendarHoldsTheHealthValues(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	app.TurnOn(t, nina)
	app.addRound(t, nina, "Morning", "2026-11-30T05:00:00Z", "done", answered)
	require.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", november30, 8421)).Code)

	recorder := app.send(t, nina, http.MethodGet, "/events?from=2026-11-30&to=2026-12-06", "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	type healthEvent struct {
		Type        string `json:"type"`
		Source      string `json:"source"`
		Title       string `json:"title"`
		AllDay      bool   `json:"all_day"`
		Date        string `json:"date"`
		HealthValue *struct {
			QuestionID string  `json:"question_id"`
			Number     float64 `json:"number"`
		} `json:"health_value"`
	}

	body := decode[struct {
		Items   []healthEvent `json:"items"`
		Sources []string      `json:"sources"`
	}](t, recorder)

	require.Len(t, body.Items, 2)
	assert.Equal(t, []string{"health_value", typeRound},
		[]string{body.Items[0].Type, body.Items[1].Type},
		"the all-day event starts at the midnight of its day")

	event := body.Items[0]
	assert.Equal(t, "health_value", event.Type)
	assert.Equal(t, "apple_health", event.Source)
	assert.Equal(t, "Steps", event.Title)
	assert.True(t, event.AllDay)
	assert.Equal(t, november30, event.Date)
	require.NotNil(t, event.HealthValue)
	assert.Equal(t, app.steps, event.HealthValue.QuestionID)
	assert.InDelta(t, 8421, event.HealthValue.Number, 0)
	assert.Equal(t, []string{"telegram", "apple_health"}, body.Sources)
}
