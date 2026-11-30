package registrar_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/plugin/registrar"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const (
	dataPath  = "/data"
	dataLabel = "Data"

	recordsLabel = "Records"
)

// pages is a plugin whose manifest lists the navigation entries that the test
// gives it.
type pages struct {
	id     string
	routes []pluginapi.UIRoute
}

var _ pluginapi.UIPlugin = (*pages)(nil)

func (p *pages) Meta() pluginapi.Metadata {
	return pluginapi.Metadata{
		ID:         pluginapi.ParsePluginID(p.id),
		Version:    pluginVersion,
		APIVersion: pluginapi.APIVersion,
	}
}

func (p *pages) UIManifest() (*pluginapi.UIManifest, error) {
	return &pluginapi.UIManifest{Routes: p.routes}, nil
}

// PLROUTE-SC-007: A navigation entry with a parameter segment stops the load of
// the plugin, and an entry with fixed segments alone registers.
func TestANavigationEntryWithAParameterFailsTheLoad(t *testing.T) {
	t.Parallel()

	manifests := registry.NewUIRegistry()
	uiRegistrar := registrar.NewUIRegistrar(manifests, registry.NewCapabilityRegistry())

	refused := &pages{id: toolPluginID, routes: []pluginapi.UIRoute{
		{Path: "/plants", Label: "Plants"},
		{Path: "/plants/:id", Label: "Plant"},
	}}

	err := uiRegistrar.Register(loaded(refused))
	require.ErrorIs(t, err, errs.ErrInvalidUIRoute)
	require.ErrorContains(t, err, "/plants/:id")

	_, held := manifests.Get(toolPluginID)
	assert.False(t, held, "a refused plugin leaves no manifest")

	accepted := &pages{id: "dev.maroid.other", routes: []pluginapi.UIRoute{
		{Path: "/plants", Label: "Plants"},
	}}

	require.NoError(t, uiRegistrar.Register(loaded(accepted)))

	_, held = manifests.Get("dev.maroid.other")
	assert.True(t, held)
}

// PLGINFO-SC-012: A navigation entry at the root of the plugin stops the load,
// and an entry below the root registers.
func TestANavigationEntryAtTheRootFailsTheLoad(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"/", ""} {
		t.Run("path "+path, func(t *testing.T) {
			t.Parallel()

			manifests := registry.NewUIRegistry()
			uiRegistrar := registrar.NewUIRegistrar(manifests, registry.NewCapabilityRegistry())

			refused := &pages{id: toolPluginID, routes: []pluginapi.UIRoute{
				{Path: path, Label: "Overview"},
			}}

			err := uiRegistrar.Register(loaded(refused))
			require.ErrorIs(t, err, errs.ErrRootUIRoute)

			_, held := manifests.Get(toolPluginID)
			assert.False(t, held, "a refused plugin leaves no manifest")
		})
	}

	manifests := registry.NewUIRegistry()
	uiRegistrar := registrar.NewUIRegistrar(manifests, registry.NewCapabilityRegistry())

	accepted := &pages{id: "dev.maroid.other", routes: []pluginapi.UIRoute{
		{Path: "/overview", Label: "Overview"},
	}}

	require.NoError(t, uiRegistrar.Register(loaded(accepted)))

	_, held := manifests.Get("dev.maroid.other")
	assert.True(t, held)
}

// refusedBy registers the plugin, and requires the error to wrap the target, to
// name the item, and to leave no manifest in the registry.
func refusedBy(t *testing.T, routes []pluginapi.UIRoute, target error, item string) {
	t.Helper()

	manifests := registry.NewUIRegistry()
	uiRegistrar := registrar.NewUIRegistrar(manifests, registry.NewCapabilityRegistry())

	err := uiRegistrar.Register(loaded(&pages{id: toolPluginID, routes: routes}))
	require.ErrorIs(t, err, target)
	require.ErrorContains(t, err, item)

	_, held := manifests.Get(toolPluginID)
	assert.False(t, held, "a refused plugin leaves no manifest")
}

