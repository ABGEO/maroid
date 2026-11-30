<script lang="ts">
	import type { PluginHost } from '@maroid/plugin-sdk';
	import { createPager, Pagination } from '@maroid/ui';

	import '../../app.css';
	import { createPulseApi } from '../../api';
	import FlightItem from '../../lib/FlightItem.svelte';
	import SourcesNote from '../../lib/Sources.svelte';

	let { host }: { host: PluginHost } = $props();

	const api = $derived(createPulseApi(host));
	const pager = createPager((link?: string) => api.jetlovers.flights(link));

	$effect(() => {
		void pager.reload();
	});
</script>

<div>
	<header class="page-header">
		<div>
			<h1 class="page-title">Flights</h1>
			<p class="page-lead">Your flights from JetLovers, the latest first.</p>
		</div>
	</header>

	{#if pager.status === 'loading' && pager.page === null}
		<div class="flex flex-col gap-2" aria-hidden="true">
			{#each [0, 1, 2] as i (i)}
				<span class="skeleton h-16 w-full"></span>
			{/each}
		</div>
	{:else if pager.status === 'error'}
		<div role="alert" class="alert alert-error alert-soft">
			<span>Failed to load the flights.</span>
			<button type="button" class="btn btn-sm" onclick={() => pager.reload()}>Retry</button>
		</div>
	{:else if pager.page?.items.length === 0}
		<div class="empty-state">
			You have no flight yet.
			<a class="link" href={host.href('/preferences')}>Connect JetLovers in Preferences.</a>
		</div>
	{:else}
		<ul class="list panel">
			{#each pager.page?.items ?? [] as flight (flight.id)}
				<li class="list-row items-start">
					<FlightItem {flight} />
				</li>
			{/each}
		</ul>
		<Pagination {pager} class="mt-4 ml-auto w-fit" />
		<SourcesNote {api} located={false} jetlovers />
	{/if}
</div>
