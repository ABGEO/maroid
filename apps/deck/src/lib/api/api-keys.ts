import type { Page } from '@maroid/api-client';

import { client } from './client';
import type { ApiKey, CreatedApiKey } from './types';

const KEYS = '/auth/api-keys';

/** The fields of a new key. A null expiry keeps the key until a revoke. */
export interface NewApiKey {
	name: string;
	workspace_id: string;
	/** The last day on which the key works, as YYYY-MM-DD in the zone of the person. */
	expires_on: string | null;
}

export const apiKeys = {
	/** Reads the first page of the keys of the person, or the page that a link names. */
	list: (link?: string): Promise<Page<ApiKey> | null> =>
		link ? client.follow<Page<ApiKey>>(link) : client.get<Page<ApiKey>>(KEYS),

	/** Creates a key. The answer holds the value, and no later answer does. */
	create: (input: NewApiKey): Promise<CreatedApiKey | null> =>
		client.post<CreatedApiKey>(KEYS, input),

	revoke: (id: string): Promise<void> =>
		client.del<void>(`${KEYS}/${encodeURIComponent(id)}`).then(() => undefined)
};
