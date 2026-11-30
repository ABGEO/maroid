package botmenu_test

import (
	"context"
	"log/slog"
	"slices"
	"sync"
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
	workspaceH    = "01998aa0-1111-7000-8000-0000000000aa"
	probePluginID = "dev.maroid.probe"
	probeName     = "Probe"
	workspaceName = "Garden"
	notesWrite    = "notes.write"
)

// countingAction counts its runs and the acting workspace of each.
type countingAction struct {
	runs       int
	workspaces []string
}

func (c *countingAction) Meta() pluginapi.TelegramActionMeta {
	return pluginapi.TelegramActionMeta{ID: "notes", Label: "Write a note", Permission: notesWrite}
}

func (c *countingAction) Run(ctx *th.Context, _ telego.Update) error {
	c.runs++
	c.workspaces = append(c.workspaces, pluginapi.ActingWorkspaceFromContext(ctx))

	return nil
}

// recorder records each request to pick a workspace and each plain answer.
type recorder struct {
	prompts []string
	replies []string
}

func (r *recorder) Prompt(_ *th.Context, _ telego.Update, text string) error {
	r.prompts = append(r.prompts, text)

	return nil
}

func (r *recorder) Reply(_ *th.Context, _ telego.Update, text string) error {
	r.replies = append(r.replies, text)

	return nil
}

// actingWorkspace answers the acting workspace of the context with a fixed name.
type actingWorkspace struct{}

func (actingWorkspace) Get(ctx context.Context) (*model.Workspace, error) {
	return &model.Workspace{ID: pluginapi.ActingWorkspaceFromContext(ctx), Name: workspaceName}, nil
}

// probeAuthorizer holds the permissions of the hub and notes.write of the probe at editor.
func probeAuthorizer(t *testing.T) *authz.RoleAuthorizer {
	t.Helper()

	permissions, err := authz.NewPermissionRegistry()
	require.NoError(t, err)
	require.NoError(t, permissions.Register(registry.PermissionEntry{
		Name:   registry.PermissionName(pluginapi.ParsePluginID(probePluginID), notesWrite),
		Lowest: pluginapi.RoleEditor,
	}))

	return authz.NewRoleAuthorizer(permissions)
}

// enabledIn answers that only the named workspaces enable the probe plugin.
type enabledIn []string

func (e enabledIn) IsEnabled(_ context.Context, workspaceID string, pluginID string) (bool, error) {
	if pluginID != probePluginID {
		return false, nil
	}

	return slices.Contains(e, workspaceID), nil
}

// lines records each line of the log.
type lines struct {
	mu      sync.Mutex
	records []slog.Record
}

func (l *lines) Enabled(context.Context, slog.Level) bool { return true }

func (l *lines) Handle(_ context.Context, record slog.Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.records = append(l.records, record)

	return nil
}

func (l *lines) WithAttrs([]slog.Attr) slog.Handler { return l }

func (l *lines) WithGroup(string) slog.Handler { return l }

// probeRunner runs the action of the probe plugin, whose link code is probeCode.
type probeRunner struct {
	runner *botmenu.Runner
}

const probeCode = "dev_maroid_probe_notes"

func (p probeRunner) Handle(ctx *th.Context, update telego.Update) error {
	_, err := p.runner.Run(ctx, update, probeCode)

	return err //nolint:wrapcheck // the test reads the error as it is.
}

func wrapped(t *testing.T, inner *countingAction, answers *recorder) probeRunner {
	t.Helper()

	return wrappedIn(t, inner, answers, enabledIn{workspaceH}, slog.New(slog.DiscardHandler))
}

