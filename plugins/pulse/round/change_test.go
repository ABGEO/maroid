package round_test

import (
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi/telegram/message"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
	"github.com/abgeo/maroid/plugins/pulse/repository"
	"github.com/abgeo/maroid/plugins/pulse/round"
)

const (
	moodText       = "How is your mood? (1 bad, 5 great)"
	sleepHoursText = "How many hours did you sleep? (h)"
	home           = 41.7151
	homeEast       = 44.8271
)

const (
	moodPrompt   = "How is your mood?"
	keep         = "Keep"
	sendLocation = "Send location"
)

// reopenedMood is the markup of the mood question that a change reopens.
func reopenedMood() [][]message.Button {
	values := make([]message.Button, 0, 5)

	for value := 1; value <= 5; value++ {
		label := strconv.Itoa(value)
		values = append(values, message.Button{Label: label, Value: round.ValuePrefix + label})
	}

	return [][]message.Button{
		values,
		{{Label: skipLabel, Value: round.ValueSkip}, {Label: keep, Value: round.ValueKeep}},
	}
}

// tripRound stores the check-in "Trip", which asks the location question, then a
// second location question, fires it at 15:00, and answers its start prompt.
func tripRound(t *testing.T, pulse *pulsetest.Pulse) message.ID {
	t.Helper()

	pulse.TurnOn(t, nina)

	location := pulse.QuestionID(t, "Where are you?")
	stay := pulsetest.ID(
		t,
		pulse.DB,
		nina,
		"INSERT INTO questions (type, prompt) VALUES ('location', 'Where do you stay?') RETURNING id::text",
	)
	require.NoError(t, pulse.DB.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		return repository.NewCheckin(tx).Insert(t.Context(), &model.Checkin{
			Name:        "Trip",
			LocalTimes:  model.Clocks{{Hour: 15}},
			Weekdays:    model.Weekdays{},
			Enabled:     true,
			FiresAfter:  pulsetest.At(24, 6, 0),
			QuestionIDs: model.IDs{location, stay},
		})
	}))

	pulse.TickAt(t, nina, pulsetest.At(24, 15, 0))
	trip := pulse.Messenger.Last()
	require.Equal(t, "Trip check-in, 2 questions.", trip.Message.Text)

	return trip.ID
}

// answerAll answers each question of the round in turn, from the last message: the
// first button, a text, or a shared location at home.
func answerAll(t *testing.T, pulse *pulsetest.Pulse, moment time.Time) {
	t.Helper()

	for {
		asked := pulse.Messenger.Last()

		switch {
		case len(asked.Message.Keyboard) > 0:
			pulse.Reply(t, moment, message.Reply{
				Message:  asked.ID,
				Location: &message.Location{Latitude: home, Longitude: homeEast},
			})
		case asked.Message.Buttons[0][0].Value != round.ValueSkip:
			press(t, pulse, moment, asked.ID, asked.Message.Buttons[0][0].Value)
		default:
			pulse.Reply(t, moment, message.Reply{Message: asked.ID, Text: "Writing"})
		}

		if strings.Contains(pulse.Messenger.Last().Message.Text, "check-in done.") {
			return
		}
	}
}

// press presses the values on the message in turn, each with no notice.
func press(
	t *testing.T,
	pulse *pulsetest.Pulse,
	moment time.Time,
	id message.ID,
	values ...string,
) {
	t.Helper()

	for _, value := range values {
		assert.Empty(t, pulse.Press(t, moment, id, value))
	}
}

func changing(t *testing.T, pulse *pulsetest.Pulse) int {
	t.Helper()

	return pulsetest.Count(
		t,
		pulse.DB,
		nina,
		"SELECT count(*) FROM prompts WHERE state = 'changing'",
	)
}

func promptState(t *testing.T, pulse *pulsetest.Pulse, id message.ID) string {
	t.Helper()

	return pulsetest.ID(
		t,
		pulse.DB,
		nina,
		"SELECT state FROM prompts WHERE message_id = $1",
		string(id),
	)
}

