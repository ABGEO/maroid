<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import SoonEntry from '#lib/components/ui/SoonEntry.svelte';
	import { enabledState, loadEnabled } from '#lib/state/plugins.svelte.ts';
	import { userState } from '#lib/state/user.svelte.ts';
	import { actingWorkspaceId, isMember, workspaceState } from '#lib/state/workspaces.svelte.ts';
	import type { UIEntry } from '#lib/api/types.ts';
	import { uiOf } from '#lib/plugins/capabilities.ts';
	import { entriesOf, isGroup } from '#lib/plugins/navigation.ts';
	import { activeEntry } from '#lib/plugins/routes.ts';

	function isActive(href: string) {
		return page.url.pathname === href;
	}

	/**
	 * The path of the entry of a plugin that the current page sits under, or null. A
	 * page of one record sits under the entry of its list.
	 */
	function activePathOf(pluginId: string, paths: string[]): string | null {
		return page.route.id === '/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]' &&
			page.params.plugin === pluginId
			? activeEntry(paths, page.params.path ?? '')
			: null;
	}

	const workspaceId = $derived(actingWorkspaceId(page.params.workspace));
	const overviewHref = $derived(
		workspaceId === null
			? resolve('')
			: resolve('/(dashboard)/w/[workspace]', { workspace: workspaceId })
	);

	$effect(() => {
		if (workspaceId !== null) {
			void loadEnabled(workspaceId);
		}
	});

	// An administrator manages a workspace of another person and reads none of its
	// records, so the navigation offers no page of a plugin there.
	const uiPlugins = $derived(
		workspaceId === null || !isMember(workspaceId) || enabledState.workspaceId !== workspaceId
			? []
			: enabledState.plugins.flatMap((plugin) => {
					const manifest = uiOf(plugin);
					if (manifest === undefined) {
						return [];
					}

					const paths = entriesOf(manifest).map(({ entry }) => entry.path);

					return [
						{
							id: plugin.id,
							name: plugin.name,
							routes: manifest.routes,
							activePath: activePathOf(plugin.id, paths)
						}
					];
				})
	);

	const pluginsLoading = $derived(
		enabledState.status === 'idle' || enabledState.status === 'loading'
	);

	const isAdministrator = $derived(userState.user?.is_administrator === true);

	const hasNoWorkspace = $derived(
		workspaceState.status === 'ready' && workspaceState.workspaces.length === 0
	);

	const pluginsGroupIsOpen = $derived(
		page.route.id === '/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]'
	);

	const showsPluginsGroup = $derived(pluginsLoading || uiPlugins.length > 0);

	const workspaceEntries = $derived(
		workspaceId === null
			? []
			: [
					{
						label: 'Members',
						href: resolve('/(dashboard)/w/[workspace]/members', { workspace: workspaceId }),
						routes: ['/(dashboard)/w/[workspace]/members']
					},
					{
						label: 'Plugins',
						href: resolve('/(dashboard)/w/[workspace]/plugins', { workspace: workspaceId }),
						routes: [
							'/(dashboard)/w/[workspace]/plugins',
							'/(dashboard)/w/[workspace]/plugins/[plugin]',
							'/(dashboard)/w/[workspace]/plugins/[plugin]/settings'
						]
					},
					{
						label: 'Notifications',
						href: resolve('/(dashboard)/w/[workspace]/settings/notifications', {
							workspace: workspaceId
						}),
						routes: ['/(dashboard)/w/[workspace]/settings/notifications']
					},
					{
						label: 'Settings',
						href: resolve('/(dashboard)/w/[workspace]/settings', { workspace: workspaceId }),
						routes: ['/(dashboard)/w/[workspace]/settings']
					}
				]
	);

	const workspaceGroupIsOpen = $derived(
		workspaceEntries.some((entry) => entry.routes.includes(page.route.id ?? ''))
	);

	function letterFromName(name: string) {
		return name.charAt(0).toUpperCase();
	}

	// Generate a hue value from a string using a hash function.
	// https://stackoverflow.com/a/15710692
	function nameToHue(name: string) {
		let hash = 5381;
		for (let i = 0; i < name.length; i++) {
			hash = ((hash << 5) + hash + name.charCodeAt(i)) | 0;
		}

		return Math.abs(hash) % 360;
	}
</script>

