<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		label,
		onclose,
		children,
		actions
	}: {
		label: string;
		onclose?: () => void;
		children: Snippet;
		actions?: Snippet;
	} = $props();

	let dialog = $state<HTMLDialogElement>();

	export function show(): void {
		if (!dialog?.open) {
			dialog?.showModal();
		}
	}

	export function close(): void {
		dialog?.close();
	}
</script>

<dialog bind:this={dialog} class="modal" aria-label={label} {onclose}>
	<div class="modal-box max-w-2xl">
		{@render children()}
		<div class="modal-action">
			{@render actions?.()}
			<form method="dialog">
				<button class="btn btn-sm btn-primary">Close</button>
			</form>
		</div>
	</div>
	<form method="dialog" class="modal-backdrop">
		<button>Close</button>
	</form>
</dialog>
