<script lang="ts">
	import { today } from '@maroid/plugin-sdk';

	import { addDays } from './days';

	let {
		pushUrl,
		zone,
		metricKey = 'steps'
	}: { pushUrl: string; zone: string; metricKey?: string } = $props();

	const yesterday = $derived(addDays(today(zone), -1));
	const example = $derived(
		JSON.stringify({ items: [{ metric: metricKey, date: yesterday, value: 8421 }] }, null, 2)
	);

	let copiedUrl = $state<string | null>(null);

	async function copy(): Promise<void> {
		try {
			await navigator.clipboard.writeText(pushUrl);
			copiedUrl = pushUrl;
		} catch (error) {
			console.error('Failed to copy the push address', error);
		}
	}
</script>

<details class="collapse-arrow panel collapse mt-6">
	<summary class="collapse-title font-medium">Set up the shortcut on your iPhone</summary>
	<div class="collapse-content text-sm">
		<p class="mb-2">The shortcut sends each push to this address:</p>
		<div class="mb-4 flex gap-2">
			<input
				class="input input-sm w-full font-mono text-xs"
				readonly
				value={pushUrl}
				aria-label="The push address"
			/>
			<button type="button" class="btn btn-sm" onclick={copy}>
				{copiedUrl === pushUrl ? 'Copied' : 'Copy'}
			</button>
		</div>

		<p class="mb-2">One push in full, with the steps of yesterday:</p>
		<pre class="bg-base-200 rounded-box mb-4 overflow-x-auto p-3 text-xs"><code
				>POST {pushUrl}
Authorization: Bearer &lt;your API key&gt;
Content-Type: application/json

{example}</code
			></pre>

		<p class="mb-2">
			The answer is <code>{'{"stored": 1}'}</code>. A second push of the same day replaces the
			value. A refused push names each item it refused.
		</p>

		<h3 class="mt-4 mb-2 font-medium">The shortcut</h3>
		<ol class="mb-4 list-decimal space-y-1 pl-5">
			<li>Create an API key on your profile, under API keys, and copy it.</li>
			<li>In the app Shortcuts, create a shortcut named "Send steps to pulse".</li>
			<li>
				Add "Find Health Samples". Set the type to Steps, the start date to Yesterday, and group by
				Day.
			</li>
			<li>Add "Calculate Statistics" with Sum of the Health Samples.</li>
			<li>
				Add "Adjust Date" to subtract 1 day from Current Date, then "Format Date" with the custom
				format <code>yyyy-MM-dd</code>.
			</li>
			<li>
				Add "Get Contents of URL" with the address above and the method POST. Add the header
				Authorization with <code>Bearer</code>, a space, and the key.
			</li>
			<li>
				Set the request body to JSON. Add the field <code>items</code> of type Array, and in it one
				Dictionary: <code>metric</code> as Text <code>{metricKey}</code>, <code>date</code> as the
				Formatted Date, and <code>value</code> as the Statistics.
			</li>
			<li>Add "Show Result" with the Contents of URL, then run the shortcut once.</li>
		</ol>

		<h3 class="mb-2 font-medium">The automation</h3>
		<ol class="list-decimal space-y-1 pl-5">
			<li>
				In Shortcuts, open Automation and create a personal automation on "Alarm is stopped", or on
				a time of day in the morning.
			</li>
			<li>Choose "Run Immediately", and pick the shortcut "Send steps to pulse".</li>
			<li>
				The iPhone locks Health while it is locked, so pick a moment when you hold the phone
				unlocked.
			</li>
		</ol>
	</div>
</details>