// NAVGRP-SC-003: A group of one entry and an entry register, in the order of the
// declaration.
func TestANavigationGroupRegisters(t *testing.T) {
	t.Parallel()

	manifests := registry.NewUIRegistry()
	uiRegistrar := registrar.NewUIRegistrar(manifests, registry.NewCapabilityRegistry())

	routes := []pluginapi.UIRoute{
		{Label: recordsLabel, Children: []pluginapi.UIRoute{{Path: dataPath, Label: dataLabel}}},
		{Path: "/map", Label: "Map"},
	}

	require.NoError(t, uiRegistrar.Register(loaded(&pages{id: toolPluginID, routes: routes})))

	entry, held := manifests.Get(toolPluginID)
	require.True(t, held)
	assert.Equal(t, routes, entry.Manifest.Routes)
}

// NAVGRP-SC-004: A group with no entry stops the load of the plugin.
func TestAnEmptyNavigationGroupFailsTheLoad(t *testing.T) {
	t.Parallel()

	refusedBy(t, []pluginapi.UIRoute{
		{Label: recordsLabel, Children: []pluginapi.UIRoute{}},
	}, errs.ErrEmptyUIGroup, recordsLabel)
}

// NAVGRP-SC-005: A group inside a group stops the load of the plugin.
func TestANestedNavigationGroupFailsTheLoad(t *testing.T) {
	t.Parallel()

	refusedBy(t, []pluginapi.UIRoute{
		{Label: recordsLabel, Children: []pluginapi.UIRoute{
			{Label: "Old", Children: []pluginapi.UIRoute{{Path: "/archive", Label: "Archive"}}},
		}},
	}, errs.ErrNestedUIGroup, recordsLabel)
}

// NAVGRP-SC-006: A group with a path stops the load of the plugin.
func TestANavigationGroupWithAPathFailsTheLoad(t *testing.T) {
	t.Parallel()

	refusedBy(t, []pluginapi.UIRoute{
		{Path: "/records", Label: recordsLabel, Children: []pluginapi.UIRoute{
			{Path: dataPath, Label: dataLabel},
		}},
	}, errs.ErrUIGroupWithPath, recordsLabel)
}

// NAVGRP-SC-007: Two entries with one path stop the load, in two groups or in a
// group and outside one, and distinct paths register.
func TestTwoNavigationEntriesWithOnePathFailTheLoad(t *testing.T) {
	t.Parallel()

	t.Run("two groups", func(t *testing.T) {
		t.Parallel()

		refusedBy(t, []pluginapi.UIRoute{
			{
				Label:    recordsLabel,
				Children: []pluginapi.UIRoute{{Path: dataPath, Label: dataLabel}},
			},
			{Label: "Setup", Children: []pluginapi.UIRoute{{Path: dataPath, Label: dataLabel}}},
		}, errs.ErrDuplicateUIRoute, dataPath)
	})

	t.Run("a group and the top", func(t *testing.T) {
		t.Parallel()

		refusedBy(t, []pluginapi.UIRoute{
			{
				Label:    recordsLabel,
				Children: []pluginapi.UIRoute{{Path: dataPath, Label: dataLabel}},
			},
			{Path: "data/", Label: dataLabel},
		}, errs.ErrDuplicateUIRoute, "data/")
	})

	manifests := registry.NewUIRegistry()
	uiRegistrar := registrar.NewUIRegistrar(manifests, registry.NewCapabilityRegistry())

	accepted := &pages{id: toolPluginID, routes: []pluginapi.UIRoute{
		{Label: recordsLabel, Children: []pluginapi.UIRoute{{Path: dataPath, Label: dataLabel}}},
		{Path: "/map", Label: "Map"},
	}}

	require.NoError(t, uiRegistrar.Register(loaded(accepted)))
}
