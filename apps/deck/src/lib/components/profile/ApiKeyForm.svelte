<script lang="ts">
	import { today } from '@maroid/plugin-sdk';

	import { ApiError, PROBLEM_TYPE, api, type CreatedApiKey } from '#lib/api/index.ts';
	import FieldError from '#lib/components/providers/FieldError.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Panel from '#lib/components/ui/Panel.svelte';
	import { trackForm } from '#lib/forms/unsaved.svelte.ts';
	import { timeZone } from '#lib/state/user.svelte.ts';
	import { landingWorkspace, workspaceState } from '#lib/state/workspaces.svelte.ts';

	interface Props {
		oncreated: (created: CreatedApiKey) => void;
		oncancel: () => void;
	}

	let { oncreated, oncancel }: Props = $props();

	const NAME_LIMIT = 100;
	const CUSTOM = 'custom';
	const NEVER = 'never';
	const PRESETS = [7, 30, 60, 90];
	const DAY_MS = 86_400_000;

	let name = $state('');
	let workspaceId = $state(landingWorkspace(workspaceState.workspaces)?.id ?? '');
	let expiry = $state('30');
	let customDate = $state('');
	let busy = $state(false);
	let failure = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});

	trackForm<{ name: string; workspaceId: string; expiry: string; customDate: string }>({
		key: 'api-key',
		dirty: () => name.trim() !== '' || expiry !== '30' || customDate !== '',
		draft: () => ({ name, workspaceId, expiry, customDate }),
		restore: (values) => {
			({ name, workspaceId, expiry, customDate } = values);
		}
	});

	const chosen = $derived(workspaceState.workspaces.find((one) => one.id === workspaceId));
	const tomorrow = $derived(daysAfter(today(timeZone()), 1));

	function daysAfter(date: string, days: number): string {
		return new Date(Date.parse(`${date}T00:00:00Z`) + days * DAY_MS).toISOString().slice(0, 10);
	}

	function expiresOn(): string | null {
		if (expiry === NEVER) {
			return null;
		}

		if (expiry === CUSTOM) {
			return customDate;
		}

		return daysAfter(today(timeZone()), Number(expiry));
	}

	function showFailure(error: unknown): void {
		if (error instanceof ApiError && error.fields.length > 0) {
			fieldErrors = Object.fromEntries(
				error.fields.map((one) => [one.pointer.replace(/^#?\//, ''), one.detail])
			);
		} else if (error instanceof ApiError && error.is(PROBLEM_TYPE.notFound)) {
			failure = 'You are no longer a member of this workspace. Pick another one.';
		} else {
			failure = 'Creating the key failed. Try again.';
		}
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();

		if (busy) {
			return;
		}

		failure = null;
		fieldErrors = {};

		if (expiry === CUSTOM && customDate === '') {
			fieldErrors = { expires_on: 'Pick the last day on which the key works.' };

			return;
		}

		busy = true;

		try {
			const created = await api.apiKeys.create({
				name: name.trim(),
				workspace_id: workspaceId,
				expires_on: expiresOn()
			});
			if (created === null) {
				return;
			}

			oncreated(created);
		} catch (error) {
			showFailure(error);
		} finally {
			busy = false;
		}
	}
</script>

<form onsubmit={submit}>
	<Panel>
		{#if failure}
			<Alert kind="error"><span class="text-sm">{failure}</span></Alert>
		{/if}

		<div class="grid gap-3 sm:grid-cols-2">
			<label class="flex flex-col gap-1">
				<span class="label">Name</span>
				<input
					class="input input-sm w-full"
					class:input-error={fieldErrors.name !== undefined}
					maxlength={NAME_LIMIT}
					required
					placeholder="Home Assistant"
					bind:value={name}
				/>
				<FieldError errors={fieldErrors} pointer="name" />
			</label>

			<label class="flex flex-col gap-1">
				<span class="label">Workspace</span>
				<select
					class="select select-sm w-full"
					class:select-error={fieldErrors.workspace_id !== undefined}
					required
					bind:value={workspaceId}
				>
					{#each workspaceState.workspaces as workspace (workspace.id)}
						<option value={workspace.id}>{workspace.name}</option>
					{/each}
				</select>
				<FieldError errors={fieldErrors} pointer="workspace_id" />
			</label>
		</div>

		{#if chosen}
			<p class="label mt-1 whitespace-normal">
				This key acts with your role in {chosen.name}: {chosen.role}.
			</p>
		{/if}

		<div class="mt-2 grid gap-3 sm:grid-cols-2">
			<label class="flex flex-col gap-1">
				<span class="label">Expiry</span>
				<select class="select select-sm w-full" bind:value={expiry}>
					{#each PRESETS as days (days)}
						<option value={String(days)}>{days} days</option>
					{/each}
					<option value={CUSTOM}>Custom date</option>
					<option value={NEVER}>No expiry</option>
				</select>
			</label>

			{#if expiry === CUSTOM}
				<label class="flex flex-col gap-1">
					<span class="label">Last day</span>
					<input
						type="date"
						class="input input-sm w-full"
						class:input-error={fieldErrors.expires_on !== undefined}
						min={tomorrow}
						bind:value={customDate}
					/>
					<FieldError errors={fieldErrors} pointer="expires_on" />
				</label>
			{/if}
		</div>
		{#if expiry !== CUSTOM}
			<FieldError errors={fieldErrors} pointer="expires_on" />
		{/if}

		<div class="mt-3 flex justify-end gap-2">
			<button type="button" class="btn btn-ghost btn-sm" onclick={oncancel}>Cancel</button>
			<button type="submit" class="btn btn-primary btn-sm" disabled={busy || workspaceId === ''}>
				Create
			</button>
		</div>
	</Panel>
</form>
