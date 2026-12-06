<script lang="ts">
	import { formatDay } from './days';
	import { yearWeeks, type GridCell, type LegendItem } from './grid';

	let {
		label,
		year,
		today,
		cells,
		legend,
		ends,
		total,
		onpick
	}: {
		label: string;
		year: number;
		today: string;
		cells: ReadonlyMap<string, GridCell>;
		legend: LegendItem[];
		/** The words at the two ends of a legend of shades: Less and More. */
		ends?: [string, string];
		total: string;
		onpick?: (date: string) => void;
	} = $props();

	const CELL_PX = 11;
	const STEP_PX = 13;

	const weeks = $derived(yearWeeks(year, today));
	const monthName = new Intl.DateTimeFormat(undefined, { month: 'short', timeZone: 'UTC' });

	let box = $state<HTMLDivElement>();

	$effect(() => {
		const index = weeks.findIndex((week) => week.slots.some((slot) => slot.date === today));
		if (box && index >= 0) {
			box.scrollLeft = index * STEP_PX - box.clientWidth / 2;
		}
	});
</script>

<figure class="min-w-0">
	<figcaption class="sr-only">{label}</figcaption>
	<div bind:this={box} class="overflow-x-auto pb-1">
		<div
			class="grid w-max gap-[2px]"
			style:grid-template-rows="auto repeat(7, {CELL_PX}px)"
			style:grid-auto-columns="{CELL_PX}px"
		>
			{#each weeks as week, column (week.slots[0].date)}
				{#if week.month !== undefined}
					<span
						class="meta text-xs leading-4 whitespace-nowrap"
						style:grid-column="{column + 1} / span 3"
						style:grid-row="1"
						aria-hidden="true"
					>
						{monthName.format(new Date(Date.UTC(year, week.month, 1)))}
					</span>
				{/if}
				{#each week.slots as slot, row (slot.date)}
					{@const cell = cells.get(slot.date)}
					{@const place = `grid-column: ${column + 1}; grid-row: ${row + 2}`}
					{#if !slot.inYear}
						<span style={place} aria-hidden="true"></span>
					{:else if slot.future}
						<span
							class="border-base-300 rounded-[2px] border border-dashed"
							style={place}
							role="img"
							aria-label="{formatDay(slot.date)}: not yet"
						></span>
					{:else if cell}
						<button
							type="button"
							class="focus-visible:outline-base-content cursor-pointer rounded-[2px] focus-visible:outline-2 focus-visible:outline-offset-1"
							style="{place}; background-color: {cell.color}"
							aria-label="{formatDay(slot.date)}: {cell.text}"
							title="{formatDay(slot.date)}: {cell.text}"
							onclick={() => onpick?.(slot.date)}
						></button>
					{:else}
						<span
							class="bg-base-200 rounded-[2px]"
							style={place}
							role="img"
							aria-label="{formatDay(slot.date)}: no value"
						></span>
					{/if}
				{/each}
			{/each}
		</div>
	</div>
	<div class="meta mt-2 flex flex-wrap items-center justify-between gap-x-4 gap-y-1 text-xs">
		<span aria-live="polite">{total}</span>
		<span class="flex flex-wrap items-center gap-x-3 gap-y-1">
			{#if ends}<span>{ends[0]}</span>{/if}
			{#each legend as item, index (index)}
				<span class="flex items-center gap-1">
					<span
						class="inline-block size-[11px] rounded-[2px]"
						style:background-color={item.color}
						aria-hidden="true"
					></span>
					{#if item.label}<span>{item.label}</span>{/if}
				</span>
			{/each}
			{#if ends}<span>{ends[1]}</span>{/if}
		</span>
	</div>
</figure>
