package registrar_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const careLinkCode = "dev_maroid_probe_care"

// BOTMENU-SC-024: The report of a bot action carries its identifier, label,
// permission, link code, and the start link that the name of the bot gives.
func TestTheReportCarriesTheStartLinkOfABotAction(t *testing.T) {
	t.Parallel()

	set := newRegistrars()

	require.NoError(t, set.load(&probe{
		id:          toolPluginID,
		permissions: notePermissions(),
		actions: []pluginapi.TelegramAction{
			noteAction{id: "care", label: "Needs care", permission: notesRead},
		},
	}))

	report := set.capabilities.Of(toolPluginID)[registry.CapTelegramActions]

	before, err := json.Marshal(report)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`[{"id":"care","label":"Needs care","permission":"dev.maroid.probe:notes.read","code":"`+
			careLinkCode+`"}]`,
		string(before),
	)

	set.links.SetUsername("MaroidBot")

	after, err := json.Marshal(report)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`[{"id":"care","label":"Needs care","permission":"dev.maroid.probe:notes.read","code":"`+
			careLinkCode+`","link":"https://t.me/MaroidBot?start=`+careLinkCode+`"}]`,
		string(after),
	)
}

// BOTMENU-SC-025: A bot action whose identifier breaks the pattern refuses the plugin,
// and the registry holds no bot action of it.
func TestABotActionWithAWrongIdentifierRefusesThePlugin(t *testing.T) {
	t.Parallel()

	set := newRegistrars()

	err := set.load(&probe{
		id:          toolPluginID,
		permissions: notePermissions(),
		actions: []pluginapi.TelegramAction{
			noteAction{id: "list", permission: notesRead},
			noteAction{id: "Start-Now", permission: notesRead},
		},
	})

	require.ErrorIs(t, err, errs.ErrTelegramActionInvalid)
	assert.Empty(t, set.actions.OfPlugin(toolPluginID))
}

// BOTMENU-SC-026: An empty label and a label of 33 characters refuse the plugin. A
// label of 32 characters passes.
func TestTheLabelOfABotActionHoldsOneTo32Characters(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		label string
		valid bool
	}{
		{name: "empty", label: "", valid: false},
		{name: "33 characters", label: strings.Repeat("a", 33), valid: false},
		{name: "32 characters", label: strings.Repeat("ა", 32), valid: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			set := newRegistrars()
			err := set.load(&probe{
				id:          toolPluginID,
				permissions: notePermissions(),
				actions:     []pluginapi.TelegramAction{labelled{label: tc.label}},
			})

			if tc.valid {
				require.NoError(t, err)
				assert.Len(t, set.actions.OfPlugin(toolPluginID), 1)

				return
			}

			require.ErrorIs(t, err, errs.ErrTelegramActionInvalid)
			assert.Empty(t, set.actions.OfPlugin(toolPluginID))
		})
	}
}

// BOTMENU-SC-027: Two plugins whose bot actions give one link code refuse the plugin
// that loads second, and the code keeps the bot action of the first. BOTMENU-INV-001.
func TestOneLinkCodeNamesOneBotAction(t *testing.T) {
	t.Parallel()

	set := newRegistrars()
	permissions := []pluginapi.Permission{{Name: notesRead, Lowest: pluginapi.RoleViewer}}

	require.NoError(t, set.load(&probe{
		id:          "dev.maroid.a-b",
		permissions: permissions,
		actions:     []pluginapi.TelegramAction{noteAction{id: "c", permission: notesRead}},
	}))

	err := set.load(&probe{
		id:          "dev.maroid.a",
		permissions: permissions,
		actions:     []pluginapi.TelegramAction{noteAction{id: "b_c", permission: notesRead}},
	})

	require.ErrorIs(t, err, errs.ErrTelegramActionAlreadyRegistered)

	held, found := set.actions.ByCode("dev_maroid_a_b_c")
	require.True(t, found)
	assert.Equal(t, "dev.maroid.a-b", held.PluginID.String())
	assert.Empty(t, set.actions.OfPlugin("dev.maroid.a"))
}

// labelled is a bot action with the label that the test gives it, empty included.
type labelled struct {
	noteAction

	label string
}

func (l labelled) Meta() pluginapi.TelegramActionMeta {
	return pluginapi.TelegramActionMeta{ID: noteID, Label: l.label, Permission: notesRead}
}
