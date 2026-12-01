<script lang="ts">
	import { ApiError, createWriteIntent, failureMessage } from '@maroid/plugin-sdk';
	import { untrack } from 'svelte';

	import type { HealthMetric, HealthMetricPayload, PulseApi, Question } from '../../api';

	const MAX_KEY = 32;
	const KEY_PATTERN = '[a-z][a-z0-9_]{0,31}';

	let {
		api,
		metric,
		etag,
		questions,
		onsaved,
		oncancel
	}: {
		api: PulseApi;
		/** The metric to change. Absent for a new metric. */
		metric?: HealthMetric;
		etag?: string;
		/** The numbers that the metric can feed: not archived, and fed by no other metric. */
		questions: Question[];
		onsaved: () => void;
		oncancel: () => void;
	} = $props();

	const intent = createWriteIntent();

	// The form copies the metric once, when it opens.
	const initial = untrack(() => metric);

	let key = $state(initial?.key ?? '');
	let questionId = $state(initial?.question.id ?? '');
	let busy = $state(false);
	let failure = $state<string | null>(null);

	const validKey = $derived(new RegExp(`^${KEY_PATTERN}$`).test(key));

	function refusal(error: unknown): string {
		const field = error instanceof ApiError ? error.fields[0] : undefined;
		if (field?.pointer === '#/question_id') {
			return `The question ${field.detail}.`;
		}

		return failureMessage(error, 'The metric was not saved. Try again.');
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) {
			return;
		}

		busy = true;
		failure = null;

		const body: HealthMetricPayload = { key, question_id: questionId };

		try {
			if (metric) {
				await api.health.update(metric.id, body, etag);
			} else {
				await api.health.create(body, { idempotencyKey: intent.keyFor(body) });
				intent.settle();
			}

			onsaved();
		} catch (error) {
			failure = refusal(error);
		} finally {
			busy = false;
		}
	}
</script>

<form class="panel mb-6 flex flex-col gap-3 p-4" onsubmit={submit}>
	<h2 class="font-medium">{metric ? 'Edit the metric' : 'New metric'}</h2>

	{#if failure}
		<div role="alert" class="alert alert-error alert-soft">
			<span>{failure}</span>
		</div>
	{/if}

	<div class="flex flex-wrap items-start gap-3">
		<fieldset class="fieldset w-60">
			<legend class="fieldset-legend">Key</legend>
			<input
				class={['input w-full font-mono', key !== '' && !validKey && 'input-error']}
				aria-invalid={key !== '' && !validKey}
				placeholder="steps"
				maxlength={MAX_KEY}
				pattern={KEY_PATTERN}
				autocapitalize="off"
				autocomplete="off"
				spellcheck="false"
				bind:value={key}
				disabled={busy}
				required
			/>
			<p class="label whitespace-normal">a to z, 0 to 9, and _, with a letter first.</p>
		</fieldset>
		<fieldset class="fieldset grow">
			<legend class="fieldset-legend">Question</legend>
			<select class="select w-full" bind:value={questionId} disabled={busy} required>
				<option value="">Choose a number</option>
				{#each questions as question (question.id)}
					<option value={question.id}>{question.prompt}</option>
				{/each}
			</select>
			<p class="label whitespace-normal">
				{questions.length === 0
					? 'No number is free. Add one on the Questions page, and keep it out of the check-ins.'
					: 'A number that no check-in asks.'}
			</p>
		</fieldset>
	</div>

	{#if metric && questionId !== metric.question.id}
		<p class="meta">The values from Apple Health stay on "{metric.question.prompt}".</p>
	{/if}

	<div class="mt-1 flex items-center gap-2">
		<button
			type="submit"
			class="btn btn-primary btn-sm"
			disabled={busy || !validKey || questionId === ''}
		>
			{busy ? 'Saving…' : 'Save'}
		</button>
		<button type="button" class="btn btn-ghost btn-sm" onclick={oncancel}>Cancel</button>
	</div>
</form>
