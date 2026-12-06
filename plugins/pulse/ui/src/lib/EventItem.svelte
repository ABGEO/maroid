<script lang="ts">
	import { formatMoment, type PluginHost } from '@maroid/plugin-sdk';

	import type { CalendarEvent } from '../api';
	import { formatDay } from './days';
	import FlightItem from './FlightItem.svelte';
	import SwarmItem from './SwarmItem.svelte';
	import {
		healthTitle,
		isFlightEvent,
		isHealthEvent,
		isRoundEvent,
		isSwarmEvent,
		sourceLabel
	} from './text';

	let { event, zone, host }: { event: CalendarEvent; zone: string; host: PluginHost } = $props();
</script>

<li class="list-row items-start">
	{#if isSwarmEvent(event)}
		<SwarmItem item={event.swarm_checkin} {zone} />
	{:else if isFlightEvent(event)}
		<FlightItem flight={event.flight} />
	{:else if isHealthEvent(event)}
		<div class="list-col-grow min-w-0">
			<div class="font-medium tabular-nums">
				{healthTitle(event.title, event.health_value.number, event.health_value.unit)}
			</div>
			<div class="meta">{formatDay(event.date)}, {sourceLabel(event.source)}</div>
		</div>
	{:else if isRoundEvent(event)}
		{@const count = event.round.value_count}
		<div class="list-col-grow min-w-0">
			<div class="font-medium">{event.title}</div>
			<div class="meta tabular-nums">
				{formatMoment(event.starts_at, zone, { timeStyle: 'short' })},
				{count}
				{count === 1 ? 'value' : 'values'}
			</div>
		</div>
		{#if host.can('checkins.use')}
			<a class="link self-center" href={host.href(`/history/rounds/${event.round.id}`)}>
				Open the check-in
			</a>
		{/if}
	{:else}
		<div class="list-col-grow min-w-0">
			<div class="font-medium">{event.title}</div>
			<div class="meta">{sourceLabel(event.source)}</div>
		</div>
	{/if}
</li>
