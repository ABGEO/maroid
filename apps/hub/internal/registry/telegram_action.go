package registry

import (
	"fmt"
	"slices"
	"sync/atomic"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/libs/pluginapi"
)

// TelegramAction is one bot action that the hub loaded, with the plugin that offers it.
type TelegramAction struct {
	PluginID   *pluginapi.PluginID
	PluginName string
	Code       string
	// Permission is the full name of the permission, with the prefix of the plugin.
	Permission string
	Action     pluginapi.TelegramAction
}

// LinkCode joins the plugin identifier in its safe form and the identifier of the
// bot action. It is the command name that the hub gave the same task before the bot
// menu, so a start link of that time keeps working.
func LinkCode(pluginID *pluginapi.PluginID, actionID string) string {
	return pluginID.ToSafeName("_") + "_" + actionID
}

// TelegramActionRegistry holds every bot action under its link code, and the bot
// actions of each plugin in the order of the declaration.
type TelegramActionRegistry struct {
	byCode   map[string]TelegramAction
	byPlugin map[string][]TelegramAction
}

// NewTelegramActionRegistry creates a new TelegramActionRegistry.
func NewTelegramActionRegistry() *TelegramActionRegistry {
	return &TelegramActionRegistry{
		byCode:   make(map[string]TelegramAction),
		byPlugin: make(map[string][]TelegramAction),
	}
}

// Register stores the bot actions of one plugin, all of them or none. A link code that
// the registry or the list already holds refuses the whole call.
func (r *TelegramActionRegistry) Register(actions ...TelegramAction) error {
	seen := make(map[string]bool, len(actions))

	for _, action := range actions {
		if _, held := r.byCode[action.Code]; held || seen[action.Code] {
			return fmt.Errorf("%w: %s", errs.ErrTelegramActionAlreadyRegistered, action.Code)
		}

		seen[action.Code] = true
	}

	for _, action := range actions {
		id := action.PluginID.String()
		r.byCode[action.Code] = action
		r.byPlugin[id] = append(r.byPlugin[id], action)
	}

	return nil
}

// ByCode answers the bot action of a link code.
func (r *TelegramActionRegistry) ByCode(code string) (TelegramAction, bool) {
	action, ok := r.byCode[code]

	return action, ok
}

// OfPlugin answers the bot actions of one plugin in the order of the declaration.
func (r *TelegramActionRegistry) OfPlugin(pluginID string) []TelegramAction {
	return slices.Clone(r.byPlugin[pluginID])
}

// Plugins answers the identifier of each plugin that offers a bot action.
func (r *TelegramActionRegistry) Plugins() []string {
	ids := make([]string, 0, len(r.byPlugin))
	for id := range r.byPlugin {
		ids = append(ids, id)
	}

	slices.Sort(ids)

	return ids
}

// BotLinks builds a start link from the name of the bot, which the hub reads from
// Telegram after it loads the plugins.
type BotLinks struct {
	username atomic.Pointer[string]
}

// SetUsername keeps the name of the bot.
func (b *BotLinks) SetUsername(username string) {
	b.username.Store(&username)
}

// Link answers the start link of a link code, or the empty string while the name of
// the bot is unknown.
func (b *BotLinks) Link(code string) string {
	if b == nil {
		return ""
	}

	username := b.username.Load()
	if username == nil || *username == "" {
		return ""
	}

	return "https://t.me/" + *username + "?start=" + code
}
