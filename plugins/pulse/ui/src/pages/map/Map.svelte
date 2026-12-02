<script lang="ts">
	import { ApiError, formatMoment, today, type PluginHost } from '@maroid/plugin-sdk';
	import { untrack } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';

	import '../../app.css';
	import {
		createPulseApi,
		type DayRange,
		type Flight,
		type Location,
		type Sources
	} from '../../api';
	import { addDays, formatSpan } from '../../lib/days';
	import FlightItem from '../../lib/FlightItem.svelte';
	import { createMap, FLIGHT_SOURCE, type LocationMap } from '../../lib/map';
	import OffPanel from '../../lib/OffPanel.svelte';
	import PeriodBar from '../../lib/PeriodBar.svelte';
	import { createPulseState, scheduleZone } from '../../lib/pulse.svelte';
	import SourcesNote from '../../lib/Sources.svelte';
	import SwarmItem from '../../lib/SwarmItem.svelte';
	import { coordinates, flightTitle, placeText, sourceLabel, weatherText } from '../../lib/text';
	import ZoneHeader from '../../lib/ZoneHeader.svelte';

	const RANGES = [7, 30, 365];
	const LOCATIONS_MAX = 10_000;

	let { host }: { host: PluginHost } = $props();

	const api = $derived(createPulseApi(host));
	const zone = $derived(scheduleZone(host));
	const pulse = createPulseState(() => host);

	function lastDays(count: number): DayRange {
		const last = today(zone);

		return { from: addDays(last, 1 - count), to: last };
	}

	const opening = lastDays(30);
	let range = $state<DayRange | null>(opening);
	let requested: DayRange | null = opening;
	let from = $state(opening.from);
	let to = $state(opening.to);
	let rangeError = $state<string | null>(null);

	let element = $state<HTMLElement>();
	let sources = $state<Sources | null>(null);
	let sourcesStatus = $state<'loading' | 'ready' | 'error'>('loading');
	let locationMap: LocationMap | null = null;

	let locations = $state.raw<Location[]>([]);
	let flights = $state.raw<Flight[]>([]);
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let failure = $state<string | null>(null);
	let picked = $state.raw<Location[]>([]);
	let pickedFlights = $state.raw<Flight[]>([]);
	let latest = 0;

	const hidden = new SvelteSet<string>();
	const seen = new SvelteSet<string>();
	const layers = $derived([...seen].sort());
	const counts = $derived.by(() => {
		const total = locations.reduce(
			(sum, location) => sum.set(location.source, (sum.get(location.source) ?? 0) + 1),
			new Map<string, number>()
		);

		return flights.length > 0 ? total.set(FLIGHT_SOURCE, flights.length) : total;
	});

	const MOMENT_STYLE: Intl.DateTimeFormatOptions = { dateStyle: 'medium', timeStyle: 'short' };

	function moment(value: string): string {
		return formatMoment(value, zone, MOMENT_STYLE);
	}

	function nameOf(location: Location): string {
		return (
			location.checkin_name ?? location.swarm_checkin?.venue.name ?? sourceLabel(location.source)
		);
	}

	const holdsSwarm = $derived(locations.some((location) => location.swarm_checkin));

	function pick(next: Location[]): void {
		pickedFlights = [];
		picked = [...next].sort((a, b) => b.occurred_at.localeCompare(a.occurred_at));
	}

	function pickFlights(next: Flight[]): void {
		picked = [];
		pickedFlights = next;
	}

	function closePicked(): void {
		picked = [];
		pickedFlights = [];
	}

	async function loadSources(): Promise<void> {
		sourcesStatus = 'loading';

		try {
			sources = await api.sources.get();
			sourcesStatus = sources ? 'ready' : 'error';
		} catch {
			sourcesStatus = 'error';
		}
	}

	async function load(next: DayRange | null): Promise<void> {
		const request = ++latest;
		requested = next;
		status = 'loading';
		failure = null;

		try {
			const answer = await api.locations.list(next);
			if (request !== latest) {
				return;
			}

			const items = answer?.items ?? [];
			const drawn = answer?.flights ?? [];

			range = next;
			locations = items;
			flights = drawn;
			closePicked();
			for (const item of items) {
				seen.add(item.source);
			}
			if (drawn.length > 0) {
				seen.add(FLIGHT_SOURCE);
			}
			status = 'ready';
			locationMap?.fill(items, drawn, hidden);
		} catch (error) {
			if (request !== latest) {
				return;
			}

			status = 'error';
			failure =
				error instanceof ApiError && error.status === 422
					? `These days hold more than ${LOCATIONS_MAX.toLocaleString()} locations. Choose a shorter range.`
					: 'Failed to load the locations.';
		}
	}

	function apply(): void {
		if (from === '' || to === '') {
			rangeError = 'Choose the first and the last day.';
		} else if (from > to) {
			rangeError = 'The first day must not come after the last day.';
		} else {
			rangeError = null;
			void load({ from, to });
		}
	}

	function isSpan(count: number): boolean {
		const span = lastDays(count);

		return range !== null && range.from === span.from && range.to === span.to;
	}

	function setSpan(count: number): void {
		({ from, to } = lastDays(count));
		apply();
	}

	function setAll(): void {
		from = '';
		to = '';
		rangeError = null;
		void load(null);
	}

	function toggle(source: string): void {
		if (hidden.has(source)) {
			hidden.delete(source);
		} else {
			hidden.add(source);
		}

		picked = picked.filter((location) => !hidden.has(location.source));
		if (hidden.has(FLIGHT_SOURCE)) {
			pickedFlights = [];
		}
		locationMap?.hide(hidden);
	}

	$effect(() => {
		if (!element || !sources) {
			return;
		}

		// One formatter for every marker: a range of 5,000 values builds 5,000 titles.
		const titles = new Intl.DateTimeFormat(undefined, { ...MOMENT_STYLE, timeZone: zone });
		const created = createMap(element, sources.map, {
			label: (location) => `${nameOf(location)}, ${titles.format(new Date(location.occurred_at))}`,
			onpick: pick,
			flightLabel: flightTitle,
			onflights: pickFlights
		});
		locationMap = created;
		untrack(() => created.fill(locations, flights, hidden));

		return () => {
			created.remove();
			locationMap = null;
		};
	});

	$effect(() => {
		untrack(() => {
			void loadSources();
			void load(range);
			void pulse.load();
		});
	});
