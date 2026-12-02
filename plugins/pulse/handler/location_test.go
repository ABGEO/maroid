package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

type locationItem struct {
	ID          string     `json:"id"`
	OccurredAt  string     `json:"occurred_at"`
	Source      string     `json:"source"`
	Latitude    float64    `json:"latitude"`
	Longitude   float64    `json:"longitude"`
	Place       *placeBody `json:"place"`
	RoundID     *string    `json:"round_id"`
	CheckinName *string    `json:"checkin_name"`
}

func (app *api) locations(t *testing.T, from, to string) *httptest.ResponseRecorder {
	t.Helper()

	return app.as(t, http.MethodGet, "/locations?from="+from+"&to="+to, "")
}

func (app *api) locationItems(t *testing.T, from, to string) []locationItem {
	t.Helper()

	recorder := app.locations(t, from, to)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	return decode[struct {
		Items []locationItem `json:"items"`
	}](t, recorder).Items
}

// addLocations writes count location values of the user, one minute apart from the
// moment start.
func (app *api) addLocations(t *testing.T, user string, start string, count int) {
	t.Helper()

	pulsetest.Exec(t, app.DB, user, `
		INSERT INTO question_values
			(question_id, type, occurred_at, answered_at, source, latitude, longitude)
		SELECT q.id, 'location', moment AS occurred_at, moment AS answered_at, 'telegram', 41.7151, 44.8271
		FROM (SELECT id FROM questions WHERE type = 'location' LIMIT 1) q,
		     generate_series(CAST($1 AS timestamptz), CAST($1 AS timestamptz)
		         + ($2 - 1) * interval '1 minute', interval '1 minute') AS moment`,
		start, count)
}

// PULSE-SC-072: The locations of a day hold the value of Nina of that day alone, with
// its source, its check-in, its round, and its place, and no value of Beka.
func TestTheLocationsOfARangeHoldTheValuesOfThePerson(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.TurnOn(t, beka)
	app.AddLocation(t, pulsetest.At(23, 22, 0), 41.7151, 44.8271)
	answerLocation(t, app)
	app.LookupAt(t, nina, pulsetest.At(25, 0, 5))
	app.addLocations(t, beka, "2026-11-24T12:00:00+04:00", 1)

	items := app.locationItems(t, "2026-11-24", "2026-11-24")
	require.Len(t, items, 1)

	evening := pulsetest.ID(
		t,
		app.DB,
		nina,
		"SELECT id::text FROM rounds WHERE checkin_name = 'Evening'",
	)
	assert.Equal(t, "telegram", items[0].Source)
	assert.Equal(t, "2026-11-24T18:00:00Z", items[0].OccurredAt)
	assert.InDelta(t, 41.7151, items[0].Latitude, 0.00001)
	assert.Equal(t, &evening, items[0].RoundID)
	assert.Equal(t, new("Evening"), items[0].CheckinName)
	assert.Equal(t, tbilisi, items[0].Place)
}

// PULSE-SC-073: A value of 23:30 is in the range that ends on its day. A last day
// before the first answers 400, and 731 days answer 200.
func TestARangeOfLocationsSpansAnyCountOfDays(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.addLocations(t, nina, "2026-11-07T23:30:00+04:00", 1)

	assert.Len(t, app.locationItems(t, "2026-11-01", "2026-11-07"), 1)
	assert.Empty(t, app.locationItems(t, "2026-11-08", "2026-11-08"))

	assert.Equal(t, http.StatusBadRequest, app.locations(t, "2026-11-07", "2026-11-01").Code)
	assert.Equal(t, http.StatusOK, app.locations(t, "2024-01-01", "2025-12-31").Code)
}

// PULSE-SC-186: No range reads every location value of Nina, newest first, and no
// value of Beka. A first day alone answers 400.
func TestNoRangeReadsEveryLocation(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.TurnOn(t, beka)
	app.addLocations(t, nina, "2020-03-03T12:00:00+04:00", 1)
	app.addLocations(t, nina, "2026-11-24T12:00:00+04:00", 1)
	app.addLocations(t, beka, "2026-11-24T12:00:00+04:00", 1)

	recorder := app.as(t, http.MethodGet, "/locations", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	items := decode[struct {
		Items []locationItem `json:"items"`
	}](t, recorder).Items
	require.Len(t, items, 2)
	assert.Equal(t, "2026-11-24T08:00:00Z", items[0].OccurredAt)
	assert.Equal(t, "2020-03-03T08:00:00Z", items[1].OccurredAt)

	fromAlone := app.as(t, http.MethodGet, "/locations?from=2026-11-01", "")
	assert.Equal(t, http.StatusBadRequest, fromAlone.Code)
}

// PULSE-SC-074: A range of 10,000 locations answers each of them, and one more
// answers 422.
func TestARangeHoldsAtMostTenThousandLocations(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.addLocations(t, nina, "2026-11-01T00:00:00+04:00", 10_000)

	assert.Len(t, app.locationItems(t, "2026-11-01", "2026-11-30"), 10_000)

	app.addLocations(t, nina, "2026-11-20T12:00:00+04:00", 1)

	tooMany := app.locations(t, "2026-11-01", "2026-11-30")
	assert.Equal(t, http.StatusUnprocessableEntity, tooMany.Code)
	assert.Equal(t, []string{pointerTo}, pointers(t, tooMany))
}
