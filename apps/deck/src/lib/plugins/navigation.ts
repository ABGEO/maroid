import type { UIEntry, UIGroup, UIManifest, UIRoute } from '#lib/api/types.ts';

/** A navigation entry, with the navigation group that holds it, or null. */
export interface PlacedEntry {
	entry: UIEntry;
	group: UIGroup | null;
}

/** Reports whether an item of the navigation is a navigation group. */
export function isGroup(route: UIRoute): route is UIGroup {
	return 'children' in route;
}

/** Every navigation entry of a manifest, in the order of the navigation. */
export function entriesOf(manifest: UIManifest | undefined): PlacedEntry[] {
	return (manifest?.routes ?? []).flatMap((route): PlacedEntry[] =>
		isGroup(route)
			? route.children.map((entry) => ({ entry, group: route }))
			: [{ entry: route, group: null }]
	);
}
