package botmenu_test

import (
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/mymmrac/telego"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/botmenu"
	"github.com/abgeo/maroid/libs/pluginapi"
)

// clock answers a time that the test moves.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.now
}

func (c *clock) pass(by time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.now = c.now.Add(by)
}

func pendingRunner(t *testing.T, inner *countingAction, now *clock) *botmenu.Runner {
	t.Helper()

	id := pluginapi.ParsePluginID(probePluginID)
	actions := registry.NewTelegramActionRegistry()
	require.NoError(t, actions.Register(registry.TelegramAction{
		PluginID:   id,
		PluginName: probeName,
		Code:       probeCode,
		Permission: registry.PermissionName(id, notesWrite),
		Action:     inner,
	}))

	return botmenu.NewRunner(actions, botmenu.Checks{
		Logger:      slog.New(slog.DiscardHandler),
		Prompter:    &recorder{},
		Replier:     &recorder{},
		Workspaces:  actingWorkspace{},
		Enablements: enabledIn{workspaceH},
		Authorizer:  probeAuthorizer(t),
		Pending:     botmenu.NewPending(now.Now),
	})
}

func linkOfNina() telego.Update {
	return telego.Update{Message: &telego.Message{
		Chat: telego.Chat{ID: 4100, Type: telego.ChatTypePrivate},
		From: &telego.User{ID: 4200},
	}}
}

// BOTMENU-SC-023: A selection 11 minutes after the start link runs no bot action. A
// selection 2 minutes after it runs the bot action once.
func TestAStartLinkWaitsTenMinutesForASelection(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		after time.Duration
		runs  int
	}{
		{name: "11 minutes", after: 11 * time.Minute, runs: 0},
		{name: "2 minutes", after: 2 * time.Minute, runs: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			inner := &countingAction{}
			now := &clock{now: time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)}
			runner := pendingRunner(t, inner, now)

			found, err := runner.Run(contextIn(t.Context(), "", ""), linkOfNina(), probeCode)
			require.NoError(t, err)
			require.True(t, found)

			now.pass(tc.after)

			selected := contextIn(t.Context(), workspaceH, pluginapi.RoleEditor)
			ran, err := runner.RunPending(selected, linkOfNina())
			require.NoError(t, err)

			assert.Equal(t, tc.runs == 1, ran)
			assert.Equal(t, tc.runs, inner.runs)
		})
	}
}
