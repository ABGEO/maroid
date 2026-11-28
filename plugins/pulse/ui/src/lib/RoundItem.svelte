<script lang="ts" module>
	import type { RoundQuestion, RoundState } from '../api';

	export const STATES: Record<RoundState, { label: string; badge: string }> = {
		offered: { label: 'Waiting to start', badge: 'badge-info' },
		started: { label: 'In progress', badge: 'badge-info' },
		done: { label: 'Done', badge: 'badge-success' },
		declined: { label: 'Declined', badge: 'badge-ghost' },
		expired: { label: 'Expired', badge: 'badge-warning' }
	};

	const OUTCOMES: Record<Exclude<RoundQuestion['state'], 'answered'>, string> = {
		pending: 'Not asked',
		waiting: 'Waiting for the answer',
		skipped: 'Skipped',
		expired: 'Expired'
	};
</script>

<script lang="ts">
	import { formatMoment } from '@maroid/plugin-sdk';

	import type { Question, Round } from '../api';
	import { mapLink, placeText, valueText, weatherText } from './text';

	let {
		round,
		questions,
		zone,
		open = true,
		ontoggle
	}: {
		round: Round;
		questions: Map<string, Question>;
		zone: string;
		open?: boolean;
		ontoggle?: () => void;
	} = $props();

	const answered = $derived(
		round.questions.filter((question) => question.state === 'answered').length
	);

	function outcome(asked: RoundQuestion): string {
		const question = questions.get(asked.question_id);

		if (asked.state !== 'answered') {
			return OUTCOMES[asked.state];
		}

		return question && asked.value ? valueText(question, asked.value) : '';
	}
</script>

{#snippet summary()}
	<span class="meta whitespace-nowrap tabular-nums">
		{formatMoment(round.occurrence_at, zone, { dateStyle: 'medium', timeStyle: 'short' })}
	</span>
	<span class="list-col-grow font-medium">{round.checkin_name}</span>
	<span class={['badge badge-soft badge-sm', STATES[round.state].badge]}>
		{STATES[round.state].label}
	</span>
	{#if round.state !== 'declined'}
		<span class="meta whitespace-nowrap tabular-nums">
			{answered} of {round.questions.length} answered
		</span>
	{/if}
{/snippet}

<li>
	{#if ontoggle}
		<button
			type="button"
			class="list-row w-full items-center text-left"
			aria-expanded={open}
			aria-controls={open ? `round-${round.id}` : undefined}
			onclick={ontoggle}
		>
			<svg
				class={['size-4 shrink-0 transition-transform', open && 'rotate-90']}
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
				stroke-linecap="round"
				stroke-linejoin="round"
				aria-hidden="true"
			>
				<path d="m9 18 6-6-6-6" />
			</svg>
			{@render summary()}
		</button>
	{:else}
		<div class="list-row items-center">
			{@render summary()}
		</div>
	{/if}
	{#if open}
		<ol id="round-{round.id}" class="border-base-300 mx-4 mb-3 border-t pt-2">
			{#each round.questions as asked, index (asked.question_id)}
				{@const question = questions.get(asked.question_id)}
				<li class="flex items-baseline gap-3 py-1.5 text-sm">
					<span class="meta w-4 shrink-0 text-right tabular-nums">{index + 1}</span>
					<span class="grow">{question?.prompt ?? 'A deleted question'}</span>
					<span class={['text-right', asked.state === 'answered' ? 'tabular-nums' : 'meta']}>
						{outcome(asked)}
						{#if question?.type === 'location' && asked.value}
							<a
								class="link ml-2"
								href={mapLink(asked.value)}
								target="_blank"
								rel="noopener noreferrer"
							>
								Open the map
							</a>
							<span class="meta block">
								{placeText(asked.value)} · {weatherText(asked.value)}
							</span>
						{/if}
					</span>
				</li>
			{/each}
		</ol>
	{/if}
</li>
