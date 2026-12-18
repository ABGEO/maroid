<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';

	import type { PluginHost } from '@maroid/plugin-sdk';

	import type { PageProps } from './$types';
	import { createFileClient, createPluginClient } from '#lib/api/index.ts';
	import { pluginCan } from '#lib/permissions.ts';
	import { displayNameOf, uiOf } from '#lib/plugins/capabilities.ts';
	import { retryPluginRemote } from '#lib/plugins/loader.ts';
	import { entriesOf } from '#lib/plugins/navigation.ts';
	import { knownPlugin } from '#lib/state/plugins.svelte.ts';
	import { pageTitle } from '#lib/state/title.svelte.ts';
	import { displayName, timeZone, userState } from '#lib/state/user.svelte.ts';

	let { data }: PageProps = $props();

	function pluginPath(path: string): string {
		return resolve('/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]', {
			workspace: data.workspace.id,
			plugin: data.pluginId,
			path: path.replace(/^\//, '')
		});
	}
	let target: HTMLElement | undefined = $state();
	let mountFailed = $state(false);
	let retrying = $state(false);

	const pluginName = $derived(displayNameOf(knownPlugin(data.pluginId), data.pluginId));

	async function retry(): Promise<void> {
		retrying = true;
		retryPluginRemote(data.pluginId);
		await invalidateAll();
		retrying = false;
	}

	const api = $derived(createPluginClient(data.workspace.id, data.pluginId));
	const files = $derived(createFileClient(data.workspace.id, data.pluginId));
	const firstEntry = $derived(entriesOf(uiOf(knownPlugin(data.pluginId)))[0]?.entry);

	const host: PluginHost = {
		get user() {
			const user = userState.user;

			return user ? { name: displayName(user), picture: user.picture ?? '' } : null;
		},
		get timeZone() {
			return timeZone();
		},
		get api() {
			return api;
		},
		get files() {
			return files;
		},
		can: (permission) => pluginCan(data.workspace, data.pluginId, permission),
		href: (path) => pluginPath(path),
		navigate: (path) => {
			void goto(
				resolve('/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]', {
					workspace: data.workspace.id,
					plugin: data.pluginId,
					path: path.replace(/^\//, '')
				})
			);
		},
		setTitle: (title) => {
			pageTitle.value = title;
		}
	};

	$effect(() => {
		const route = data.route;
		if (data.failed) {
			return;
		}

		if (route === null) {
			pageTitle.value = 'Not found';

			return () => {
				pageTitle.value = null;
			};
		}

		if (!target) {
			return;
		}

		const element = target;
		let unmount: (() => void) | undefined;

		try {
			unmount = route.mount(element, { host, params: route.params });
		} catch (error) {
			console.error('Failed to open the page of a plugin', error);
			element.replaceChildren();
			mountFailed = true;
		}

		return () => {
			unmount?.();
			mountFailed = false;
			pageTitle.value = null;
		};
	});
</script>

{#if data.failed}
	<div role="alert" class="alert alert-error alert-soft max-w-2xl">
		<span>The page of {pluginName} did not load.</span>
		<button class="btn btn-sm" disabled={retrying} onclick={() => void retry()}>
			{#if retrying}
				<span class="loading loading-spinner loading-xs"></span>
			{/if}
			Try again
		</button>
	</div>
{:else if mountFailed}
	<div role="alert" class="alert alert-error alert-soft max-w-2xl">
		<span>The page of {pluginName} failed to open.</span>
	</div>
{:else if data.route === null}
	<header class="page-header">
		<div>
			<h1 class="page-title">Not found</h1>
			<p class="page-lead">This plugin has no page at this address.</p>
		</div>
	</header>
	{#if firstEntry}
		<a
			class="btn btn-sm"
			href={resolve('/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]', {
				workspace: data.workspace.id,
				plugin: data.pluginId,
				path: firstEntry.path.replace(/^\//, '')
			})}
		>
			{firstEntry.label}
		</a>
	{/if}
{/if}

<div bind:this={target}></div>
