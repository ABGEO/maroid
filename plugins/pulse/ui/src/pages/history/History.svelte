<script lang="ts">
	import type { PluginHost, RouteParams } from '@maroid/plugin-sdk';
	import { createPager, Pagination } from '@maroid/ui';
	import { untrack } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';

	import '../../app.css';
	import {
		createPulseApi,
		type Checkin,
		type Question,
		type Round,
		type RoundState
	} from '../../api';
	import OffPanel from '../../lib/OffPanel.svelte';
	import { readAll } from '../../lib/pages';
	import { createPulseState, scheduleZone } from '../../lib/pulse.svelte';
	import RoundItem, { STATES } from '../../lib/RoundItem.svelte';
	import Sources from '../../lib/Sources.svelte';
	import ZoneHeader from '../../lib/ZoneHeader.svelte';

	let { host, params = {} }: { host: PluginHost; params?: RouteParams } = $props();

	const api = $derived(createPulseApi(host));
	const zone = $derived(scheduleZone(host));
	const pulse = createPulseState(() => host);

	let checkinId = $state('');
	let roundState = $state<RoundState | ''>('');
	let questions = $state(new Map<string, Question>());
	let checkins = $state<Checkin[]>([]);
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	const opened = new SvelteSet<string>();

	function listRounds() {
		const filter = { checkin_id: checkinId || undefined, state: roundState || undefined };

		return createPager((link?: string) => api.rounds.list(filter, link));
	}

	let pager = $state(listRounds());
	const showsLocation = $derived(
		(pager.page?.items ?? []).some((round) =>
			round.questions.some(
				(asked) => asked.value && questions.get(asked.question_id)?.type === 'location'
			)
		)
	);

	async function loadReferences(): Promise<void> {
		status = 'loading';

		try {
			const [active, archived, listed] = await Promise.all([
				readAll((link) => api.questions.list(false, link)),
				readAll((link) => api.questions.list(true, link)),
				readAll((link) => api.checkins.list(link))
			]);
			questions = new Map([...active, ...archived].map((question) => [question.id, question]));
			checkins = listed;
			status = 'ready';
		} catch {
			status = 'error';
		}
	}

	function narrow(): void {
		opened.clear();
		pager = listRounds();
		void pager.reload();
	}

	function chooseCheckin(id: string): void {
		host.navigate(id === '' ? '/history' : `/history/${id}`);
	}

	function toggle(round: Round): void {
		if (opened.has(round.id)) {
			opened.delete(round.id);
		} else {
			opened.add(round.id);
		}
	}

	$effect(() => {
		const fromRoute = params.checkin ?? '';

		untrack(() => {
			checkinId = fromRoute;
			narrow();
		});
	});

	$effect(() => {
		untrack(() => {
			void loadReferences();
			void pulse.load();
		});
	});

	$effect(() => {
		if (params.checkin === undefined || status === 'loading') {
			return;
		}

		const named = checkins.find((checkin) => checkin.id === params.checkin);
		host.setTitle(named?.name ?? 'Not found');
	});
</script>

<div class="max-w-3xl">
	<ZoneHeader {host} title="History" lead="Every check-in that pulse sent, newest first." />

	{#if pulse.enabled === false}
		<OffPanel {host} />
	{/if}

	<div class="mb-4 flex flex-wrap gap-2">
		<select
			class="select select-sm w-auto"
			aria-label="Check-in"
			value={checkinId}
			onchange={(event) => chooseCheckin(event.currentTarget.value)}
		>
			<option value="">Every check-in</option>
			{#each checkins as checkin (checkin.id)}
				<option value={checkin.id}>{checkin.name}</option>
			{/each}
		</select>
		<select
			class="select select-sm w-auto"
			aria-label="State"
			bind:value={roundState}
			onchange={narrow}
		>
			<option value="">Every state</option>
			{#each Object.entries(STATES) as [value, state] (value)}
				<option {value}>{state.label}</option>
			{/each}
		</select>
	</div>

	{#if status === 'error'}
		<div role="alert" class="alert alert-error alert-soft">
			<span>Failed to load the questions and the check-ins.</span>
			<button type="button" class="btn btn-sm" onclick={() => loadReferences()}>Retry</button>
		</div>
	{:else if (status === 'loading' || pager.status === 'loading') && pager.page === null}
		<div class="flex flex-col gap-2" aria-hidden="true">
			{#each [0, 1, 2] as i (i)}
				<span class="skeleton h-12 w-full"></span>
			{/each}
		</div>
	{:else if pager.status === 'error'}
		<div role="alert" class="alert alert-error alert-soft">
			<span>Failed to load the history.</span>
			<button type="button" class="btn btn-sm" onclick={() => pager.reload()}>Retry</button>
		</div>
	{:else if pager.page?.items.length === 0}
		<div class="empty-state">
			{checkinId || roundState ? 'No check-in matches.' : 'No check-in has fired yet.'}
		</div>
	{:else}
		<ul class="list panel">
			{#each pager.page?.items ?? [] as round (round.id)}
				<RoundItem
					{round}
					{questions}
					{zone}
					open={opened.has(round.id)}
					ontoggle={() => toggle(round)}
				/>
			{/each}
		</ul>
		<Pagination {pager} class="mt-4 ml-auto w-fit" />
		{#if showsLocation}
			<Sources {api} />
		{/if}
	{/if}
</div>
