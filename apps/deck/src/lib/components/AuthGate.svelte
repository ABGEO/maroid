<script lang="ts">
	import { onDestroy, onMount } from 'svelte';

	import { goto } from '$app/navigation';
	import { page } from '$app/state';

	import { loadDrafts } from '#lib/forms/unsaved.svelte.ts';
	import { loadUser, userState } from '#lib/state/user.svelte.ts';

	let { children } = $props();

	const CHECK_LIMIT_MS = 10_000;
	const RETRY_DELAY_MS = 10_000;

	let gate = $state<'checking' | 'ready' | 'failed'>('checking');
	let checking = $state(false);
	let retry: ReturnType<typeof setTimeout> | undefined;
	let destroyed = false;

	async function check(): Promise<void> {
		clearTimeout(retry);
		checking = true;

		const failedBefore = gate === 'failed';
		const result = await loadUser(AbortSignal.timeout(CHECK_LIMIT_MS));

		checking = false;

		if (destroyed) {
			return;
		}

		if (result === 'signed-in') {
			if (userState.user !== null) {
				loadDrafts(userState.user.id);
			}

			// The loads of the page ran while the hub did not answer, so they hold a failure.
			try {
				if (failedBefore) {
					// eslint-disable-next-line svelte/no-navigation-without-resolve -- the address of the open page is already resolved
					await goto(page.url.href, { invalidateAll: true, replaceState: true });
				}
			} catch (error) {
				// A failed load renders its own error page, so the frame still opens.
				console.error('Failed to reload the page after the session check', error);
			} finally {
				gate = 'ready';
			}

			return;
		}

		// A refused credential started a sign in, and the browser leaves the page.
		if (result === 'refused') {
			return;
		}

		gate = 'failed';
		retry = setTimeout(check, RETRY_DELAY_MS);
	}

	onMount(() => {
		void check();
	});

	onDestroy(() => {
		destroyed = true;
		clearTimeout(retry);
	});
</script>

{#if gate === 'ready'}
	{@render children()}
{:else if gate === 'failed'}
	<div class="bg-base-200 flex min-h-screen items-center justify-center p-4">
		<div class="card panel w-full max-w-sm" role="alert">
			<div class="card-body gap-6 text-center">
				<div class="flex flex-col gap-2">
					<h1 class="page-title">Maroid cannot reach the hub.</h1>
					<p class="page-lead mx-auto">
						The deck tries again every 10 seconds, and opens this page when the hub answers.
					</p>
				</div>

				<button class="btn btn-primary w-full" disabled={checking} onclick={() => void check()}>
					{#if checking}
						<span class="loading loading-spinner loading-sm"></span>
					{/if}
					Try again
				</button>
			</div>
		</div>
	</div>
{:else}
	<div class="flex min-h-screen items-center justify-center" role="status" aria-label="Loading">
		<span class="loading loading-spinner loading-xl text-primary"></span>
	</div>
{/if}
