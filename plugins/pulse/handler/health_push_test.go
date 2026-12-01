package handler_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

// linkedApp is a healthApp whose metric steps feeds "Steps".
func linkedApp(t *testing.T) *healthApp {
	t.Helper()

	app := newHealthApp(t)
	app.linkSteps(t, nina, app.steps)

	return app
}

// stepsOfDays answers one item of steps for each of the count days to 2026-11-30.
func stepsOfDays(count int, value int) []string {
	last := time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)

	items := make([]string, 0, count)
	for offset := range count {
		day := last.AddDate(0, 0, -offset).Format(time.DateOnly)
		items = append(items, pushItem("steps", day, value+offset))
	}

	return items
}

// PULSE-SC-170: a value that is a JSON string is no number.
func TestAValueIsANumber(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)

	refused := app.push(t, nina, `{"metric":"steps","date":november30,"value":"8421"}`)
	require.Equal(t, http.StatusBadRequest, refused.Code, refused.Body.String())
	assert.Equal(t, "/problems/http/body-invalid", decode[failure](t, refused).Type)

	stored := app.push(t, nina, pushItem("steps", november30, "8421.0"))
	require.Equal(t, http.StatusOK, stored.Code, stored.Body.String())
	assert.Equal(t, map[string]float64{november30: 8421}, app.healthValues(t, nina, app.steps))
}

// PULSE-SC-167: a push stores the values for the acting user, and another person reads
// none of them.
func TestAPushStoresForTheActingUser(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)

	stored := app.push(t, nina, pushItem("steps", november30, 8421))
	require.Equal(t, http.StatusOK, stored.Code, stored.Body.String())
	assert.JSONEq(t, `{"stored":1}`, stored.Body.String())

	var value struct {
		Source     string    `db:"source"`
		PromptID   *string   `db:"prompt_id"`
		OccurredAt time.Time `db:"occurred_at"`
		AnsweredAt time.Time `db:"answered_at"`
		Number     float64   `db:"number_value"`
	}

	require.NoError(t, app.DB.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		return tx.Get(&value, `
			SELECT source, prompt_id, occurred_at, answered_at, number_value
			FROM question_values WHERE question_id = $1`, app.steps)
	}))
	assert.Equal(t, "apple_health", value.Source)
	assert.Nil(t, value.PromptID)
	assert.True(t, value.OccurredAt.Equal(time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)))
	assert.True(t, value.AnsweredAt.Equal(app.Clock.Now()))
	assert.InDelta(t, 8421, value.Number, 0)

	assert.Equal(t, 0, pulsetest.Count(t, app.DB, beka, "SELECT count(*) FROM health_metrics"))
	assert.Equal(t, 0, pulsetest.Count(t, app.DB, beka, "SELECT count(*) FROM question_values"))
}

// PULSE-SC-168: a push holds 1 to 1000 items.
func TestAPushHoldsOneToAThousandItems(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)

	for _, count := range []int{0, 1001} {
		refused := app.push(t, nina, stepsOfDays(count, 1)...)
		assert.Equal(t, []fieldError{{"#/items", "must hold 1 to 1000 items"}},
			fieldErrors(t, refused), count)
	}

	assert.Empty(t, app.healthValues(t, nina, app.steps))

	stored := app.push(t, nina, stepsOfDays(1000, 1)...)
	require.Equal(t, http.StatusOK, stored.Code, stored.Body.String())
	assert.JSONEq(t, `{"stored":1000}`, stored.Body.String())
}

// PULSE-SC-169: one refused item stores nothing, and the answer names each refused
// member in the order of the items.
func TestARefusedItemStoresNothing(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)

	refused := app.push(t, nina,
		pushItem("steps", "2026-11-29", 9000),
		pushItem("steps", "2026-12-02", 9000),
		pushItem("steps", november30, 120000),
	)
	assert.Equal(t, []fieldError{
		{"#/items/1/date", "must be today or earlier in Asia/Tbilisi"},
		{"#/items/2/value", detailLimits},
	}, fieldErrors(t, refused))
	assert.Empty(t, app.healthValues(t, nina, app.steps))
	assert.Equal(t, 0, pulsetest.Count(t, app.DB, nina,
		"SELECT count(*) FROM health_metrics WHERE received_at IS NOT NULL"))
}

// PULSE-SC-170: each kind of refused item answers its pointer and its detail.
func TestEachKindOfRefusedItem(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	valid := []string{
		pushItem("steps", "2026-11-27", 1),
		pushItem("steps", "2026-11-28", 2),
		pushItem("steps", "2026-11-29", 3),
	}

	cases := []struct {
		item string
		want fieldError
	}{
		{
			pushItem("heart_rate", november30, 60),
			fieldError{pointerMetric3, detailNoMetric},
		},
		{
			`{"metric":"steps","date":"2026-11-30"}`,
			fieldError{pointerValue3, "must be a number"},
		},
		{
			pushItem("steps", november30, -5),
			fieldError{pointerValue3, detailLimits},
		},
		{
			pushItem("steps", november30, 120000),
			fieldError{pointerValue3, detailLimits},
		},
		{
			pushItem("steps", "2026-02-30", 1),
			fieldError{pointerDate3, "must be a date, 2026-11-30"},
		},
		{
			pushItem("steps", "2026-12-02", 1),
			fieldError{pointerDate3, "must be today or earlier in Asia/Tbilisi"},
		},
		{
			pushItem("steps", "2026-11-28", 1),
			fieldError{pointerDate3, "repeats the metric and the date of item 1"},
		},
	}

	for _, item := range cases {
		refused := app.push(t, nina, append(append([]string{}, valid...), item.item)...)
		assert.Equal(t, []fieldError{item.want}, fieldErrors(t, refused), item.item)
	}
}

