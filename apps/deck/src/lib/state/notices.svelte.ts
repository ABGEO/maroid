/** A message that tells the person that an action succeeded. */
export interface Notice {
	id: number;
	text: string;
}

const LIFETIME_MS = 6_000;
const LEAST_REMAINDER_MS = 2_000;
const LIMIT = 3;

interface Clock {
	timer: ReturnType<typeof setTimeout> | undefined;
	endsAt: number;
	remaining: number;
	holds: number;
}

export const noticeState = $state<{ notices: Notice[] }>({ notices: [] });

// eslint-disable-next-line svelte/prefer-svelte-reactivity -- the clocks drive no rendering
const clocks = new Map<number, Clock>();
let lastId = 0;
let muted = false;

function start(id: number, duration: number): void {
	const clock = clocks.get(id);
	if (!clock) {
		return;
	}

	clearTimeout(clock.timer);
	clock.endsAt = Date.now() + duration;
	clock.timer = setTimeout(() => dismiss(id), duration);
}

/** Shows a notice, and closes the oldest when more than three would show. */
export function notify(text: string): void {
	if (muted) {
		return;
	}

	lastId += 1;

	const id = lastId;

	clocks.set(id, { timer: undefined, endsAt: 0, remaining: LIFETIME_MS, holds: 0 });
	noticeState.notices.push({ id, text });
	start(id, LIFETIME_MS);

	while (noticeState.notices.length > LIMIT) {
		dismiss(noticeState.notices[0].id);
	}
}

/** Closes a notice at once. */
export function dismiss(id: number): void {
	clearTimeout(clocks.get(id)?.timer);
	clocks.delete(id);
	noticeState.notices = noticeState.notices.filter((notice) => notice.id !== id);
}

/** Stops the timer of a notice while the pointer or the focus rests on it. */
export function hold(id: number): void {
	const clock = clocks.get(id);
	if (!clock) {
		return;
	}

	clock.holds += 1;

	if (clock.holds === 1) {
		clearTimeout(clock.timer);
		clock.remaining = Math.max(0, clock.endsAt - Date.now());
	}
}

/** Starts the timer of a notice again once neither the pointer nor the focus rests on it. */
export function release(id: number): void {
	const clock = clocks.get(id);
	if (!clock || clock.holds === 0) {
		return;
	}

	clock.holds -= 1;

	if (clock.holds === 0) {
		start(id, Math.max(clock.remaining, LEAST_REMAINDER_MS));
	}
}

/**
 * Stops every later notice. The client calls it when it leaves for the sign in, because
 * a write that the hub refused with 401 resolves like a write that succeeded with no body.
 */
export function muteNotices(): void {
	muted = true;
}
