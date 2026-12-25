<script lang="ts">
	import { formatRetention } from '$lib/format';
	import type { PublicSettings } from '$lib/types';
	let { settings }: { settings: PublicSettings | null } = $props();

	const items = $derived([
		{ q: 'Do I need an account?', a: 'No. Open Memora and start taking photos. It never asks for an email address, a phone number or a password.' },
		{
			q: 'How long are my photos kept?',
			a: settings
				? `Photos from a session are removed after ${formatRetention(settings.photoRetentionHours)}. Results you share stay available for ${settings.shareRetentionDays} days.`
				: 'Photos are temporary and removed automatically after a short time.'
		},
		{ q: 'How does a room work?', a: 'The host creates a room for 2, 4 or 8 people and shares the code or link. Everyone takes their own photos on their own device, then the host combines them into one frame.' },
		{ q: 'What if I block camera access?', a: 'Memora cannot take photos without it. You will see a message with steps to allow the camera in your browser settings, then you can try again.' },
		{ q: 'Which devices work?', a: 'Any modern browser with a camera. On a phone you can switch between the front and rear cameras.' }
	]);
</script>

<section class="mx-auto max-w-3xl px-5 pt-16" aria-labelledby="faq-title">
	<h2 id="faq-title" class="text-3xl font-black">Questions</h2>
	<div class="mt-5 divide-y divide-line rounded-lg border border-line bg-white">
		{#each items as item}
			<details class="group p-5">
				<summary class="flex cursor-pointer list-none items-center justify-between gap-4 font-display text-lg font-extrabold">
					{item.q}
					<svg class="h-5 w-5 shrink-0 transition-transform group-open:rotate-45" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d="M10 4v12M4 10h12" /></svg>
				</summary>
				<p class="mt-2 max-w-prose text-plum-soft">{item.a}</p>
			</details>
		{/each}
	</div>
</section>
