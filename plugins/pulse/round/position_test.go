package round_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi/telegram/message"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
	"github.com/abgeo/maroid/plugins/pulse/repository"
	"github.com/abgeo/maroid/plugins/pulse/round"
)

const (
	firstMood  = "1/6: " + moodText
	secondHour = "2/6: " + sleepHoursText
)

// PULSE-SC-095: Each question of Morning starts with its position, before and after
// its answer or its skip, and the start prompt shows none.
func TestAQuestionShowsItsPosition(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	first := offer(t, pulse, 24, 9)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), first)

	assert.Equal(t, firstMood, pulse.Messenger.Last().Message.Text)

	press(t, pulse, pulsetest.At(24, 9, 6), mood, four)
	assert.Equal(t, "1/6: "+moodPrompt+" 4", pulse.Messenger.Text(mood))

	weight := skip(t, pulse, pulsetest.At(24, 9, 7), "m3", 4)
	assert.Equal(t, secondHour+" skipped", pulse.Messenger.Text("m3"))
	assert.Equal(t, message.ID("m7"), weight)
	assert.Equal(t, "6/6: Weight (kg)", pulse.Messenger.Last().Message.Text)
	assert.Equal(t, "Morning check-in, 6 questions. Started.", pulse.Messenger.Text(first))
}

// PULSE-SC-096: A question reopened in place and a question asked again below keep
// their position.
func TestAChangedQuestionKeepsItsPosition(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 6), mood, four)
	press(t, pulse, pulsetest.At(24, 9, 6), "m3", "v:8")

	press(t, pulse, pulsetest.At(24, 9, 10), mood, round.ValueChange)
	assert.Equal(t, firstMood, pulse.Messenger.Text(mood))
	press(t, pulse, pulsetest.At(24, 9, 10), mood, round.ValueKeep)
	assert.Equal(t, "1/6: "+moodPrompt+" 4", pulse.Messenger.Text(mood))

	press(t, pulse, pulsetest.At(24, 9, 11), "m3", round.ValueChange)
	assert.Equal(t, secondHour+" asked again below.", pulse.Messenger.Text("m3"))

	again := pulse.Messenger.Last()
	require.Equal(t, message.ID("m5"), again.ID)
	assert.Equal(t, secondHour, again.Message.Text)

	press(t, pulse, pulsetest.At(24, 9, 12), again.ID, "v:7")
	assert.Equal(t, secondHour+" 7", pulse.Messenger.Text(again.ID))
}

// PULSE-SC-097: A round of one question shows no position, and an expired question
// keeps its position.
func TestARoundOfOneQuestionShowsNoPosition(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	midday := start(t, pulse, pulsetest.At(24, 13, 5), offer(t, pulse, 24, 13))

	assert.Equal(t, moodText, pulse.Messenger.Last().Message.Text)
	press(t, pulse, pulsetest.At(24, 13, 6), midday, four)
	assert.Equal(t, moodPrompt+" 4", pulse.Messenger.Text(midday))

	mood := start(t, pulse, pulsetest.At(25, 9, 5), offer(t, pulse, 25, 9))
	offer(t, pulse, 25, 13)

	assert.Equal(t, "1/6: "+moodPrompt+" expired", pulse.Messenger.Text(mood))
}

// PULSE-SC-098: A round keeps its count when its check-in loses a question after the
// round fired.
func TestARoundKeepsItsCount(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	current := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))

	morning := pulsetest.ID(
		t,
		pulse.DB,
		nina,
		"SELECT id::text FROM checkins WHERE name = 'Morning'",
	)
	bedtime := pulse.QuestionID(t, "When did you go to bed last night?")

	require.NoError(t, pulse.DB.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		checkins := repository.NewCheckin(tx)

		checkin, err := checkins.GetByID(t.Context(), morning)
		if err != nil {
			return fmt.Errorf("reading Morning: %w", err)
		}

		checkin.QuestionIDs = slices.DeleteFunc(checkin.QuestionIDs, func(id string) bool {
			return id == bedtime
		})

		return checkins.Update(t.Context(), checkin, nil)
	}))

	skip(t, pulse, pulsetest.At(24, 9, 6), current, 5)
	assert.Equal(t, "6/6: Weight (kg)", pulse.Messenger.Last().Message.Text)

	offer(t, pulse, 25, 9)
	assert.Equal(t, "Morning check-in, 5 questions.", pulse.Messenger.Last().Message.Text)
}