// PULSE-SC-170: a key of no metric, or a metric with an archived question, refuses every
// item of the key.
func TestARefusedMetricRefusesEveryItem(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	valid := []string{
		pushItem("steps", "2026-11-27", 1),
		pushItem("steps", "2026-11-28", 2),
		pushItem("steps", "2026-11-29", 3),
	}

	noMetric := newHealthApp(t)
	assert.Equal(t,
		[]fieldError{
			{pointerMetric0, detailNoMetric},
			{"#/items/1/metric", detailNoMetric},
			{"#/items/2/metric", detailNoMetric},
			{pointerMetric3, detailNoMetric},
		},
		fieldErrors(t, noMetric.push(t, nina, append(append([]string{}, valid...),
			pushItem("steps", november30, 1))...)))

	pulsetest.Exec(t, app.DB, nina, "UPDATE questions SET archived_at = now() WHERE id = $1",
		app.steps)
	assert.Equal(t,
		[]fieldError{
			{pointerMetric0, detailArchived},
			{"#/items/1/metric", detailArchived},
			{"#/items/2/metric", detailArchived},
			{pointerMetric3, detailArchived},
		},
		fieldErrors(t, app.push(t, nina, append(append([]string{}, valid...),
			pushItem("steps", november30, 1))...)))
}

// PULSE-SC-171: pulse refuses a date after today in the zone of the person alone.
func TestAPushRefusesTheFutureAlone(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	app.Clock.Set(time.Date(2026, time.November, 30, 22, 30, 0, 0, time.UTC))

	assert.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", "2026-12-01", 1)).Code)
	assert.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", "2024-01-01", 1)).Code)
	assert.Equal(t, "#/items/0/date",
		fieldErrors(t, app.push(t, nina, pushItem("steps", "2026-12-02", 1)))[0].Pointer)

	request := `{"items":[` + pushItem("steps", "2026-12-01", 1) + `]}`
	inUTC := app.sendIn(t, nina, time.UTC, http.MethodPost, targetValues, request)
	assert.Equal(t, []fieldError{{"#/items/0/date", "must be today or earlier in UTC"}},
		fieldErrors(t, inUTC))
}

// PULSE-SC-172: a second push of a date replaces its value, and keeps its identifier.
func TestAPushReplacesTheValueOfADate(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	app.Clock.Set(time.Date(2026, time.December, 1, 14, 0, 0, 0, pulsetest.Tbilisi()))

	identifiers := make([]string, 0, 3)
	numbers := []int{3000, 3000, 11250}

	for index, number := range numbers {
		if index == 2 {
			app.Clock.Set(time.Date(2026, time.December, 2, 9, 30, 0, 0, pulsetest.Tbilisi()))
		}

		require.Equal(t, http.StatusOK,
			app.push(t, nina, pushItem("steps", "2026-12-01", number)).Code)
		assert.Equal(t, map[string]float64{"2026-12-01": float64(number)},
			app.healthValues(t, nina, app.steps))
		identifiers = append(identifiers, pulsetest.ID(t, app.DB, nina,
			"SELECT id::text FROM question_values WHERE question_id = $1", app.steps))
	}

	assert.Equal(t, []string{identifiers[0], identifiers[0], identifiers[0]}, identifiers)
	assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina,
		"SELECT count(*) FROM question_values WHERE answered_at = $1", app.Clock.Now()))
}

// PULSE-SC-173: pulse off and pulse paused both take a push.
func TestAPushLandsWhilePulseIsOffOrPaused(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	pulsetest.Exec(t, app.DB, nina, "INSERT INTO settings (enabled) VALUES (false)")

	bekaSteps := app.numberQuestion(t, beka, "Steps")
	pulsetest.Exec(t, app.DB, beka, `
		INSERT INTO settings (enabled, seeded_at, paused_until)
		VALUES (true, now(), '2026-12-05T00:00:00Z')`)
	app.linkSteps(t, beka, bekaSteps)

	assert.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", november30, 8421)).Code)
	assert.Equal(t, http.StatusOK, app.push(t, beka, pushItem("steps", november30, 5000)).Code)
	assert.Equal(t, map[string]float64{november30: 8421}, app.healthValues(t, nina, app.steps))
	assert.Equal(t, map[string]float64{november30: 5000}, app.healthValues(t, beka, bekaSteps))
}

// PULSE-SC-182: a push of 1000 items that replaces 1000 values answers in less than 2
// seconds.
func TestAPushOfAThousandItemsIsQuick(t *testing.T) {
	t.Parallel()

	app := linkedApp(t)
	require.Equal(t, http.StatusOK, app.push(t, nina, stepsOfDays(1000, 1)...).Code)

	body := `{"items":[` + strings.Join(stepsOfDays(1000, 5000), ",") + `]}`
	started := time.Now()
	replaced := app.as(t, http.MethodPost, targetValues, body)
	elapsed := time.Since(started)

	require.Equal(t, http.StatusOK, replaced.Code, replaced.Body.String())
	assert.Less(t, elapsed, 2*time.Second, "the push took %s", elapsed)
	assert.Equal(t, 1000, pulsetest.Count(t, app.DB, nina,
		"SELECT count(*) FROM question_values WHERE number_value >= 5000"))
}
