<script lang="ts">
	import type { PulseApi, Sources } from '../api';

	let { api }: { api: PulseApi } = $props();

	let sources = $state<Sources | null>(null);

	$effect(() => {
		let current = true;

		api.sources
			.get()
			.then((loaded) => {
				if (current) {
					sources = loaded;
				}
			})
			.catch(() => {
				sources = null;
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
	</p>
{/if}
