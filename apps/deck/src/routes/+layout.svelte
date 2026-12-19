<script lang="ts">
	import '../app.css';

	import UnsavedGuard from '#lib/components/UnsavedGuard.svelte';
	import NoticeStack from '#lib/components/ui/NoticeStack.svelte';

	let { children } = $props();
</script>

<main class="bg-base-100 min-h-screen">
	{@render children()}
</main>

<NoticeStack />
<UnsavedGuard />
