import { onMount, untrack } from 'svelte';

/** A form whose input the deck guards before a navigation, and keeps across a sign in. */
export interface EditForm<T> {
	/** Unique among the forms of one page. A form of one record adds the record identifier. */
	readonly key: string;
	/** True while the values differ from the stored ones, and false from the end of a successful save. */
	dirty: () => boolean;
	/** The values without a secret field and without a password, or null when the form keeps nothing. */
	draft: () => T | null;
	/** The entity tag of the read that the form edits, when its save sends one. */
	tag?: () => string | undefined;
	restore: (values: T, tag: string | undefined) => void;
	/** False until the record of the form arrived. The form restores after it turns true. */
	ready?: () => boolean;
}

interface KeptForm {
	values: unknown;
	tag?: string;
}

interface StoredDrafts {
	user_id: string;
	address: string;
	forms: Record<string, KeptForm>;
}

type Asker = () => Promise<boolean>;

const STORAGE_KEY = 'maroid.drafts';

// eslint-disable-next-line svelte/prefer-svelte-reactivity -- the guard reads the set on demand
const forms = new Set<EditForm<unknown>>();
const pending = $state<{ address: string; forms: Record<string, KeptForm> }>({
	address: '',
	forms: {}
});

/** True while the page shows a form that took back a draft. */
export const restoredState = $state({ shown: false });

let asker: Asker | undefined;
let passing = false;
let sessionUser: string | undefined;

function addressOf(url: URL | Location): string {
	return `${url.pathname}${url.search}`;
}

/** Registers the form for the life of the component that calls it. */
export function trackForm<T>(form: EditForm<T>): void {
	const tracked = form as EditForm<unknown>;

	onMount(() => {
		forms.add(tracked);

		return () => forms.delete(tracked);
	});

	$effect(() => {
		const kept = pending.forms[form.key];
		if (kept === undefined || (form.ready !== undefined && !form.ready())) {
			return;
		}

		delete pending.forms[form.key];
		untrack(() => form.restore(kept.values as T, kept.tag));
		restoredState.shown = true;
	});
}

/** Answers whether a form of the page holds input that differs from the stored values. */
export function hasUnsavedInput(): boolean {
	return !passing && [...forms].some((form) => form.dirty());
}

/** The guard component gives the dialog that asks before a navigation. */
export function setLeaveAsker(ask: Asker | undefined): void {
	asker = ask;
}

/** Asks the person whether to leave the page and lose the unsaved input. */
export function confirmLeave(): Promise<boolean> {
	return asker?.() ?? Promise.resolve(true);
}

/** Lets the next navigation pass with no question. */
export function discardUnsaved(): void {
	passing = true;
}

/** The guard calls it after each navigation that completed. */
export function settleNavigation(to: URL | null): void {
	passing = false;

	if (to !== null && pending.address !== '' && addressOf(to) !== pending.address) {
		pending.address = '';
		pending.forms = {};
		restoredState.shown = false;
	}
}

/** Writes the input of each changed form to the tab, before the browser leaves for the sign in. */
export function keepDrafts(open: URL): void {
	discardUnsaved();

	if (sessionUser === undefined) {
		return;
	}

	const kept: Record<string, KeptForm> = {};

	for (const form of forms) {
		const values = form.dirty() ? form.draft() : null;

		if (values !== null) {
			kept[form.key] = { values, tag: form.tag?.() };
		}
	}

	if (Object.keys(kept).length === 0) {
		return;
	}

	const stored: StoredDrafts = { user_id: sessionUser, address: addressOf(open), forms: kept };

	try {
		sessionStorage.setItem(STORAGE_KEY, JSON.stringify(stored));
	} catch (error) {
		console.error('Failed to keep the drafts', error);
	}
}

function takeStored(): StoredDrafts | null {
	try {
		const raw = sessionStorage.getItem(STORAGE_KEY);
		sessionStorage.removeItem(STORAGE_KEY);

		return raw === null ? null : (JSON.parse(raw) as StoredDrafts);
	} catch (error) {
		console.error('Failed to read the drafts', error);

		return null;
	}
}

/**
 * Records the person of the session, takes the drafts out of the tab, and keeps them
 * when the person and the address match.
 */
export function loadDrafts(userId: string): void {
	sessionUser = userId;

	const stored = takeStored();
	const address = addressOf(window.location);

	if (stored === null || stored.user_id !== userId || stored.address !== address) {
		return;
	}

	pending.address = address;
	pending.forms = stored.forms;
}

/** The keys of the restorable drafts that start with the prefix. */
export function draftKeys(prefix: string): string[] {
	return Object.keys(pending.forms).filter((key) => key.startsWith(prefix));
}
