package handler_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const (
	targetMetrics = "/health/metrics"
	targetValues  = "/health/values"

	november30 = "2026-11-30"
	evening22  = "22:00"

	pointerQuestion = "#/question_id"
	pointerKey      = "#/key"
	pointerMetric0  = "#/items/0/metric"
	pointerMetric3  = "#/items/3/metric"
	pointerValue3   = "#/items/3/value"
	pointerDate3    = "#/items/3/date"

	detailNoMetric = "names no metric of yours"
	detailLimits   = "must be from 0 to 100000, the limits of the question"
	detailArchived = "names a metric whose question is archived"
)

// healthApp is pulse at 2026-12-01 09:30 in Asia/Tbilisi, with the number "Steps" of
// Nina from 0 to 100000 in no check-in.
type healthApp struct {
	*api

	steps string
}

func newHealthApp(t *testing.T) *healthApp {
	t.Helper()

	app := newAPI(t)
	app.Clock.Set(time.Date(2026, time.December, 1, 9, 30, 0, 0, pulsetest.Tbilisi()))

	return &healthApp{api: app, steps: app.numberQuestion(t, nina, "Steps")}
}

// numberQuestion creates a number from 0 to 100000 for the user.
func (app *api) numberQuestion(t *testing.T, user, prompt string) string {
	t.Helper()

	created := app.send(t, user, http.MethodPost, targetQuestions, fmt.Sprintf(
		`{"type":"number","prompt":%q,"archived":false,"config":{"min":0,"max":100000}}`,
		prompt), "")
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())

	return decode[question](t, created).ID
}

func metricJSON(key, questionID string) string {
	return fmt.Sprintf(`{"key":%q,"question_id":%q}`, key, questionID)
}

// createMetric posts the metric of the key for the question.
func (app *api) createMetric(
	t *testing.T,
	user, key, questionID string,
) *httptest.ResponseRecorder {
	t.Helper()

	return app.send(t, user, http.MethodPost, targetMetrics, metricJSON(key, questionID), "")
}

// linkSteps creates the metric steps for the question, and answers its id.
func (app *api) linkSteps(t *testing.T, user, questionID string) string {
	t.Helper()

	created := app.createMetric(t, user, "steps", questionID)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())

	return decode[healthMetricBody](t, created).ID
}

// pushItem is one item of a push, as the shortcut writes it.
func pushItem(metric, date string, value any) string {
	return fmt.Sprintf(`{"metric":%q,"date":%q,"value":%v}`, metric, date, value)
}

func (app *api) push(t *testing.T, user string, items ...string) *httptest.ResponseRecorder {
	t.Helper()

	return app.send(t, user, http.MethodPost, targetValues,
		`{"items":[`+strings.Join(items, ",")+`]}`, "")
}

type healthMetricBody struct {
	ID       string `json:"id"`
	Key      string `json:"key"`
	Question struct {
		ID       string `json:"id"`
		Prompt   string `json:"prompt"`
		Archived bool   `json:"archived"`
	} `json:"question"`
	LinkedAt   time.Time  `json:"linked_at"`
	ReceivedAt *time.Time `json:"received_at"`
	Stale      bool       `json:"stale"`
}

type fieldError struct {
	Pointer string `json:"pointer"`
	Detail  string `json:"detail"`
}

// fieldErrors answers the items of errors of a 422.
func fieldErrors(t *testing.T, recorder *httptest.ResponseRecorder) []fieldError {
	t.Helper()

	require.Equal(t, http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())

	return decode[struct {
		Errors []fieldError `json:"errors"`
	}](t, recorder).Errors
}

// healthValues answers the numbers of the Health values of the question by date.
func (app *api) healthValues(t *testing.T, user, questionID string) map[string]float64 {
	t.Helper()

	var rows []struct {
		Day    string  `db:"day"`
		Number float64 `db:"number_value"`
	}

	require.NoError(t, app.DB.WithTx(pulsetest.ActingAs(user), func(tx *sqlx.Tx) error {
		return tx.Select(&rows, `
			SELECT to_char(occurred_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS day, number_value
			FROM question_values WHERE question_id = $1 AND source = 'apple_health'`,
			questionID)
	}))

	values := map[string]float64{}
	for _, row := range rows {
		values[row.Day] = row.Number
	}

	return values
}