</script>

<div>
	<ZoneHeader {host} title="Map" lead="Where you answered, over the days you choose.">
		{#snippet actions()}
			<div class="flex flex-wrap items-center gap-2">
				<div class="join" role="group" aria-label="Period">
					{#each RANGES as count (count)}
						<button
							type="button"
							class={['btn btn-sm join-item', isSpan(count) && 'btn-active']}
							aria-pressed={isSpan(count)}
							onclick={() => setSpan(count)}
						>
							{count} days
						</button>
					{/each}
					<button
						type="button"
						class={['btn btn-sm join-item', range === null && 'btn-active']}
						aria-pressed={range === null}
						onclick={setAll}
					>
						All
					</button>
				</div>
				<label class="input input-sm w-auto">
					<span class="label">From</span>
					<input type="date" bind:value={from} max={to} onchange={apply} />
				</label>
				<label class="input input-sm w-auto">
					<span class="label">To</span>
					<input type="date" bind:value={to} min={from} onchange={apply} />
				</label>
			</div>
		{/snippet}
	</ZoneHeader>

	{#if pulse.enabled === false}
		<OffPanel {host} />
	{/if}

	{#if rangeError}
		<div role="alert" class="alert alert-warning alert-soft mb-4 max-w-xl">
			<span>{rangeError}</span>
		</div>
	{/if}

	{#if failure}
		<div role="alert" class="alert alert-error alert-soft mb-4 max-w-xl">
			<span>{failure}</span>
			<button type="button" class="btn btn-sm" onclick={() => load(requested)}>Retry</button>
		</div>
	{/if}

	<PeriodBar
		label={range ? formatSpan(range.from, range.to) : 'All days'}
		loading={status === 'loading'}
		loadingLabel="Loading the locations"
		sources={layers}
		{counts}
		{hidden}
		ontoggle={toggle}
	/>

	{#if status === 'ready' && locations.length === 0 && flights.length === 0}
		<p class="meta mb-2" role="status">No location falls in these days.</p>
	{/if}

	{#if sourcesStatus === 'error'}
		<div role="alert" class="alert alert-error alert-soft">
			<span>Failed to load the map.</span>
			<button type="button" class="btn btn-sm" onclick={() => loadSources()}>Retry</button>
		</div>
	{:else if sourcesStatus === 'loading'}
		<span class="skeleton block h-[calc(100svh-26rem)] min-h-[28rem] w-full" aria-hidden="true"
		></span>
	{:else}
		<div
			bind:this={element}
			class="panel isolate h-[calc(100svh-26rem)] min-h-[28rem] w-full overflow-hidden"
			role="region"
			aria-label="The map of your locations"
		></div>
	{/if}

	{#if pickedFlights.length > 0}
		<section class="panel mt-4" aria-live="polite">
			<div class="flex items-center gap-2 px-4 pt-3">
				<h2 class="grow font-medium">
					{pickedFlights.length === 1 ? 'One flight' : `${pickedFlights.length} flights here`}
				</h2>
				<button type="button" class="btn btn-ghost btn-sm" onclick={closePicked}>Close</button>
			</div>
			<ul class="list">
				{#each pickedFlights as flight (flight.id)}
					<li class="list-row items-start">
						<FlightItem {flight} />
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if picked.length > 0}
		<section class="panel mt-4" aria-live="polite">
			<div class="flex items-center gap-2 px-4 pt-3">
				<h2 class="grow font-medium">
					{picked.length === 1 ? 'One location' : `${picked.length} locations here`}
				</h2>
				<button type="button" class="btn btn-ghost btn-sm" onclick={closePicked}>Close</button>
			</div>
			<ul class="list">
				{#each picked as location (location.id)}
					{#if location.swarm_checkin}
						<li class="list-row items-start">
							<SwarmItem item={location.swarm_checkin} {zone} />
						</li>
					{:else}
						<li class="list-row items-center">
							<div class="list-col-grow">
								<div class="font-medium">{nameOf(location)}, {moment(location.occurred_at)}</div>
								<div>{placeText(location)}</div>
								<div class="meta tabular-nums">
									{weatherText(location)} · {coordinates(location)}
								</div>
							</div>
							{#if location.round_id}
								<a class="link" href={host.href(`/history/rounds/${location.round_id}`)}>
									Open the check-in
								</a>
							{/if}
						</li>
					{/if}
				{/each}
			</ul>
		</section>
	{/if}

	{#if sourcesStatus === 'ready'}
		<SourcesNote {api} swarm={holdsSwarm} jetlovers={flights.length > 0} />
	{/if}
</div>
