// Package round runs one firing of a check-in on Telegram: the start prompt, one
// question at a time, and the expiry.
package round

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/abgeo/maroid/libs/pluginapi/telegram/message"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

// The button values of a round. A value of a scale or a number is ValuePrefix and
// the number, and a choice is ChoicePrefix and the id of the choice.
const (
	ValueStart   = "start"
	ValueDecline = "decline"
	ValueSkip    = "skip"
	ValueYes     = "y"
	ValueNo      = "n"
	ValueChange  = "change"
	ValueKeep    = "keep"
	ValuePrefix  = "v:"
	ChoicePrefix = "c:"
)

// The texts that need no question.
const (
	ClosedNotice     = "This check-in is closed."
	ChangeOpenNotice = "Finish the change first."
	RetryChange      = "Answer the question you are changing, or press Keep."
	LocationSaved    = "Location saved."
	LocationSkipped  = "Skipped."
	LocationExpired  = "The location question expired."
	RetryText        = "Send at most 1000 characters, or press Skip."
	RetryLocation    = "Share a location, or press Skip."

	sendLocationLabel = "Send location"
	skipLabel         = "Skip"
	keepLabel         = "Keep"
	changeLabel       = "Change"
	shownSkipped      = "skipped"
)

const (
	// claimLife keeps a claim inside message.Lifetime, so the claim ends before the
	// hub forgets the message.
	claimLife = 29 * 24 * time.Hour

	numberedFrom = 2

	widestRow          = 5
	wideScaleRows      = 2
	choicesPerRow      = 2
	coordinateDecimals = 5
)

// StartText is the start prompt of a round.
func StartText(name string, count int) string {
	noun := "questions"
	if count == 1 {
		noun = "question"
	}

	return fmt.Sprintf("%s check-in, %d %s.", name, count, noun)
}

// StartedText is the start prompt of a round that started.
func StartedText(name string, count int) string {
	return StartText(name, count) + " Started."
}

// ClosedText is the start prompt of a round that ends in the state.
func ClosedText(name string, state model.RoundState) string {
	return fmt.Sprintf("%s check-in: %s.", name, state)
}

// ClosingText is the message after the last question of a round, with the count of
// its values and of its skipped questions.
func ClosingText(name string, answered int, skipped int) string {
	stored := "No answer stored"

	switch {
	case answered == 1:
		stored = "1 answer stored"
	case answered > 1:
		stored = fmt.Sprintf("%d answers stored", answered)
	}

	if skipped > 0 {
		stored += fmt.Sprintf(", %d skipped", skipped)
	}

	return fmt.Sprintf("%s check-in done. %s.", name, stored)
}

// AskedAgainText is the old message of a question that a change asks again below.
func AskedAgainText(question *model.Question, place Place) string {
	return place.Numbered(Title(question) + " asked again below.")
}

// ShownValue is the text that the question message shows for the value. No value
// reads "skipped".
func ShownValue(question *model.Question, value *model.Value) string {
	switch {
	case value == nil:
		return shownSkipped
	case value.Number != nil:
		return FormatNumber(*value.Number)
	case value.Boolean != nil:
		return shownBoolean(*value.Boolean)
	case value.ChoiceID != nil:
		for _, choice := range question.Choices {
			if choice.ID == *value.ChoiceID {
				return choice.Label
			}
		}
	case value.Text != nil:
		return *value.Text
	case value.Latitude != nil && value.Longitude != nil:
		return formatCoordinate(*value.Latitude) + ", " + formatCoordinate(*value.Longitude)
	}

	return ""
}

// ChangeMarkup is the button of a question that holds an answer or a skip.
func ChangeMarkup() [][]message.Button {
	return [][]message.Button{{{Label: changeLabel, Value: ValueChange}}}
}

// ReopenMarkup is the markup of a question that a change reopens, with Keep beside
// Skip.
func ReopenMarkup(question *model.Question) [][]message.Button {
	rows := Markup(question)
	last := len(rows) - 1
	rows[last] = append(rows[last], message.Button{Label: keepLabel, Value: ValueKeep})

	return rows
}

// ReopenMessage is the message that asks a number, a text, or a location again for
// a change. It claims the next reply.
func ReopenMessage(question *model.Question, place Place, now time.Time) message.Message {
	msg := QuestionMessage(question, place, now)

	if question.Type == model.QuestionTypeLocation {
		msg.Keyboard[0] = append(msg.Keyboard[0], message.Key{Label: keepLabel})
	} else {
		msg.Buttons = ReopenMarkup(question)
	}

	return msg
}

// AfterLocation is the message after a location question settles. It shows the
// keyboard again when the waiting question is a location, and else removes it. An
// empty type stands for no waiting question.
func AfterLocation(text string, waiting model.QuestionType) message.Message {
	if waiting == model.QuestionTypeLocation {
		return message.Message{Text: text, Keyboard: locationKeyboard()}
	}

	return message.Message{Text: text, RemoveKeyboard: true}
}

