package pluginapi_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
)

// NAVGRP-SC-001: A group encodes its label and its children with no path, the
// routes keep the order of the declaration, and only the group is a group.
func TestANavigationGroupEncodesItsChildren(t *testing.T) {
	t.Parallel()

	records := pluginapi.UIRoute{Label: "Records", Children: []pluginapi.UIRoute{
		{Path: "/data", Label: "Data"},
		{Path: "/history", Label: "History"},
	}}
	mapEntry := pluginapi.UIRoute{Path: "/map", Label: "Map"}

	manifest := pluginapi.UIManifest{Routes: []pluginapi.UIRoute{records, mapEntry}}

	encoded, err := json.Marshal(manifest)

	require.NoError(t, err)
	require.JSONEq(t, `{"routes":[`+
		`{"label":"Records","children":[{"path":"/data","label":"Data"},{"path":"/history","label":"History"}]},`+
		`{"path":"/map","label":"Map"}]}`, string(encoded))
	assert.True(t, records.IsGroup())
	assert.False(t, mapEntry.IsGroup())
	assert.False(t, records.Children[0].IsGroup())
}

// NAVGRP-SC-002: An entry outside a group encodes as it did before groups existed.
func TestANavigationEntryEncodesAsBefore(t *testing.T) {
	t.Parallel()

	encoded, err := json.Marshal(pluginapi.UIRoute{Path: "/map", Label: "Map"})

	require.NoError(t, err)
	require.JSONEq(t, `{"path":"/map","label":"Map"}`, string(encoded))
}
