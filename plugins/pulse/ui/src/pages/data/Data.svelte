<script lang="ts">
	import {
		failureMessage,
		formatMoment,
		today,
		type PluginHost,
		type RouteParams
	} from '@maroid/plugin-sdk';
	import { createPager, Pagination } from '@maroid/ui';
	import { untrack } from 'svelte';

	import '../../app.css';
	import {
		createPulseApi,
		type CalendarEvent,
		type Day,
		type DayRange,
		type EventDay,
		type EventDayPage,
		type HealthMetric,
		type Question,
		type Value
	} from '../../api';
	import DayGrid from '../../lib/DayGrid.svelte';
	import { addDays, formatDay } from '../../lib/days';
	import DetailDialog from '../../lib/DetailDialog.svelte';
	import EventItem from '../../lib/EventItem.svelte';
	import { countGrid, questionGrid, type GridView } from '../../lib/grid';
	import OffPanel from '../../lib/OffPanel.svelte';
	import { readAll } from '../../lib/pages';
	import { createPulseState, scheduleZone } from '../../lib/pulse.svelte';
	import Sources from '../../lib/Sources.svelte';
	import {
		choicesOf,
		isFlightEvent,
		isSwarmEvent,
		mapLink,
		numberOf,
		placeText,
		scaleOf,
		staleText,
		TYPE_LABELS,
		valueText,
		weatherText
	} from '../../lib/text';
	import ZoneHeader from '../../lib/ZoneHeader.svelte';
	import DayChart from './DayChart.svelte';

	const RANGES = [7, 30, 365];
	const CHARTED = new Set(['scale', 'number', 'boolean']);
	const SOURCES = {
		swarm: { source: 'swarm', title: 'Swarm', noun: ['check-in', 'check-ins'] },
		flights: { source: 'jetlovers', title: 'Flights', noun: ['flight', 'flights'] }
	} as const;

	type Feed = keyof typeof SOURCES;
	type Load = 'loading' | 'ready' | 'error';

	let { host, params = {} }: { host: PluginHost; params?: RouteParams } = $props();

	const api = $derived(createPulseApi(host));
	const zone = $derived(scheduleZone(host));
	const pulse = createPulseState(() => host);

	let questions = $state<Question[]>([]);
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let selected = $state<Question | null>(null);
	let span = $state(30);
	let days = $state<Day[]>([]);
	let failure = $state<string | null>(null);
	let metrics = $state<HealthMetric[]>([]);

	const canEvents = $derived(host.can('events.read'));
	const todayDate = $derived(today(zone));
	const currentYear = $derived(Number(todayDate.slice(0, 4)));

	let year = $state(0);
	let feed = $state<Feed | null>(null);
	let activity = $state<EventDay[]>([]);
	let activityStatus = $state<Load>('loading');
	let firstDate = $state<string | null>(null);
	let sources = $state<string[]>([]);
	let yearDays = $state<Day[]>([]);
	let yearStatus = $state<Load>('loading');
	let latestActivity = 0;
	let latestYear = 0;

	const yearRange = $derived<DayRange>({ from: `${year}-01-01`, to: `${year}-12-31` });
	const firstYear = $derived(firstDate ? Number(firstDate.slice(0, 4)) : currentYear);
	const feeds = $derived(
		(Object.keys(SOURCES) as Feed[]).filter((key) => sources.includes(SOURCES[key].source))
	);

	const activityGrid = $derived(
		countGrid(
			year,
			activity.map((day) => ({
				date: day.date,
				count: Object.values(day.counts).reduce((sum, count) => sum + count, 0)
			})),
			['activity', 'activities']
		)
	);

	const sourceGrid = $derived.by((): GridView | null => {
		if (feed !== null) {
			const source = SOURCES[feed].source;

			return countGrid(
				year,
				activity
					.filter((day) => (day.counts[source] ?? 0) > 0)
					.map((day) => ({ date: day.date, count: day.counts[source] })),
				[...SOURCES[feed].noun]
			);
		}

		if (selected === null) {
			return null;
		}

		const scale = scaleOf(selected);
		const number = numberOf(selected);

		return questionGrid(
			year,
			{
				type: selected.type,
				min: scale?.min ?? number?.min,
				max: scale?.max ?? number?.max,
				unit: number?.unit,
				choices: selected.type === 'choice' ? choicesOf(selected) : undefined
			},
			yearDays
		);
	});

	let dialog = $state<ReturnType<typeof DetailDialog>>();
	let pickedDate = $state('');
	let pickedLabel = $state('');
	let pickStatus = $state<Load>('loading');
	let pickedEvents = $state<CalendarEvent[]>([]);
	let pickedValues = $state<Value[]>([]);
	let pickedQuestion = $state<Question | null>(null);
	let retryPick: () => void = () => {};
	let latestPick = 0;

	const staleMetric = $derived(
		metrics.find((metric) => metric.stale && metric.question.id === selected?.id)
	);

	const range = $derived<DayRange>({ from: addDays(today(zone), 1 - span), to: today(zone) });
	const values = createPager((link?: string) =>
		selected === null ? Promise.resolve(null) : api.questions.values(selected.id, range, link)
	);

	const holdsHealth = $derived(
		values.page?.items.some((value) => value.source === 'apple_health') ?? false
	);

	async function loadQuestions(): Promise<void> {
		status = 'loading';

		try {
			const [active, archived] = await Promise.all([
				readAll((link) => api.questions.list(false, link)),
				readAll((link) => api.questions.list(true, link))
			]);
			questions = [...active, ...archived];
			status = 'ready';
			selectFromRoute();
		} catch {
			status = 'error';
		}
	}

	async function loadSelected(): Promise<void> {
		if (selected === null) {
			return;
		}

		failure = null;
		days = [];
		void values.reload();

		if (!CHARTED.has(selected.type)) {
			return;
		}

		try {
			const question = selected.id;
			days = await readAll((link) => api.questions.days(question, range, link));
		} catch (error) {
			failure = failureMessage(error, 'The chart did not load. Try again.');
		}
	}

	async function loadActivity(): Promise<void> {
		if (!canEvents) {
			activityStatus = 'ready';

			return;
		}

		const request = ++latestActivity;
		const range = yearRange;
		activityStatus = 'loading';

		try {
			const last: { page: EventDayPage | null } = { page: null };
			const days = await readAll(async (link) => {
				last.page = await api.events.days(range, link);

				return last.page;
			});
			if (request !== latestActivity) {
				return;
			}

			activity = days;
			firstDate = last.page?.first_date ?? null;
			sources = last.page?.sources ?? [];
			activityStatus = 'ready';
		} catch {
			if (request === latestActivity) {
				activityStatus = 'error';
			}
		}
	}

	async function loadYearDays(): Promise<void> {
		if (selected === null) {
			return;
		}

		const request = ++latestYear;
		const question = selected.id;
		const range = yearRange;
		yearStatus = 'loading';

		try {
			const days = await readAll((link) => api.questions.days(question, range, link));
			if (request === latestYear) {
				yearDays = days;
				yearStatus = 'ready';
			}
		} catch {
			if (request === latestYear) {
				yearStatus = 'error';
			}
		}
	}

	function setYear(next: number): void {
		year = next;
		activity = [];
		yearDays = [];
		void loadActivity();
		void loadYearDays();
	}

	async function pick(date: string, label: string, read: () => Promise<void>): Promise<void> {
		const request = ++latestPick;
		pickedDate = date;
		pickedLabel = label;
		pickStatus = 'loading';
		pickedEvents = [];
		pickedValues = [];
		retryPick = () => void pick(date, label, read);
		dialog?.show();

		try {
			await read();
			if (request === latestPick) {
				pickStatus = 'ready';
			}
		} catch {
			if (request === latestPick) {
				pickStatus = 'error';
			}
		}
	}

	function pickEvents(date: string, only?: Feed): void {
		const request = latestPick + 1;
		const keep = (event: CalendarEvent) =>
			only === 'swarm' ? isSwarmEvent(event) : only === 'flights' ? isFlightEvent(event) : true;

		void pick(date, only ? SOURCES[only].title : 'Activity', async () => {
			const answer = await api.events.list({ from: date, to: date });
			if (request === latestPick) {
				pickedEvents = (answer?.items ?? []).filter(keep);
			}
		});
	}

	function pickValues(date: string): void {
		if (selected === null) {
			return;
		}

		const question = selected;
		const request = latestPick + 1;
		pickedQuestion = question;

		void pick(date, question.prompt, async () => {
			const values = await readAll((link) =>
				api.questions.values(question.id, { from: date, to: date }, link)
			);
			if (request === latestPick) {
				pickedValues = values.reverse();
			}
		});
	}

	async function loadMetrics(): Promise<void> {
		try {
			metrics = (await api.health.get())?.metrics ?? [];
		} catch {
			metrics = [];
		}
	}

	function selectFromRoute(): void {
		if (params.question === 'swarm' || params.question === 'flights') {
			feed = params.question;
			selected = null;
			host.setTitle(SOURCES[feed].title);

			return;
		}

		feed = null;
		if (params.question === undefined || status !== 'ready') {
			return;
		}

		const named = questions.find((question) => question.id === params.question);
		host.setTitle(named?.prompt ?? 'Not found');
		if (named && named.id !== selected?.id) {
			choose(named);
		}
	}

	function choose(question: Question): void {
		selected = question;
		yearDays = [];
		void loadSelected();
		void loadYearDays();
	}

	function setSpan(next: number): void {
		span = next;
		void loadSelected();
	}

	function moment(value: string): string {
		return formatMoment(value, zone, { dateStyle: 'medium', timeStyle: 'short' });
	}

	function valueMoment(value: Value): string {
		return value.date ? formatDay(value.date) : moment(value.occurred_at);
	}

	$effect(() => {
		untrack(() => {
			year = currentYear;
			void loadActivity();
			void loadQuestions();
			void loadMetrics();
			void pulse.load();
		});
	});

	$effect(() => {
		void params.question;
		untrack(selectFromRoute);
	});
