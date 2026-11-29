<script lang="ts">
	import type { PulseApi, Sources } from '../api';

	// PULSE-FR-127: a page that shows a Swarm check-in credits Swarm.
	let { api, swarm = false }: { api: PulseApi; swarm?: boolean } = $props();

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
		Place data
		<a class="link" href={sources.place.url} target="_blank" rel="noopener noreferrer">
			{sources.place.attribution}
		</a>.
		<a class="link" href={sources.weather.url} target="_blank" rel="noopener noreferrer">
			{sources.weather.attribution}
		</a>.
		{#if swarm}
			Swarm data
			<a class="link" href={sources.swarm.url} target="_blank" rel="noopener noreferrer">
				{sources.swarm.attribution}
			</a>.
		{/if}
	</p>
{:else if failed}
	<div role="alert" class="alert alert-error alert-soft mt-4">
		<span>Failed to load the sources of the place and the weather.</span>
		<button type="button" class="btn btn-sm" onclick={() => attempt++}>Retry</button>
	</div>
{/if}