{#snippet entryLink(workspace: string, pluginId: string, entry: UIEntry, activePath: string | null)}
	<li>
		<a
			href={resolve('/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]', {
				workspace,
				plugin: pluginId,
				path: entry.path.replace(/^\//, '')
			})}
			class:menu-active={entry.path === activePath}
		>
			{entry.label}
		</a>
	</li>
{/snippet}

<aside
	class="border-base-300 bg-base-200 lg:bg-base-200/40 is-drawer-close:w-14 is-drawer-open:w-68 flex min-h-full shrink-0 flex-col border-r pt-14 pb-10 transition-[width] duration-200 ease-out"
>
	<div class="is-drawer-close:overflow-visible flex-1 overflow-y-auto">
		<ul class="menu w-full">
			<li>
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- overviewHref resolves its target -->
				<a href={overviewHref} class:menu-active={isActive(overviewHref)}>
					<svg
						xmlns="http://www.w3.org/2000/svg"
						width="16"
						height="16"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="shrink-0"
					>
						<rect x="3" y="3" width="7" height="9" rx="1" />
						<rect x="14" y="3" width="7" height="5" rx="1" />
						<rect x="14" y="12" width="7" height="9" rx="1" />
						<rect x="3" y="16" width="7" height="5" rx="1" />
					</svg>
					<span class="is-drawer-close:hidden">Overview</span>
				</a>
			</li>
			<SoonEntry label="Alerts" folds>
				{#snippet icon()}
					<svg
						xmlns="http://www.w3.org/2000/svg"
						width="16"
						height="16"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="shrink-0"
					>
						<path d="M6 2h12l-1 7H7z" />
						<path d="M12 9v8" />
						<circle cx="12" cy="20" r="2" />
					</svg>
				{/snippet}
			</SoonEntry>
			<!-- @todo: move to a dedicated component -->
			{#if !hasNoWorkspace && showsPluginsGroup}
				<li>
					<details open={pluginsGroupIsOpen}>
						<summary>
							<svg
								xmlns="http://www.w3.org/2000/svg"
								width="16"
								height="16"
								viewBox="0 0 24 24"
								fill="none"
								stroke="currentColor"
								stroke-width="1.75"
								class="shrink-0"
							>
								<path d="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z" />
							</svg>
							<span class="is-drawer-close:hidden">Plugins</span>
						</summary>
						<ul>
							{#if pluginsLoading}
								{#each [0, 1, 2] as i (i)}
									<li>
										<div class="flex items-center gap-2 px-3 py-1.5">
											<span class="skeleton h-4 w-4 shrink-0 rounded" aria-hidden="true"></span>
											<span class="skeleton h-4 w-24" aria-hidden="true"></span>
										</div>
									</li>
								{/each}
							{:else if enabledState.status === 'ready' && workspaceId !== null}
								{#each uiPlugins as plugin (plugin.id)}
									<li>
										<details open={plugin.activePath !== null}>
											<summary>
												<span
													class="grid h-4 w-4 shrink-0 place-items-center rounded font-mono text-[10px] font-semibold"
													style="background:oklch(92% 0.04 {nameToHue(
														plugin.name
													)});color:oklch(40% 0.1 {nameToHue(plugin.name)})"
												>
													{letterFromName(plugin.name)}
												</span>
												<span class="is-drawer-close:hidden">{plugin.name}</span>
											</summary>
											<ul>
												{#each plugin.routes as route, index (index)}
													{#if isGroup(route)}
														<li>
															<details
																open={route.children.some(
																	(entry) => entry.path === plugin.activePath
																)}
															>
																<summary>{route.label}</summary>
																<ul>
																	{#each route.children as entry (entry.path)}
																		{@render entryLink(
																			workspaceId,
																			plugin.id,
																			entry,
																			plugin.activePath
																		)}
																	{/each}
																</ul>
															</details>
														</li>
													{:else}
														{@render entryLink(workspaceId, plugin.id, route, plugin.activePath)}
													{/if}
												{/each}
											</ul>
										</details>
									</li>
								{/each}
							{/if}
						</ul>
					</details>
				</li>
			{/if}
			{#if workspaceEntries.length > 0}
				<li>
					<details open={workspaceGroupIsOpen}>
						<summary>
							<svg
								xmlns="http://www.w3.org/2000/svg"
								width="16"
								height="16"
								viewBox="0 0 24 24"
								fill="none"
								stroke="currentColor"
								stroke-width="1.75"
								class="shrink-0"
							>
								<path d="M3 21h18M5 21V7l7-4 7 4v14M9 21v-6h6v6" />
							</svg>
							<span class="is-drawer-close:hidden">Workspace</span>
						</summary>
						<ul>
							{#each workspaceEntries as entry (entry.label)}
								<li>
									<!-- eslint-disable svelte/no-navigation-without-resolve -- workspaceEntries resolves every target -->
									<a
										href={entry.href}
										class:menu-active={entry.routes.includes(page.route.id ?? '')}
									>
										{entry.label}
									</a>
									<!-- eslint-enable svelte/no-navigation-without-resolve -->
								</li>
							{/each}
						</ul>
					</details>
				</li>
			{/if}
			{#if isAdministrator}
				<li>
					<details open={page.route.id?.startsWith('/(dashboard)/admin') === true}>
						<summary>
							<svg
								xmlns="http://www.w3.org/2000/svg"
								width="16"
								height="16"
								viewBox="0 0 24 24"
								fill="none"
								stroke="currentColor"
								stroke-width="1.75"
								class="shrink-0"
							>
								<path d="M12 3l8 3v6c0 4.5-3.4 8.3-8 9-4.6-.7-8-4.5-8-9V6z" />
							</svg>
							<span class="is-drawer-close:hidden">Administration</span>
						</summary>
						<ul>
							<li>
								<a
									href={resolve('admin/users')}
									class:menu-active={page.route.id?.startsWith('/(dashboard)/admin/users') === true}
								>
									Users
								</a>
							</li>
							<li>
								<a
									href={resolve('admin/workspaces')}
									class:menu-active={isActive(resolve('admin/workspaces'))}
								>
									Workspaces
								</a>
							</li>
							<li>
								<a
									href={resolve('admin/plugins')}
									class:menu-active={isActive(resolve('admin/plugins'))}
								>
									Plugins
								</a>
							</li>
							<li>
								<a
									href={resolve('admin/providers')}
									class:menu-active={page.route.id?.startsWith('/(dashboard)/admin/providers') ===
										true}
								>
									Sign-in providers
								</a>
							</li>
						</ul>
					</details>
				</li>
			{/if}
		</ul>
	</div>
</aside>
