<script lang="ts">
	import type { PulseApi, Sources } from '../api';

	let {
		api,
		located = true,
		swarm = false,
		jetlovers = false,
		appleHealth = false
	}: {
		api: PulseApi;
		located?: boolean;
		swarm?: boolean;
		jetlovers?: boolean;
		appleHealth?: boolean;
	} = $props();

	let sources = $state<Sources | null>(null);
	let failed = $state(false);
	let attempt = $state(0);

	$effect(() => {
		void attempt;
		let current = true;
		failed = false;

		api.sources
			.get()
			.then((loaded) => {
				if (current) {
					sources = loaded;
				}
			})
			.catch(() => {
				if (current) {
					failed = true;
				}
			});

		return () => {
			current = false;
		};
	});
</script>

{#if sources}
	<p class="meta mt-4 text-xs">
		{#if located}
			Place data
			<a class="link" href={sources.place.url} target="_blank" rel="noopener noreferrer">
				{sources.place.attribution}
			</a>.
			<a class="link" href={sources.weather.url} target="_blank" rel="noopener noreferrer">
				{sources.weather.attribution}
			</a>.
		{/if}
		{#if swarm}
			Swarm data
			<a class="link" href={sources.swarm.url} target="_blank" rel="noopener noreferrer">
				{sources.swarm.attribution}
			</a>.
		{/if}
		{#if jetlovers}
			<a class="link" href={sources.jetlovers.url} target="_blank" rel="noopener noreferrer">
				{sources.jetlovers.attribution}
			</a>.
		{/if}
		{#if appleHealth}
			<a class="link" href={sources.apple_health.url} target="_blank" rel="noopener noreferrer">
				{sources.apple_health.attribution}
			</a>.
		{/if}
	</p>
{:else if failed}
	<div role="alert" class="alert alert-error alert-soft mt-4">
		<span>Failed to load the sources of the data.</span>
		<button type="button" class="btn btn-sm" onclick={() => attempt++}>Retry</button>
	</div>
{/if}