func locationKeyboard() [][]message.Key {
	return [][]message.Key{{
		{Label: sendLocationLabel, RequestLocation: true},
		{Label: skipLabel},
	}}
}

// Title is the prompt of the question, with the unit of a number.
func Title(question *model.Question) string {
	if question.Type == model.QuestionTypeNumber {
		if unit := question.Number().Unit; unit != "" {
			return question.Prompt + " (" + unit + ")"
		}
	}

	return question.Prompt
}

// AskText is the text that asks the question. A scale shows the labels of its ends.
func AskText(question *model.Question) string {
	if question.Type != model.QuestionTypeScale {
		return Title(question)
	}

	config := question.Scale()

	var ends []string
	if config.LowLabel != "" {
		ends = append(ends, strconv.Itoa(config.Min)+" "+config.LowLabel)
	}

	if config.HighLabel != "" {
		ends = append(ends, strconv.Itoa(config.Max)+" "+config.HighLabel)
	}

	if len(ends) == 0 {
		return question.Prompt
	}

	return question.Prompt + " (" + strings.Join(ends, ", ") + ")"
}

// Place is the position of a question in its round, and the count of the questions
// of the round.
type Place struct {
	Position int
	Count    int
}

// PlaceOf answers the place of the question of the prompt.
func PlaceOf(prompt *model.Prompt) Place {
	return Place{Position: prompt.Position, Count: prompt.QuestionCount}
}

// Numbered starts the text with the place, as "2/6: ". A round of one question shows
// the text alone.
func (p Place) Numbered(text string) string {
	if p.Count < numberedFrom {
		return text
	}

	return fmt.Sprintf("%d/%d: %s", p.Position, p.Count, text)
}

// ClosedQuestionText is the question after its answer, its skip, or its expiry.
func ClosedQuestionText(question *model.Question, place Place, shown string) string {
	return place.Numbered(Title(question) + " " + shown)
}

// RetryNumber is the answer to a reply that is no number of the range.
func RetryNumber(config model.NumberConfig) string {
	return fmt.Sprintf("Send a number from %s to %s, or press Skip.",
		FormatNumber(config.Min), FormatNumber(config.Max))
}

// FormatNumber prints a number with no trailing zero.
func FormatNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// QuestionMessage is the message that asks the question. A number, a text, and a
// location claim the next reply.
func QuestionMessage(question *model.Question, place Place, now time.Time) message.Message {
	msg := message.Message{Text: place.Numbered(AskText(question))}

	if question.Type == model.QuestionTypeLocation {
		msg.Keyboard = locationKeyboard()
	} else {
		msg.Buttons = Markup(question)
	}

	if question.Type.ClaimsReply() {
		msg.ClaimReplyUntil = now.Add(claimLife)
	}

	return msg
}

// Markup answers the inline buttons of the question, with Skip in the last row.
func Markup(question *model.Question) [][]message.Button {
	var rows [][]message.Button

	switch question.Type {
	case model.QuestionTypeScale:
		rows = scaleRows(question.Scale())
	case model.QuestionTypeBoolean:
		rows = [][]message.Button{{{Label: "Yes", Value: ValueYes}, {Label: "No", Value: ValueNo}}}
	case model.QuestionTypeChoice:
		rows = choiceRows(question.Choices)
	case model.QuestionTypeNumber:
		rows = quickRows(question.Number().QuickValues)
	case model.QuestionTypeText, model.QuestionTypeLocation:
	}

	return append(rows, []message.Button{{Label: skipLabel, Value: ValueSkip}})
}

func scaleRows(config model.ScaleConfig) [][]message.Button {
	buttons := make([]message.Button, 0, config.Max-config.Min+1)
	for value := config.Min; value <= config.Max; value++ {
		label := strconv.Itoa(value)
		buttons = append(buttons, message.Button{Label: label, Value: ValuePrefix + label})
	}

	if len(buttons) <= widestRow {
		return [][]message.Button{buttons}
	}

	first := (len(buttons) + wideScaleRows - 1) / wideScaleRows

	return [][]message.Button{buttons[:first], buttons[first:]}
}

func choiceRows(choices []model.Choice) [][]message.Button {
	var rows [][]message.Button

	for start := 0; start < len(choices); start += choicesPerRow {
		end := min(start+choicesPerRow, len(choices))

		row := make([]message.Button, 0, choicesPerRow)
		for _, choice := range choices[start:end] {
			row = append(row, message.Button{Label: choice.Label, Value: ChoicePrefix + choice.ID})
		}

		rows = append(rows, row)
	}

	return rows
}

func quickRows(values []float64) [][]message.Button {
	if len(values) == 0 {
		return nil
	}

	row := make([]message.Button, 0, len(values))
	for _, value := range values {
		label := FormatNumber(value)
		row = append(row, message.Button{Label: label, Value: ValuePrefix + label})
	}

	return [][]message.Button{row}
}