</script>

<div>
	<ZoneHeader {host} title="Data" lead="Your answers, one question at a time.">
		{#snippet actions()}
			{#if year > 0}
				<div class="join" role="group" aria-label="Year">
					<button
						type="button"
						class="btn btn-sm join-item"
						disabled={year <= Math.min(firstYear, currentYear)}
						onclick={() => setYear(year - 1)}
					>
						<span aria-hidden="true">‹</span><span class="sr-only">Previous year</span>
					</button>
					<span class="btn btn-sm join-item pointer-events-none tabular-nums" aria-live="polite">
						{year}
					</span>
					<button
						type="button"
						class="btn btn-sm join-item"
						disabled={year >= currentYear}
						onclick={() => setYear(year + 1)}
					>
						<span aria-hidden="true">›</span><span class="sr-only">Next year</span>
					</button>
				</div>
			{/if}
		{/snippet}
	</ZoneHeader>

	{#if pulse.enabled === false}
		<OffPanel {host} />
	{/if}

	{#if canEvents}
		<section class="panel mb-6 p-4" aria-labelledby="activity-title">
			<h2 id="activity-title" class="mb-3 font-medium">All activity in {year}</h2>
			{#if activityStatus === 'error'}
				<div role="alert" class="alert alert-error alert-soft">
					<span>Failed to load the activity.</span>
					<button type="button" class="btn btn-sm" onclick={() => loadActivity()}>Retry</button>
				</div>
			{:else if activityStatus === 'loading' && activity.length === 0}
				<span class="skeleton block h-28 w-full" aria-hidden="true"></span>
			{:else}
				<DayGrid
					label="All activity in {year}"
					{year}
					today={todayDate}
					cells={activityGrid.cells}
					legend={activityGrid.legend}
					ends={activityGrid.ends}
					total={activityGrid.total}
					onpick={(date) => pickEvents(date)}
				/>
			{/if}
		</section>
	{/if}

	{#if status === 'loading'}
		<div class="flex flex-col gap-2" aria-hidden="true">
			{#each [0, 1, 2] as i (i)}
				<span class="skeleton h-12 w-full"></span>
			{/each}
		</div>
	{:else if status === 'error'}
		<div role="alert" class="alert alert-error alert-soft">
			<span>Failed to load the questions.</span>
			<button type="button" class="btn btn-sm" onclick={() => loadQuestions()}>Retry</button>
		</div>
	{:else if questions.length === 0 && feeds.length === 0}
		<div class="empty-state">You have no question yet.</div>
	{:else}
		<ul class="list panel mb-6">
			{#each questions as question (question.id)}
				<li>
					<a
						class={[
							'list-row w-full items-center text-left',
							selected?.id === question.id && 'bg-base-200'
						]}
						href={host.href(`/data/${question.id}`)}
						aria-current={selected?.id === question.id ? 'page' : undefined}
					>
						<div class="list-col-grow">
							<div class="font-medium">
								{question.prompt}
								{#if question.archived}<span class="badge badge-ghost badge-sm ml-1">
										Archived
									</span>{/if}
							</div>
							<div class="meta">
								{TYPE_LABELS[question.type]},
								{question.value_count}
								{question.value_count === 1 ? 'value' : 'values'}
							</div>
						</div>
						{#if question.latest}
							<div class="text-right">
								<div class="tabular-nums">{valueText(question, question.latest)}</div>
								<div class="meta">{valueMoment(question.latest)}</div>
							</div>
						{/if}
					</a>
				</li>
			{/each}
			{#each feeds as key (key)}
				<li>
					<a
						class={['list-row w-full items-center text-left', feed === key && 'bg-base-200']}
						href={host.href(`/data/${key}`)}
						aria-current={feed === key ? 'page' : undefined}
					>
						<div class="list-col-grow">
							<div class="font-medium">{SOURCES[key].title}</div>
							<div class="meta">The {SOURCES[key].noun[1]} of each day</div>
						</div>
					</a>
				</li>
			{/each}
		</ul>

		{#if feed !== null && canEvents && sourceGrid}
			<section class="panel p-4" aria-labelledby="feed-title">
				<h2 id="feed-title" class="mb-3 font-medium">{SOURCES[feed].title} in {year}</h2>
				{#if activityStatus === 'error'}
					<div role="alert" class="alert alert-error alert-soft">
						<span>Failed to load the {SOURCES[feed].noun[1]}.</span>
						<button type="button" class="btn btn-sm" onclick={() => loadActivity()}>Retry</button>
					</div>
				{:else}
					{@const shown = feed}
					<DayGrid
						label="{SOURCES[shown].title} in {year}"
						{year}
						today={todayDate}
						cells={sourceGrid.cells}
						legend={sourceGrid.legend}
						ends={sourceGrid.ends}
						total={sourceGrid.total}
						onpick={(date) => pickEvents(date, shown)}
					/>
				{/if}
			</section>
		{/if}

		{#if selected}
			{@const question = selected}
			<section class="panel p-4">
				<h2 class="mb-3 font-medium">{question.prompt} in {year}</h2>
				{#if yearStatus === 'error'}
					<div role="alert" class="alert alert-error alert-soft mb-6">
						<span>Failed to load the days of {year}.</span>
						<button type="button" class="btn btn-sm" onclick={() => loadYearDays()}>Retry</button>
					</div>
				{:else if yearStatus === 'loading' && yearDays.length === 0}
					<span class="skeleton mb-6 block h-28 w-full" aria-hidden="true"></span>
				{:else if sourceGrid}
					<div class="mb-6">
						<DayGrid
							label="{question.prompt} in {year}"
							{year}
							today={todayDate}
							cells={sourceGrid.cells}
							legend={sourceGrid.legend}
							ends={sourceGrid.ends}
							total={sourceGrid.total}
							onpick={pickValues}
						/>
					</div>
				{/if}

				<div class="mb-4 flex flex-wrap items-center gap-2">
					<h3 class="grow font-medium">Values</h3>
					<div class="join" role="group" aria-label="Period">
						{#each RANGES as count (count)}
							<button
								type="button"
								class={['btn btn-sm join-item', span === count && 'btn-active']}
								aria-pressed={span === count}
								onclick={() => setSpan(count)}
							>
								{count} days
							</button>
						{/each}
					</div>
				</div>

				{#if failure}
					<div role="alert" class="alert alert-error alert-soft mb-4">
						<span>{failure}</span>
					</div>
				{/if}

				{#if staleMetric}
					<div role="alert" class="alert alert-warning alert-soft mb-4">
						<span>{staleText(staleMetric.key)}</span>
					</div>
				{/if}

				{#if CHARTED.has(question.type) && days.length > 0}
					<div class="mb-6">
						<DayChart {question} {days} />
					</div>
				{/if}

				{#if values.status === 'loading' && values.page === null}
					<span class="skeleton block h-24 w-full" aria-hidden="true"></span>
				{:else if values.status === 'error'}
					<div role="alert" class="alert alert-error alert-soft">
						<span>Failed to load the values.</span>
						<button type="button" class="btn btn-sm" onclick={() => values.reload()}>Retry</button>
					</div>
				{:else if values.page?.items.length === 0}
					<div class="empty-state">No value in these {span} days.</div>
				{:else}
					<div class="overflow-x-auto">
						<table class="table-zebra table">
							<thead>
								<tr>
									<th>Moment</th>
									{#if question.type === 'location'}
										<th>Place</th>
										<th>Weather</th>
										<th>Coordinates</th>
										<th><span class="sr-only">Map</span></th>
									{:else}
										<th>Value</th>
									{/if}
								</tr>
							</thead>
							<tbody>
								{#each values.page?.items ?? [] as value (value.id)}
									<tr>
										<td class="whitespace-nowrap tabular-nums">{valueMoment(value)}</td>
										{#if question.type === 'location'}
											<td>{placeText(value)}</td>
											<td class="whitespace-nowrap tabular-nums">{weatherText(value)}</td>
											<td class="whitespace-nowrap tabular-nums">{valueText(question, value)}</td>
											<td class="text-right">
												<a
													class="link"
													href={mapLink(value)}
													target="_blank"
													rel="noopener noreferrer"
												>
													Open the map
												</a>
											</td>
										{:else}
											<td class="tabular-nums">{valueText(question, value)}</td>
										{/if}
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
					<Pagination pager={values} class="mt-4 ml-auto w-fit" />
					{#if question.type === 'location'}
						<Sources {api} />
					{:else if holdsHealth}
						<Sources {api} located={false} appleHealth />
					{/if}
				{/if}
			</section>
		{/if}
	{/if}

	<DetailDialog bind:this={dialog} label="{pickedLabel}, {pickedDate ? formatDay(pickedDate) : ''}">
		<h3 class="mb-2 font-medium">
			{pickedLabel}
			<span class="meta font-normal">{pickedDate ? formatDay(pickedDate) : ''}</span>
		</h3>
		{#if pickStatus === 'loading'}
			<span class="skeleton block h-24 w-full" aria-hidden="true"></span>
		{:else if pickStatus === 'error'}
			<div role="alert" class="alert alert-error alert-soft">
				<span>Failed to load the day.</span>
				<button type="button" class="btn btn-sm" onclick={() => retryPick()}>Retry</button>
			</div>
		{:else if pickedValues.length > 0 && pickedQuestion}
			{@const question = pickedQuestion}
			<ul class="list">
				{#each pickedValues as value (value.id)}
					<li class="list-row items-center">
						<div class="list-col-grow min-w-0">
							<div class="font-medium tabular-nums">{valueText(question, value)}</div>
							<div class="meta tabular-nums">{valueMoment(value)}</div>
						</div>
						{#if value.round_id}
							<a class="link" href={host.href(`/history/rounds/${value.round_id}`)}>
								Open the check-in
							</a>
						{/if}
					</li>
				{/each}
			</ul>
		{:else if pickedEvents.length > 0}
			<ul class="list">
				{#each pickedEvents as event (event.id)}
					<EventItem {event} {zone} {host} />
				{/each}
			</ul>
		{:else}
			<p>Nothing on this day.</p>
		{/if}
	</DetailDialog>
</div>
