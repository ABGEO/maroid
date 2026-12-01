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
		type Day,
		type DayRange,
		type HealthMetric,
		type Question,
		type Value
	} from '../../api';
	import { addDays, formatDay } from '../../lib/days';
	import OffPanel from '../../lib/OffPanel.svelte';
	import { readAll } from '../../lib/pages';
	import { createPulseState, scheduleZone } from '../../lib/pulse.svelte';
	import Sources from '../../lib/Sources.svelte';
	import {
		mapLink,
		placeText,
		staleText,
		TYPE_LABELS,
		valueText,
		weatherText
	} from '../../lib/text';
	import ZoneHeader from '../../lib/ZoneHeader.svelte';
	import DayChart from './DayChart.svelte';

	const RANGES = [7, 30, 365];
	const CHARTED = new Set(['scale', 'number', 'boolean']);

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
			days = (await api.questions.days(selected.id, range))?.items ?? [];
		} catch (error) {
			failure = failureMessage(error, 'The chart did not load. Try again.');
		}
	}

	async function loadMetrics(): Promise<void> {
		try {
			metrics = (await api.health.get())?.metrics ?? [];
		} catch {
			metrics = [];
		}
	}

	function selectFromRoute(): void {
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
		void loadSelected();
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
	<ZoneHeader {host} title="Data" lead="Your answers, one question at a time." />

	{#if pulse.enabled === false}
		<OffPanel {host} />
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
	{:else if questions.length === 0}
		<div class="empty-state">You have no question yet.</div>
	{:else}
		<ul class="list panel mb-6">
			{#each questions as question (question.id)}
				<li>
					<button
						type="button"
						class={[
							'list-row w-full items-center text-left',
							selected?.id === question.id && 'bg-base-200'
						]}
						aria-pressed={selected?.id === question.id}
						onclick={() => choose(question)}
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
					</button>
				</li>
			{/each}
		</ul>

		{#if selected}
			{@const question = selected}
			<section class="panel p-4">
				<div class="mb-4 flex flex-wrap items-center gap-2">
					<h2 class="grow font-medium">{question.prompt}</h2>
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
</div>
