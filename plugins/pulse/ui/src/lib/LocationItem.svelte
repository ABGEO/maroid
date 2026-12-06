<script lang="ts">
	import { formatMoment } from '@maroid/plugin-sdk';

	import type { Location } from '../api';
	import { coordinates, placeText, sourceLabel, weatherText } from './text';

	let { location, zone, href }: { location: Location; zone: string; href?: string } = $props();

	const name = $derived(location.checkin_name ?? sourceLabel(location.source));
	const moment = $derived(
		formatMoment(location.occurred_at, zone, { dateStyle: 'medium', timeStyle: 'short' })
	);
</script>

<div class="list-col-grow min-w-0">
	<div class="font-medium">{name}, {moment}</div>
	<div>{placeText(location)}</div>
	<div class="meta tabular-nums">{weatherText(location)} · {coordinates(location)}</div>
</div>
{#if href}
	<a class="link self-center" {href}>Open the check-in</a>
{/if}
