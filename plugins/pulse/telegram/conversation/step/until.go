package step

import (
	"context"
	"fmt"
	"strings"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
	"github.com/abgeo/maroid/plugins/pulse/telegram/action"
)

const (
	// UntilID names the step that asks for the end of a pause.
	UntilID = "until"

	questionText = "Pause the check-ins until when? Tap a length, or send a date " +
		"(2026-12-01) or a duration (3d, 12h)."
	cancelKey     = "Cancel"
	cancelledText = "Nothing changed."
	// wrongAnswer marks the data of a step whose last answer ParseUntil could not
	// read, so the step asks again with the help in place of the question.
	wrongAnswer = "wrong_answer"
)

// lengthKeys pairs each key of a set length with the duration that ParseUntil reads.
//
//nolint:gochecknoglobals // a fixed table, read only
var lengthKeys = []struct {
	key      string
	duration string
}{
	{key: "1 day", duration: "1d"},
	{key: "3 days", duration: "3d"},
	{key: "1 week", duration: "7d"},
	{key: "2 weeks", duration: "14d"},
}

// Until asks for the end of a pause, with a key for each set length.
type Until struct {
	ender *action.Ender
	bot   pluginapi.TelegramBot
}

var _ conversation.Step = (*Until)(nil)

// NewUntil creates an Until.
func NewUntil(ender *action.Ender, bot pluginapi.TelegramBot) *Until {
	return &Until{ender: ender, bot: bot}
}

// ID names the step.
func (u *Until) ID() string {
	return UntilID
}

// OnEnter asks the question, or the help after an answer that it could not read.
func (u *Until) OnEnter(ctx *conversation.Context, update telego.Update) error {
	text := questionText
	if wrong, _ := ctx.Data[wrongAnswer].(bool); wrong {
		text = action.PauseHelp

		delete(ctx.Data, wrongAnswer)
	}

	return u.send(ctx, update.Message, text, lengthKeyboard())
}

// OnMessage sets the pause that the answer names, and ends the conversation. An answer
// that it cannot read stays in the step.
func (u *Until) OnMessage(ctx *conversation.Context, update telego.Update) (string, error) {
	if update.Message == nil {
		return UntilID, nil
	}

	text := strings.TrimSpace(update.Message.Text)
	if text == cancelKey {
		return "", u.send(ctx, update.Message, cancelledText, tu.ReplyKeyboardRemove())
	}

	answer, accepted, err := u.ender.Reply(ctx, durationOf(text))
	if err != nil {
		return "", fmt.Errorf("setting the pause: %w", err)
	}

	if !accepted {
		ctx.Data[wrongAnswer] = true

		return UntilID, nil
	}

	return "", u.send(ctx, update.Message, answer, tu.ReplyKeyboardRemove())
}

func (u *Until) send(
	ctx context.Context,
	message *telego.Message,
	text string,
	markup telego.ReplyMarkup,
) error {
	if message == nil {
		return nil
	}

	params := tu.Message(tu.ID(message.Chat.ID), text).
		WithMessageThreadID(message.MessageThreadID).
		WithReplyMarkup(markup)

	if _, err := u.bot.SendMessage(ctx, params); err != nil {
		return fmt.Errorf("sending the question of a pause: %w", err)
	}

	return nil
}

func durationOf(text string) string {
	for _, length := range lengthKeys {
		if length.key == text {
			return length.duration
		}
	}

	return text
}

func lengthKeyboard() *telego.ReplyKeyboardMarkup {
	return tu.Keyboard(
		tu.KeyboardRow(tu.KeyboardButton(lengthKeys[0].key), tu.KeyboardButton(lengthKeys[1].key)),
		tu.KeyboardRow(tu.KeyboardButton(lengthKeys[2].key), tu.KeyboardButton(lengthKeys[3].key)),
		tu.KeyboardRow(tu.KeyboardButton(cancelKey)),
	).WithResizeKeyboard().WithOneTimeKeyboard()
}
