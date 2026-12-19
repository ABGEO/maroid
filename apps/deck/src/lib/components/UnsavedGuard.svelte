<script lang="ts">
	import { onMount } from 'svelte';

	import { afterNavigate, beforeNavigate, goto, type BeforeNavigate } from '$app/navigation';

	import { ConfirmDialog } from '@maroid/ui';

	import {
		confirmLeave,
		discardUnsaved,
		hasUnsavedInput,
		setLeaveAsker,
		settleNavigation
	} from '#lib/forms/unsaved.svelte.ts';

	let confirmDialog = $state<ReturnType<typeof ConfirmDialog>>();

	function repeat(navigation: BeforeNavigate): void {
		const to = navigation.to?.url;

		if (navigation.type === 'popstate') {
			if (navigation.delta !== undefined) {
				history.go(navigation.delta);
			}
		} else if (to === undefined) {
			return;
		} else if (navigation.willUnload || to.origin !== window.location.origin) {
			window.location.assign(to.href);
		} else {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- the router already resolved the address
			void goto(to.href);
		}
	}

	beforeNavigate((navigation) => {
		if (!hasUnsavedInput()) {
			return;
		}

		// The browser asks with its own dialog when a handler cancels an unload.
		navigation.cancel();

		if (navigation.type === 'leave') {
			return;
		}

		void confirmLeave().then((leave) => {
			if (leave) {
				discardUnsaved();
				repeat(navigation);
			}
		});
	});

	afterNavigate((navigation) => {
		settleNavigation(navigation.to?.url ?? null);
	});

	onMount(() => {
		setLeaveAsker(
			async () =>
				(await confirmDialog?.ask(
					'The changes on this page are not saved. They are lost when you leave.',
					{ title: 'Leave this page?', confirmLabel: 'Leave', cancelLabel: 'Stay' }
				)) === true
		);

		return () => setLeaveAsker(undefined);
	});
</script>

<ConfirmDialog bind:this={confirmDialog} />
