package command

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
)

const unknownCommandText = "I do not know this command. Send /menu to see what I can do."

// Unknown answers a command that the hub does not offer, a typed name of a bot action
// included.
type Unknown struct{}

// Handle answers the text of an unknown command.
func (Unknown) Handle(ctx *th.Context, update telego.Update) error {
	if update.Message == nil {
		return ErrNoMessage
	}

	return sendMessage(ctx, update, unknownCommandText)
}
