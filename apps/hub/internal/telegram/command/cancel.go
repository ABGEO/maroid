package command

import (
	"context"
	"fmt"
	"strconv"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"

	"github.com/abgeo/maroid/apps/hub/internal/telegram/reply"
)

const (
	cancelledText     = "Cancelled."
	nothingCancelText = "Nothing to cancel."
)

// Canceller ends the open conversation of a person. conversation.Engine satisfies it.
type Canceller interface {
	Cancel(ctx context.Context, telegramUserID string) (bool, error)
}

// Cancel is the command /cancel.
type Cancel struct {
	conversations Canceller
}

var _ Command = (*Cancel)(nil)

// NewCancel creates a new Cancel command.
func NewCancel(conversations Canceller) *Cancel {
	return &Cancel{conversations: conversations}
}

// Meta names the command.
func (c *Cancel) Meta() Meta {
	return Meta{Name: "cancel", Description: "End the open conversation", Ephemeral: true}
}

// Handle ends the open conversation of the sender, and removes the keys of its step.
func (c *Cancel) Handle(ctx *th.Context, update telego.Update) error {
	message := update.Message
	if message == nil || message.From == nil {
		return ErrNoMessage
	}

	cancelled, err := c.conversations.Cancel(ctx, strconv.FormatInt(message.From.ID, 10))
	if err != nil {
		return fmt.Errorf("cancelling the conversation: %w", err)
	}

	if !cancelled {
		//nolint:wrapcheck // reply names the step that failed.
		return reply.Send(ctx, update, nothingCancelText, nil)
	}

	//nolint:wrapcheck // reply names the step that failed.
	return reply.Send(ctx, update, cancelledText, tu.ReplyKeyboardRemove())
}
