import type { UserChange } from '#lib/api/index.ts';

/** The notice that reports an accepted change of a user. */
export function changeNotice(name: string, change: UserChange): string {
	if (change.status !== undefined) {
		return `${name} is ${change.status === 'blocked' ? 'blocked' : 'unblocked'}.`;
	}

	if (change.is_administrator !== undefined) {
		return change.is_administrator
			? `${name} administers the instance.`
			: `${name} no longer administers the instance.`;
	}

	return `${name} is saved.`;
}
