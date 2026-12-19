<script lang="ts">
	import { ApiError, PROBLEM_TYPE, api, type Tagged, type UserRecord } from '#lib/api/index.ts';
	import NameForm from '#lib/components/users/NameForm.svelte';
	import { notify } from '#lib/state/notices.svelte.ts';
	import { loadUser } from '#lib/state/user.svelte.ts';

	interface Props {
		self: Tagged<UserRecord> | null;
		onchanged: (tagged: Tagged<UserRecord>) => void;
	}

	let { self, onchanged }: Props = $props();

	let failure = $state<string | null>(null);
	let keptTag = $state<string | undefined>(undefined);

	function failureMessage(error: unknown): string {
		if (error instanceof ApiError && error.is(PROBLEM_TYPE.preconditionFailed)) {
			return 'Your name changed in another tab. Reload the page.';
		}

		return 'Your name stays as it was. Try again.';
	}

	async function save(names: { first_name: string; last_name: string }): Promise<void> {
		failure = null;

		try {
			const tagged = await api.users.changeSelf(names, keptTag ?? self?.etag);
			keptTag = undefined;
			if (tagged !== null) {
				onchanged(tagged);
			}

			notify('Your name is saved.');
			await loadUser();
		} catch (error) {
			failure = failureMessage(error);
		}
	}
</script>

<NameForm
	record={self?.value ?? null}
	own
	{failure}
	formKey="profile-name"
	tag={self?.etag}
	onsave={save}
	onrestore={(tag) => (keptTag = tag)}
/>
