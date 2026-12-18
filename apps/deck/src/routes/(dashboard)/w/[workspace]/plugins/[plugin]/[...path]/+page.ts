import { resolve } from '$app/paths';

import { loadPluginRoute } from '#lib/plugins/loader.ts';

import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, url }) => {
	const { workspace, plugin } = params;
	// The params of the route arrive decoded, so a value that held an encoded slash
	// would split. The matcher reads the raw address and decodes each segment.
	const prefix = resolve('/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]', {
		workspace,
		plugin,
		path: ''
	});

	try {
		const route = await loadPluginRoute(plugin, url.pathname.slice(prefix.length));

		return { route, failed: false, pluginId: plugin };
	} catch (error) {
		console.error('Failed to load the remote of a plugin', error);

		return { route: null, failed: true, pluginId: plugin };
	}
};
