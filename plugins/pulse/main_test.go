package main

import (
	"log/slog"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/handler"
	"github.com/abgeo/maroid/plugins/pulse/permission"
)

// PULSE-SC-111: GET /events names events.read, which pulse declares for a viewer beside
// checkins.use.
func TestTheEventsNeedAPermissionOfTheirOwn(t *testing.T) {
	t.Parallel()

	permissions, err := (&PulsePlugin{}).Permissions()
	require.NoError(t, err)

	lowest := map[string]pluginapi.Role{}
	for _, declared := range permissions {
		lowest[declared.Name] = declared.Lowest
	}

	assert.Equal(t, map[string]pluginapi.Role{
		permission.CheckinsUse: pluginapi.RoleViewer,
		permission.EventsRead:  pluginapi.RoleViewer,
	}, lowest)
	assert.Equal(t, "events.read", permission.EventsRead)

	routes := handler.NewEventHandler(slog.New(slog.DiscardHandler), nil).Routes()
	index := slices.IndexFunc(routes, func(route pluginapi.Route) bool {
		return route.Pattern == "/events"
	})
	require.GreaterOrEqual(t, index, 0)
	assert.Equal(t, http.MethodGet, routes[index].Method)
	assert.Equal(t, permission.EventsRead, routes[index].Permission)
}
