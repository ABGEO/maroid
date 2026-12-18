import { apiKeys } from './api-keys';
import { auth } from './auth';
import { enablements } from './enablements';
import { identities } from './identities';
import { instance } from './instance';
import { notifications } from './notifications';
import { plugins } from './plugins';
import { providers } from './providers';
import { settings } from './settings';
import { users } from './users';
import { widgets } from './widgets';
import { workspaces } from './workspaces';

export {
	ApiError,
	FLOW_ID_HEADER,
	PROBLEM_MEDIA_TYPE,
	PROBLEM_TYPE,
	isProblem
} from '@maroid/api-client';
export type { ApiClient, FieldFailure, Problem, RequestOptions } from '@maroid/api-client';
export { createWriteIntent } from '@maroid/api-client';
export { createFileClient, createPluginClient, signedOutUrl, startSignIn } from './client';
export { SECRET_MASK } from './types';
export type {
	ApiKey,
	ApiKeyState,
	CreatedApiKey,
	User,
	SignOut,
	Plugin,
	ProviderIdentity,
	Instance,
	UIManifest,
	UIEntry,
	UIGroup,
	UIRoute,
	SchemaProperty,
	SettingsSchema,
	SettingsValue,
	SettingsValues,
	SettingsInput,
	Workspace,
	Member,
	Role,
	Candidate,
	UserRecord,
	UserStatus,
	Invitation,
	InvitedUser,
	PluginRef,
	EnabledPlugin,
	InstanceWorkspace,
	UserIdentity,
	UserRef,
	Provider,
	ProviderPreset,
	NotificationProviderKind,
	NotificationProvider,
	NotificationRoute,
	NotificationTopic,
	Widget,
	WidgetAnswer,
	WidgetKind,
	WidgetSize,
	WidgetState,
	StatData,
	ListData,
	ListItem
} from './types';
export type { NewApiKey } from './api-keys';
export type { NewUser, SelfChange, UserChange } from './users';
export { LOCAL_PROVIDER } from './users';
export type { NewProvider, ProviderChange } from './providers';
export type {
	NewNotificationProvider,
	NotificationProviderChange,
	NewNotificationRoute,
	NotificationRouteChange
} from './notifications';
export type { Tagged } from '@maroid/api-client';

export const api = {
	apiKeys,
	auth,
	enablements,
	identities,
	instance,
	notifications,
	plugins,
	providers,
	settings,
	users,
	widgets,
	workspaces
};