// PULSE-SC-160: a metric takes a new key and a number that no other metric feeds.
func TestAMetricTakesANewKeyAndANumber(t *testing.T) {
	t.Parallel()

	app := newHealthApp(t)
	steps2027 := app.numberQuestion(t, nina, "Steps 2027")
	mood := app.as(t, http.MethodPost, targetQuestions,
		`{"type":"scale","prompt":"Mood","archived":false,"config":{"min":1,"max":5}}`)
	require.Equal(t, http.StatusCreated, mood.Code, mood.Body.String())

	created := app.createMetric(t, nina, "steps", app.steps)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	assert.NotEmpty(t, created.Header().Get("ETag"))

	body := decode[healthMetricBody](t, created)
	assert.True(t, strings.HasSuffix(created.Header().Get("Location"), targetMetrics+"/"+body.ID))
	assert.Equal(t, "steps", body.Key)
	assert.Equal(t, app.steps, body.Question.ID)
	assert.Equal(t, "Steps", body.Question.Prompt)
	assert.True(t, app.Clock.Now().Equal(body.LinkedAt))
	assert.Nil(t, body.ReceivedAt)
	assert.False(t, body.Stale)

	refusals := []struct {
		key, questionID string
		want            fieldError
	}{
		{"steps", steps2027, fieldError{pointerKey, "is the key of another metric"}},
		{"walk", app.steps, fieldError{pointerQuestion, "is fed by the metric steps"}},
		{
			"mood",
			decode[question](t, mood).ID,
			fieldError{pointerQuestion, "names a question that is not a number"},
		},
		{
			"Steps!",
			steps2027,
			fieldError{
				pointerKey,
				"must be 1 to 32 lowercase letters, digits, or _, with a letter first",
			},
		},
	}

	for _, refusal := range refusals {
		assert.Equal(t, []fieldError{refusal.want},
			fieldErrors(t, app.createMetric(t, nina, refusal.key, refusal.questionID)), refusal.key)
	}

	assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina, "SELECT count(*) FROM health_metrics"))
}

// PULSE-SC-161: a new question moves the metric under its validator, and the values
// stay on the old question.
func TestANewQuestionLeavesTheValues(t *testing.T) {
	t.Parallel()

	app := newHealthApp(t)
	id := app.linkSteps(t, nina, app.steps)
	require.Equal(t, http.StatusOK, app.push(t, nina,
		pushItem("steps", "2026-11-28", 7000), pushItem("steps", "2026-11-29", 9000)).Code)

	read := app.as(t, http.MethodGet, targetMetrics+"/"+id, "")
	require.Equal(t, http.StatusOK, read.Code, read.Body.String())
	etag := read.Header().Get("ETag")

	app.Clock.Set(app.Clock.Now().Add(time.Hour))

	steps2027 := app.numberQuestion(t, nina, "Steps 2027")
	moved := app.send(t, nina, http.MethodPut, targetMetrics+"/"+id,
		metricJSON("steps", steps2027), etag)
	require.Equal(t, http.StatusOK, moved.Code, moved.Body.String())

	body := decode[healthMetricBody](t, moved)
	assert.Equal(t, steps2027, body.Question.ID)
	assert.True(t, app.Clock.Now().Equal(body.LinkedAt))
	require.NotNil(t, body.ReceivedAt)

	stale := app.send(t, nina, http.MethodPut, targetMetrics+"/"+id,
		metricJSON("steps", app.steps), etag)
	assert.Equal(t, http.StatusPreconditionFailed, stale.Code, stale.Body.String())

	require.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", november30, 8421)).Code)

	assert.Equal(t, map[string]float64{"2026-11-28": 7000, "2026-11-29": 9000},
		app.healthValues(t, nina, app.steps))
	assert.Equal(t, map[string]float64{november30: 8421}, app.healthValues(t, nina, steps2027))
}

// PULSE-SC-162: a delete keeps the values, and the next push names no metric.
func TestADeleteKeepsTheValues(t *testing.T) {
	t.Parallel()

	app := newHealthApp(t)
	id := app.linkSteps(t, nina, app.steps)
	require.Equal(t, http.StatusOK, app.push(t, nina, pushItem("steps", november30, 8421)).Code)

	deleted := app.as(t, http.MethodDelete, targetMetrics+"/"+id, "")
	require.Equal(t, http.StatusNoContent, deleted.Code, deleted.Body.String())
	assert.Len(t, app.healthValues(t, nina, app.steps), 1)

	refused := app.push(t, nina, pushItem("steps", november30, 8421))
	assert.Equal(t, []fieldError{{pointerMetric0, detailNoMetric}}, fieldErrors(t, refused))

	state := app.as(t, http.MethodGet, "/health", "")
	require.Equal(t, http.StatusOK, state.Code, state.Body.String())
	assert.Empty(t, decode[struct {
		Metrics []healthMetricBody `json:"metrics"`
	}](t, state).Metrics)
}

