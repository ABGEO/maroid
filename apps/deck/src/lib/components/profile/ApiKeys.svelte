<script lang="ts">
	import { onMount } from 'svelte';

	import { formatMoment } from '@maroid/plugin-sdk';
	import { ConfirmDialog, Pagination, createPager } from '@maroid/ui';

	import { api, type ApiKey, type CreatedApiKey } from '#lib/api/index.ts';
	import ApiKeyForm from '#lib/components/profile/ApiKeyForm.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import CopyField from '#lib/components/ui/CopyField.svelte';
	import Panel from '#lib/components/ui/Panel.svelte';
	import SkeletonList from '#lib/components/ui/SkeletonList.svelte';
	import { draftKeys } from '#lib/forms/unsaved.svelte.ts';
	import { notify } from '#lib/state/notices.svelte.ts';
	import { timeZone } from '#lib/state/user.svelte.ts';
	import { workspaceById } from '#lib/state/workspaces.svelte.ts';

	const pager = createPager((link?: string) => api.apiKeys.list(link));

	let creating = $state(false);
	let fresh = $state<CreatedApiKey | null>(null);
	let revoking = $state<string | null>(null);
	let failure = $state<string | null>(null);
	let confirmDialog = $state<ReturnType<typeof ConfirmDialog>>();

	const DATE: Intl.DateTimeFormatOptions = { dateStyle: 'medium' };

	/** A date of the person, YYYY-MM-DD, needs no zone: it already names their day. */
	function dayOf(date: string): string {
		return formatMoment(`${date}T00:00:00Z`, 'UTC', DATE);
	}

	function summary(key: ApiKey): string {
		return [
			workspaceById(key.workspace_id)?.name ?? 'A workspace',
			`Created ${formatMoment(key.created_at, timeZone(), DATE)}`,
			key.expires_on ? `Expires on ${dayOf(key.expires_on)}` : 'No expiry',
			key.last_used_at ? `Last used ${formatMoment(key.last_used_at, timeZone())}` : 'Never used'
		].join(' · ');
	}

	function created(key: CreatedApiKey): void {
		creating = false;
		fresh = key;
		notify(`The API key ${key.name} is created.`);
		void pager.reload();
	}

	async function revoke(key: ApiKey): Promise<void> {
		const proceed = await confirmDialog?.ask('Scripts that use this key stop working at once.', {
			title: `Revoke ${key.name}?`,
			confirmLabel: 'Revoke'
		});

		if (!proceed) {
			return;
		}

		revoking = key.id;
		failure = null;

		try {
			await api.apiKeys.revoke(key.id);
			notify(`The API key ${key.name} is revoked.`);
			await pager.reload();
		} catch (error) {
			console.error('Failed to revoke the key', error);
			failure = 'Revoking the key failed. Try again.';
		} finally {
			revoking = null;
		}
	}

	onMount(() => {
		void pager.reload();
	});

	$effect(() => {
		if (draftKeys('api-key').length > 0) {
			creating = true;
		}
	});
</script>

{#if fresh}
	<Alert kind="info" class="mb-6 flex flex-col items-start gap-2">
		<span class="text-sm">The key {fresh.name}. It shows this one time. Copy it now.</span>
		<CopyField value={fresh.value} label="The value of {fresh.name}">
			<button type="button" class="btn btn-ghost btn-sm" onclick={() => (fresh = null)}>
				Close
			</button>
		</CopyField>
	</Alert>
{/if}

{#if creating}
	<ApiKeyForm oncreated={created} oncancel={() => (creating = false)} />
{/if}

<Panel>
	{#if failure}
		<Alert kind="error"><span class="text-sm">{failure}</span></Alert>
	{/if}

	{#if pager.status === 'loading' && pager.page === null}
		<SkeletonList count={2} row="h-16" />
	{:else if pager.status === 'error'}
		<Alert kind="error">
			<span class="text-sm">Failed to load the API keys.</span>
			<button type="button" class="btn btn-sm" onclick={() => void pager.reload()}>Retry</button>
		</Alert>
	{:else if pager.page?.items.length === 0}
		<div class="empty-state">
			You hold no API key. A key lets a script call one workspace as you.
		</div>
	{:else}
		<ul class="list panel">
			{#each pager.page?.items ?? [] as key (key.id)}
				<li class="list-row flex items-center justify-between gap-3">
					<span class="min-w-0">
						<span class="flex items-center gap-2">
							<span class="text-sm font-semibold">{key.name}</span>
							<span class="meta font-mono">…{key.last_four}</span>
							{#if key.state === 'expired'}
								<span class="badge badge-warning badge-xs">Expired</span>
							{/if}
						</span>
						<span class="meta block truncate">{summary(key)}</span>
					</span>

					<button
						type="button"
						class="btn btn-ghost btn-sm text-error"
						disabled={revoking === key.id}
						onclick={() => void revoke(key)}
					>
						Revoke
					</button>
				</li>
			{/each}
		</ul>
		<Pagination {pager} class="mt-2 ml-auto w-fit" />
	{/if}

	{#if !creating}
		<div class="mt-3 flex justify-end">
			<button type="button" class="btn btn-sm" onclick={() => (creating = true)}>
				Create API key
			</button>
		</div>
	{/if}
</Panel>

<ConfirmDialog bind:this={confirmDialog} />
