package command

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
)

// Meta names a command of the hub for the menu of commands of Telegram.
type Meta struct {
	Name        string
	Description string
	// Ephemeral makes the command, and the answer to it, visible to the sender and the
	// bot only in a group.
	Ephemeral bool
}

// Command is one command of the hub. No plugin declares a command.
type Command interface {
	Meta() Meta
	Handle(ctx *th.Context, update telego.Update) error
}

// Commands answers the commands of the hub, in the order of the menu of commands of
// Telegram.
func Commands(
	runner ActionRunner,
	menu MenuSender,
	chats WorkspaceChats,
	conversations Canceller,
) []Command {
	return []Command{
		NewStart(runner),
		NewMenu(menu),
		NewWorkspace(chats),
		Help{},
		NewCancel(conversations),
	}
}
