<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';

	import { failureCopy } from '#lib/navigation/failure.ts';
	import { pageTitle } from '#lib/state/title.svelte.ts';
	import { isMember } from '#lib/state/workspaces.svelte.ts';

	const copy = $derived(failureCopy(page.status, page.error?.message));

	// A workspace address that failed names no workspace of the person, and the home
	// of the deck opens the workspace to land on.
	const addressed = $derived(page.params.workspace);
	const home = $derived(
		addressed !== undefined && isMember(addressed)
			? {
					href: resolve('/(dashboard)/w/[workspace]', { workspace: addressed }),
					label: 'Go to the workspace'
				}
			: { href: resolve(''), label: 'Go to the home page' }
	);

	$effect(() => {
		pageTitle.value = copy.title;

		return () => {
			pageTitle.value = null;
		};
	});
</script>

<div class="max-w-2xl" role="alert">
	<header class="page-header">
		<div>
			<p class="meta font-mono">{page.status}</p>
			<h1 class="page-title">{copy.title}</h1>
			<p class="page-lead">{copy.message}</p>
		</div>
	</header>

	<div class="flex gap-2">
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- home resolves each target -->
		<a class="btn btn-primary btn-sm" href={home.href}>{home.label}</a>
		{#if page.status !== 404}
			<button class="btn btn-ghost btn-sm" onclick={() => window.location.reload()}>Reload</button>
		{/if}
	</div>
</div>
