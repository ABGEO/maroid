package botmenu_test

import (
	"context"
	"testing"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/authz"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/botmenu"
	"github.com/abgeo/maroid/apps/hub/internal/workspace"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const (
	homeID  = "01998aa0-2222-7000-8000-0000000000a1"
	workID  = "01998aa0-2222-7000-8000-0000000000a2"
	emptyID = "01998aa0-2222-7000-8000-0000000000a3"
	parking = "dev.maroid.parking"
	jasmine = "dev.maroid.jasmine"
	pulse   = "dev.maroid.pulse"

	parkingName = "Tbilisi Parking"
	pulseName   = "Pulse"
	statusLabel = "Status"
	balance     = "Balance"
	switchLabel = "Switch workspace"
	backLabel   = "Back"
)

// labelled is a bot action that does nothing.
type labelled struct {
	meta pluginapi.TelegramActionMeta
}

func (l labelled) Meta() pluginapi.TelegramActionMeta { return l.meta }

func (labelled) Run(*th.Context, telego.Update) error { return nil }

type declared struct {
	plugin     string
	name       string
	id         string
	label      string
	permission string
	lowest     pluginapi.Role
}

// theActions answers the bot actions of section 4.3, with the lowest role of each.
func theActions() []declared {
	return []declared{
		{parking, parkingName, "start", "Start", "sessions.write", pluginapi.RoleEditor},
		{parking, parkingName, "stop", "Stop", "sessions.write", pluginapi.RoleEditor},
		{parking, parkingName, "status", statusLabel, "sessions.read", pluginapi.RoleViewer},
		{parking, parkingName, "balance", balance, "sessions.read", pluginapi.RoleViewer},
		{jasmine, "Jasmine", "care", "Needs care", "plants.read", pluginapi.RoleViewer},
		{pulse, pulseName, "pause", "Pause", "checkins.use", pluginapi.RoleViewer},
		{pulse, pulseName, "resume", "Resume", "checkins.use", pluginapi.RoleViewer},
	}
}

// world holds Home, which enables Jasmine, Pulse, and Tbilisi Parking, Work, which
// enables Jasmine, and Empty, which enables none.
type world struct {
	enabled map[string][]string
	menu    *botmenu.Menu
}

func newWorld(t *testing.T) *world {
	t.Helper()

	actions := registry.NewTelegramActionRegistry()
	permissions, err := authz.NewPermissionRegistry()
	require.NoError(t, err)

	registered := map[string]bool{}

	for _, action := range theActions() {
		id := pluginapi.ParsePluginID(action.plugin)
		name := registry.PermissionName(id, action.permission)

		if !registered[name] {
			require.NoError(t, permissions.Register(registry.PermissionEntry{
				Name: name, Lowest: action.lowest,
			}))

			registered[name] = true
		}

		require.NoError(t, actions.Register(registry.TelegramAction{
			PluginID:   id,
			PluginName: action.name,
			Code:       registry.LinkCode(id, action.id),
			Permission: name,
			Action: labelled{meta: pluginapi.TelegramActionMeta{
				ID: action.id, Label: action.label, Permission: action.permission,
			}},
		}))
	}

	scene := &world{enabled: map[string][]string{
		homeID: {jasmine, pulse, parking},
		workID: {jasmine},
	}}

	scene.menu = botmenu.NewMenu(botmenu.Sources{
		Actions:     actions,
		Workspaces:  named{},
		Enablements: scene,
		Authorizer:  authz.NewRoleAuthorizer(permissions),
		Choices:     named{},
	})

	return scene
}

func (w *world) Enabled(ctx context.Context) ([]model.Enablement, error) {
	acting := pluginapi.ActingWorkspaceFromContext(ctx)

	enablements := make([]model.Enablement, 0, len(w.enabled[acting]))
	for _, plugin := range w.enabled[acting] {
		enablements = append(enablements, model.Enablement{WorkspaceID: acting, PluginID: plugin})
	}

	return enablements, nil
}

// named answers the name of each workspace, and the workspaces Home and Work as the
// choices of every person.
type named struct{}

func (named) Get(ctx context.Context) (*model.Workspace, error) {
	acting := pluginapi.ActingWorkspaceFromContext(ctx)
	names := map[string]string{homeID: "Home", workID: "Work", emptyID: "Empty"}

	return &model.Workspace{ID: acting, Name: names[acting]}, nil
}

func (named) Choices(context.Context) ([]model.Workspace, error) {
	return []model.Workspace{{ID: homeID, Name: "Home"}, {ID: workID, Name: "Work"}}, nil
}

func actingIn(workspaceID string, role pluginapi.Role) context.Context {
	return workspace.ContextWithRole(
		pluginapi.ContextWithActingWorkspace(context.Background(), workspaceID), role,
	)
}

// labels answers the text of each button, row by row.
func labels(view botmenu.View) [][]string {
	rows := make([][]string, 0, len(view.Keyboard.InlineKeyboard))

	for _, row := range view.Keyboard.InlineKeyboard {
		texts := make([]string, 0, len(row))
		for _, button := range row {
			texts = append(texts, button.Text)
		}

		rows = append(rows, texts)
	}

	return rows
}

func dataOf(view botmenu.View, text string) string {
	for _, row := range view.Keyboard.InlineKeyboard {
		for _, button := range row {
			if button.Text == text {
				return button.CallbackData
			}
		}
	}

	return ""
}

// BOTMENU-SC-006: The list of plugins of Home names the workspace, puts two plugins in
// a row by name, and ends with Switch workspace.
func TestTheListOfPluginsOfAWorkspace(t *testing.T) {
	t.Parallel()

	view, err := newWorld(t).menu.Home(actingIn(homeID, pluginapi.RoleEditor))
	require.NoError(t, err)

	assert.Equal(t, "Workspace: Home", view.Text)
	assert.Equal(t, [][]string{
		{"Jasmine", pulseName},
		{parkingName},
		{switchLabel},
	}, labels(view))
	assert.Equal(t, "m:p:dev.maroid.parking", dataOf(view, parkingName))
	assert.Equal(t, "m:w", dataOf(view, switchLabel))
}

// BOTMENU-SC-007: A plugin that the workspace disables leaves the list.
func TestADisabledPluginLeavesTheList(t *testing.T) {
	t.Parallel()

	scene := newWorld(t)
	scene.enabled[homeID] = []string{pulse, parking}

	view, err := scene.menu.Home(actingIn(homeID, pluginapi.RoleEditor))
	require.NoError(t, err)

	assert.Equal(t, [][]string{{pulseName, parkingName}, {switchLabel}}, labels(view))
}

// BOTMENU-SC-008: The view of a plugin lists its bot actions two in a row, in the
// order of the declaration, then Back to the list.
func TestTheViewOfAPluginListsItsBotActions(t *testing.T) {
	t.Parallel()

	view, err := newWorld(t).menu.Plugin(actingIn(homeID, pluginapi.RoleEditor), parking)
	require.NoError(t, err)

	assert.Equal(t, "Tbilisi Parking in Home", view.Text)
	assert.Equal(
		t,
		[][]string{{"Start", "Stop"}, {statusLabel, balance}, {backLabel}},
		labels(view),
	)
	assert.Equal(t, "m:h", dataOf(view, backLabel))
	assert.Equal(t, "m:a:dev_maroid_parking_start", dataOf(view, "Start"))
}

// BOTMENU-SC-009: A viewer sees the bot actions that the role reaches, and no other.
func TestAViewerSeesTheBotActionsOfTheRole(t *testing.T) {
	t.Parallel()

	scene := newWorld(t)
	asGio := actingIn(homeID, pluginapi.RoleViewer)

	parkingView, err := scene.menu.Plugin(asGio, parking)
	require.NoError(t, err)
	assert.Equal(t, [][]string{{statusLabel, balance}, {backLabel}}, labels(parkingView))

	jasmineView, err := scene.menu.Plugin(asGio, jasmine)
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"Needs care"}, {backLabel}}, labels(jasmineView))
}

// BOTMENU-SC-011: A workspace that enables no plugin with a bot action says so, and
// offers Switch workspace alone.
func TestAWorkspaceOfNoBotActionSaysSo(t *testing.T) {
	t.Parallel()

	view, err := newWorld(t).menu.Home(actingIn(emptyID, pluginapi.RoleManager))
	require.NoError(t, err)

	assert.Equal(t, "Workspace: Empty\n\nNo plugin here offers an action to your role.", view.Text)
	assert.Equal(t, [][]string{{switchLabel}}, labels(view))
}
