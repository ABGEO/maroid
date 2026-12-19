<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';

	import { api, signedOutUrl } from '#lib/api/index.ts';
	import SoonEntry from '#lib/components/ui/SoonEntry.svelte';
	import { confirmLeave, discardUnsaved, hasUnsavedInput } from '#lib/forms/unsaved.svelte.ts';
	import { displayName, userState } from '#lib/state/user.svelte.ts';
	import { themeState, setTheme, type ThemePreference } from '#lib/state/theme.svelte.ts';

	const name = $derived(displayName(userState.user));
	const picture = $derived(userState.user?.picture ?? '');
	const initial = $derived(name.charAt(0).toUpperCase());

	const themes: { value: ThemePreference; label: string }[] = [
		{ value: 'auto', label: 'Auto' },
		{ value: 'maroid', label: 'Paper' },
		{ value: 'maroid-dusk', label: 'Dusk' }
	];

	let signingOut = $state(false);

	async function signOut(): Promise<void> {
		if (hasUnsavedInput() && !(await confirmLeave())) {
			return;
		}

		signingOut = true;

		try {
			const result = await api.auth.logout(signedOutUrl());
			discardUnsaved();
			window.location.href = result?.redirect ?? signedOutUrl();
		} catch (error) {
			console.error('Failed to sign out', error);
			signingOut = false;
		}
	}
</script>

<div class="dropdown dropdown-end">
	<div
		tabindex="0"
		role="button"
		class="hover:bg-base-200 flex cursor-pointer items-center gap-2 rounded-full py-1 pr-2 pl-1"
	>
		<div class="avatar">
			{#if picture}
				<div class="ring-base-300 w-8 rounded-full ring-1">
					<img alt={name} src={picture} />
				</div>
			{:else}
				<div
					class="bg-primary text-primary-content flex w-8 items-center justify-center rounded-full"
				>
					<span class="text-sm">{initial}</span>
				</div>
			{/if}
		</div>
		<div class="hidden pr-1 text-left leading-tight sm:block">
			<div class="text-[12px] font-semibold">{name}</div>
			<div class="text-base-content/50 font-mono text-[10px]">{page.url.hostname}</div>
		</div>
		<svg
			xmlns="http://www.w3.org/2000/svg"
			width="12"
			height="12"
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			stroke-width="2"
			opacity="0.5"
		>
			<path d="m6 9 6 6 6-6" />
		</svg>
	</div>

	<div
		tabindex="-1"
		role="menu"
		class="dropdown-content bg-base-100 border-base-300 rounded-box z-50 mt-2 w-60 border p-2 shadow-lg"
	>
		<div class="bg-base-200/50 flex items-center gap-3 rounded-md p-3">
			<div class="avatar">
				{#if picture}
					<div class="ring-base-300 w-10 rounded-full ring-1">
						<img src={picture} alt={name} />
					</div>
				{:else}
					<div
						class="bg-primary text-primary-content flex w-10 items-center justify-center rounded-full"
					>
						<span class="text-base">{initial}</span>
					</div>
				{/if}
			</div>
			<div class="min-w-0">
				<div class="truncate text-sm font-semibold">{name}</div>
			</div>
		</div>

		<ul class="menu menu-sm mt-2 w-full">
			<li>
				<a href={resolve('profile')}>
					<svg
						xmlns="http://www.w3.org/2000/svg"
						width="14"
						height="14"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
					>
						<circle cx="12" cy="8" r="4" />
						<path d="M6 21v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2" />
					</svg>
					Profile
				</a>
			</li>
			<SoonEntry label="Settings">
				{#snippet icon()}
					<svg
						xmlns="http://www.w3.org/2000/svg"
						width="14"
						height="14"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
					>
						<path d="M4 4h16v4H4zM4 12h16v8H4z" />
						<path d="M8 6h.01M8 14h.01" />
					</svg>
				{/snippet}
			</SoonEntry>
		</ul>

		<div class="border-base-300 mt-1 border-t px-3 py-2">
			<div class="flex items-center justify-between">
				<span class="text-base-content/50 font-mono text-[10px] tracking-wider uppercase">
					Theme
				</span>
				<div class="join">
					{#each themes as { value, label } (value)}
						<input
							type="radio"
							name="theme-buttons"
							class="btn btn-xs join-item"
							aria-label={label}
							{value}
							checked={themeState.pref === value}
							onchange={() => setTheme(value)}
						/>
					{/each}
				</div>
			</div>
		</div>

		<ul class="menu menu-sm w-full">
			<li>
				<button type="button" class="text-error" disabled={signingOut} onclick={signOut}>
					<svg
						xmlns="http://www.w3.org/2000/svg"
						width="14"
						height="14"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
					>
						<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
						<path d="m16 17 5-5-5-5" />
						<path d="M21 12H9" />
					</svg>
					Sign out
				</button>
			</li>
		</ul>
	</div>
</div>