// PULSE-SC-081: A round of skips shows Change on each question, is done, and closes
// with no answer stored.
func TestARoundOfSkipsCloses(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	first := offer(t, pulse, 24, 9)

	skip(t, pulse, pulsetest.At(24, 9, 6), start(t, pulse, pulsetest.At(24, 9, 5), first), 6)

	for index, prompt := range []string{
		moodPrompt, "How many hours did you sleep? (h)", "How well did you sleep?",
		"When did you go to bed last night?", "Did you wake up by yourself?", "Weight (kg)",
	} {
		id := message.ID("m" + strconv.Itoa(index+2))
		assert.Equal(t, prompt+" skipped", pulse.Messenger.Question(id))
		assert.Equal(t, round.ChangeMarkup(), pulse.Messenger.Buttons(id))
	}

	assert.Equal(t, "Morning check-in: done.", pulse.Messenger.Text(first))
	assert.Empty(t, storedValues(t, pulse))
	assert.Equal(t, message.Message{Text: "Morning check-in done. No answer stored, 6 skipped."},
		pulse.Messenger.Last().Message)
}

// PULSE-SC-082: The closing message counts the answers and the skips, drops a count
// of 0 skipped, and follows the removal of the keyboard after a last location.
func TestTheClosingMessageCounts(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 6), mood, four)
	press(t, pulse, pulsetest.At(24, 9, 6), "m3", "v:8")
	press(t, pulse, pulsetest.At(24, 9, 6), "m4", four)
	skip(t, pulse, pulsetest.At(24, 9, 7), "m5", 3)
	assert.Equal(t, "Morning check-in done. 3 answers stored, 3 skipped.",
		pulse.Messenger.Last().Message.Text)

	midday := start(t, pulse, pulsetest.At(24, 13, 5), offer(t, pulse, 24, 13))
	press(t, pulse, pulsetest.At(24, 13, 6), midday, four)
	assert.Equal(t, "Midday check-in done. 1 answer stored.", pulse.Messenger.Last().Message.Text)

	start(t, pulse, pulsetest.At(24, 22, 5), offer(t, pulse, 24, 22))
	answerAll(t, pulse, pulsetest.At(24, 22, 6))

	assert.Equal(t, message.Message{Text: round.LocationSaved, RemoveKeyboard: true},
		beforeLast(pulse).Message)
	assert.Equal(t, message.Message{Text: "Evening check-in done. 10 answers stored."},
		pulse.Messenger.Last().Message)
	assert.Len(t, storedValues(t, pulse), 14)
}

// PULSE-SC-083: A declined round and an expired round send no closing message.
func TestAClosedRoundSendsNoClosingMessage(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	afternoon := offer(t, pulse, 24, 17)
	assert.Empty(t, pulse.Press(t, pulsetest.At(24, 17, 2), afternoon, round.ValueDecline))

	evening := start(t, pulse, pulsetest.At(24, 22, 5), offer(t, pulse, 24, 22))
	press(t, pulse, pulsetest.At(24, 22, 6), evening, four)
	press(t, pulse, pulsetest.At(24, 22, 6), "m4", four)
	press(t, pulse, pulsetest.At(24, 22, 6), "m5", "v:0")
	press(t, pulse, pulsetest.At(24, 22, 6), "m6", "v:0")
	offer(t, pulse, 25, 9)

	require.Len(t, storedValues(t, pulse), 4)
	assert.Equal(t, "Evening check-in: expired.", pulse.Messenger.Text("m2"))

	for _, sent := range pulse.Messenger.Sent() {
		assert.NotContains(t, sent.Message.Text, "check-in done.")
	}
}

// PULSE-SC-084: An answer and a skip each show Change, and the next question follows.
func TestAnAnswerShowsChange(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))

	press(t, pulse, pulsetest.At(24, 9, 6), mood, four)
	assert.Equal(t, sleepHoursText, pulse.Messenger.Question("m3"))
	press(t, pulse, pulsetest.At(24, 9, 7), "m3", round.ValueSkip)

	assert.Equal(t, moodPrompt+" 4", pulse.Messenger.Question(mood))
	assert.Equal(t, round.ChangeMarkup(), pulse.Messenger.Buttons(mood))
	assert.Equal(t, sleepHoursText+" skipped", pulse.Messenger.Question("m3"))
	assert.Equal(t, round.ChangeMarkup(), pulse.Messenger.Buttons("m3"))
	assert.Equal(t, message.ID("m4"), pulse.Messenger.Last().ID)
	assert.Equal(
		t,
		"How well did you sleep? (1 badly, 5 very well)",
		pulsetest.Unnumbered(pulse.Messenger.Last().Message.Text),
	)
}

