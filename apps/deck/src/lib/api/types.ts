export interface User {
	/** The identifier of the user record. */
	id: string;
	first_name?: string;
	last_name?: string;
	picture?: string;
	/** The connector that authenticated this session. */
	provider: string;
	/** Whether the person administers the instance. */
	is_administrator: boolean;
	/** The IANA time zone of the profile. Absent when the person chose none. */
	time_zone?: string;
}

export type UserStatus = 'active' | 'blocked';

/** A user record, as an administrator reads it. */
export interface UserRecord {
	id: string;
	first_name?: string;
	last_name?: string;
	status: UserStatus;
	is_administrator: boolean;
	time_zone?: string;
	created_at: string;
	updated_at: string;
}

/** One identity of a user record, as an administrator reads it. */
export interface UserIdentity {
	provider: string;
	/** The email address of a local account, or the handle at the provider. */
	username?: string;
	display_name?: string;
	created_at: string;
}

/** A user record that the report of a removal names. */
export interface UserRef {
	id: string;
	first_name?: string;
	last_name?: string;
}

export type ProviderPreset = 'local' | 'telegram' | 'oidc';

/** One provider of the instance. It never carries a secret. */
export interface Provider {
	id: string;
	/** The label of the button on the sign in page of Dex. */
	name: string;
	/** Absent on a static provider, which the file of Dex holds. */
	preset?: ProviderPreset;
	static: boolean;
	issuer?: string;
	client_id?: string;
	client_secret_set?: boolean;
	user_id_key?: string;
	scopes?: string[];
	options?: Record<string, unknown>;
	/** The address to register at the upstream provider. */
	redirect_uri?: string;
	/** The identities that a removal deletes. */
	identity_count: number;
	/** The administrators who hold no sign in after a removal. */
	administrators_without_sign_in: UserRef[];
}

/** The address that redeems an invitation. The hub answers it one time. */
export interface Invitation {
	address: string;
	expires_at: string;
}

/** A new user record and its first invitation. */
export interface InvitedUser {
	user: UserRecord;
	invitation: Invitation;
}

/** A plugin on an allowlist, or a plugin that a workspace enables. */
export interface PluginRef {
	plugin_id: string;
	created_at: string;
}

/**
 * A plugin that a workspace enables. `plugin` is its entry, absent when the hub did not
 * load the plugin. Every member reads it, whatever their allowlist holds.
 */
export interface EnabledPlugin {
	plugin_id: string;
	created_at: string;
	plugin?: Plugin;
}

/** A workspace of the instance, as an administrator reads it. */
export interface InstanceWorkspace {
	id: string;
	name: string;
	member_count: number;
	plugin_ids: string[];
	created_at: string;
	updated_at: string;
}

/**
 * The body that a route starting a flow answers. It names the address of the
 * identity provider that the browser visits next.
 */
export interface Handoff {
	authorization_url: string;
}

/** The body of a sign out. It names the target that the browser goes to. */
export interface SignOut {
	redirect: string;
}

/** One navigation entry of a plugin: a page that the navigation opens. */
export interface UIEntry {
	path: string;
	label: string;
}

/** A navigation group: a label with no address that folds navigation entries. */
export interface UIGroup {
	label: string;
	children: UIEntry[];
}

/** One item of the navigation of a plugin. */
export type UIRoute = UIEntry | UIGroup;

export interface UIManifest {
	routes: UIRoute[];
}

/** One route that a plugin serves, with the prefix that the hub mounts it under. */
export interface APIRoute {
	method: string;
	path: string;
	permission: string;
}

/**
 * One bot action that a plugin offers in the bot menu. `link` is the start link, and
 * is absent while the hub does not know the name of the bot.
 */
export interface TelegramAction {
	id: string;
	label: string;
	permission: string;
	code: string;
	link?: string;
}

/** One tool that a plugin exposes over the Model Context Protocol. */
export interface MCPTool {
	name: string;
	description: string;
	permission: string;
}

/** One permission that a plugin declares, with the lowest workspace role that holds it. */
export interface Permission {
	name: string;
	role: 'manager' | 'editor' | 'viewer';
}

/** One job that a plugin runs on a schedule. */
export interface CronJob {
	id: string;
	schedule: string;
}

/** One topic that a plugin subscribes to. */
export interface MQTTSubscriber {
	id: string;
	topic: string;
}

/** One conversation that a plugin drives. */
export interface TelegramConversation {
	id: string;
	entry: string;
}

/** One command that a plugin adds to the command tree. */
export interface CLICommand {
	command: string;
}

/**
 * What a plugin can do. A key is present when the hub loaded that capability,
 * and absent otherwise. A capability that holds no item carries `true`, so every
 * present capability is truthy.
 */
export interface Capabilities {
	settings?: true;
	migrations?: true;
	telegram_messages?: true;
	ui?: UIManifest;
	api?: APIRoute[];
	cli?: CLICommand[];
	cron?: CronJob[];
	mqtt?: MQTTSubscriber[];
	telegram_actions?: TelegramAction[];
	telegram_conversations?: TelegramConversation[];
	mcp_tools?: MCPTool[];
	widgets?: Widget[];
	files?: FileKind[];
	permissions?: Permission[];
	notification_topics?: string[];
}

