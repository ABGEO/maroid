package action

import (
	"context"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/permission"
)

const resumedText = "Check-ins resumed."

// Resume is the bot action that ends the pause.
type Resume struct {
	pauser Pauser
	bot    pluginapi.TelegramBot
}

var _ pluginapi.TelegramAction = (*Resume)(nil)

// NewResume creates a Resume.
func NewResume(pauser Pauser, bot pluginapi.TelegramBot) *Resume {
	return &Resume{pauser: pauser, bot: bot}
}

// Meta names the bot action.
func (r *Resume) Meta() pluginapi.TelegramActionMeta {
	return pluginapi.TelegramActionMeta{
		ID:         "resume",
		Label:      "Resume",
		Permission: permission.CheckinsUse,
	}
}

// Run ends the pause, and answers in the chat of the request.
func (r *Resume) Run(ctx *th.Context, update telego.Update) error {
	text, err := r.Reply(ctx)
	if err != nil {
		return err
	}

	return answer(ctx, r.bot, update.Message, text)
}

// Reply ends the pause and answers the text for the person.
func (r *Resume) Reply(ctx context.Context) (string, error) {
	if err := r.pauser.Resume(ctx); err != nil {
		return offOr(err)
	}

	return resumedText, nil
}
