<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';

	import { failureCopy } from '#lib/navigation/failure.ts';
	import { documentTitle } from '#lib/navigation/title.ts';

	const notFound = $derived(page.status === 404);
	const copy = $derived(failureCopy(page.status, page.error?.message));
	const title = $derived(copy.title);
	const message = $derived(copy.message);
</script>

<svelte:head><title>{documentTitle(title)}</title></svelte:head>

<div class="bg-base-200 flex min-h-screen items-center justify-center p-4">
	<div class="card panel w-full max-w-sm">
		<div class="card-body gap-6 text-center">
			<div class="flex flex-col gap-2">
				<p class="meta font-mono">{page.status}</p>
				<h1 class="page-title">{title}</h1>
				<p class="page-lead mx-auto">{message}</p>
			</div>

			<div class="flex flex-col gap-2">
				<a class="btn btn-primary w-full" href={resolve('')}>Go to the home page</a>
				{#if !notFound}
					<button class="btn btn-ghost w-full" onclick={() => window.location.reload()}>
						Reload
					</button>
				{/if}
			</div>
		</div>
	</div>
</div>
