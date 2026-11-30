package botmenu

import "strings"

// DataPrefix starts the data of every button of the bot menu.
const DataPrefix = "m:"

const (
	dataHome          = DataPrefix + "h"
	dataPluginPrefix  = DataPrefix + "p:"
	dataActionPrefix  = DataPrefix + "a:"
	dataWorkspaces    = DataPrefix + "w"
	dataWorkspaceFrom = DataPrefix + "w:"
)

type pressKind int

const (
	pressUnknown pressKind = iota
	pressHome
	pressPlugin
	pressAction
	pressWorkspaces
	pressWorkspace
)

// parseData reads the data of a button. A client can forge it, so an empty argument
// answers pressUnknown.
func parseData(data string) (pressKind, string) {
	switch data {
	case dataHome:
		return pressHome, ""
	case dataWorkspaces:
		return pressWorkspaces, ""
	}

	for prefix, kind := range map[string]pressKind{
		dataPluginPrefix:  pressPlugin,
		dataActionPrefix:  pressAction,
		dataWorkspaceFrom: pressWorkspace,
	} {
		if argument, found := strings.CutPrefix(data, prefix); found && argument != "" {
			return kind, argument
		}
	}

	return pressUnknown, ""
}
