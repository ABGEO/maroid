package registrar

import (
	"fmt"
	"slices"
	"strings"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	pluginui "github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/libs/pluginapi"
)

// UIRegistrar is responsible for registering plugin UI manifests and assets.
type UIRegistrar struct {
	registry     *pluginui.UIRegistry
	capabilities *pluginui.CapabilityRegistry
}

var _ Registrar = (*UIRegistrar)(nil)

// NewUIRegistrar creates a new UIRegistrar.
func NewUIRegistrar(
	reg *pluginui.UIRegistry,
	capabilities *pluginui.CapabilityRegistry,
) *UIRegistrar {
	return &UIRegistrar{
		registry:     reg,
		capabilities: capabilities,
	}
}

// Name returns the name of the registrar.
func (r *UIRegistrar) Name() string {
	return "ui"
}

// Supports indicates whether the registrar can handle the given plugin.
func (r *UIRegistrar) Supports(plugin pluginui.LoadedPlugin) bool {
	_, ok := plugin.Instance.(pluginapi.UIPlugin)

	return ok
}

// Register handles the registration of a plugin UI manifest and assets.
func (r *UIRegistrar) Register(plugin pluginui.LoadedPlugin) error {
	id := plugin.Meta.ID

	uiPlugin, ok := plugin.Instance.(pluginapi.UIPlugin)
	if !ok {
		return fmt.Errorf(
			"plugin %s does not support UI capability: %w",
			id,
			errs.ErrPluginCapabilityNotSupported,
		)
	}

	manifest, err := uiPlugin.UIManifest()
	if err != nil {
		return fmt.Errorf("retrieving UI manifest for plugin %s: %w", id, err)
	}

	if manifest != nil {
		if err := checkNavigation(id.String(), manifest.Routes); err != nil {
			return err
		}
	}

	r.registry.Register(id, manifest)
	r.capabilities.Record(id, pluginui.CapUI, manifest)

	return nil
}

func checkNavigation(pluginID string, routes []pluginapi.UIRoute) error {
	seen := make(map[string]struct{})

	checkEntry := func(route pluginapi.UIRoute) error {
		err := checkNavigationEntry(route.Path)
		if err == nil {
			err = claimPath(seen, route.Path)
		}

		if err != nil {
			return fmt.Errorf("checking the route %s of plugin %s: %w", route.Path, pluginID, err)
		}

		return nil
	}

	for _, route := range routes {
		if !route.IsGroup() {
			if err := checkEntry(route); err != nil {
				return err
			}

			continue
		}

		if err := checkGroup(route); err != nil {
			return fmt.Errorf("checking the group %s of plugin %s: %w", route.Label, pluginID, err)
		}

		for _, child := range route.Children {
			if err := checkEntry(child); err != nil {
				return err
			}
		}
	}

	return nil
}

func checkGroup(group pluginapi.UIRoute) error {
	switch {
	case group.Path != "":
		return errs.ErrUIGroupWithPath
	case len(group.Children) == 0:
		return errs.ErrEmptyUIGroup
	case slices.ContainsFunc(group.Children, pluginapi.UIRoute.IsGroup):
		return errs.ErrNestedUIGroup
	default:
		return nil
	}
}

// claimPath records the path of an entry, and refuses a path that an earlier
// entry holds. The deck trims the slashes of a path when it builds an address, so
// the comparison trims them too.
func claimPath(seen map[string]struct{}, path string) error {
	key := strings.Trim(path, "/")
	if _, taken := seen[key]; taken {
		return errs.ErrDuplicateUIRoute
	}

	seen[key] = struct{}{}

	return nil
}

func checkNavigationEntry(path string) error {
	switch {
	case isRoot(path):
		return errs.ErrRootUIRoute
	case hasParameterSegment(path):
		return errs.ErrInvalidUIRoute
	default:
		return nil
	}
}

// isRoot reports whether the path names the root of the plugin, which the deck
// keeps for the plugin detail page.
func isRoot(path string) bool {
	return strings.Trim(path, "/") == ""
}

// hasParameterSegment reports whether a segment of the path takes a value, which
// the navigation cannot give.
func hasParameterSegment(path string) bool {
	for segment := range strings.SplitSeq(path, "/") {
		if strings.HasPrefix(segment, ":") {
			return true
		}
	}

	return false
}
