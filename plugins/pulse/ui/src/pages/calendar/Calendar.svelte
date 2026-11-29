<script lang="ts">
	import {
		ApiError,
		PROBLEM_TYPE,
		today,
		type PluginHost,
		type RouteParams
	} from '@maroid/plugin-sdk';
	import { untrack } from 'svelte';

	import '../../app.css';
	import {
		createPulseApi,
		type CalendarEvent,
		type DayRange,
		type RoundEvent,
		type Question,
		type Round
	} from '../../api';
	import {
		addressOf,
		createCalendar,
		firstOf,
		periodLinks,
		readAddress,
		VIEWS,
		type CalendarView,
		type EventCalendar
	} from '../../lib/calendar';
	import { hiddenSources } from '../../lib/calendar.svelte';
	import OffPanel from '../../lib/OffPanel.svelte';
	import { readAll } from '../../lib/pages';
	import { createPulseState, scheduleZone } from '../../lib/pulse.svelte';
	import RoundItem from '../../lib/RoundItem.svelte';
	import { eventTitle, isRoundEvent, sourceLabel } from '../../lib/text';
	import ZoneHeader from '../../lib/ZoneHeader.svelte';

	const VIEW_LABELS: Record<CalendarView, string> = { month: 'Month', week: 'Week', day: 'Day' };

	let { host, params = {} }: { host: PluginHost; params?: RouteParams } = $props();

	const api = $derived(createPulseApi(host));
	const zone = $derived(scheduleZone(host));
	const pulse = createPulseState(() => host);

	const period = $derived(readAddress(params, today(zone)));
	const links = $derived(periodLinks(period));
	const todayPeriod = $derived({ view: period.view, date: firstOf(period.view, today(zone)) });
	const holdsToday = $derived(todayPeriod.date === period.date);

	let element = $state<HTMLElement>();
	let grid: EventCalendar | null = null;
	let range = $state<DayRange | null>(null);
	let title = $state('');

	let events = $state.raw<CalendarEvent[]>([]);
	let sources = $state.raw<string[]>([]);
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let latest = 0;

	const shown = $derived(events.filter((event) => !hiddenSources.has(event.source)));
	const counts = $derived(
		events.reduce(
			(total, event) => total.set(event.source, (total.get(event.source) ?? 0) + 1),
			new Map<string, number>()
		)
	);

	let dialog = $state<HTMLDialogElement>();
	let picked = $state<Round | null>(null);
	let pickStatus = $state<'idle' | 'loading' | 'ready' | 'missing' | 'error'>('idle');
	let pickedRoundID = '';
	let questions = $state(new Map<string, Question>());
	let questionsRead = false;
	let latestPick = 0;

	async function load(next: DayRange): Promise<void> {
		const request = ++latest;
		status = 'loading';

		try {
			const answer = await api.events.list(next);
			if (request !== latest) {
				return;
			}

			events = answer?.items ?? [];
			sources = [...(answer?.sources ?? [])].sort();
			status = 'ready';
		} catch {
			if (request === latest) {
				status = 'error';
			}
		}
	}

	function toggle(source: string): void {
		if (hiddenSources.has(source)) {
			hiddenSources.delete(source);
		} else {
			hiddenSources.add(source);
		}
	}

	async function readQuestions(): Promise<void> {
		if (questionsRead) {
			return;
		}

		const [active, archived] = await Promise.all([
			readAll((link) => api.questions.list(false, link)),
			readAll((link) => api.questions.list(true, link))
		]);
		questions = new Map([...active, ...archived].map((question) => [question.id, question]));
		questionsRead = true;
	}

	async function openRound(id: string): Promise<void> {
		const request = ++latestPick;
		pickedRoundID = id;
		picked = null;
		pickStatus = 'loading';
		dialog?.showModal();

		try {
			const [round] = await Promise.all([api.rounds.get(id), readQuestions()]);
			if (request !== latestPick) {
				return;
			}

			picked = round;
			pickStatus = round ? 'ready' : 'missing';
		} catch (error) {
			if (request !== latestPick) {
				return;
			}

			pickStatus =
				error instanceof ApiError && error.is(PROBLEM_TYPE.notFound) ? 'missing' : 'error';
		}
	}

	function opens(event: CalendarEvent): event is RoundEvent {
		return isRoundEvent(event) && host.can('checkins.use');
	}

	function pick(id: string): void {
		const event = events.find((candidate) => candidate.id === id);

		if (event && opens(event)) {
			void openRound(event.round.id);
		}
	}

	$effect(() => {
		if (!element) {
			return;
		}

		const created = untrack(() =>
			createCalendar(element as HTMLElement, {
				period,
				timeZone: zone,
				onrange: (from, to, label) => {
					title = label;
					host.setTitle(label);
					range = { from, to };
					void load(range);
				},
				onday: (date) => host.navigate(addressOf({ view: 'day', date })),
				onpick: pick
			})
		);
		grid = created;

		return () => {
			created.remove();
			grid = null;
		};
	});

	$effect(() => {
		grid?.show(
			shown.map((event) => ({
				id: event.id,
				title: eventTitle(event),
				start: event.starts_at,
				className: opens(event) ? 'cursor-pointer' : ''
			}))
		);
	});

	$effect(() => {
		untrack(() => {
			void pulse.load();
		});
	});
</script>

