package pluginapi

import (
	"context"
	"errors"
)

// ErrPageAddressAbsent reports that the host cannot build the address of a page or a
// route: the configuration names no deck, or the unit of work carries no acting
// workspace.
var ErrPageAddressAbsent = errors.New("page: no address")

// PluginPages builds the address of a page or a route of one plugin, in the acting
// workspace.
type PluginPages interface {
	// PageURL answers the deck address of the page route path of the plugin.
	PageURL(ctx context.Context, path string) (string, error)
	// RouteURL answers the public hub address of the route pattern of the plugin, for
	// an external service that calls the route back.
	RouteURL(ctx context.Context, pattern string) (string, error)
}