// PULSE-SC-085: Change reopens a scale in place, and a new answer replaces the value
// with the moment of the change, while the waiting question stays.
func TestAChangeInPlaceReplacesTheValue(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 10), mood, four)
	sent := len(pulse.Messenger.Sent())

	press(t, pulse, pulsetest.At(24, 9, 20), mood, round.ValueChange)
	assert.Equal(t, moodText, pulse.Messenger.Question(mood))
	assert.Equal(t, reopenedMood(), pulse.Messenger.Buttons(mood))
	assert.Equal(t, "changing", promptState(t, pulse, mood))

	press(t, pulse, pulsetest.At(24, 9, 20), mood, "v:3")
	assert.Equal(t, moodPrompt+" 3", pulse.Messenger.Question(mood))
	assert.Equal(t, round.ChangeMarkup(), pulse.Messenger.Buttons(mood))
	assert.Equal(t, "answered", promptState(t, pulse, mood))
	assert.Equal(t, []storedValue{{
		Prompt:     moodPrompt,
		Type:       "scale",
		Number:     new(3.0),
		OccurredAt: pulsetest.At(24, 9, 0).UTC(),
		AnsweredAt: pulsetest.At(24, 9, 20).UTC(),
		Source:     "telegram",
	}}, utcValues(storedValues(t, pulse)))
	assert.Equal(t, "waiting", promptState(t, pulse, "m3"))
	assert.Len(t, pulse.Messenger.Sent(), sent)
}

// PULSE-SC-086: Keep leaves an answer and a skip as they were.
func TestKeepLeavesTheAnswer(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 10), mood, four)
	press(t, pulse, pulsetest.At(24, 9, 10), "m3", round.ValueSkip)
	valueID := pulsetest.ID(t, pulse.DB, nina, "SELECT id::text FROM question_values")

	press(t, pulse, pulsetest.At(24, 9, 20), mood, round.ValueChange, round.ValueKeep)
	assert.Equal(t, moodPrompt+" 4", pulse.Messenger.Question(mood))
	assert.Equal(t, round.ChangeMarkup(), pulse.Messenger.Buttons(mood))
	assert.Equal(t, "answered", promptState(t, pulse, mood))
	assert.Equal(
		t,
		valueID,
		pulsetest.ID(t, pulse.DB, nina, "SELECT id::text FROM question_values"),
	)
	assert.Equal(t, pulsetest.At(24, 9, 10).UTC(), utcValues(storedValues(t, pulse))[0].AnsweredAt)

	press(t, pulse, pulsetest.At(24, 9, 21), "m3", round.ValueChange)
	again := pulse.Messenger.Last().ID
	assert.Equal(t, message.ID("m5"), again)
	press(t, pulse, pulsetest.At(24, 9, 21), again, round.ValueKeep)

	assert.Equal(t, sleepHoursText+" asked again below.", pulse.Messenger.Question("m3"))
	assert.Equal(t, sleepHoursText+" skipped", pulse.Messenger.Question(again))
	assert.Equal(t, round.ChangeMarkup(), pulse.Messenger.Buttons(again))
	assert.Equal(t, "skipped", promptState(t, pulse, again))
	assert.Zero(t, changing(t, pulse))
}

// PULSE-SC-087: Skip on a change removes the value, and a skipped question takes an
// answer through Change.
func TestASkipOnAChangeRemovesTheValue(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 10), mood, four)

	press(t, pulse, pulsetest.At(24, 9, 20), mood, round.ValueChange, round.ValueSkip)
	assert.Empty(t, storedValues(t, pulse))
	assert.Equal(t, moodPrompt+" skipped", pulse.Messenger.Question(mood))
	assert.Equal(t, round.ChangeMarkup(), pulse.Messenger.Buttons(mood))

	press(t, pulse, pulsetest.At(24, 9, 21), mood, round.ValueChange, "v:5")
	stored := storedValues(t, pulse)
	require.Len(t, stored, 1)
	assert.InDelta(t, 5.0, *stored[0].Number, 0)
	assert.Equal(t, "answered", promptState(t, pulse, mood))
}

