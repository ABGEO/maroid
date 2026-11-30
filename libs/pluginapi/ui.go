package pluginapi

import "io/fs"

// UIPlugin is a plugin that provides a web UI.
type UIPlugin interface {
	UIManifest() (*UIManifest, error)
}

// UIManifest describes a plugin's UI capabilities. Routes lists the navigation
// entries and the navigation groups in the order of the navigation, and the remote
// declares every page route, also the ones with a parameter, in its own routes
// object.
type UIManifest struct {
	Routes []UIRoute `json:"routes"`
	Assets fs.FS     `json:"-"`
}

// UIRoute is one navigation entry of the plugin UI, or a navigation group.
//
// An entry sets Path and Label. Its path holds no parameter segment, because the
// navigation opens the page with no value, and it is not the root, where the deck
// serves the plugin detail page.
//
// A group sets Label and Children, and no Path. Its children are entries, never
// groups. Two entries of one plugin, in a group or not, never share a path.
//
// The hub refuses a plugin whose route breaks one of these rules.
type UIRoute struct {
	Path     string    `json:"path,omitempty"`
	Label    string    `json:"label"`
	Children []UIRoute `json:"children,omitempty"`
}

// IsGroup reports whether the route is a navigation group. A non-nil empty
// Children makes an empty group, which the hub refuses, so that the error names
// the group and not an entry at the root.
func (r UIRoute) IsGroup() bool {
	return r.Children != nil
}
