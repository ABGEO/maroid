package command

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"

	"github.com/abgeo/maroid/apps/hub/internal/telegram/reply"
)

const helpText = `/menu  Open the menu of this workspace
/workspace  Pick the workspace of this chat
/cancel  End the open conversation
/help  Show this help
/start  Show the greeting`

// Help is the command /help. It names the commands of the hub and no bot action.
type Help struct{}

var _ Command = Help{}

// Meta names the command.
func (Help) Meta() Meta {
	return Meta{Name: "help", Description: "Show the commands of the bot", Ephemeral: true}
}

// Handle answers the help text.
func (Help) Handle(ctx *th.Context, update telego.Update) error {
	if update.Message == nil {
		return ErrNoMessage
	}

	return reply.Send(ctx, update, helpText, nil) //nolint:wrapcheck // reply names the step.
}
