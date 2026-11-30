<script lang="ts">
	import type { Flight } from '../api';
	import { flightLabels } from './text';

	let { flight }: { flight: Flight } = $props();

	const labels = $derived(flightLabels(flight));
</script>

<div class="list-col-grow min-w-0">
	<div class="font-medium tabular-nums">{labels.heading}</div>
	<div class="meta tabular-nums">{labels.details}</div>
</div>
