package registrar

import (
	"fmt"
	"regexp"
	"unicode/utf8"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const (
	// labelMax keeps a label on one button of a phone.
	labelMax = 32
	// linkCodeMax leaves 4 bytes of the 64 bytes of the data of a button for the
	// prefix of the bot menu, and stays under the 64 characters of a start parameter.
	linkCodeMax = 60
	// pluginIDMax holds the identifier of a plugin in the data of a button of the bot
	// menu, beside the same prefix.
	pluginIDMax = 60
)

var actionIDPattern = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

// TelegramActionRegistrar registers the bot actions of a plugin.
type TelegramActionRegistrar struct {
	registry     *registry.TelegramActionRegistry
	capabilities *registry.CapabilityRegistry
	permissions  *registry.PermissionRegistry
	links        *registry.BotLinks
}

var _ Registrar = (*TelegramActionRegistrar)(nil)

// NewTelegramActionRegistrar creates a new TelegramActionRegistrar.
func NewTelegramActionRegistrar(
	reg *registry.TelegramActionRegistry,
	capabilities *registry.CapabilityRegistry,
	permissions *registry.PermissionRegistry,
	links *registry.BotLinks,
) *TelegramActionRegistrar {
	return &TelegramActionRegistrar{
		registry:     reg,
		capabilities: capabilities,
		permissions:  permissions,
		links:        links,
	}
}

// Name returns the name of the registrar.
func (r *TelegramActionRegistrar) Name() string {
	return "telegram_action"
}

// Supports indicates whether the plugin offers bot actions.
func (r *TelegramActionRegistrar) Supports(plugin registry.LoadedPlugin) bool {
	_, ok := plugin.Instance.(pluginapi.TelegramActionPlugin)

	return ok
}

// Register checks every bot action of the plugin, then registers all of them or none.
func (r *TelegramActionRegistrar) Register(plugin registry.LoadedPlugin) error {
	id := plugin.Meta.ID

	actionPlugin, ok := plugin.Instance.(pluginapi.TelegramActionPlugin)
	if !ok {
		return fmt.Errorf(
			"plugin %s does not offer bot actions: %w",
			id,
			errs.ErrPluginCapabilityNotSupported,
		)
	}

	declared, err := actionPlugin.TelegramActions()
	if err != nil {
		return fmt.Errorf("retrieving the bot actions of plugin %s: %w", id, err)
	}

	if utf8.RuneCountInString(id.String()) > pluginIDMax {
		return fmt.Errorf(
			"%w: plugin %s: the identifier holds over %d characters",
			errs.ErrTelegramActionInvalid, id, pluginIDMax,
		)
	}

	actions := make([]registry.TelegramAction, 0, len(declared))
	items := make([]registry.TelegramActionItem, 0, len(declared))

	for _, action := range declared {
		entry, checkErr := r.check(plugin.Meta, action)
		if checkErr != nil {
			return checkErr
		}

		actions = append(actions, entry)
		items = append(items, registry.TelegramActionItem{
			ID:         action.Meta().ID,
			Label:      action.Meta().Label,
			Permission: entry.Permission,
			Code:       entry.Code,
		})
	}

	if err = r.registry.Register(actions...); err != nil {
		return fmt.Errorf("registering the bot actions of plugin %s: %w", id, err)
	}

	r.capabilities.Record(id, registry.CapTelegramActions, registry.TelegramActionItems{
		Items: items,
		Links: r.links,
	})

	return nil
}

func (r *TelegramActionRegistrar) check(
	meta pluginapi.Metadata,
	action pluginapi.TelegramAction,
) (registry.TelegramAction, error) {
	local := action.Meta()

	if !actionIDPattern.MatchString(local.ID) {
		return registry.TelegramAction{}, fmt.Errorf(
			"%w: plugin %s, bot action %q: the identifier must match %s",
			errs.ErrTelegramActionInvalid, meta.ID, local.ID, actionIDPattern,
		)
	}

	if length := utf8.RuneCountInString(local.Label); length == 0 || length > labelMax {
		return registry.TelegramAction{}, fmt.Errorf(
			"%w: plugin %s, bot action %s: the label holds %d characters, not 1 to %d",
			errs.ErrTelegramActionInvalid, meta.ID, local.ID, length, labelMax,
		)
	}

	code := registry.LinkCode(meta.ID, local.ID)
	if len(code) > linkCodeMax {
		return registry.TelegramAction{}, fmt.Errorf(
			"%w: plugin %s, bot action %s: the link code holds over %d characters",
			errs.ErrTelegramActionInvalid, meta.ID, local.ID, linkCodeMax,
		)
	}

	permission, err := permissionOf(r.permissions, meta.ID, local.ID, local.Permission)
	if err != nil {
		return registry.TelegramAction{}, err
	}

	return registry.TelegramAction{
		PluginID:   meta.ID,
		PluginName: meta.Name,
		Code:       code,
		Permission: permission,
		Action:     action,
	}, nil
}
