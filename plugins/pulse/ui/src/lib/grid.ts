import type { QuestionType } from '../api/types';

const DAY_MS = 86_400_000;

/** A shade of a cell, from the lightest to the darkest. */
export type Shade = 1 | 2 | 3 | 4;

/** One slot of a week column. A slot outside the year holds no day. */
export interface GridSlot {
	/** YYYY-MM-DD. */
	date: string;
	inYear: boolean;
	/** The day comes after today. */
	future: boolean;
}

/** One week column, Monday first, with the month whose first Monday it holds. */
export interface GridWeek {
	slots: GridSlot[];
	/** 0 for January. Absent on a column that starts no month. */
	month?: number;
}

/** The drawing of a day with a value. */
export interface GridCell {
	color: string;
	/** The value of the day as a person reads it: "4 activities". */
	text: string;
}

/** One entry of the legend of a grid. A shade has no label. */
export interface LegendItem {
	color: string;
	label?: string;
}

/** The cell of a day of a yes or no question. */
export type BooleanCell = 'yes' | 'no' | 'both';

function dayOf(time: number): string {
	return new Date(time).toISOString().slice(0, 10);
}

/** The weeks of a year: Monday columns from the Monday on or before 1 January to the
 * Sunday on or after 31 December. */
export function yearWeeks(year: number, today: string): GridWeek[] {
	const first = Date.UTC(year, 0, 1);
	const last = Date.UTC(year, 11, 31);
	const start = first - ((new Date(first).getUTCDay() + 6) % 7) * DAY_MS;
	const weeks: GridWeek[] = [];

	for (let monday = start; monday <= last; monday += 7 * DAY_MS) {
		const slots: GridSlot[] = [];

		for (let offset = 0; offset < 7; offset++) {
			const time = monday + offset * DAY_MS;
			const date = dayOf(time);
			slots.push({ date, inYear: time >= first && time <= last, future: date > today });
		}

		const week: GridWeek = { slots };
		const mondayDate = new Date(monday);
		if (mondayDate.getUTCFullYear() === year && mondayDate.getUTCDate() <= 7) {
			week.month = mondayDate.getUTCMonth();
		}

		weeks.push(week);
	}

	return weeks;
}

/** The nearest rank value at the fraction of the sorted values. */
function rank(sorted: number[], fraction: number): number {
	return sorted[Math.max(0, Math.ceil(fraction * sorted.length) - 1)];
}

/** The shade of each value from the quartiles of all the values. The highest value
 * takes the darkest shade, and a higher value never takes a lighter one. */
export function countShades(values: number[]): (value: number) => Shade {
	const sorted = [...values].sort((a, b) => a - b);
	const highest = sorted.at(-1);
	const quartiles = sorted.length === 0 ? [] : [0.25, 0.5, 0.75].map((f) => rank(sorted, f));

	return (value) => {
		if (value === highest) {
			return 4;
		}

		return (1 + quartiles.filter((quartile) => value > quartile).length) as Shade;
	};
}

/** The shade of a mean between the lowest and the highest value of a scale. */
export function scaleShade(mean: number, min: number, max: number): Shade {
	if (max <= min) {
		return 4;
	}

	const shade = Math.ceil((4 * (mean - min)) / (max - min));

	return Math.min(4, Math.max(1, shade)) as Shade;
}

/** Yes when every value of the day is yes, no when none is, and both between. */
export function booleanCell(day: { count: number; yes_count?: number }): BooleanCell {
	const yes = day.yes_count ?? 0;
	if (yes === 0) {
		return 'no';
	}

	return yes === day.count ? 'yes' : 'both';
}

/** The four shades, from the lightest. Each mixes the primary color into the empty day. */
export const SHADES = [30, 55, 80, 100].map(
	(share) => `color-mix(in oklab, var(--color-primary) ${share}%, var(--color-base-200))`
);

const BOOLEAN_COLORS: Record<BooleanCell, string> = {
	yes: 'var(--color-success)',
	no: 'var(--color-error)',
	both: 'var(--color-warning)'
};

const BOOLEAN_TEXT: Record<BooleanCell, string> = { yes: 'Yes', no: 'No', both: 'Yes and no' };

/** The color of the choice at the index: twelve hues 30 degrees apart. */
export function choiceColor(index: number): string {
	return `oklch(68% 0.14 ${index * 30}deg)`;
}

