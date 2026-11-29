<script lang="ts">
	import { formatMoment } from '@maroid/plugin-sdk';

	import type { SwarmCheckin } from '../api';
	import { mapLink, placeText, swarmTime, weatherText } from './text';

	// PULSE-FR-123: the venue and its category, the moment, the place, the day weather,
	// and the shout.
	let { item, zone }: { item: SwarmCheckin; zone: string } = $props();

	const point = $derived({ latitude: item.venue.latitude, longitude: item.venue.longitude });
</script>

<div class="list-col-grow min-w-0">
	<div class="flex flex-wrap items-baseline gap-x-2">
		<span class="font-medium">{item.venue.name}</span>
		{#if item.venue.category}
			<span class="badge badge-ghost badge-sm">{item.venue.category}</span>
		{/if}
	</div>
	<div class="meta tabular-nums">
		{formatMoment(item.occurred_at, zone, { dateStyle: 'medium' })}, {swarmTime(item, zone)}
	</div>
	<div>
		{placeText(item)}
		<a class="link ml-2" href={mapLink(point)} target="_blank" rel="noopener noreferrer">
			Open the map
		</a>
	</div>
	<div class="meta tabular-nums">{weatherText(item)}</div>
	{#if item.shout}
		<p class="mt-1 break-words italic">“{item.shout}”</p>
	{/if}
</div>
