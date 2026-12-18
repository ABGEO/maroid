<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		label: string;
		icon: Snippet;
		/** Hides the label and the mark when the navigation folds to its narrow form. */
		folds?: boolean;
	}

	let { label, icon, folds = false }: Props = $props();
</script>

<li class="menu-disabled">
	<button type="button" disabled title="{label} is coming soon">
		{@render icon()}
		<span class={[folds && 'is-drawer-close:hidden']}>{label}</span>
		<span class={['badge badge-ghost badge-xs ml-auto', folds && 'is-drawer-close:hidden']}>
			Soon
		</span>
	</button>
</li>
