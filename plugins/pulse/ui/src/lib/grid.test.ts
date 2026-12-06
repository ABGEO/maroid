import assert from 'node:assert/strict';
import { test } from 'node:test';

import { booleanCell, countShades, scaleShade, yearWeeks } from './grid.ts';

// PULSE-SC-191: The weeks of 2026 run from Monday 29 December 2025 to Sunday
// 3 January 2027, and only the days after today are marked as not come yet.
test('yearWeeks answers Monday weeks around the year', () => {
	const weeks = yearWeeks(2026, '2026-12-06');
	const slots = weeks.flatMap((week) => week.slots);

	assert.equal(weeks[0].slots[0].date, '2025-12-29');
	assert.deepEqual(
		weeks[0].slots.slice(0, 3).map((slot) => slot.inYear),
		[false, false, false]
	);
	assert.equal(weeks[0].slots[3].date, '2026-01-01');
	assert.ok(weeks[0].slots[3].inYear);

	const lastWeek = weeks.at(-1)!.slots;
	assert.equal(lastWeek[6].date, '2027-01-03');
	assert.deepEqual(
		lastWeek.slice(4).map((slot) => slot.inYear),
		[false, false, false]
	);
	assert.ok(weeks.every((week) => week.slots.length === 7));

	assert.ok(slots.find((slot) => slot.date === '2026-12-07')?.future);
	assert.equal(slots.find((slot) => slot.date === '2026-12-06')?.future, false);

	assert.equal(weeks.find((week) => week.month === 0)?.slots[0].date, '2026-01-05');
	assert.equal(weeks.filter((week) => week.month !== undefined).length, 12);
});

// PULSE-SC-192: The quartiles spread the counts over four shades, a year of equal
// counts takes the darkest, a scale shades from its limits, and a yes or no day reads
// yes, no, or both.
test('countShades, scaleShade, and booleanCell shade a day', () => {
	const counts = Array.from({ length: 12 }, (_, index) => index + 1);
	const shade = countShades(counts);

	assert.equal(shade(12), 4);
	assert.equal(shade(1), 1);
	for (let index = 1; index < counts.length; index++) {
		assert.ok(shade(counts[index]) >= shade(counts[index - 1]));
	}

	const ones = countShades(Array.from({ length: 20 }, () => 1));
	assert.equal(ones(1), 4);

	assert.deepEqual(
		[4.5, 0, 2.5].map((mean) => scaleShade(mean, 0, 5)),
		[4, 1, 2]
	);
	assert.deepEqual(
		[2, 0, 1].map((yes) => booleanCell({ count: 2, yes_count: yes })),
		['yes', 'no', 'both']
	);
});
