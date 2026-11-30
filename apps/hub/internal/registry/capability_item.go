package registry

import (
	"encoding/json"
	"fmt"

	"github.com/abgeo/maroid/libs/pluginapi"
)

// APIRoute is one route that a plugin serves.
type APIRoute struct {
	Method     string `json:"method"`
	Path       string `json:"path"`
	Permission string `json:"permission"`
}

// CLICommand is one command that a plugin adds to the command tree.
type CLICommand struct {
	Command string `json:"command"`
}

// CronJob is one job that a plugin runs on a schedule.
type CronJob struct {
	ID       string `json:"id"`
	Schedule string `json:"schedule"`
}

// MQTTSubscriber is one topic that a plugin subscribes to.
type MQTTSubscriber struct {
	ID    string `json:"id"`
	Topic string `json:"topic"`
}

// TelegramActionItem is one bot action that a plugin offers. Link is empty until the
// hub reads the name of the bot.
type TelegramActionItem struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Permission string `json:"permission"`
	Code       string `json:"code"`
	Link       string `json:"link,omitempty"`
}

// TelegramActionItems is the report of the bot actions of one plugin. It builds each
// start link when the report is read, because the hub reads the name of the bot after
// it loads the plugins.
type TelegramActionItems struct {
	Items []TelegramActionItem
	Links *BotLinks
}

// MarshalJSON writes the items, each with its start link when the name of the bot is
// known.
func (t TelegramActionItems) MarshalJSON() ([]byte, error) {
	items := make([]TelegramActionItem, len(t.Items))

	for index, item := range t.Items {
		item.Link = t.Links.Link(item.Code)
		items[index] = item
	}

	data, err := json.Marshal(items)
	if err != nil {
		return nil, fmt.Errorf("writing the bot actions: %w", err)
	}

	return data, nil
}

// TelegramConversation is one conversation that a plugin drives.
type TelegramConversation struct {
	ID    string `json:"id"`
	Entry string `json:"entry"`
}

// MCPToolItem is one tool that a plugin exposes over the Model Context Protocol.
type MCPToolItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Permission  string `json:"permission"`
}

// WidgetItem is one widget that a plugin shows on the home page.
type WidgetItem struct {
	PluginID   string `json:"plugin_id"`
	Key        string `json:"key"`
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	Size       string `json:"size"`
	Permission string `json:"permission"`
}

// PermissionItem is one permission that a plugin declares, with the lowest role that
// holds it.
type PermissionItem struct {
	Name string         `json:"name"`
	Role pluginapi.Role `json:"role"`
}

// FileKindItem is one file kind that a plugin accepts.
type FileKindItem struct {
	PluginID   string   `json:"plugin_id"`
	Key        string   `json:"key"`
	Scope      string   `json:"scope"`
	MediaTypes []string `json:"media_types"`
	MaxSize    int64    `json:"max_size"`
	Image      bool     `json:"image"`
	Permission string   `json:"permission"`
}
