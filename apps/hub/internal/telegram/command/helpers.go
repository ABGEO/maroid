package command

import (
	"fmt"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"

	"github.com/abgeo/maroid/apps/hub/internal/telegram/reply"
)

// sendMessage sends a text message to the chat from the given update,
// respecting message thread and direct messages topic IDs.
func sendMessage(ctx *th.Context, update telego.Update, text string) error {
	return sendMessageWithMarkup(ctx, update, text, nil)
}

// sendMessageWithMarkup sends a text message with a reply markup to the chat from the
// given update.
func sendMessageWithMarkup(
	ctx *th.Context,
	update telego.Update,
	text string,
	markup telego.ReplyMarkup,
) error {
	message := tu.Message(
		tu.ID(update.Message.Chat.ID),
		text,
	).WithMessageThreadID(update.Message.MessageThreadID)

	if markup != nil {
		message.WithReplyMarkup(markup)
	}

	if update.Message.DirectMessagesTopic != nil {
		message.WithDirectMessagesTopicID(update.Message.DirectMessagesTopic.TopicID)
	}

	if _, err := ctx.Bot().SendMessage(ctx, message); err != nil {
		return fmt.Errorf("sending message: %w", err)
	}

	return nil
}

// TextReply answers an update with one plain message in its chat. In a group, only
// the sender sees it.
type TextReply struct{}

// Reply sends the text to the chat of the update.
func (TextReply) Reply(ctx *th.Context, update telego.Update, text string) error {
	return reply.Send(ctx, update, text, nil) //nolint:wrapcheck // reply names the step.
}
