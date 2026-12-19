<script lang="ts">
	import { invalidateAll } from '$app/navigation';

	import { ApiError, PROBLEM_TYPE, api, type Workspace } from '#lib/api/index.ts';
	import Alert from '#lib/components/ui/Alert.svelte';
	import { trackForm } from '#lib/forms/unsaved.svelte.ts';
	import { notify } from '#lib/state/notices.svelte.ts';
	import { loadWorkspaces } from '#lib/state/workspaces.svelte.ts';

	interface Props {
		workspace: Workspace;
		etag: string | undefined;
	}

	let { workspace, etag }: Props = $props();

	const MAX_NAME = 64;

	let name = $derived(workspace.name);
	let saving = $state(false);
	let failure = $state<string | null>(null);

	let keptTag = $state<string | undefined>(undefined);

	const length = $derived([...name].length);
	const valid = $derived(length >= 1 && length <= MAX_NAME);

	trackForm<{ name: string }>({
		key: 'rename-workspace',
		dirty: () => name.trim() !== workspace.name,
		draft: () => ({ name }),
		tag: () => etag,
		restore: (values, tag) => {
			name = values.name;
			keptTag = tag;
		}
	});

	function failureMessage(error: unknown): string {
		if (error instanceof ApiError && error.problem !== null) {
			if (error.is(PROBLEM_TYPE.preconditionFailed)) {
				return 'Someone renamed the workspace since you opened this page. Reload it and try again.';
			}

			return error.problem.errors?.[0]?.detail ?? error.problem.title;
		}

		return 'The name stays. Try again.';
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();

		if (saving || !valid) {
			return;
		}

		saving = true;
		failure = null;

		try {
			const renamed = await api.workspaces.rename(workspace.id, name, keptTag ?? etag);
			keptTag = undefined;
			if (renamed === null) {
				return;
			}

			notify(`The workspace is renamed to ${renamed.name}.`);
			await Promise.all([invalidateAll(), loadWorkspaces()]);
		} catch (error) {
			failure = failureMessage(error);
		} finally {
			saving = false;
		}
	}
</script>

{#if failure}
	<Alert kind="error" class="mb-6"><span>{failure}</span></Alert>
{/if}

<form class="panel max-w-md p-5" onsubmit={submit}>
	<fieldset class="fieldset">
		<legend class="fieldset-legend">Name</legend>
		<input type="text" class="input w-full" bind:value={name} required />
		<p class="label">{length} / {MAX_NAME}</p>
	</fieldset>

	<div class="mt-4">
		<button type="submit" class="btn btn-primary btn-sm" disabled={saving || !valid}>Save</button>
	</div>
</form>
