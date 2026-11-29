import { SvelteSet } from 'svelte/reactivity';

// The deck mounts the page again on each period, and the set lives in the module so
// a move keeps it. A reload clears it.
export const hiddenSources = new SvelteSet<string>();
