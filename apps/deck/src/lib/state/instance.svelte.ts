import { api, type Instance } from '#lib/api/index.ts';

export type InstancePhase = 'waiting' | 'answers' | 'silent';

const READ_INTERVAL_MS = 60_000;
const READ_LIMIT_MS = 10_000;

const MINUTE_MS = 60_000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;

export const instanceState = $state<{ phase: InstancePhase; instance: Instance | null }>({
	phase: 'waiting',
	instance: null
});

async function readInstance(): Promise<void> {
	try {
		const answered = await api.instance.read(AbortSignal.timeout(READ_LIMIT_MS));

		// A refused session answers null while the client starts a sign in, and the
		// status line keeps what it showed.
		if (answered === null) {
			return;
		}

		instanceState.instance = answered;
		instanceState.phase = 'answers';
	} catch (error) {
		console.error('Failed to read the instance status', error);
		instanceState.instance = null;
		instanceState.phase = 'silent';
	}
}

/**
 * Reads the instance status now, and again 60 seconds after the end of each read.
 * Answers the function that stops the reads.
 */
export function watchInstance(): () => void {
	let stopped = false;
	let timer: ReturnType<typeof setTimeout> | undefined;

	async function cycle(): Promise<void> {
		await readInstance();

		if (!stopped) {
			timer = setTimeout(cycle, READ_INTERVAL_MS);
		}
	}

	void cycle();

	return () => {
		stopped = true;
		clearTimeout(timer);
	};
}

function twoDigits(value: number): string {
	return String(value).padStart(2, '0');
}

/** The time from the start to now, in days and hours, in hours and minutes, or in minutes. */
export function uptimeOf(startedAt: string, now: number): string {
	// A browser clock ahead of the hub would give a negative time.
	const elapsed = Math.max(0, now - Date.parse(startedAt));

	const days = Math.floor(elapsed / DAY_MS);
	const hours = Math.floor((elapsed % DAY_MS) / HOUR_MS);
	const minutes = Math.floor((elapsed % HOUR_MS) / MINUTE_MS);

	if (days > 0) {
		return `${days}d ${twoDigits(hours)}h`;
	}

	if (hours > 0) {
		return `${hours}h ${twoDigits(minutes)}m`;
	}

	return `${minutes}m`;
}
