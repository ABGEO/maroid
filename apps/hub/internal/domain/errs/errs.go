// Package errs defines common error variables used across the application.
package errs

import (
	"errors"
	"fmt"
)

var (
	// ErrPluginAlreadyRegistered indicates that a plugin with the same ID
	// has already been loaded and registered.
	ErrPluginAlreadyRegistered = errors.New("plugin: already registered")
	// ErrPluginCapabilityNotSupported indicates that a plugin capability is not supported.
	ErrPluginCapabilityNotSupported = errors.New("plugin: capability not supported")
	// ErrPluginHostConfigAbsent indicates a plugin host built with no configuration.
	ErrPluginHostConfigAbsent = errors.New("plugin host: no configuration")
	// ErrInvalidPluginID indicates that a plugin configuration is missing its required ID, or it is not valid.
	ErrInvalidPluginID = errors.New("plugin: ID is missing or invalid")
	// ErrInvalidPluginMetadata indicates that the name or the description of a plugin
	// breaks a limit.
	ErrInvalidPluginMetadata = errors.New("plugin: invalid metadata")
	// ErrUnexpectedPluginSymbolType indicates that a plugin symbol has an unexpected type
	// (e.g., constructor symbol does not match the expected type).
	ErrUnexpectedPluginSymbolType = errors.New("plugin: symbol has unexpected type")
	// ErrIncompatiblePluginAPIVersion indicates that a plugin was built for a different
	// API version than the one expected by the host.
	ErrIncompatiblePluginAPIVersion = errors.New("plugin: incompatible API version")
	// ErrUnknownMigrationTarget is returned when a migration target is not recognized.
	ErrUnknownMigrationTarget = errors.New("unknown migration target")
	// ErrCommandAlreadyRegistered indicates that a command has already been registered.
	ErrCommandAlreadyRegistered = errors.New("command: already registered")
	// ErrMigrationSourceAlreadyRegistered indicates that a migration source has already been registered.
	ErrMigrationSourceAlreadyRegistered = errors.New("migration: source already registered")
	// ErrTelegramActionAlreadyRegistered reports a link code that another bot action
	// already uses.
	ErrTelegramActionAlreadyRegistered = errors.New("bot action: link code already registered")
	// ErrTelegramActionInvalid reports a bot action whose identifier, label, or link
	// code breaks a limit.
	ErrTelegramActionInvalid = errors.New("bot action: invalid")
	// ErrCronAlreadyRegistered indicates that a cron job has already been registered.
	ErrCronAlreadyRegistered = errors.New("cron: already registered")
	// ErrTelegramConversationNotFound indicates that a telegram conversation was not found.
	ErrTelegramConversationNotFound = errors.New("telegram conversation: not found")
	// ErrTelegramConversationStepNotFound indicates that a step within a telegram conversation was not found.
	ErrTelegramConversationStepNotFound = errors.New("telegram conversation: step not found")
	// ErrMQTTSubscriberAlreadyRegistered indicates that an MQTT subscriber has already been registered for a topic.
	ErrMQTTSubscriberAlreadyRegistered = errors.New("mqtt subscriber: already registered for topic")
	// ErrInvalidMQTTTopic indicates that an MQTT subscriber topic is invalid.
	ErrInvalidMQTTTopic = errors.New("mqtt subscriber: invalid topic")
	// ErrInvalidUIRoute indicates a navigation entry of a UI manifest that holds a
	// parameter segment, which no entry of the navigation can open.
	ErrInvalidUIRoute = errors.New("ui manifest: navigation entry with a parameter segment")
	// ErrRootUIRoute indicates a navigation entry of a UI manifest at the root of the
	// plugin, where the deck serves the plugin detail page.
	ErrRootUIRoute = errors.New("ui manifest: navigation entry at the root of the plugin")
	// ErrUIGroupWithPath indicates a navigation group with a path. A group folds its
	// entries and opens no page.
	ErrUIGroupWithPath = errors.New("ui manifest: navigation group with a path")
	// ErrEmptyUIGroup indicates a navigation group that holds no navigation entry.
	ErrEmptyUIGroup = errors.New("ui manifest: navigation group with no entry")
	// ErrNestedUIGroup indicates a navigation group that holds a navigation group.
	ErrNestedUIGroup = errors.New("ui manifest: navigation group inside a navigation group")
	// ErrDuplicateUIRoute indicates two navigation entries of one plugin with one
	// path, which makes the active entry depend on the order of the declaration.
	ErrDuplicateUIRoute = errors.New("ui manifest: two navigation entries with one path")
	// ErrMQTTBrokerNotConfigured indicates that MQTT subscribers are registered but no broker is configured.
	ErrMQTTBrokerNotConfigured = errors.New("mqtt: broker not configured")
	// ErrUnknownWorkerType indicates that a requested worker type is not registered.
	ErrUnknownWorkerType = errors.New("worker: unknown type")
	// ErrUnknownStatus indicates that a user record carries a status the hub does not allow.
	ErrUnknownStatus = errors.New("user: unknown status")
	// ErrUserNotFound indicates that no active user record holds the given identity.
	ErrUserNotFound = errors.New("user: not found")
	// ErrTimeZoneUnknown indicates a name that the IANA time zone database does not hold.
	ErrTimeZoneUnknown = errors.New("user: unknown time zone")
	// ErrUnknownIntent indicates that an authorization flow carries an intent that
	// Maroid does not recognize.
	ErrUnknownIntent = errors.New("auth flow: unknown intent")
	// ErrIdentityTaken indicates that the external account already holds an identity
	// that names another user record.
	ErrIdentityTaken = errors.New("identity: the external account belongs to another user")
	// ErrIdentityNotFound indicates that no identity of the user record names the
	// given provider.
	ErrIdentityNotFound = errors.New("identity: not found")
	// ErrLastIdentity indicates that the identity is the last one of its user
	// record, so the detach refuses it.
	ErrLastIdentity = errors.New("identity: the last external account cannot be detached")
	// ErrWorkspaceNotFound indicates that no workspace holds the given identifier.
	ErrWorkspaceNotFound = errors.New("workspace: not found")
	// ErrMembersRemain indicates a removal of a workspace that other members still
	// share. MembersRemainError carries their count.
	ErrMembersRemain = errors.New("workspace: other members remain")
	// ErrMemberNotFound indicates that the user record is no member of the workspace.
	ErrMemberNotFound = errors.New("workspace member: not found")
	// ErrAPIKeyNotFound indicates an API key that the acting user does not hold, or a
	// value that names no active key. It answers an unknown, a revoked, and an expired
	// key in one way.
	ErrAPIKeyNotFound = errors.New("api key: not found")
	// ErrAllowedPluginNotFound indicates a plugin that the allowlist does not hold.
	ErrAllowedPluginNotFound = errors.New("allowed plugin: not found")
	// ErrEnablementNotFound indicates a plugin that the workspace does not enable.
	ErrEnablementNotFound = errors.New("enablement: not found")
	// ErrPluginNotAllowed indicates a plugin that the allowlist of the acting user does
	// not hold.
	ErrPluginNotAllowed = errors.New("plugin: not on the allowlist")
	// ErrPluginNotLoaded indicates a plugin identifier that the hub did not load.
	ErrPluginNotLoaded = errors.New("plugin: not loaded")
	// ErrAdministratorLast indicates a change that would leave the instance with no
	// active administrator.
	ErrAdministratorLast = errors.New("user: the last administrator")
	// ErrAdministratorAllowlist indicates a change to the allowlist of an administrator,
	// who turns on every plugin.
	ErrAdministratorAllowlist = errors.New("user: an administrator holds no allowlist")
	// ErrManagerLast indicates a change that would leave a workspace with no manager.
	ErrManagerLast = errors.New("workspace member: the last manager")
	// ErrMemberExists indicates that the user record is already a member of the
	// workspace.
	ErrMemberExists = errors.New("workspace member: already a member")
	// ErrInvitationNotValid indicates that the invitation is absent, consumed, or
	// expired. The three cases answer the same way.
	ErrInvitationNotValid = errors.New("invitation: not valid")
	// ErrAuthFlowNotFound indicates that no unconsumed authorization flow holds the
	// given state.
	ErrAuthFlowNotFound = errors.New("auth flow: not found")
	// ErrAuthFlowBindingMismatch indicates that the browser that finished the
	// authorization flow is not the browser that started it. A forged callback
	// reaches this, and so does a browser that lost the cookie.
	ErrAuthFlowBindingMismatch = errors.New("auth flow: the browser does not hold the binding")
	// ErrAuthFlowExpired indicates that the authorization flow outlived
	// auth.flow_ttl. The caller still holds the row, so it can report the failure
	// at the target that the row names.
	ErrAuthFlowExpired = errors.New("auth flow: expired")
	// ErrInvalidSettingsModel indicates that a plugin declared a settings model that
	// the hub cannot reflect into a schema.
	ErrInvalidSettingsModel = errors.New("settings model: invalid")
	// ErrSettingsSchemaAlreadyRegistered indicates that a settings schema has already
	// been registered for a plugin.
	ErrSettingsSchemaAlreadyRegistered = errors.New("settings schema: already registered")
	// ErrSettingsSchemaNotFound indicates that no loaded plugin holds a settings
	// schema under the given identifier.
	ErrSettingsSchemaNotFound = errors.New("settings schema: not found")
	// ErrSecretKeyMissing indicates a task to destroy a key that names no key.
	ErrSecretKeyMissing = errors.New("secret key: the task names no key")
	// ErrSecretKeyOwnerInvalid indicates a task to create a key that names no known
	// kind of owner, or an identifier that is no UUID.
	ErrSecretKeyOwnerInvalid = errors.New("secret key: the task names no valid owner")
	// ErrProtectionUnavailable indicates that the service that protects a secret is
	// unreachable, or that it answered with no usable data.
	ErrProtectionUnavailable = errors.New("protection: unavailable")
	// ErrUnsupportedFieldsSource indicates that the driver returned a type that the
	// settings fields cannot decode.
	ErrUnsupportedFieldsSource = errors.New("plugin settings: unsupported fields source")
	// ErrPermissionAlreadyRegistered indicates a permission name that the registry
	// already holds.
	ErrPermissionAlreadyRegistered = errors.New("permission: already registered")
	// ErrNotificationKindAlreadyRegistered indicates a notification provider kind that
	// the registry already holds.
	ErrNotificationKindAlreadyRegistered = errors.New("notification kind: already registered")
	// ErrNilNotificationKind indicates a registration of no notification provider kind.
	ErrNilNotificationKind = errors.New("notification kind: nil")
	// ErrInvalidNotificationKind indicates a kind whose models cannot serve a
	// notification provider or a destination.
	ErrInvalidNotificationKind = errors.New("notification kind: invalid")
	// ErrNotificationProviderNotFound indicates a notification provider that the acting
	// workspace does not hold.
	ErrNotificationProviderNotFound = errors.New("notification provider: not found")
	// ErrNotificationRouteNotFound indicates a notification route that the acting
	// workspace does not hold.
	ErrNotificationRouteNotFound = errors.New("notification route: not found")
	// ErrNotificationRouteExists indicates a route that repeats the topic, the provider,
	// and the destination of another route.
	ErrNotificationRouteExists = errors.New("notification route: already exists")
	// ErrDeliveryRefused indicates that an external messaging service refused a call.
	ErrDeliveryRefused = errors.New("delivery: refused")
	// ErrMessagingUnreachable indicates that an external messaging service did not answer.
	ErrMessagingUnreachable = errors.New("delivery: the messaging service is unreachable")
	// ErrNotificationTopicAlreadyRegistered indicates a notification topic that the
	// registry already holds for the plugin.
	ErrNotificationTopicAlreadyRegistered = errors.New("notification topic: already registered")
	// ErrInvalidNotificationTopic indicates a notification topic whose identifier, name,
	// or description breaks a limit.
	ErrInvalidNotificationTopic = errors.New("notification topic: invalid")
	// ErrInvalidPermission indicates a permission with no name or with no known lowest role.
	ErrInvalidPermission = errors.New("permission: invalid")
	// ErrPermissionMissing indicates an entry of a plugin that names no permission.
	ErrPermissionMissing = errors.New("permission: missing")
	// ErrPermissionUndeclared indicates an entry that names a permission that its
	// plugin does not declare.
	ErrPermissionUndeclared = errors.New("permission: undeclared")
	// ErrUnknownSettingScope indicates a scope of a settings field that the hub holds
	// no table for.
	ErrUnknownSettingScope = errors.New("plugin settings: unknown scope")
	// ErrUnknownSecretScope indicates a scope of a plugin secret that the hub holds no
	// table for.
	ErrUnknownSecretScope = errors.New("plugin secret: unknown scope")
	// ErrMCPToolAlreadyRegistered indicates that a Model Context Protocol tool has
	// already been registered under the same name.
	ErrMCPToolAlreadyRegistered = errors.New("mcp tool: already registered")
	// ErrInvalidMCPToolModel indicates that a plugin declared an input or an output
	// model that the hub cannot reflect into a JSON schema.
	ErrInvalidMCPToolModel = errors.New("mcp tool model: invalid")
	// ErrFileStoreUnavailable indicates a file store that did not answer before an upload.
	ErrFileStoreUnavailable = errors.New("file store: unavailable")
	// ErrUnknownFileScope indicates a scope of a file that the hub holds no table for.
	ErrUnknownFileScope = errors.New("file: unknown scope")
	// ErrFileKindAlreadyRegistered indicates a file kind key that the registry already
	// holds for the plugin.
	ErrFileKindAlreadyRegistered = errors.New("file kind: already registered")
	// ErrInvalidFileKind indicates a file kind whose key, scope, media types, size limit,
	// or image flag breaks a rule.
	ErrInvalidFileKind = errors.New("file kind: invalid")
	// ErrWidgetAlreadyRegistered indicates a widget key that the registry already holds
	// for the plugin.
	ErrWidgetAlreadyRegistered = errors.New("widget: already registered")
	// ErrInvalidWidget indicates a widget whose key, title, kind, or size breaks a rule.
	ErrInvalidWidget = errors.New("widget: invalid")
	// ErrWidgetTimeout indicates a plugin that did not answer a widget before the deadline.
	ErrWidgetTimeout = errors.New("widget: the plugin did not answer in time")
	// ErrInvalidWidgetAnswer indicates an answer of a widget that breaks the shape of its
	// state or of its kind, or that carries a link outside its plugin.
	ErrInvalidWidgetAnswer = errors.New("widget answer: invalid")
	// ErrWidgetPanicked indicates a Load of a widget that panicked.
	ErrWidgetPanicked = errors.New("widget: the plugin panicked")
	// ErrIDPUnavailable indicates that the API of the identity provider refused the
	// connection or did not answer before the deadline.
	ErrIDPUnavailable = errors.New("idp: unavailable")
	// ErrDexNoAuthority indicates that the authority file of the Dex API holds no
	// PEM certificate.
	ErrDexNoAuthority = errors.New("dex: the authority file holds no certificate")
	// ErrProviderExists indicates that the identity provider holds a connector with
	// the same identifier.
	ErrProviderExists = errors.New("provider: already exists")
	// ErrProviderNotFound indicates that the identity provider holds no connector
	// with the identifier.
	ErrProviderNotFound = errors.New("provider: not found")
	// ErrProviderStatic indicates a change or a removal of a provider that the
	// configuration file of the identity provider holds.
	ErrProviderStatic = errors.New("provider: static")
	// ErrLocalAccountExists indicates that another local account holds the email address.
	ErrLocalAccountExists = errors.New("local account: already exists")
	// ErrLocalAccountNotFound indicates that the identity provider holds no password
	// for the email address.
	ErrLocalAccountNotFound = errors.New("local account: not found")
	// ErrLocalProviderAbsent indicates a local account while the identity provider
	// holds no local provider.
	ErrLocalProviderAbsent = errors.New("local account: no local provider")
	// ErrLocalAccountEmail indicates an email address for a record that already holds a
	// local account, whose address stays.
	ErrLocalAccountEmail = errors.New("local account: the record holds one, so --email is refused")
	// ErrLocalAccountEmailMissing indicates a new local account with no email address.
	ErrLocalAccountEmailMissing = errors.New(
		"local account: the record holds none, so --email is required",
	)
	// ErrPasswordMismatch indicates two entries of a password at a prompt that differ.
	ErrPasswordMismatch = errors.New("password: the two entries differ")
	// ErrPasswordMissing indicates a standard input that holds no password.
	ErrPasswordMissing = errors.New("password: the standard input holds none")
)

// MembersRemainError reports a removal of a workspace that other members block, with
// the count of the members other than the acting user. It matches ErrMembersRemain
// under errors.Is.
type MembersRemainError struct {
	Others int
}

func (e *MembersRemainError) Error() string {
	return fmt.Sprintf("%s: %d", ErrMembersRemain, e.Others)
}

// Is reports whether the target is ErrMembersRemain.
func (e *MembersRemainError) Is(target error) bool {
	return target == ErrMembersRemain
}
