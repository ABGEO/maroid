import { client } from './client';
import type { Instance } from './types';

export const instance = {
	read: (signal?: AbortSignal): Promise<Instance | null> =>
		client.get<Instance>('/instance', { signal })
};