func wrappedIn(
	t *testing.T,
	inner *countingAction,
	answers *recorder,
	enabled enabledIn,
	logger *slog.Logger,
) probeRunner {
	t.Helper()

	id := pluginapi.ParsePluginID(probePluginID)
	actions := registry.NewTelegramActionRegistry()
	require.NoError(t, actions.Register(registry.TelegramAction{
		PluginID:   id,
		PluginName: probeName,
		Code:       registry.LinkCode(id, inner.Meta().ID),
		Permission: registry.PermissionName(id, notesWrite),
		Action:     inner,
	}))

	return probeRunner{runner: botmenu.NewRunner(actions, botmenu.Checks{
		Logger:      logger,
		Prompter:    answers,
		Replier:     answers,
		Workspaces:  actingWorkspace{},
		Enablements: enabled,
		Authorizer:  probeAuthorizer(t),
	})}
}

// contextIn is the context of an update in the workspace, with the role of the sender.
func contextIn(ctx context.Context, workspaceID string, role pluginapi.Role) *th.Context {
	if workspaceID != "" {
		ctx = workspace.ContextWithRole(
			pluginapi.ContextWithActingWorkspace(ctx, workspaceID),
			role,
		)
	}

	return (&th.Context{}).WithContext(ctx)
}

// WSPACE-SC-015: A bot action with no acting workspace asks the person to pick one,
// and the bot action runs zero times.
func TestABotActionWithNoWorkspaceAsksForAPick(t *testing.T) {
	t.Parallel()

	inner := &countingAction{}
	answers := &recorder{}

	require.NoError(
		t,
		wrapped(t, inner, answers).Handle(contextIn(t.Context(), "", ""), telego.Update{}),
	)

	assert.Zero(t, inner.runs)
	assert.Equal(t, []string{"Pick a workspace first"}, answers.prompts)
}

// WSPACE-SC-013: A bot action runs in the acting workspace of the update, for a role
// that holds its permission.
func TestABotActionRunsInTheActingWorkspace(t *testing.T) {
	t.Parallel()

	inner := &countingAction{}
	answers := &recorder{}
	ctx := contextIn(t.Context(), workspaceH, pluginapi.RoleEditor)

	require.NoError(t, wrapped(t, inner, answers).Handle(ctx, telego.Update{}))

	assert.Equal(t, []string{workspaceH}, inner.workspaces)
	assert.Empty(t, answers.prompts)
	assert.Empty(t, answers.replies)
}

// PERMS-SC-013: A bot action whose permission the role does not hold answers a text
// that names the permission and the role, and runs zero times.
func TestABotActionOfARoleBelowItsPermissionRunsNothing(t *testing.T) {
	t.Parallel()

	inner := &countingAction{}
	answers := &recorder{}
	ctx := contextIn(t.Context(), workspaceH, pluginapi.RoleViewer)

	require.NoError(t, wrapped(t, inner, answers).Handle(ctx, telego.Update{}))

	assert.Zero(t, inner.runs)
	require.Len(t, answers.replies, 1)
	assert.Contains(t, answers.replies[0], "dev.maroid.probe:notes.write")
	assert.Contains(t, answers.replies[0], "editor")
}

// PLUGACC-SC-032: A bot action of a plugin that the acting workspace does not enable
// answers one message that names the plugin, the workspace, and the role manager, runs
// zero times, and writes one line at the level info. A viewer meets the check before
// the permission, so the message names no permission.
func TestABotActionOfADisabledPluginNamesThePluginAndTheWorkspace(t *testing.T) {
	t.Parallel()

	for _, role := range []pluginapi.Role{pluginapi.RoleEditor, pluginapi.RoleViewer} {
		inner := &countingAction{}
		answers := &recorder{}
		log := &lines{}
		ctx := contextIn(t.Context(), workspaceH, role)

		require.NoError(t, wrappedIn(t, inner, answers, enabledIn{}, slog.New(log)).
			Handle(ctx, telego.Update{}))

		assert.Zero(t, inner.runs, role)
		assert.Empty(t, answers.prompts, role)
		assert.Equal(t, []string{
			"The plugin `Probe` is not enabled in the workspace `Garden`. A manager can enable it",
		}, answers.replies, role)
		assert.NotContains(t, answers.replies[0], notesWrite, role)
		require.Len(t, log.records, 1, role)
		assert.Equal(t, slog.LevelInfo, log.records[0].Level, role)
	}
}
