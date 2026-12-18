import { api, type User } from '#lib/api/index.ts';

export const userState = $state<{ user: User | null }>({
	user: null
});

/**
 * The result of a read of the session: a user, a refused credential that started a
 * sign in, or a hub that did not answer.
 */
export type SessionCheck = 'signed-in' | 'refused' | 'failed';

export async function loadUser(signal?: AbortSignal): Promise<SessionCheck> {
	try {
		userState.user = await api.auth.me(signal);

		return userState.user === null ? 'refused' : 'signed-in';
	} catch (error) {
		console.error('Failed to load current user', error);
		userState.user = null;

		return 'failed';
	}
}

/** The time zone of the profile of the session. Undefined means the zone of the browser. */
export function timeZone(): string | undefined {
	return userState.user?.time_zone;
}

/** The two names of the record, joined for display. Falls back when the owner set neither. */
export function displayName(user: User | null): string {
	const name = [user?.first_name, user?.last_name].filter(Boolean).join(' ');

	return name || 'Maroid User';
}
