package command

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

const (
	greetingText = "Hey, I am Maroid 🤖 I automate the small things for you, " +
		"so you can get on with your day.\n\n" +
		"/menu shows what I can do in this workspace.\n" +
		"/help lists every command."
	unknownLinkText = "I do not know this link. Send /menu to see what I can do."
)

// ActionRunner runs the bot action of a link code. botmenu.Runner satisfies it.
type ActionRunner interface {
	Run(ctx *th.Context, request telego.Update, code string) (bool, error)
}

// Start is the command /start. With a payload, it runs the bot action of a start link.
type Start struct {
	runner ActionRunner
}

var _ Command = (*Start)(nil)

// NewStart creates a new Start command.
func NewStart(runner ActionRunner) *Start {
	return &Start{runner: runner}
}

// Meta names the command.
func (c *Start) Meta() Meta {
	return Meta{Name: "start", Description: "Show the greeting"}
}

// Handle answers the greeting, or runs the bot action of the payload.
func (c *Start) Handle(ctx *th.Context, update telego.Update) error {
	if update.Message == nil {
		return ErrNoMessage
	}

	_, _, args := tu.ParseCommand(update.Message.Text)
	if len(args) == 0 {
		return sendMessageWithMarkup(ctx, update, greetingText, tu.ReplyKeyboardRemove())
	}

	found, err := c.runner.Run(ctx, requestOf(update), args[0])
	if err != nil {
		return err //nolint:wrapcheck // the runner names the step that failed.
	}

	if !found {
		return sendMessage(ctx, update, unknownLinkText)
	}

	return nil
}

// requestOf is the message of the person with no text, so a bot action reads no
// command as its own input.
func requestOf(update telego.Update) telego.Update {
	message := *update.Message
	message.Text = ""
	message.Entities = nil
	update.Message = &message

	return update
}
