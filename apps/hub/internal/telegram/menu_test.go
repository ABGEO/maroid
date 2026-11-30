package telegram_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
)

const (
	pressedNoText = ""
	slowestPress  = 300 * time.Millisecond
	measuredTaps  = 20
)

// BOTMENU-SC-010: Switch workspace and a workspace edit the bot menu in place, send no
// new message, and select the workspace for the chat.
func TestTheBotMenuSwitchesTheWorkspaceInPlace(t *testing.T) {
	t.Parallel()

	scene := newMenuScene(t)
	scene.selectIn(t, scene.home)
	scene.say("/menu")

	scene.press("m:w")
	scene.press("m:w:" + scene.work)

	edits := scene.api.CallsOf("editMessageText")
	require.Len(t, edits, 2)
	assert.Equal(t, edits[0].Params["message_id"], edits[1].Params["message_id"])
	assert.Len(t, scene.api.CallsOf("sendMessage"), 1)
	assert.Equal(t, scene.work, scene.selected(t))

	text, buttons := scene.lastView()
	assert.Equal(t, "Workspace: Work", text)
	assert.Equal(t, [][]string{{jasmineName}, {"Switch workspace"}}, buttons)
}

// BOTMENU-SC-012: A press on a bot action answers the press with no text, and runs the
// bot action in the chat of the menu, for Nina, with an empty text, in Home.
func TestAPressRunsTheBotActionInTheChatOfTheMenu(t *testing.T) {
	t.Parallel()

	scene := newMenuScene(t)
	scene.selectIn(t, scene.home)
	scene.say("/menu")

	scene.press("m:a:" + parkingStart)

	answers := scene.api.CallsOf("answerCallbackQuery")
	require.Len(t, answers, 1)
	assert.Equal(t, pressedNoText, answers[0].Text())

	runs := scene.actions[parkingStart].ran()
	require.Len(t, runs, 1)

	request := runs[0].request.Message
	assert.Equal(t, telegramOfNina, request.Chat.ID)
	assert.Equal(t, telegramOfNina, request.From.ID)
	assert.Empty(t, request.Text)
	assert.Equal(t, scene.home, runs[0].workspace)
}

// BOTMENU-SC-013: A press on a bot action of a plugin that the workspace disabled after
// the menu answers the text of PLUGACC-FR-038, and runs nothing.
func TestAPressOnADisabledPluginRunsNothing(t *testing.T) {
	t.Parallel()

	scene := newMenuScene(t)
	scene.selectIn(t, scene.home)
	scene.say("/menu")
	scene.disable(t, scene.home, parkingID)

	scene.press("m:a:" + parkingStart)

	assert.Contains(
		t,
		scene.texts("sendMessage"),
		"The plugin `Tbilisi Parking` is not enabled in the workspace `Home`. A manager can enable it",
	)
	assert.Empty(t, scene.actions[parkingStart].ran())
}

// BOTMENU-SC-014: A press after a manager lowered the role answers the text of
// PERMS-FR-016, and runs nothing.
func TestAPressBelowThePermissionRunsNothing(t *testing.T) {
	t.Parallel()

	scene := newMenuScene(t)
	scene.selectIn(t, scene.home)
	scene.say("/menu")
	scene.changeRole(t, scene.home, scene.nina, pluginapi.RoleViewer)

	scene.press("m:a:" + parkingStart)

	assert.Contains(t, scene.texts("sendMessage"),
		"This needs the role `editor` (`dev.maroid.parking:sessions.write`)")
	assert.Empty(t, scene.actions[parkingStart].ran())
}

// BOTMENU-SC-015: /menu in a chat of no selection asks for the workspace. The press
// selects it and shows the list of plugins of it.
func TestTheMenuAsksForAWorkspaceFirst(t *testing.T) {
	t.Parallel()

	scene := newMenuScene(t)
	scene.say("/menu")

	text, buttons := scene.lastView()
	assert.Equal(t, "Pick the workspace of this chat", text)
	assert.Equal(t, [][]string{{"Home"}, {"Work"}}, buttons)

	scene.press("m:w:" + scene.home)

	assert.Equal(t, scene.home, scene.selected(t))

	text, buttons = scene.lastView()
	assert.Equal(t, "Workspace: Home", text)
	assert.Equal(
		t,
		[][]string{{jasmineName, pulseName}, {parkingName}, {"Switch workspace"}},
		buttons,
	)
}

// BOTMENU-SC-019: A start link runs its bot action once, in the workspace of the chat.
func TestAStartLinkRunsInTheWorkspaceOfTheChat(t *testing.T) {
	t.Parallel()

	scene := newMenuScene(t)
	scene.selectIn(t, scene.home)

	scene.say("/start " + jasmineCare)

	runs := scene.actions[jasmineCare].ran()
	require.Len(t, runs, 1)
	assert.Equal(t, scene.home, runs[0].workspace)
}

// BOTMENU-SC-022: A start link in a chat of no selection asks for the workspace, and
// runs its bot action once after the selection.
func TestAStartLinkRunsAfterTheSelection(t *testing.T) {
	t.Parallel()

	scene := newMenuScene(t)
	scene.say("/start " + jasmineCare)

	text, buttons := scene.lastView()
	assert.Equal(t, "Pick a workspace first", text)
	assert.Equal(t, [][]string{{"Home"}, {"Work"}}, buttons)
	assert.Empty(t, scene.actions[jasmineCare].ran())

	scene.press("workspace:" + scene.home)

	assert.Equal(t, scene.home, scene.selected(t))

	runs := scene.actions[jasmineCare].ran()
	require.Len(t, runs, 1)
	assert.Equal(t, scene.home, runs[0].workspace)
}

// BOTMENU-SC-028: With 20 plugins of 5 bot actions each, the slowest of 20 presses on
// the list of plugins takes less than 300 milliseconds.
func TestTheListOfPluginsAnswersInTime(t *testing.T) {
	t.Parallel()

	scene := startScene(t)
	scene.nina = scene.person(t, "Nina", telegramOfNina)
	scene.home = scene.place(t, "Home")
	scene.join(t, scene.home, scene.nina, pluginapi.RoleEditor)

	var offers []offered

	for plugin := 1; plugin <= 20; plugin++ {
		id := fmt.Sprintf("dev.maroid.p%02d", plugin)
		scene.enable(t, scene.home, id)

		for action := 1; action <= 5; action++ {
			offers = append(offers, offered{
				plugin:     id,
				name:       fmt.Sprintf("Plugin %02d", plugin),
				id:         fmt.Sprintf("a%d", action),
				label:      fmt.Sprintf("Action %d", action),
				permission: "things.read",
				lowest:     pluginapi.RoleViewer,
			})
		}
	}

	scene.serve(t, offers)
	scene.selectIn(t, scene.home)
	scene.say("/menu")

	var slowest time.Duration

	for range measuredTaps {
		started := time.Now()

		scene.press("m:h")

		slowest = max(slowest, time.Since(started))
	}

	_, buttons := scene.lastView()
	require.Len(t, buttons, 11)
	assert.Less(t, slowest, slowestPress)
}
