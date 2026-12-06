package handler_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

type eventDay struct {
	Date   string         `json:"date"`
	Counts map[string]int `json:"counts"`
}

type eventDayPage struct {
	Items     []eventDay `json:"items"`
	Self      string     `json:"self"`
	First     string     `json:"first"`
	Next      *string    `json:"next"`
	Prev      *string    `json:"prev"`
	FirstDate *string    `json:"first_date"`
	Sources   []string   `json:"sources"`
}

func (app *api) eventDays(t *testing.T, target string) eventDayPage {
	t.Helper()

	recorder := app.send(t, nina, http.MethodGet, target, "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	return decode[eventDayPage](t, recorder)
}

// replaceQuery answers the address with one parameter of its query set to the value.
func replaceQuery(t *testing.T, address, name, value string) string {
	t.Helper()

	parsed, err := url.Parse(address)
	require.NoError(t, err)

	query := parsed.Query()
	query.Set(name, value)
	parsed.RawQuery = query.Encode()

	return parsed.RequestURI()
}

// addHealthValue stores a Health value of the question as Nina, at 00:00 UTC of the
// date, as a push stores it.
func (app *api) addHealthValue(t *testing.T, questionID, date string, number float64) {
	t.Helper()

	pulsetest.Exec(t, app.DB, nina, `
		INSERT INTO question_values (question_id, type, occurred_at, answered_at, source, number_value)
		VALUES ($1, 'number', CAST($2 AS date) AT TIME ZONE 'UTC', now(), 'apple_health', $3)`,
		questionID, date, number)
}

// PULSE-SC-188: A day counts each event once, from every source, with the first day and
// the sources of the person. A year reads in pages, and a span over 366 days answers 422.
func TestEveryEventOfADayCountsOnce(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.TurnOn(t, beka)

	app.addRound(t, nina, "Evening", "2026-11-24T22:00:00+04:00", "done", times(answered, 5)...)
	app.addRound(t, nina, "Midday", "2026-11-24T13:00:00+04:00", "expired", "expired")
	app.addRound(t, beka, "Evening", "2026-11-24T22:00:00+04:00", "done", answered)
	app.addSwarm(t, "2026-11-24T10:00:00+04:00", 2)
	app.addSwarm(t, "2024-03-03T10:00:00+04:00", 1)

	flight := pulsetest.FlightA()
	flight.FlownOn = time.Date(2026, time.November, 24, 0, 0, 0, 0, time.UTC)
	pulsetest.StoreFlights(t, app.DB, nina, flight)

	app.addHealthValue(t, app.numberQuestion(t, nina, "Steps"), "2026-11-24", 8421)
	app.addHealthValue(t, app.numberQuestion(t, nina, "Weight"), "2026-11-24", 72)

	year := app.eventDays(t, "/event-days?from=2026-01-01&to=2026-12-31")
	require.Len(t, year.Items, 1)
	assert.Equal(t, "2026-11-24", year.Items[0].Date)
	assert.Equal(
		t,
		map[string]int{sourceTelegram: 1, sourceSwarm: 2, sourceJetLovers: 1, sourceHealth: 2},
		year.Items[0].Counts,
	)
	require.NotNil(t, year.FirstDate)
	assert.Equal(t, "2024-03-03", *year.FirstDate)
	assert.ElementsMatch(
		t,
		[]string{sourceTelegram, sourceSwarm, sourceJetLovers, sourceHealth},
		year.Sources,
	)

	tooLong := app.send(
		t,
		nina,
		http.MethodGet,
		"/event-days?from=2026-01-01&to=2027-01-02",
		"",
		"",
	)
	assert.Equal(t, http.StatusUnprocessableEntity, tooLong.Code)
	assert.Equal(t, []string{pointerTo}, pointers(t, tooLong))
}

// PULSE-SC-188: 365 days of events read in four pages of 100, 100, 100, and 65, with
// no date twice, and every page holds the first day and the sources.
func TestTheEventDaysOfAYearReadInPages(t *testing.T) {
	t.Parallel()

	app := newAPI(t)

	pulsetest.Exec(t, app.DB, nina, `
		WITH venue AS (
			INSERT INTO swarm_venues (swarm_id, name, latitude, longitude, city, country, country_code)
			VALUES ('palmebi', 'Palmebi', 41.717039, 44.797151, 'Tbilisi', 'Georgia', 'GE')
			RETURNING id
		)
		INSERT INTO swarm_checkins (swarm_id, venue_id, occurred_at, offset_minutes)
		SELECT 'day-' || n, venue.id, TIMESTAMPTZ '2025-01-01 12:00:00+04' + n * interval '1 day', 240
		FROM venue, generate_series(0, 364) AS n`)

	target := "/event-days?from=2025-01-01&to=2025-12-31&limit=100"
	seen := map[string]bool{}
	sizes := []int{}

	current := app.eventDays(t, target)
	assert.Nil(t, current.Prev)
	assert.NotEmpty(t, current.First)
	firstCursor := current.Next

	for {
		sizes = append(sizes, len(current.Items))

		for _, item := range current.Items {
			assert.False(t, seen[item.Date], item.Date)
			seen[item.Date] = true
		}

		assert.NotEmpty(t, current.Self)
		require.NotNil(t, current.FirstDate)
		assert.Equal(t, "2025-01-01", *current.FirstDate)
		assert.Equal(t, []string{sourceSwarm}, current.Sources)

		if current.Next == nil {
			break
		}

		current = app.eventDays(t, *current.Next)
	}

	assert.Equal(t, []int{100, 100, 100, 65}, sizes)

	require.NotNil(t, firstCursor)
	stale := app.send(t, nina, http.MethodGet,
		replaceQuery(t, *firstCursor, "to", "2025-06-30"), "", "")
	assert.Equal(t, http.StatusBadRequest, stale.Code)
	assert.Contains(t, stale.Body.String(), "cursor-stale")
}

// PULSE-SC-189: A round at 02:00 in Tbilisi, a flight, and a Health value count on the
// day where the calendar shows them.
func TestADayCountsTheEventsThatTheCalendarShows(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)

	app.addRound(t, nina, "Morning", "2026-11-24T02:00:00+04:00", "done", answered)

	flight := pulsetest.FlightA()
	flight.FlownOn = time.Date(2026, time.November, 24, 0, 0, 0, 0, time.UTC)
	pulsetest.StoreFlights(t, app.DB, nina, flight)

	app.addHealthValue(t, app.numberQuestion(t, nina, "Steps"), "2026-11-24", 8421)

	days := app.eventDays(t, "/event-days?from=2026-11-20&to=2026-11-30")
	require.Len(t, days.Items, 1)
	assert.Equal(t, "2026-11-24", days.Items[0].Date)

	total := 0
	for _, count := range days.Items[0].Counts {
		total += count
	}

	assert.Equal(t, 3, total)
	assert.Len(t, app.events(t, nina, "2026-11-24", "2026-11-24").Items, 3)
}
