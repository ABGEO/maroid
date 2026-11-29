package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const answered = "answered"

type eventItem struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Source   string `json:"source"`
	StartsAt string `json:"starts_at"`
	Title    string `json:"title"`
	Round    *struct {
		ID         string `json:"id"`
		ValueCount int    `json:"value_count"`
	} `json:"round"`
}

type eventList struct {
	Items   []eventItem `json:"items"`
	Sources []string    `json:"sources"`
}

func (app *api) eventsIn(
	t *testing.T,
	user string,
	location *time.Location,
	from, to string,
) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, "/events?from="+from+"&to="+to, nil)
	recorder := httptest.NewRecorder()
	app.routerIn(user, location).ServeHTTP(recorder, request)

	return recorder
}

func (app *api) events(t *testing.T, user, from, to string) eventList {
	t.Helper()

	recorder := app.send(t, user, http.MethodGet, "/events?from="+from+"&to="+to, "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	return decode[eventList](t, recorder)
}

// addRound stores a round of the check-in at the moment, in the state, with one
// question for each outcome. Each answered question holds a value of the moment,
// answered 40 minutes later.
func (app *api) addRound(
	t *testing.T,
	user, checkin, moment, state string,
	outcomes ...string,
) string {
	t.Helper()

	id := pulsetest.ID(t, app.DB, user, `
		INSERT INTO rounds (checkin_id, checkin_name, occurrence_at, state)
		VALUES ((SELECT id FROM checkins WHERE name = $1), $1, $2, $3)
		RETURNING id::text`, checkin, moment, state)

	for position, outcome := range outcomes {
		pulsetest.Exec(t, app.DB, user, `
			WITH scale AS (SELECT id FROM questions WHERE type = 'scale' LIMIT 1),
			prompt AS (
				INSERT INTO prompts (round_id, question_id, position, state)
				SELECT $1, scale.id, $2, $3 FROM scale
				RETURNING id, question_id
			)
			INSERT INTO question_values
				(question_id, type, occurred_at, answered_at, source, prompt_id, number_value)
			SELECT prompt.question_id, 'scale', $4, CAST($4 AS timestamptz) + interval '40 minutes',
			       'telegram', prompt.id, 3
			FROM prompt
			WHERE $3 = 'answered'`, id, position+1, outcome, moment)
	}

	return id
}

func times(outcome string, count int) []string {
	out := make([]string, count)
	for index := range out {
		out[index] = outcome
	}

	return out
}

// PULSE-SC-100: The events of a day are its rounds with a value, oldest first, each
// with its count of values and the name of its check-in when it fired.
func TestTheEventsOfADayAreTheRoundsWithAValue(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.TurnOn(t, beka)

	morning := app.addRound(t, nina, "Morning", "2026-11-24T09:00:00+04:00", "done",
		times(answered, 6)...)
	midday := app.addRound(t, nina, "Midday", "2026-11-24T13:00:00+04:00", "started",
		answered, answered, "waiting", "pending", "pending")
	evening := app.addRound(t, nina, "Evening", "2026-11-24T22:00:00+04:00", "expired",
		answered, answered, answered, "expired", "pending", "pending")
	app.addRound(t, nina, "Weekly", "2026-11-24T18:00:00+04:00", "done",
		times("skipped", 3)...)
	app.addRound(t, nina, "Afternoon", "2026-11-24T17:00:00+04:00", "declined",
		times("pending", 2)...)
	app.addRound(t, beka, "Morning", "2026-11-24T09:00:00Z", "done", answered)
	pulsetest.Exec(t, app.DB, nina, "UPDATE checkins SET name = 'Wake' WHERE name = 'Morning'")

	recorder := app.send(t, nina, http.MethodGet, "/events?from=2026-11-24&to=2026-11-24", "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	items := decode[eventList](t, recorder).Items
	require.Len(t, items, 3)

	wanted := []struct {
		id    string
		title string
		count int
	}{{morning, "Morning", 6}, {midday, "Midday", 2}, {evening, "Evening", 3}}

	for index, want := range wanted {
		item := items[index]
		assert.Equal(t, want.id, item.ID)
		assert.Equal(t, "round", item.Type)
		assert.Equal(t, sourceTelegram, item.Source)
		assert.Equal(t, want.title, item.Title)
		require.NotNil(t, item.Round)
		assert.Equal(t, want.id, item.Round.ID)
		assert.Equal(t, want.count, item.Round.ValueCount)
	}

	members := decode[struct {
		Items []map[string]any `json:"items"`
	}](t, recorder).Items
	for _, member := range members {
		assert.ElementsMatch(t,
			[]string{"id", "type", "source", "starts_at", "title", "round"}, keys(member))
	}
}

func keys(member map[string]any) []string {
	out := make([]string, 0, len(member))
	for key := range member {
		out = append(out, key)
	}

	return out
}

// PULSE-SC-101: An event sits at the occurrence of its round, not at the answer, and
// the span follows the days of the zone of the person.
func TestAnEventSitsAtTheOccurrenceInTheZoneOfThePerson(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.addRound(t, nina, "Evening", "2026-11-24T22:00:00+04:00", "done", answered)
	app.addRound(t, nina, "Weekly", "2026-11-25T01:30:00+04:00", "done", answered)

	inTbilisi := app.eventsIn(t, nina, pulsetest.Tbilisi(), "2026-11-24", "2026-11-24")
	require.Equal(t, http.StatusOK, inTbilisi.Code, inTbilisi.Body.String())

	tbilisiItems := decode[eventList](t, inTbilisi).Items
	require.Len(t, tbilisiItems, 1)
	assert.Equal(t, "2026-11-24T18:00:00Z", tbilisiItems[0].StartsAt)

	inBerlin := app.eventsIn(t, nina, pulsetest.Berlin(), "2026-11-24", "2026-11-24")
	require.Equal(t, http.StatusOK, inBerlin.Code, inBerlin.Body.String())

	berlinItems := decode[eventList](t, inBerlin).Items
	require.Len(t, berlinItems, 2)
	assert.Equal(t, "2026-11-24T18:00:00Z", berlinItems[0].StartsAt)
	assert.Equal(t, "2026-11-24T21:30:00Z", berlinItems[1].StartsAt)
}

// PULSE-SC-102: The event, the round, and the location value of one answer hold the
// same moment.
func TestAnEventHoldsTheMomentOfItsRoundAndItsValue(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	answerLocation(t, app)

	events := app.events(t, nina, "2026-11-24", "2026-11-24").Items
	require.Len(t, events, 1)
	require.NotNil(t, events[0].Round)

	recorder := app.as(t, http.MethodGet, "/rounds/"+events[0].Round.ID, "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	round := decode[struct {
		OccurrenceAt string `json:"occurrence_at"`
	}](t, recorder)

	locations := app.locationItems(t, "2026-11-24", "2026-11-24")
	require.Len(t, locations, 1)

	assert.Equal(t, "2026-11-24T18:00:00Z", events[0].StartsAt)
	assert.Equal(t, events[0].StartsAt, round.OccurrenceAt)
	assert.Equal(t, events[0].StartsAt, locations[0].OccurredAt)
}

// PULSE-SC-103: A source with an event at any time stays in the sources of a span with
// no event, and a person with no event holds no source.
func TestTheSourcesHoldEverySourceWithAnEvent(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.TurnOn(t, beka)
	app.addRound(t, nina, "Evening", "2026-11-03T22:00:00+04:00", "done", answered)

	ninas := app.events(t, nina, "2026-11-24", "2026-11-24")
	assert.Empty(t, ninas.Items)
	assert.Equal(t, []string{sourceTelegram}, ninas.Sources)

	bekas := app.events(t, beka, "2026-11-24", "2026-11-24")
	assert.NotNil(t, bekas.Items)
	assert.Empty(t, bekas.Items)
	assert.Equal(t, []string{}, bekas.Sources)
}

// PULSE-SC-104: A last day before the first answers 400, 42 days answer 200, and 43
// days answer 422 at /to.
func TestASpanOfEventsHoldsAtMostSixWeeks(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)

	read := func(from, to string) *httptest.ResponseRecorder {
		return app.send(t, nina, http.MethodGet, "/events?from="+from+"&to="+to, "", "")
	}

	assert.Equal(t, http.StatusBadRequest, read("2026-11-07", "2026-11-01").Code)
	assert.Equal(t, http.StatusOK, read("2026-10-26", "2026-12-06").Code)

	tooLong := read("2026-10-26", "2026-12-07")
	assert.Equal(t, http.StatusUnprocessableEntity, tooLong.Code)
	assert.Equal(t, []string{pointerTo}, pointers(t, tooLong))
}
