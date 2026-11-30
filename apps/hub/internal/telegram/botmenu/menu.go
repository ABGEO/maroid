package botmenu

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"

	"github.com/abgeo/maroid/apps/hub/internal/authz"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/reply"
	"github.com/abgeo/maroid/apps/hub/internal/workspace"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const (
	buttonsInRow      = 2
	switchText        = "Switch workspace"
	backText          = "Back"
	pickText          = "Pick the workspace of this chat"
	noMembershipText  = "You are a member of no workspace yet."
	noPluginText      = "No plugin here offers an action to your role."
	homeTextFormat    = "Workspace: %s"
	actionsTextFormat = "%s in %s"
)

// EnabledLister lists the plugins that the acting workspace enables.
type EnabledLister interface {
	Enabled(ctx context.Context) ([]model.Enablement, error)
}

// WorkspaceChoices lists the workspaces of the acting user.
type WorkspaceChoices interface {
	Choices(ctx context.Context) ([]model.Workspace, error)
}

// Sources holds what a view of the bot menu reads.
type Sources struct {
	Actions     *registry.TelegramActionRegistry
	Workspaces  ActingWorkspaceReader
	Enablements EnabledLister
	Authorizer  authz.Authorizer
	Choices     WorkspaceChoices
}

// View is one state of the message of the bot menu.
type View struct {
	Text     string
	Keyboard *telego.InlineKeyboardMarkup
}

// Menu builds the views of the bot menu for the acting user, the acting workspace,
// and the role in it.
type Menu struct {
	sources Sources
}

// NewMenu creates a Menu.
func NewMenu(sources Sources) *Menu {
	return &Menu{sources: sources}
}

// Send sends the first view of the bot menu as an answer to the request.
func (m *Menu) Send(ctx *th.Context, request telego.Update) error {
	view, err := m.Home(ctx)
	if err != nil {
		return err
	}

	//nolint:wrapcheck // reply names the step that failed.
	return reply.Send(ctx, request, view.Text, view.Keyboard)
}

// Home answers the list of the plugins, or the choice of the workspace when the chat
// selected none.
func (m *Menu) Home(ctx context.Context) (View, error) {
	if pluginapi.ActingWorkspaceFromContext(ctx) == "" {
		return m.workspaces(ctx, false)
	}

	acting, err := m.sources.Workspaces.Get(ctx)
	if err != nil {
		return View{}, fmt.Errorf("reading the acting workspace: %w", err)
	}

	passing, err := m.passingPlugins(ctx)
	if err != nil {
		return View{}, err
	}

	text := fmt.Sprintf(homeTextFormat, acting.Name)
	if len(passing) == 0 {
		text += "\n\n" + noPluginText
	}

	buttons := make([]telego.InlineKeyboardButton, 0, len(passing))
	for _, plugin := range passing {
		buttons = append(buttons, button(plugin.name, dataPluginPrefix+plugin.id))
	}

	rows := append(paired(buttons), tu.InlineKeyboardRow(button(switchText, dataWorkspaces)))

	return View{Text: text, Keyboard: tu.InlineKeyboard(rows...)}, nil
}

// Plugin answers the bot actions of the plugin that the role reaches. A plugin that
// no longer passes answers the list of the plugins.
func (m *Menu) Plugin(ctx context.Context, pluginID string) (View, error) {
	if pluginapi.ActingWorkspaceFromContext(ctx) == "" {
		return m.Home(ctx)
	}

	enabled, err := m.enabledPlugins(ctx)
	if err != nil {
		return View{}, err
	}

	reached, err := m.reachedActions(ctx, pluginID)
	if err != nil {
		return View{}, err
	}

	if !enabled[pluginID] || len(reached) == 0 {
		return m.Home(ctx)
	}

	acting, err := m.sources.Workspaces.Get(ctx)
	if err != nil {
		return View{}, fmt.Errorf("reading the acting workspace: %w", err)
	}

	buttons := make([]telego.InlineKeyboardButton, 0, len(reached))
	for _, action := range reached {
		buttons = append(buttons, button(action.Action.Meta().Label, dataActionPrefix+action.Code))
	}

	rows := append(paired(buttons), tu.InlineKeyboardRow(button(backText, dataHome)))

	return View{
		Text:     fmt.Sprintf(actionsTextFormat, reached[0].PluginName, acting.Name),
		Keyboard: tu.InlineKeyboard(rows...),
	}, nil
}

