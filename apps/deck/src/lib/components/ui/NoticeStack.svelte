<script lang="ts">
	import { dismiss, hold, noticeState, release } from '#lib/state/notices.svelte.ts';
</script>

<!-- A reader announces an addition to a live region that already exists, so the region
     stays in the page while it holds no notice. -->
<div class="toast toast-end pointer-events-none bottom-12 z-[60]" role="status" aria-live="polite">
	{#each noticeState.notices as notice (notice.id)}
		<div
			class="alert alert-success pointer-events-auto max-w-sm text-sm shadow-sm"
			role="presentation"
			onpointerenter={() => hold(notice.id)}
			onpointerleave={() => release(notice.id)}
			onfocusin={() => hold(notice.id)}
			onfocusout={() => release(notice.id)}
		>
			<span>{notice.text}</span>
			<button
				type="button"
				class="btn btn-ghost btn-xs btn-square"
				aria-label="Close"
				onclick={() => dismiss(notice.id)}
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					width="14"
					height="14"
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="2"
					aria-hidden="true"
				>
					<path d="M18 6 6 18M6 6l12 12" />
				</svg>
			</button>
		</div>
	{/each}
</div>
