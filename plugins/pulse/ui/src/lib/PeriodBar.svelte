<script lang="ts">
	import { sourceLabel } from './text';

	let {
		label,
		loading,
		loadingLabel,
		sources,
		counts,
		hidden,
		ontoggle
	}: {
		label: string;
		loading: boolean;
		loadingLabel: string;
		sources: readonly string[];
		counts: ReadonlyMap<string, number>;
		hidden: ReadonlySet<string>;
		ontoggle: (source: string) => void;
	} = $props();
</script>

<div class="mb-4 flex min-h-8 flex-wrap items-center gap-x-4 gap-y-2">
	<h2 class="font-medium" aria-live="polite">{label}</h2>
	{#if loading}
		<span class="loading loading-spinner loading-sm" aria-label={loadingLabel}></span>
	{/if}
	{#if sources.length > 0}
		<fieldset class="ml-auto flex flex-wrap gap-4">
			<legend class="sr-only">Sources</legend>
			{#each sources as source (source)}
				<label class="label cursor-pointer gap-2">
					<input
						type="checkbox"
						class="checkbox checkbox-sm checkbox-primary"
						checked={!hidden.has(source)}
						onchange={() => ontoggle(source)}
					/>
					{sourceLabel(source)}
					<span class="badge badge-ghost badge-sm tabular-nums">{counts.get(source) ?? 0}</span>
				</label>
			{/each}
		</fieldset>
	{/if}
</div>
