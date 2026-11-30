package telegram

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/config"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/command"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/telegramtest"
)

// BOTMENU-SC-001: The hub sets its five commands one time for the default scope, each
// ephemeral but start.
func TestTheHubSetsItsFiveCommandsOneTime(t *testing.T) {
	t.Parallel()

	bot, api := telegramtest.NewBot(t)
	cfg := &config.Config{}
	cfg.Telegram.Setup = true

	handler := &ChannelHandler{
		cfg:    cfg,
		bot:    bot,
		routes: Routes{Commands: command.Commands(nil, nil, nil, nil)},
	}

	require.NoError(t, handler.setCommands(t.Context()))

	calls := api.CallsOf("setMyCommands")
	require.Len(t, calls, 1)
	assert.Equal(t, map[string]any{"type": "default"}, calls[0].Params["scope"])

	ephemeral := map[string]bool{}

	commands, ok := calls[0].Params["commands"].([]any)
	require.True(t, ok)

	for _, raw := range commands {
		entry, isMap := raw.(map[string]any)
		require.True(t, isMap)

		name, _ := entry["command"].(string)
		flag, _ := entry["is_ephemeral"].(bool)
		ephemeral[name] = flag
	}

	assert.Equal(t, map[string]bool{
		"start": false, "menu": true, "workspace": true, "help": true, "cancel": true,
	}, ephemeral)
}
