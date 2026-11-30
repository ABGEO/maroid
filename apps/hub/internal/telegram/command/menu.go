package command

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
)

// MenuSender sends the first view of the bot menu. botmenu.Menu satisfies it.
type MenuSender interface {
	Send(ctx *th.Context, request telego.Update) error
}

// Menu is the command /menu.
type Menu struct {
	menu MenuSender
}

var _ Command = (*Menu)(nil)

// NewMenu creates a new Menu command.
func NewMenu(menu MenuSender) *Menu {
	return &Menu{menu: menu}
}

// Meta names the command.
func (c *Menu) Meta() Meta {
	return Meta{Name: "menu", Description: "Open the menu of this workspace", Ephemeral: true}
}

// Handle answers the bot menu.
func (c *Menu) Handle(ctx *th.Context, update telego.Update) error {
	if update.Message == nil {
		return ErrNoMessage
	}

	return c.menu.Send(ctx, update) //nolint:wrapcheck // the menu names the step that failed.
}