<div>
	<ZoneHeader
		{host}
		title="Calendar"
		lead="What happened, on the days and the hours it happened."
	/>

	{#if pulse.enabled === false}
		<OffPanel {host} />
	{/if}

	<nav class="mb-4 flex flex-wrap items-center gap-2" aria-label="The period of the calendar">
		<div class="join">
			<a class="btn btn-sm join-item" href={host.href(addressOf(links.previous))}>Previous</a>
			<a class="btn btn-sm join-item" href={host.href(addressOf(todayPeriod))}>Today</a>
			<a class="btn btn-sm join-item" href={host.href(addressOf(links.next))}>Next</a>
		</div>
		<h2 class="grow font-medium" aria-live="polite">{title}</h2>
		{#if status === 'loading'}
			<span class="loading loading-spinner loading-sm" aria-label="Loading the events"></span>
		{/if}
		<div role="tablist" class="tabs tabs-box tabs-sm">
			{#each VIEWS as view (view)}
				<a
					role="tab"
					class={['tab', view === period.view && 'tab-active']}
					aria-selected={view === period.view}
					href={host.href(addressOf({ view, date: holdsToday ? today(zone) : period.date }))}
				>
					{VIEW_LABELS[view]}
				</a>
			{/each}
		</div>
	</nav>

	{#if status === 'error'}
		<div role="alert" class="alert alert-error alert-soft mb-4">
			<span>The events did not load.</span>
			<button type="button" class="btn btn-sm" onclick={() => range && load(range)}>Retry</button>
		</div>
	{/if}

	{#if sources.length > 0}
		<fieldset class="mb-4 flex flex-wrap gap-4">
			<legend class="sr-only">Sources</legend>
			{#each sources as source (source)}
				<label class="label cursor-pointer gap-2">
					<input
						type="checkbox"
						class="checkbox checkbox-sm checkbox-primary"
						checked={!hiddenSources.has(source)}
						onchange={() => toggle(source)}
					/>
					{sourceLabel(source)}
					<span class="badge badge-ghost badge-sm tabular-nums">{counts.get(source) ?? 0}</span>
				</label>
			{/each}
		</fieldset>
	{/if}

	{#if status === 'ready' && shown.length === 0}
		<p class="meta mb-2" role="status">No event falls in this period.</p>
	{/if}

	<div
		bind:this={element}
		class="calendar panel p-2"
		role="region"
		aria-label="Your calendar"
	></div>

	<dialog
		bind:this={dialog}
		class="modal"
		aria-label="Check-in"
		onclose={() => (pickStatus = 'idle')}
	>
		<div class="modal-box max-w-2xl">
			{#if pickStatus === 'loading'}
				<span class="skeleton block h-32 w-full" aria-hidden="true"></span>
			{:else if pickStatus === 'error'}
				<div role="alert" class="alert alert-error alert-soft">
					<span>Failed to load the check-in.</span>
					<button type="button" class="btn btn-sm" onclick={() => openRound(pickedRoundID)}>
						Retry
					</button>
				</div>
			{:else if pickStatus === 'missing'}
				<p>This check-in no longer exists.</p>
			{:else if picked}
				<ul class="list">
					<RoundItem round={picked} {questions} {zone} />
				</ul>
			{/if}
			<div class="modal-action">
				{#if picked}
					<a class="btn btn-sm" href={host.href(`/history/rounds/${picked.id}`)}>
						Open the check-in
					</a>
				{/if}
				<form method="dialog">
					<button class="btn btn-sm btn-primary">Close</button>
				</form>
			</div>
		</div>
		<form method="dialog" class="modal-backdrop">
			<button>Close</button>
		</form>
	</dialog>
</div>

<style>
	.calendar {
		--fc-classic-primary: var(--color-primary);
		--fc-classic-primary-foreground: var(--color-primary-content);
		--fc-classic-event: var(--color-primary);
		--fc-classic-event-contrast: var(--color-primary-content);
		--fc-classic-background-event: var(--color-success);
		--fc-classic-background-event-opacity: 15%;
		--fc-classic-background-event-foreground-opacity: 50%;
		--fc-classic-highlight: color-mix(in oklab, var(--color-primary) 15%, transparent);
		--fc-classic-today: color-mix(in oklab, var(--color-warning) 15%, transparent);
		--fc-classic-now: var(--color-error);
		--fc-classic-small-dot-width: 8px;
		--fc-classic-large-dot-width: 10px;
		--fc-classic-background: var(--color-base-100);
		--fc-classic-faint: color-mix(in oklab, var(--color-base-content) 4%, transparent);
		--fc-classic-muted: color-mix(in oklab, var(--color-base-content) 8%, transparent);
		--fc-classic-strong: color-mix(in oklab, var(--color-base-content) 14%, transparent);
		--fc-classic-foreground: var(--color-base-content);
		--fc-classic-faint-foreground: color-mix(in oklab, var(--color-base-content) 40%, transparent);
		--fc-classic-muted-foreground: color-mix(in oklab, var(--color-base-content) 60%, transparent);
		--fc-classic-border: var(--color-base-300);
		--fc-classic-strong-border: color-mix(in oklab, var(--color-base-content) 30%, transparent);
		--fc-classic-button: var(--color-neutral);
		--fc-classic-button-border: var(--color-neutral);
		--fc-classic-button-strong: var(--color-neutral);
		--fc-classic-button-strong-border: var(--color-neutral);
		--fc-classic-button-outline: color-mix(in oklab, var(--color-neutral) 50%, transparent);
		--fc-classic-button-foreground: var(--color-neutral-content);
	}
</style>