// PULSE-SC-088: Change asks a number again below, a plain reply on the claim of the
// waiting question answers the change, and the waiting question takes the next one.
func TestAChangedNumberTakesTheNextReply(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 6), mood, four)
	press(t, pulse, pulsetest.At(24, 9, 6), "m3", "v:8")
	weight := skip(t, pulse, pulsetest.At(24, 9, 7), "m4", 3)
	require.Equal(t, message.ID("m7"), weight)

	press(t, pulse, pulsetest.At(24, 9, 10), "m3", round.ValueChange)

	assert.Equal(t, sleepHoursText+" asked again below.", pulse.Messenger.Question("m3"))
	assert.Nil(t, pulse.Messenger.Buttons("m3"))

	again := pulse.Messenger.Last()
	assert.Equal(t, message.ID("m8"), again.ID)
	assert.Equal(t, sleepHoursText, pulsetest.Unnumbered(again.Message.Text))
	assert.Equal(t, [][]message.Button{
		{
			{Label: "6", Value: "v:6"},
			{Label: "7", Value: "v:7"},
			{Label: "8", Value: "v:8"},
			{Label: "9", Value: "v:9"},
		},
		{{Label: skipLabel, Value: round.ValueSkip}, {Label: keep, Value: round.ValueKeep}},
	}, again.Message.Buttons)
	assert.False(t, again.Message.ClaimReplyUntil.IsZero())

	pulse.Reply(t, pulsetest.At(24, 9, 11), message.Reply{Message: weight, Text: "7"})

	assert.Equal(t, sleepHoursText+" 7", pulse.Messenger.Question("m8"))
	assert.Equal(t, round.ChangeMarkup(), pulse.Messenger.Buttons("m8"))
	assert.True(t, pulse.Messenger.Released("m8"))
	assert.False(t, pulse.Messenger.Released(weight))
	assert.Equal(t, "waiting", promptState(t, pulse, weight))

	stored := storedValues(t, pulse)
	require.Len(t, stored, 2)
	assert.Equal(t, "How many hours did you sleep?", stored[1].Prompt)
	assert.InDelta(t, 7.0, *stored[1].Number, 0)

	pulse.Reply(t, pulsetest.At(24, 9, 12), message.Reply{Message: weight, Text: "72"})

	stored = storedValues(t, pulse)
	require.Len(t, stored, 3)
	assert.Equal(t, "Weight", stored[2].Prompt)
	assert.Equal(t, "Morning check-in: done.", pulse.Messenger.Text("m1"))
}

// PULSE-SC-089: A changed location replaces the value and its lookup, and the message
// after it shows the keyboard of the waiting location question again.
func TestAChangedLocationKeepsTheWaitingKeyboard(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	where := start(t, pulse, pulsetest.At(24, 15, 5), tripRound(t, pulse))
	pulse.Reply(t, pulsetest.At(24, 15, 6), message.Reply{
		Message:  where,
		Location: &message.Location{Latitude: home, Longitude: homeEast},
	})
	assert.Equal(t, round.LocationSaved, pulse.Messenger.Text("m3"))
	assert.Equal(t, message.ID("m4"), pulse.Messenger.Last().ID)

	pulse.LookupAt(t, nina, pulsetest.At(25, 0, 5))
	require.Equal(t, 1, pulsetest.Count(t, pulse.DB, nina, "SELECT count(*) FROM location_lookups"))

	press(t, pulse, pulsetest.At(25, 0, 10), where, round.ValueChange)
	assert.Equal(t, "Where are you? asked again below.", pulse.Messenger.Question(where))

	again := pulse.Messenger.Last()
	assert.Equal(t, message.ID("m5"), again.ID)
	assert.Equal(t, [][]message.Key{{
		{Label: sendLocation, RequestLocation: true},
		{Label: skipLabel},
		{Label: keep},
	}}, again.Message.Keyboard)

	pulse.Reply(t, pulsetest.At(25, 0, 11), message.Reply{
		Message:  again.ID,
		Location: &message.Location{Latitude: 41.7225, Longitude: 44.7925},
	})

	stored := storedValues(t, pulse)
	require.Len(t, stored, 1)
	assert.InDelta(t, 41.7225, *stored[0].Latitude, 1e-9)
	assert.InDelta(t, 44.7925, *stored[0].Longitude, 1e-9)
	assert.Zero(t, pulsetest.Count(t, pulse.DB, nina, "SELECT count(*) FROM location_lookups"))
	assert.Equal(t, message.Message{
		Text: round.LocationSaved,
		Keyboard: [][]message.Key{{
			{Label: sendLocation, RequestLocation: true},
			{Label: skipLabel},
		}},
	}, pulse.Messenger.Last().Message)
	assert.Equal(t, "waiting", promptState(t, pulse, "m4"))
}

// PULSE-SC-090: While a change is open, a press on another question gets the notice,
// and a reply that the changing question refuses gets the retry.
func TestAnOpenChangeRefusesOtherAnswers(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 6), mood, four)
	press(t, pulse, pulsetest.At(24, 9, 6), "m3", "v:8")

	press(t, pulse, pulsetest.At(24, 9, 10), "m3", round.ValueChange)
	again := pulse.Messenger.Last().ID

	assert.Equal(t, round.ChangeOpenNotice, pulse.Press(t, pulsetest.At(24, 9, 11), "m4", four))
	assert.Equal(t, round.ChangeOpenNotice,
		pulse.Press(t, pulsetest.At(24, 9, 11), mood, round.ValueChange))

	pulse.Reply(t, pulsetest.At(24, 9, 12), message.Reply{Message: again, Text: "lots"})

	assert.Equal(t, round.RetryChange, pulse.Messenger.Last().Message.Text)
	assert.False(t, pulse.Messenger.Released(again))
	assert.Equal(t, "waiting", promptState(t, pulse, "m4"))
	assert.Equal(t, 1, changing(t, pulse))
	assert.Len(t, storedValues(t, pulse), 2)
}

