<script lang="ts">
	import Alert from '#lib/components/ui/Alert.svelte';
	import Panel from '#lib/components/ui/Panel.svelte';
	import { trackForm } from '#lib/forms/unsaved.svelte.ts';

	interface Names {
		first_name: string;
		last_name: string;
	}

	interface Props {
		record: { first_name?: string; last_name?: string } | null;
		disabled?: boolean;
		own?: boolean;
		failure?: string | null;
		/** The key of the form among the edit forms of the page. */
		formKey: string;
		/** The entity tag of the read that the form edits. */
		tag?: string;
		onsave: (names: Names) => Promise<void>;
		/** Receives the entity tag of a draft that the form took back. */
		onrestore?: (tag: string | undefined) => void;
	}

	let {
		record,
		disabled = false,
		own = false,
		failure = null,
		formKey,
		tag,
		onsave,
		onrestore
	}: Props = $props();

	let firstName = $derived(record?.first_name ?? '');
	let lastName = $derived(record?.last_name ?? '');
	let saving = $state(false);

	const changed = $derived(
		record !== null &&
			(firstName.trim() !== (record.first_name ?? '') ||
				lastName.trim() !== (record.last_name ?? ''))
	);

	trackForm<Names>({
		get key() {
			return formKey;
		},
		dirty: () => changed,
		draft: () => ({ first_name: firstName, last_name: lastName }),
		tag: () => tag,
		restore: (values, kept) => {
			firstName = values.first_name;
			lastName = values.last_name;
			onrestore?.(kept);
		},
		ready: () => record !== null
	});

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();

		saving = true;

		try {
			await onsave({ first_name: firstName.trim(), last_name: lastName.trim() });
		} finally {
			saving = false;
		}
	}
</script>

<form onsubmit={submit}>
	<Panel>
		{#if failure}
			<Alert kind="error"><span class="text-sm">{failure}</span></Alert>
		{/if}

		<div class="grid gap-3 sm:grid-cols-2">
			<label class="flex flex-col gap-1">
				<span class="label">First name</span>
				<input
					class="input input-sm w-full"
					autocomplete={own ? 'given-name' : 'off'}
					bind:value={firstName}
					disabled={disabled || record === null || saving}
				/>
			</label>
			<label class="flex flex-col gap-1">
				<span class="label">Last name</span>
				<input
					class="input input-sm w-full"
					autocomplete={own ? 'family-name' : 'off'}
					bind:value={lastName}
					disabled={disabled || record === null || saving}
				/>
			</label>
		</div>

		<div class="mt-3 flex justify-end">
			<button
				type="submit"
				class="btn btn-primary btn-sm"
				disabled={disabled || saving || !changed}
			>
				Save
			</button>
		</div>
	</Panel>
</form>
