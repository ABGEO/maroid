<script lang="ts">
	import { instanceState, uptimeOf } from '#lib/state/instance.svelte.ts';

	const UNKNOWN_REVISION = 'unknown';
	const SHORT_COMMIT = 7;

	const year = new Date().getFullYear();

	const instance = $derived(instanceState.phase === 'answers' ? instanceState.instance : null);
	const commit = $derived(
		instance && instance.revision !== UNKNOWN_REVISION
			? instance.revision.slice(0, SHORT_COMMIT)
			: ''
	);
	const uptime = $derived(instance ? uptimeOf(instance.started_at, Date.now()) : '');
	const pluginsLabel = $derived(
		instance
			? `${instance.plugin_count} ${instance.plugin_count === 1 ? 'plugin' : 'plugins'} loaded`
			: ''
	);

	const dot = $derived(
		{ waiting: 'bg-base-content/30', answers: 'bg-success', silent: 'bg-error' }[
			instanceState.phase
		]
	);
</script>

<footer
	class="footer sm:footer-horizontal border-base-300 bg-base-100/90 text-base-content/55 fixed inset-x-0 bottom-0 z-50 flex h-10 items-center justify-between border-t px-4 font-mono text-[11px] backdrop-blur"
>
	<aside class="flex items-center gap-3">
		<span>© {year} Maroid</span>
		<span class="hidden sm:inline">·</span>
		<span class="hidden sm:inline">self-hosted</span>
		<span class="hidden md:inline">·</span>
		<span class="hidden md:inline">your data stays with you</span>
	</aside>
	<aside class="flex items-center gap-3" aria-label="The state of the hub">
		{#if instance}
			<span class="hidden md:inline" title={commit ? instance.revision : undefined}>
				hub {instance.version}{#if commit}&nbsp;({commit}){/if}
			</span>
			<span class="hidden md:inline">·</span>
			<span class="hidden md:inline">up {uptime}</span>
			<span class="hidden md:inline">·</span>
		{/if}
		<!-- The uptime changes every minute, so only the phase is announced. -->
		<span class="flex items-center gap-1.5" role="status">
			<span class={['h-1.5 w-1.5 rounded-full', dot]} aria-hidden="true"></span>
			{#if instanceState.phase === 'waiting'}
				waiting for the hub
			{:else if instance}
				{pluginsLabel}
			{:else}
				hub not answering
			{/if}
		</span>
	</aside>
</footer>
