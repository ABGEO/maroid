<script lang="ts">
	import type { PluginHost } from '@maroid/plugin-sdk';
	import { createPager, Pagination } from '@maroid/ui';

	import '../../app.css';
	import { createPulseApi } from '../../api';
	import { scheduleZone } from '../../lib/pulse.svelte';
	import SourcesNote from '../../lib/Sources.svelte';
	import SwarmItem from '../../lib/SwarmItem.svelte';
	import ZoneHeader from '../../lib/ZoneHeader.svelte';

	let { host }: { host: PluginHost } = $props();

	const api = $derived(createPulseApi(host));
	const zone = $derived(scheduleZone(host));
	// PULSE-FR-122: newest first, 50 on a page.
	const pager = createPager((link?: string) => api.swarm.checkins(link));

	$effect(() => {
		void pager.reload();
	});
</script>

<div>
	<ZoneHeader {host} title="Swarm" lead="Your Swarm check-ins, newest first." />

	{#if pager.status === 'loading' && pager.page === null}
		<div class="flex flex-col gap-2" aria-hidden="true">
			{#each [0, 1, 2] as i (i)}
				<span class="skeleton h-20 w-full"></span>
			{/each}
		</div>
	{:else if pager.status === 'error'}
		<div role="alert" class="alert alert-error alert-soft">
			<span>Failed to load the Swarm check-ins.</span>
			<button type="button" class="btn btn-sm" onclick={() => pager.reload()}>Retry</button>
		</div>
	{:else if pager.page?.items.length === 0}
		<div class="empty-state">
			You have no Swarm check-in yet.
			<a class="link" href={host.href('/preferences')}>Connect Swarm in Preferences.</a>
		</div>
	{:else}
		<ul class="list panel">
			{#each pager.page?.items ?? [] as item (item.id)}
				<li class="list-row items-start">
					<SwarmItem {item} {zone} />
				</li>
			{/each}
		</ul>
		<Pagination {pager} class="mt-4 ml-auto w-fit" />
		<SourcesNote {api} swarm />
	{/if}
</div>
