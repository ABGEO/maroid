package pluginapi

import (
	"context"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"

	telegramconversationapi "github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/message"
)

// TelegramActionPlugin is a plugin that offers bot actions.
type TelegramActionPlugin interface {
	TelegramActions() ([]TelegramAction, error)
}

// TelegramConversationPlugin is a plugin that can provide Telegram conversations.
type TelegramConversationPlugin interface {
	TelegramConversations() ([]telegramconversationapi.Conversation, error)
}

// TelegramMessagePlugin is a plugin that receives a press and a reply on its plugin
// messages. Each one arrives with the acting user and no acting workspace.
type TelegramMessagePlugin interface {
	// OnTelegramPress answers the notice that the client of the person shows, or the
	// empty string for none.
	OnTelegramPress(ctx context.Context, press message.Press) (string, error)
	// OnTelegramReply receives a reply. The claim stays open until the plugin
	// releases it.
	OnTelegramReply(ctx context.Context, reply message.Reply) error
}

// TelegramBot defines the interface for a Telegram bot.
type TelegramBot interface {
	SendMessage(ctx context.Context, params *telego.SendMessageParams) (*telego.Message, error)
	SendPhoto(ctx context.Context, params *telego.SendPhotoParams) (*telego.Message, error)
	AnswerCallbackQuery(ctx context.Context, params *telego.AnswerCallbackQueryParams) error
	EditMessageText(
		ctx context.Context,
		params *telego.EditMessageTextParams,
	) (*telego.Message, error)
}

// TelegramActionMeta describes one bot action.
type TelegramActionMeta struct {
	// ID names the bot action within its plugin: 1 to 32 characters of a to z, 0 to 9,
	// and the underscore. The link code joins it to the plugin identifier, so a change
	// breaks every start link of the bot action.
	ID string
	// Label is the text of the button: 1 to 32 characters of plain text, with no emoji.
	Label string
	// Permission is a permission that the plugin declares.
	Permission string
}

// TelegramAction is one task that a person starts from the bot menu or a start link.
type TelegramAction interface {
	// Meta describes the bot action.
	Meta() TelegramActionMeta
	// Run receives a message update in the chat and the thread of the request, sent by
	// the person who made it. Its text is empty. The hub checks the acting workspace,
	// the enablement, and the permission before it calls Run.
	Run(ctx *th.Context, update telego.Update) error
}