// PULSE-SC-163: a question that a check-in asks takes no metric.
func TestAQuestionOfACheckinTakesNoMetric(t *testing.T) {
	t.Parallel()

	app := newHealthApp(t)
	energy := app.numberQuestion(t, nina, "Energy")
	evening := app.as(t, http.MethodPost, targetCheckins,
		checkinJSON("Evening", []string{evening22}, nil, []string{energy}))
	require.Equal(t, http.StatusCreated, evening.Code, evening.Body.String())

	refused := app.createMetric(t, nina, "energy", energy)
	assert.Equal(t, []fieldError{{pointerQuestion, "is asked by the check-in Evening"}},
		fieldErrors(t, refused))
	assert.Equal(t, 0, pulsetest.Count(t, app.DB, nina, "SELECT count(*) FROM health_metrics"))
}

// PULSE-SC-164: a check-in refuses a question that a metric feeds.
func TestACheckinRefusesAQuestionOfAMetric(t *testing.T) {
	t.Parallel()

	app := newHealthApp(t)
	energy := app.numberQuestion(t, nina, "Energy")
	mood := app.numberQuestion(t, nina, "Mood")
	evening := app.as(t, http.MethodPost, targetCheckins,
		checkinJSON("Evening", []string{evening22}, nil, []string{energy, mood}))
	require.Equal(t, http.StatusCreated, evening.Code, evening.Body.String())
	app.linkSteps(t, nina, app.steps)

	changed := app.as(t, http.MethodPut, targetCheckins+"/"+decode[checkin](t, evening).ID,
		checkinJSON("Evening", []string{evening22}, nil, []string{energy, mood, app.steps}))
	assert.Equal(t,
		[]fieldError{{"#/question_ids/2", "names a question that Apple Health feeds"}},
		fieldErrors(t, changed))

	created := app.as(t, http.MethodPost, targetCheckins,
		checkinJSON("Walk", []string{"18:00"}, nil, []string{app.steps}))
	assert.Equal(t,
		[]fieldError{{"#/question_ids/0", "names a question that Apple Health feeds"}},
		fieldErrors(t, created))
	assert.Equal(t, 2, pulsetest.Count(t, app.DB, nina, "SELECT count(*) FROM checkin_questions"))
}

// PULSE-SC-165: an archived question takes no metric, and an archive after the create
// refuses the push.
func TestAnArchivedQuestionTakesNoValue(t *testing.T) {
	t.Parallel()

	app := newHealthApp(t)
	old := app.numberQuestion(t, nina, "Old steps")
	pulsetest.Exec(t, app.DB, nina, "UPDATE questions SET archived_at = now() WHERE id = $1", old)
	app.linkSteps(t, nina, app.steps)

	assert.Equal(t, []fieldError{{pointerQuestion, "names an archived question"}},
		fieldErrors(t, app.createMetric(t, nina, "old", old)))

	archived := app.as(t, http.MethodPut, targetQuestions+"/"+app.steps,
		`{"type":"number","prompt":"Steps","archived":true,"config":{"min":0,"max":100000}}`)
	require.Equal(t, http.StatusOK, archived.Code, archived.Body.String())

	refused := app.push(t, nina, pushItem("steps", november30, 8421))
	assert.Equal(t,
		[]fieldError{{pointerMetric0, detailArchived}},
		fieldErrors(t, refused))
}

// PULSE-SC-166: the question of a metric keeps its type, and its delete deletes the
// metric.
func TestTheQuestionOfAMetricKeepsItsType(t *testing.T) {
	t.Parallel()

	app := newHealthApp(t)
	app.linkSteps(t, nina, app.steps)

	changed := app.as(t, http.MethodPut, targetQuestions+"/"+app.steps,
		`{"type":"scale","prompt":"Steps","archived":false,"config":{"min":1,"max":5}}`)
	require.Equal(t, http.StatusConflict, changed.Code, changed.Body.String())
	assert.Equal(t, "/problems/dev.maroid.pulse/question-linked", decode[failure](t, changed).Type)
	assert.Equal(t, "number", pulsetest.ID(t, app.DB, nina,
		"SELECT type FROM questions WHERE id = $1", app.steps))

	deleted := app.as(t, http.MethodDelete, targetQuestions+"/"+app.steps, "")
	require.Equal(t, http.StatusNoContent, deleted.Code, deleted.Body.String())
	assert.Equal(t, 0, pulsetest.Count(t, app.DB, nina, "SELECT count(*) FROM health_metrics"))
}