// PULSE-SC-091: An expiry during a change keeps the value, and the question shows the
// old answer with no button.
func TestAnExpiryEndsTheChange(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 6), mood, four, round.ValueChange)

	offer(t, pulse, 24, 13)

	assert.Equal(t, "answered", promptState(t, pulse, mood))
	stored := storedValues(t, pulse)
	require.Len(t, stored, 1)
	assert.InDelta(t, 4.0, *stored[0].Number, 0)
	assert.Equal(t, moodPrompt+" 4", pulse.Messenger.Question(mood))
	assert.Nil(t, pulse.Messenger.Buttons(mood))
	assert.Equal(t, sleepHoursText+" expired", pulse.Messenger.Question("m3"))
	assert.True(t, pulse.Messenger.Released("m3"))
}

// PULSE-SC-092: Change on a done round gets the closed notice, and of two parallel
// presses of Change one opens the change.
func TestOneChangeAtATime(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))
	press(t, pulse, pulsetest.At(24, 9, 6), mood, four)
	skip(t, pulse, pulsetest.At(24, 9, 6), "m3", 5)

	assert.Equal(t, round.ClosedNotice,
		pulse.Press(t, pulsetest.At(24, 9, 10), mood, round.ValueChange))
	assert.Len(t, storedValues(t, pulse), 1)

	today := start(t, pulse, pulsetest.At(25, 9, 5), offer(t, pulse, 25, 9))
	press(t, pulse, pulsetest.At(25, 9, 6), today, four)
	second := pulse.Messenger.Last().ID
	press(t, pulse, pulsetest.At(25, 9, 6), second, "v:8")

	notices := make([]string, 2)

	var wait sync.WaitGroup

	for index, id := range []message.ID{today, second} {
		wait.Go(func() {
			notice, err := pulse.Rounds.Press(
				pulsetest.ActingAs(nina),
				message.Press{Message: id, Value: round.ValueChange},
			)
			assert.NoError(t, err)

			notices[index] = notice
		})
	}

	wait.Wait()

	assert.ElementsMatch(t, []string{"", round.ChangeOpenNotice}, notices)
	assert.Equal(t, 1, changing(t, pulse))
}

// PULSE-SC-094: A Change in parallel with the last answer either opens the change and
// refuses the answer, or ends the round and refuses the Change. A round that is done
// holds no changing prompt.
func TestAChangeRacesTheLastAnswer(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	mood := start(t, pulse, pulsetest.At(24, 9, 5), offer(t, pulse, 24, 9))

	for range 5 {
		asked := pulse.Messenger.Last()
		press(t, pulse, pulsetest.At(24, 9, 6), asked.ID, asked.Message.Buttons[0][0].Value)
	}

	weight := pulse.Messenger.Last().ID
	require.Equal(t, message.ID("m7"), weight)

	var (
		notice string
		wait   sync.WaitGroup
	)

	wait.Go(func() {
		var err error

		notice, err = pulse.Rounds.Press(
			pulsetest.ActingAs(nina),
			message.Press{Message: mood, Value: round.ValueChange},
		)
		assert.NoError(t, err)
	})
	wait.Go(func() {
		assert.NoError(t, pulse.Rounds.Reply(
			pulsetest.ActingAs(nina),
			message.Reply{Message: weight, Text: "72"},
		))
	})
	wait.Wait()

	done := pulsetest.Count(t, pulse.DB, nina, "SELECT count(*) FROM rounds WHERE state = 'done'")

	if notice == round.ClosedNotice {
		assert.Equal(t, 1, done)
		assert.Zero(t, changing(t, pulse))
		assert.Len(t, storedValues(t, pulse), 6)

		return
	}

	assert.Empty(t, notice)
	assert.Zero(t, done)
	assert.Equal(t, 1, changing(t, pulse))
	assert.Equal(t, round.RetryChange, pulse.Messenger.Last().Message.Text)
	assert.Len(t, storedValues(t, pulse), 5)
}
