const DAY_MS = 86_400_000;

/** The day count days after a day, both as YYYY-MM-DD. */
export function addDays(day: string, count: number): string {
	return new Date(Date.parse(`${day}T00:00:00Z`) + count * DAY_MS).toISOString().slice(0, 10);
}

/** A day as YYYY-MM-DD, in the medium form of the browser. */
export function formatDay(day: string): string {
	return new Date(`${day}T00:00:00Z`).toLocaleDateString(undefined, {
		dateStyle: 'medium',
		timeZone: 'UTC'
	});
}

/** A range of two days as YYYY-MM-DD, in the medium form of the browser. */
export function formatSpan(from: string, to: string): string {
	return new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeZone: 'UTC' }).formatRange(
		new Date(`${from}T00:00:00Z`),
		new Date(`${to}T00:00:00Z`)
	);
}

/** The count of days in a range, both days included. */
export function dayCount(from: string, to: string): number {
	return Math.round((Date.parse(`${to}T00:00:00Z`) - Date.parse(`${from}T00:00:00Z`)) / DAY_MS) + 1;
}

/** The day count months after a day, kept inside the month it lands in. */
export function addMonths(day: string, count: number): string {
	const date = new Date(`${day}T00:00:00Z`);
	const target = new Date(Date.UTC(date.getUTCFullYear(), date.getUTCMonth() + count, 1));
	const last = new Date(
		Date.UTC(target.getUTCFullYear(), target.getUTCMonth() + 1, 0)
	).getUTCDate();
	target.setUTCDate(Math.min(date.getUTCDate(), last));

	return target.toISOString().slice(0, 10);
}

/** The Monday of the ISO week that holds the day. */
export function mondayOf(day: string): string {
	const weekday = new Date(`${day}T00:00:00Z`).getUTCDay();

	return addDays(day, -((weekday + 6) % 7));
}
