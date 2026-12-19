import { ApiError, PROBLEM_TYPE, api } from '#lib/api/index.ts';
import { displayNameOf } from '#lib/plugins/capabilities.ts';
import { notify } from '#lib/state/notices.svelte.ts';
import { knownPlugin } from '#lib/state/plugins.svelte.ts';
import { workspaceById } from '#lib/state/workspaces.svelte.ts';

/**
 * Turns a plugin on or off in a workspace. Answers null when the hub accepts the
 * change, and the message to show when it refuses.
 */
export async function switchPlugin(
	workspaceId: string,
	pluginId: string,
	on: boolean
): Promise<string | null> {
	try {
		if (on) {
			await api.enablements.enable(workspaceId, pluginId);
		} else {
			await api.enablements.disable(workspaceId, pluginId);
		}

		const plugin = displayNameOf(knownPlugin(pluginId), pluginId);
		const workspace = workspaceById(workspaceId)?.name ?? 'this workspace';
		notify(`${plugin} is ${on ? 'on' : 'off'} for ${workspace}.`);

		return null;
	} catch (error) {
		return failureMessage(error, 'The plugin stays as it was. Try again.');
	}
}

function failureMessage(error: unknown, fallback: string): string {
	if (error instanceof ApiError && error.problem !== null) {
		if (error.is(PROBLEM_TYPE.permissionDenied) && error.problem.detail) {
			return error.problem.detail;
		}

		return error.problem.errors?.[0]?.detail ?? error.problem.title;
	}

	return fallback;
}
