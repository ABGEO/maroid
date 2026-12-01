<script lang="ts">
	import { failureMessage, formatMoment, type PluginHost } from '@maroid/plugin-sdk';
	import { ConfirmDialog } from '@maroid/ui';

	import '../../app.css';
	import { createPulseApi, type HealthMetric, type HealthState, type Question } from '../../api';
	import HealthSetup from '../../lib/HealthSetup.svelte';
	import { readAll } from '../../lib/pages';
	import { scheduleZone } from '../../lib/pulse.svelte';
	import { staleText } from '../../lib/text';
	import ZoneHeader from '../../lib/ZoneHeader.svelte';
	import MetricForm from './MetricForm.svelte';

	let { host }: { host: PluginHost } = $props();

	const api = $derived(createPulseApi(host));
	const zone = $derived(scheduleZone(host));

	let health = $state<HealthState | null>(null);
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let questions = $state<Question[]>([]);
	let asked = $state(new Set<string>());
	let form = $state<{ metric?: HealthMetric; etag?: string } | null>(null);
	let confirmDialog = $state<ReturnType<typeof ConfirmDialog>>();
	let busy = $state(false);
	let failure = $state<string | null>(null);

	/** The numbers that the open form can choose: the question of its metric, and each free one. */
	const choosable = $derived(
		questions.filter(
			(question) =>
				question.type === 'number' &&
				(question.id === form?.metric?.question.id ||
					(!asked.has(question.id) &&
						!health?.metrics.some((metric) => metric.question.id === question.id)))
		)
	);

	function moment(value: string): string {
		return formatMoment(value, zone, { dateStyle: 'medium', timeStyle: 'short' });
	}

	async function load(): Promise<void> {
		status = 'loading';

		try {
			health = await api.health.get();
			status = health ? 'ready' : 'error';
		} catch {
			status = 'error';
		}
	}

	async function loadQuestions(): Promise<void> {
		try {
			const [read, checkins] = await Promise.all([
				readAll((link) => api.questions.list(false, link)),
				readAll((link) => api.checkins.list(link))
			]);
			questions = read;
			asked = new Set(checkins.flatMap((checkin) => checkin.question_ids));
		} catch (error) {
			failure = failureMessage(error, 'The questions did not load. Reload the page.');
		}
	}

	async function edit(metric: HealthMetric): Promise<void> {
		failure = null;

		try {
			const read = await api.health.getMetric(metric.id);
			if (read !== null) {
				form = { metric: read.value, etag: read.etag };
			}
		} catch (error) {
			failure = failureMessage(error, 'The metric did not load. Try again.');
		}
	}

	async function remove(metric: HealthMetric): Promise<void> {
		const proceed = await confirmDialog?.ask(
			`${metric.key} goes, and the shortcut can no longer send it. The values stay on "${metric.question.prompt}".`,
			{ title: 'Delete this metric?', confirmLabel: 'Delete' }
		);
		if (!proceed || busy) {
			return;
		}

		busy = true;
		failure = null;

		try {
			await api.health.remove(metric.id);
			await load();
		} catch (error) {
			failure = failureMessage(error, 'The metric stays. Try again.');
		} finally {
			busy = false;
		}
	}

	function openData(event: MouseEvent, metric: HealthMetric): void {
		event.preventDefault();
		host.navigate(`/data/${metric.question.id}`);
	}

	function saved(): void {
		form = null;
		void load();
	}

	$effect(() => {
		void load();
		void loadQuestions();
	});
</script>

<div class="max-w-3xl">
	<ZoneHeader
		{host}
		title="Apple Health"
		lead="Which numbers a shortcut on your iPhone fills from Apple Health."
	>
		{#snippet actions()}
			{#if form === null}
				<button type="button" class="btn btn-primary btn-sm" onclick={() => (form = {})}>
					Add metric
				</button>
			{/if}
		{/snippet}
	</ZoneHeader>

	{#if failure}
		<div role="alert" class="alert alert-error alert-soft mb-4">
			<span>{failure}</span>
		</div>
	{/if}

	{#if form}
		<MetricForm
			{api}
			questions={choosable}
			metric={form.metric}
			etag={form.etag}
			onsaved={saved}
			oncancel={() => (form = null)}
		/>
	{/if}

	{#if status === 'loading' && health === null}
		<div class="flex flex-col gap-2" aria-hidden="true">
			{#each [0, 1] as i (i)}
				<span class="skeleton h-12 w-full"></span>
			{/each}
		</div>
	{:else if status === 'error' || health === null}
		<div role="alert" class="alert alert-error alert-soft">
			<span>Failed to load the metrics.</span>
			<button type="button" class="btn btn-sm" onclick={() => load()}>Retry</button>
		</div>
	{:else}
		{#if health.metrics.length === 0}
			<div class="empty-state">You have no metric.</div>
		{:else}
			<ul class="list panel">
				{#each health.metrics as metric (metric.id)}
					<li class="list-row items-center">
						<div class="list-col-grow">
							<div class="font-mono font-medium">{metric.key}</div>
							<div class="meta">
								<a
									class="link"
									href={host.href(`/data/${metric.question.id}`)}
									onclick={(event) => openData(event, metric)}
								>
									{metric.question.prompt}
								</a>{metric.question.archived ? ' (archived)' : ''},
								{metric.received_at ? `last value ${moment(metric.received_at)}` : 'No value yet'}
							</div>
							{#if metric.stale}
								<div role="alert" class="alert alert-warning alert-soft mt-2">
									<span>{staleText(metric.key)}</span>
								</div>
							{/if}
						</div>
						<button
							type="button"
							class="btn btn-ghost btn-sm"
							disabled={busy}
							onclick={() => edit(metric)}
						>
							Edit
						</button>
						<button
							type="button"
							class="btn btn-ghost btn-sm text-error"
							disabled={busy}
							onclick={() => remove(metric)}
						>
							Delete
						</button>
					</li>
				{/each}
			</ul>
		{/if}
		<HealthSetup pushUrl={health.push_url} {zone} metricKey={health.metrics[0]?.key} />
	{/if}
</div>

<ConfirmDialog bind:this={confirmDialog} />