export type WidgetKind = 'stat' | 'list';
export type WidgetSize = 'xs' | 's' | 'm' | 'l';
export type WidgetState = 'ready' | 'empty' | 'not_set_up';

/** One widget that a plugin shows on the home page. */
/** One file kind that a plugin accepts. */
export interface FileKind {
	plugin_id: string;
	key: string;
	scope: 'workspace' | 'user';
	media_types: string[];
	max_size: number;
	image: boolean;
	permission: string;
}

export interface Widget {
	plugin_id: string;
	key: string;
	title: string;
	kind: WidgetKind;
	size: WidgetSize;
	permission: string;
}

/** The data of a stat widget. A link is a path of the plugin. */
export interface StatData {
	value: string;
	unit?: string;
	caption?: string;
	link?: string;
}

/** One line of a list widget. A link is a path of the plugin. */
export interface ListItem {
	label: string;
	meta?: string;
	link?: string;
}

/** The data of a list widget. `more` links to the page that shows every item. */
export interface ListData {
	items: ListItem[];
	more?: string;
}

/** One answer of a widget. `ready` carries the data of its kind. */
export interface WidgetAnswer {
	state: WidgetState;
	message?: string;
	link?: string;
	stat?: StatData;
	list?: ListData;
}

export interface Plugin {
	id: string;
	name: string;
	description?: string;
	version: string;
	capabilities: Capabilities;
}

/** One provider that Maroid offers, attached to the acting user's record or not. */
/** Whether a key still authenticates a request. */
export type ApiKeyState = 'active' | 'expired';

/** One API key of the person. No answer but the create holds its value. */
export interface ApiKey {
	id: string;
	name: string;
	workspace_id: string;
	/** The last four characters of the value. */
	last_four: string;
	state: ApiKeyState;
	created_at: string;
	/** The last day on which the key works, as YYYY-MM-DD, or null for no expiry. */
	expires_on: string | null;
	last_used_at: string | null;
}

/** A key that a create answers, with its value. */
export interface CreatedApiKey extends ApiKey {
	value: string;
}

export interface ProviderIdentity {
	provider: string;
	name: string;
	attached: boolean;
	username?: string;
	display_name?: string;
	picture_url?: string;
	attached_at?: string;
}

/** One property of a settings schema. The hub infers it from the struct of the plugin. */
export interface SchemaProperty {
	type?: string;
	title?: string;
	description?: string;
	format?: string;
	writeOnly?: boolean;
	enum?: string[];
	default?: unknown;
	maxLength?: number;
	'x-maroid-scope'?: 'workspace' | 'user';
}

/** A JSON Schema document, draft 2020-12. */
export interface SettingsSchema {
	properties?: Record<string, SchemaProperty>;
	required?: string[];
}

/**
 * The value that a secret field carries in place of its own. The hub returns it when the
 * field holds a value, and a save that names it keeps that value.
 */
export const SECRET_MASK = '******';

export type SettingsValue = string | boolean;

export type SettingsValues = Record<string, SettingsValue>;

export type SettingsInput = Record<string, string | boolean | null>;

/** An external messaging service that the hub delivers a notification through. */
export interface NotificationProviderKind {
	id: string;
	name: string;
	provider_schema: SettingsSchema;
	destination_schema: SettingsSchema;
}

/** An account at an external messaging service that the workspace stores. */
export interface NotificationProvider {
	id: string;
	kind: string;
	name: string;
	fields: SettingsValues;
	enabled: boolean;
	created_at: string;
	updated_at: string;
}

/** The rule that sends one topic through one provider to one destination. */
export interface NotificationRoute {
	id: string;
	plugin_id: string;
	topic_id: string;
	provider_id: string;
	destination: SettingsValues;
	enabled: boolean;
	created_at: string;
	updated_at: string;
}

/** One kind of notification that a plugin of the workspace sends, with its routes. */
export interface NotificationTopic {
	plugin_id: string;
	topic_id: string;
	name: string;
	description?: string;
	unrouted: boolean;
	routes: NotificationRoute[];
}

/** A workspace that the person is a member of. */
/** The role of a member in a workspace, from the most access to the least. */
export type Role = 'manager' | 'editor' | 'viewer';

export interface Workspace {
	id: string;
	name: string;
	/** The role of the person in the workspace. */
	role: Role;
	/** Every permission that the role holds. The read of one workspace answers it. */
	permissions?: string[];
	created_at: string;
	updated_at: string;
}

/** One member of a workspace. A name is absent when the record holds none. */
export interface Member {
	user_id: string;
	first_name?: string;
	last_name?: string;
	role: Role;
	created_at: string;
	updated_at: string;
}

/** An active user record that is no member of the workspace yet. */
export interface Candidate {
	user_id: string;
	first_name?: string;
	last_name?: string;
}

/** The instance status that the hub process answers. */
export interface Instance {
	/** The version that the build stamped on the hub, or `dev`. */
	version: string;
	/** The commit that the build stamped on the hub, or `unknown`. */
	revision: string;
	/** The start of the hub process that answered, in UTC. */
	started_at: string;
	/** The count of the plugins that the hub process loaded. */
	plugin_count: number;
}