/** The drawing of one grid: its cells by date, its legend, and its total. */
export interface GridView {
	cells: Map<string, GridCell>;
	legend: LegendItem[];
	ends?: [string, string];
	total: string;
}

/** The singular and the plural name of what a grid counts. */
export type Noun = [string, string];

function counted(count: number, noun: Noun): string {
	return `${count.toLocaleString()} ${count === 1 ? noun[0] : noun[1]}`;
}

function totalText(year: number, values: number, days: number, noun: Noun): string {
	if (days === 0) {
		return `No ${noun[0]} in ${year}`;
	}

	return `${counted(values, noun)} on ${counted(days, ['day', 'days'])}`;
}

const SHADE_LEGEND: LegendItem[] = SHADES.map((color) => ({ color }));

/** A grid that shades each day by its count. */
export function countGrid(
	year: number,
	days: { date: string; count: number }[],
	noun: Noun
): GridView {
	const shade = countShades(days.map((day) => day.count));
	const cells = new Map(
		days.map((day) => [
			day.date,
			{ color: SHADES[shade(day.count) - 1], text: counted(day.count, noun) }
		])
	);
	const sum = days.reduce((total, day) => total + day.count, 0);

	return {
		cells,
		legend: SHADE_LEGEND,
		ends: ['Less', 'More'],
		total: totalText(year, sum, days.length, noun)
	};
}

/** The days of a question as /questions/{id}/days answers them. */
export interface QuestionDay {
	date: string;
	count: number;
	mean?: number;
	yes_count?: number;
	choice_id?: string;
}

/** The members of a question that its grid reads. */
export interface GridQuestion {
	type: QuestionType;
	min?: number;
	max?: number;
	unit?: string;
	choices?: { id?: string; label: string }[];
}

const VALUES: Noun = ['value', 'values'];

function decimal(value: number): string {
	return value.toLocaleString(undefined, { maximumFractionDigits: 1 });
}

/** The text of a mean: "4", or "mean 3.5, 2 values" for a day of several values. */
function meanText(day: QuestionDay, suffix: string): string {
	const mean = `${decimal(day.mean ?? 0)}${suffix}`;

	return day.count === 1 ? mean : `mean ${mean}, ${counted(day.count, VALUES)}`;
}

/** A grid of the days of a question, drawn by the type of the question. */
export function questionGrid(year: number, question: GridQuestion, days: QuestionDay[]): GridView {
	const total = totalText(
		year,
		days.reduce((sum, day) => sum + day.count, 0),
		days.length,
		VALUES
	);
	const draw = (
		cell: (day: QuestionDay) => GridCell,
		legend: LegendItem[],
		ends?: [string, string]
	): GridView => ({
		cells: new Map(days.map((day) => [day.date, cell(day)])),
		legend,
		ends,
		total
	});

	switch (question.type) {
		case 'scale': {
			const min = question.min ?? 0;
			const max = question.max ?? 0;

			return draw(
				(day) => ({
					color: SHADES[scaleShade(day.mean ?? min, min, max) - 1],
					text: meanText(day, ` of ${max}`)
				}),
				SHADE_LEGEND,
				[String(min), String(max)]
			);
		}
		case 'number': {
			const shade = countShades(days.map((day) => day.mean ?? 0));
			const suffix = question.unit ? ` ${question.unit}` : '';

			return draw(
				(day) => ({ color: SHADES[shade(day.mean ?? 0) - 1], text: meanText(day, suffix) }),
				SHADE_LEGEND,
				['Less', 'More']
			);
		}
		case 'boolean':
			return draw(
				(day) => {
					const cell = booleanCell(day);

					return { color: BOOLEAN_COLORS[cell], text: BOOLEAN_TEXT[cell] };
				},
				(['yes', 'no', 'both'] as const).map((cell) => ({
					color: BOOLEAN_COLORS[cell],
					label: cell === 'both' ? 'Both' : BOOLEAN_TEXT[cell]
				}))
			);
		case 'choice': {
			const choices = question.choices ?? [];

			return draw(
				(day) => {
					const index = choices.findIndex((choice) => choice.id === day.choice_id);

					return index < 0
						? { color: 'var(--color-base-300)', text: counted(day.count, VALUES) }
						: { color: choiceColor(index), text: choices[index].label };
				},
				choices.map((choice, index) => ({ color: choiceColor(index), label: choice.label }))
			);
		}
		case 'text':
		case 'location':
			return countGrid(year, days, VALUES);
	}
}
