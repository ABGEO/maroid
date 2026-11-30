// Package reply sends and edits the answers of the hub. In a group, only the person
// who asked sees the answer.
package reply

import (
	"errors"
	"fmt"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

var (
	// ErrNoMessage reports an update that carries no message to answer.
	ErrNoMessage = errors.New("the update carries no message")
	// ErrNoPressedMessage reports a press on a message that the bot cannot read.
	ErrNoPressedMessage = errors.New("the press carries no message that the bot can read")
)

// Request answers a message update in the chat and the thread of the pressed message,
// sent by the person who pressed, with an empty text. It reports false for a press on
// a message that the bot cannot read.
func Request(query *telego.CallbackQuery) (telego.Update, bool) {
	if query == nil || query.Message == nil {
		return telego.Update{}, false
	}

	pressed := query.Message.Message()
	if pressed == nil {
		return telego.Update{}, false
	}

	from := query.From

	return telego.Update{Message: &telego.Message{
		MessageID:           pressed.MessageID,
		MessageThreadID:     pressed.MessageThreadID,
		DirectMessagesTopic: pressed.DirectMessagesTopic,
		Chat:                pressed.Chat,
		From:                &from,
		Date:                pressed.Date,
	}}, true
}

// Send sends the text and the markup to the chat and the thread of the request. In a
// group, the message is ephemeral to the sender of the request, and carries an inline
// keyboard alone: a reply keyboard belongs to every member of the chat.
func Send(ctx *th.Context, request telego.Update, text string, markup telego.ReplyMarkup) error {
	if request.Message == nil {
		return ErrNoMessage
	}

	if inline, ok := markup.(*telego.InlineKeyboardMarkup); ok && inline == nil {
		markup = nil
	}

	asked := request.Message
	message := tu.Message(tu.ID(asked.Chat.ID), text).WithMessageThreadID(asked.MessageThreadID)

	if asked.DirectMessagesTopic != nil {
		message.WithDirectMessagesTopicID(asked.DirectMessagesTopic.TopicID)
	}

	if inGroup(asked.Chat) && asked.From != nil {
		message.WithEphemeralMessageParameters(&telego.EphemeralMessageParameters{
			ReceiverUserID: int(asked.From.ID),
		})

		if _, inline := markup.(*telego.InlineKeyboardMarkup); !inline {
			markup = nil
		}
	}

	if markup != nil {
		message.WithReplyMarkup(markup)
	}

	if _, err := ctx.Bot().SendMessage(ctx, message); err != nil {
		return fmt.Errorf("sending the answer: %w", err)
	}

	return nil
}

// Edit changes the text and the buttons of the pressed message. An ephemeral message
// has no message identifier, so it changes through its ephemeral identifier.
func Edit(
	ctx *th.Context,
	query *telego.CallbackQuery,
	text string,
	markup *telego.InlineKeyboardMarkup,
) error {
	if query == nil || query.Message == nil || query.Message.Message() == nil {
		return ErrNoPressedMessage
	}

	pressed := query.Message.Message()

	if pressed.EphemeralMessageID != 0 {
		err := ctx.Bot().EditEphemeralMessageText(ctx, &telego.EditEphemeralMessageTextParams{
			ChatID:             tu.ID(pressed.Chat.ID),
			ReceiverUserID:     query.From.ID,
			EphemeralMessageID: pressed.EphemeralMessageID,
			Text:               text,
			ReplyMarkup:        markup,
		})
		if err != nil {
			return fmt.Errorf("editing the ephemeral message: %w", err)
		}

		return nil
	}

	_, err := ctx.Bot().EditMessageText(ctx, &telego.EditMessageTextParams{
		ChatID:      tu.ID(pressed.Chat.ID),
		MessageID:   pressed.MessageID,
		Text:        text,
		ReplyMarkup: markup,
	})
	if err != nil {
		return fmt.Errorf("editing the message: %w", err)
	}

	return nil
}

func inGroup(chat telego.Chat) bool {
	return chat.Type == telego.ChatTypeGroup || chat.Type == telego.ChatTypeSupergroup
}