// Workspaces answers one button for each workspace of the person, then Back.
func (m *Menu) Workspaces(ctx context.Context) (View, error) {
	return m.workspaces(ctx, pluginapi.ActingWorkspaceFromContext(ctx) != "")
}

// workspaces leaves Back out when the chat selected no workspace, since the list of
// the plugins would answer this view again.
func (m *Menu) workspaces(ctx context.Context, withBack bool) (View, error) {
	choices, err := m.sources.Choices.Choices(ctx)
	if err != nil {
		return View{}, fmt.Errorf("listing the workspaces to pick: %w", err)
	}

	if len(choices) == 0 {
		return View{Text: noMembershipText}, nil
	}

	rows := make([][]telego.InlineKeyboardButton, 0, len(choices)+1)
	for _, choice := range choices {
		rows = append(rows, tu.InlineKeyboardRow(button(choice.Name, dataWorkspaceFrom+choice.ID)))
	}

	if withBack {
		rows = append(rows, tu.InlineKeyboardRow(button(backText, dataHome)))
	}

	return View{Text: pickText, Keyboard: tu.InlineKeyboard(rows...)}, nil
}

type passingPlugin struct {
	id   string
	name string
}

// passingPlugins answers each plugin that the acting workspace enables and whose bot
// actions the role reaches in part, ordered by name with no regard to case.
func (m *Menu) passingPlugins(ctx context.Context) ([]passingPlugin, error) {
	enabled, err := m.enabledPlugins(ctx)
	if err != nil {
		return nil, err
	}

	var passing []passingPlugin

	for _, pluginID := range m.sources.Actions.Plugins() {
		if !enabled[pluginID] {
			continue
		}

		reached, err := m.reachedActions(ctx, pluginID)
		if err != nil {
			return nil, err
		}

		if len(reached) > 0 {
			passing = append(passing, passingPlugin{id: pluginID, name: reached[0].PluginName})
		}
	}

	slices.SortFunc(passing, func(left, right passingPlugin) int {
		byCase := strings.Compare(strings.ToLower(left.name), strings.ToLower(right.name))
		if byCase != 0 {
			return byCase
		}

		return strings.Compare(left.name, right.name)
	})

	return passing, nil
}

func (m *Menu) enabledPlugins(ctx context.Context) (map[string]bool, error) {
	enablements, err := m.sources.Enablements.Enabled(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the plugins of the workspace: %w", err)
	}

	enabled := make(map[string]bool, len(enablements))
	for _, enablement := range enablements {
		enabled[enablement.PluginID] = true
	}

	return enabled, nil
}

func (m *Menu) reachedActions(
	ctx context.Context,
	pluginID string,
) ([]registry.TelegramAction, error) {
	role := workspace.RoleFromContext(ctx)

	var reached []registry.TelegramAction

	for _, action := range m.sources.Actions.OfPlugin(pluginID) {
		allowed, _, err := m.sources.Authorizer.Allowed(role, action.Permission)
		if err != nil {
			return nil, fmt.Errorf("checking the permission of a bot action: %w", err)
		}

		if allowed {
			reached = append(reached, action)
		}
	}

	return reached, nil
}

func button(text, data string) telego.InlineKeyboardButton {
	return tu.InlineKeyboardButton(text).WithCallbackData(data)
}

func paired(buttons []telego.InlineKeyboardButton) [][]telego.InlineKeyboardButton {
	rows := make([][]telego.InlineKeyboardButton, 0, len(buttons)/buttonsInRow+1)

	for chunk := range slices.Chunk(buttons, buttonsInRow) {
		rows = append(rows, chunk)
	}

	return rows
}
