<script lang="ts">
	import { failureMessage, formatMoment, type PluginHost } from '@maroid/plugin-sdk';
	import { ConfirmDialog } from '@maroid/ui';

	import type { PulseApi, SwarmConnection } from '../api';
	import { swarmOutcome } from './text';

	const OUTCOME_PARAM = 'swarm';

	let { host, api, zone }: { host: PluginHost; api: PulseApi; zone: string } = $props();

	let connection = $state<SwarmConnection | null>(null);
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let busy = $state(false);
	let failure = $state<string | null>(null);
	let confirmDialog = $state<ReturnType<typeof ConfirmDialog>>();

	// The callback returns here with the outcome in the query. It shows once, and a
	// reload must not show it again.
	const outcome = swarmOutcome(new URL(window.location.href).searchParams.get(OUTCOME_PARAM));

	function dropOutcome(): void {
		const address = new URL(window.location.href);
		if (address.searchParams.has(OUTCOME_PARAM)) {
			address.searchParams.delete(OUTCOME_PARAM);
			history.replaceState(history.state, '', address);
		}
	}

	function moment(value: string): string {
		return formatMoment(value, zone, { dateStyle: 'medium', timeStyle: 'short' });
	}

	async function load(): Promise<void> {
		status = 'loading';

		try {
			connection = await api.swarm.connection();
			status = connection ? 'ready' : 'error';
		} catch {
			status = 'error';
		}
	}

	async function connect(): Promise<void> {
		if (busy) {
			return;
		}

		busy = true;
		failure = null;

		try {
			const started = await api.swarm.start();
			if (started === null) {
				throw new Error('no address');
			}

			window.location.assign(started.url);
		} catch (error) {
			failure = failureMessage(error, 'Swarm did not open. Try again.');
			busy = false;
		}
	}

	async function disconnect(): Promise<void> {
		const proceed = await confirmDialog?.ask(
			'Pulse stops reading Swarm. Your Swarm check-ins stay.',
			{ title: 'Disconnect Swarm?', confirmLabel: 'Disconnect' }
		);
		if (!proceed || busy) {
			return;
		}

		busy = true;
		failure = null;

		try {
			await api.swarm.disconnect();
			await load();
		} catch (error) {
			failure = failureMessage(error, 'Swarm stays connected. Try again.');
		} finally {
			busy = false;
		}
	}

	$effect(() => {
		dropOutcome();
		void load();
	});
</script>

<!-- PULSE-FR-106, PULSE-FR-109: the connect, and the state of the connection. -->
<section class="panel mt-6 p-4">
	<h2 class="font-medium">Swarm</h2>

	{#if outcome}
		<div
			role="status"
			class={['alert alert-soft my-3', outcome.success ? 'alert-success' : 'alert-warning']}
		>
			<span>{outcome.text}</span>
		</div>
	{/if}

	{#if failure}
		<div role="alert" class="alert alert-error alert-soft my-3">
			<span>{failure}</span>
		</div>
	{/if}

	{#if status === 'loading' && connection === null}
		<span class="skeleton mt-2 block h-12 w-full" aria-hidden="true"></span>
	{:else if status === 'error' || connection === null}
		<div role="alert" class="alert alert-error alert-soft mt-2">
			<span>Failed to load the connection to Swarm.</span>
			<button type="button" class="btn btn-sm" onclick={() => load()}>Retry</button>
		</div>
	{:else if !connection.available}
		<p class="meta">This installation holds no credentials of Swarm, so it cannot connect.</p>
	{:else if connection.state === 'not_connected'}
		<p class="meta mb-3">
			Connect your Swarm account, and pulse reads your Swarm check-ins every hour.
		</p>
		<button type="button" class="btn btn-primary btn-sm" disabled={busy} onclick={connect}>
			Connect Swarm
		</button>
	{:else if connection.state === 'needs_reconnect'}
		<p class="mb-1">Swarm needs a reconnect.</p>
		{#if connection.failure}
			<p class="meta mb-3">{connection.failure}</p>
		{/if}
		<div class="flex gap-2">
			<button type="button" class="btn btn-primary btn-sm" disabled={busy} onclick={connect}>
				Reconnect Swarm
			</button>
			<button type="button" class="btn btn-ghost btn-sm" disabled={busy} onclick={disconnect}>
				Disconnect
			</button>
		</div>
	{:else}
		<p class="mb-1">Connected.</p>
		<p class="meta">
			{connection.synced_at ? `Last read ${moment(connection.synced_at)}.` : 'Not read yet.'}
			{#if connection.failure && connection.failed_at}
				The read of {moment(connection.failed_at)} failed: {connection.failure}
			{/if}
		</p>
		<div class="mt-3 flex gap-2">
			<a class="btn btn-sm" href={host.href('/swarm')}>Open the Swarm check-ins</a>
			<button type="button" class="btn btn-ghost btn-sm" disabled={busy} onclick={disconnect}>
				Disconnect
			</button>
		</div>
	{/if}
</section>

<ConfirmDialog bind:this={confirmDialog} />
