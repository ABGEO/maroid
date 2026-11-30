<script lang="ts">
	import { ApiError, failureMessage, formatMoment, type PluginHost } from '@maroid/plugin-sdk';
	import { ConfirmDialog } from '@maroid/ui';

	import type { JetLoversConnection, PulseApi } from '../api';
	import { jetloversProblem } from './text';

	let { host, api, zone }: { host: PluginHost; api: PulseApi; zone: string } = $props();

	let connection = $state<JetLoversConnection | null>(null);
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let busy = $state(false);
	let failure = $state<string | null>(null);
	let email = $state('');
	let password = $state('');
	let confirmDialog = $state<ReturnType<typeof ConfirmDialog>>();

	function moment(value: string): string {
		return formatMoment(value, zone, { dateStyle: 'medium', timeStyle: 'short' });
	}

	async function load(): Promise<void> {
		status = 'loading';

		try {
			connection = await api.jetlovers.connection();
			status = connection ? 'ready' : 'error';
		} catch {
			status = 'error';
		}
	}

	async function connect(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) {
			return;
		}

		busy = true;
		failure = null;

		try {
			connection = await api.jetlovers.connect(email.trim(), password);
		} catch (error) {
			failure =
				(error instanceof ApiError ? jetloversProblem(error.type) : undefined) ??
				failureMessage(error, 'JetLovers was not connected. Try again.');
		} finally {
			password = '';
			busy = false;
		}
	}

	async function disconnect(): Promise<void> {
		const proceed = await confirmDialog?.ask(
			'Pulse stops reading JetLovers and signs out there. Your flights stay.',
			{ title: 'Disconnect JetLovers?', confirmLabel: 'Disconnect' }
		);
		if (!proceed || busy) {
			return;
		}

		busy = true;
		failure = null;

		try {
			await api.jetlovers.disconnect();
			await load();
		} catch (error) {
			failure = failureMessage(error, 'JetLovers stays connected. Try again.');
		} finally {
			busy = false;
		}
	}

	$effect(() => {
		void load();
	});
</script>

{#snippet disconnectButton()}
	<button
		type="button"
		class="btn btn-ghost btn-sm text-error"
		disabled={busy}
		onclick={disconnect}
	>
		Disconnect
	</button>
{/snippet}

{#snippet signIn(label: string, reconnect: boolean)}
	<form class="grid gap-3 sm:grid-cols-2" onsubmit={connect}>
		<label class="flex flex-col gap-1">
			<span class="label">Email at JetLovers</span>
			<input
				class="input input-sm w-full"
				type="email"
				autocomplete="username"
				required
				minlength="3"
				maxlength="254"
				disabled={busy}
				bind:value={email}
			/>
		</label>
		<label class="flex flex-col gap-1">
			<span class="label">Password at JetLovers</span>
			<input
				class="input input-sm w-full"
				type="password"
				autocomplete="current-password"
				required
				maxlength="200"
				disabled={busy}
				bind:value={password}
			/>
		</label>
		<span class="label whitespace-normal sm:col-span-2">
			Pulse signs in once and keeps the token of JetLovers, never the password.
		</span>
		<div class="flex justify-end gap-2 sm:col-span-2">
			{#if reconnect}
				{@render disconnectButton()}
			{/if}
			<button type="submit" class="btn btn-primary btn-sm" disabled={busy}>{label}</button>
		</div>
	</form>
{/snippet}

<section class="panel mt-6 p-4">
	<h2 class="font-medium">JetLovers</h2>

	{#if failure}
		<div role="alert" class="alert alert-error alert-soft my-3">
			<span>{failure}</span>
		</div>
	{/if}

	{#if status === 'loading' && connection === null}
		<span class="skeleton mt-2 block h-12 w-full" aria-hidden="true"></span>
	{:else if status === 'error' || connection === null}
		<div role="alert" class="alert alert-error alert-soft mt-2">
			<span>Failed to load the connection to JetLovers.</span>
			<button type="button" class="btn btn-sm" onclick={() => load()}>Retry</button>
		</div>
	{:else if connection.state === 'not_connected'}
		<p class="meta mb-3">Connect your JetLovers account, and pulse reads your flights every day.</p>
		{@render signIn('Connect JetLovers', false)}
	{:else if connection.state === 'needs_reconnect'}
		<p class="meta mb-3">
			JetLovers needs a reconnect.
			{#if connection.failure}
				{connection.failure}
			{/if}
		</p>
		{@render signIn('Reconnect JetLovers', true)}
	{:else}
		<p class="meta mb-3">
			Connected. {connection.synced_at
				? `Last read ${moment(connection.synced_at)}.`
				: 'Not read yet.'}
			{#if connection.failure && connection.failed_at}
				The read of {moment(connection.failed_at)} failed: {connection.failure}
			{/if}
		</p>
		<div class="flex gap-2">
			<a class="btn btn-sm" href={host.href('/flights')}>Open the flights</a>
			{@render disconnectButton()}
		</div>
	{/if}
</section>

<ConfirmDialog bind:this={confirmDialog} />
