<script lang="ts">
	import {
		ApiError,
		formatMoment,
		PROBLEM_TYPE,
		type PluginHost,
		type RouteParams
	} from '@maroid/plugin-sdk';

	import '../../app.css';
	import { createPulseApi, type Question, type Round } from '../../api';
	import { readAll } from '../../lib/pages';
	import { scheduleZone } from '../../lib/pulse.svelte';
	import RoundItem from '../../lib/RoundItem.svelte';
	import Sources from '../../lib/Sources.svelte';
	import ZoneHeader from '../../lib/ZoneHeader.svelte';

	let { host, params = {} }: { host: PluginHost; params?: RouteParams } = $props();

	const api = $derived(createPulseApi(host));
	const zone = $derived(scheduleZone(host));

	let round = $state<Round | null>(null);
	let questions = $state(new Map<string, Question>());
	let status = $state<'loading' | 'ready' | 'missing' | 'error'>('loading');
	let latest = 0;

	const showsLocation = $derived(
		round?.questions.some(
			(asked) => asked.value && questions.get(asked.question_id)?.type === 'location'
		) ?? false
	);

	async function load(id: string): Promise<void> {
		const request = ++latest;
		status = 'loading';

		try {
			const [loaded, active, archived] = await Promise.all([
				api.rounds.get(id),
				readAll((link) => api.questions.list(false, link)),
				readAll((link) => api.questions.list(true, link))
			]);
			if (request !== latest || loaded === null) {
				return;
			}

			round = loaded;
			questions = new Map([...active, ...archived].map((question) => [question.id, question]));
			status = 'ready';
			host.setTitle(
				`${loaded.checkin_name}, ${formatMoment(loaded.occurrence_at, zone, { dateStyle: 'medium' })}`
			);
		} catch (error) {
			if (request !== latest) {
				return;
			}

			if (error instanceof ApiError && error.is(PROBLEM_TYPE.notFound)) {
				status = 'missing';
				host.setTitle('Not found');

				return;
			}

			status = 'error';
		}
	}

	$effect(() => {
		void load(params.round ?? '');
	});
</script>

<div class="max-w-3xl">
	{#if status === 'missing'}
		<header class="page-header">
			<div>
				<h1 class="page-title">Not found</h1>
				<p class="page-lead">Pulse holds no check-in of yours at this address.</p>
			</div>
		</header>
		<a class="btn btn-sm" href={host.href('/history')}>History</a>
	{:else}
		<ZoneHeader {host} title="Check-in" lead="One check-in that pulse sent, with its answers." />

		{#if status === 'loading'}
			<span class="skeleton h-32 w-full" aria-hidden="true"></span>
		{:else if status === 'error' || round === null}
			<div role="alert" class="alert alert-error alert-soft">
				<span>Failed to load the check-in.</span>
				<button type="button" class="btn btn-sm" onclick={() => load(params.round ?? '')}>
					Retry
				</button>
			</div>
		{:else}
			<ul class="list panel">
				<RoundItem {round} {questions} {zone} />
			</ul>
			<a class="btn btn-sm mt-4" href={host.href('/history')}>History</a>
			{#if showsLocation}
				<Sources {api} />
			{/if}
		{/if}
	{/if}
</div>
