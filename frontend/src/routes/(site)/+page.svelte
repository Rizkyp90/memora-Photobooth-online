<script lang="ts">
	import HeroCollage from '$lib/components/HeroCollage.svelte';
	import Features from '$lib/components/Features.svelte';
	import TemplatesSection from '$lib/components/TemplatesSection.svelte';
	import HowItWorks from '$lib/components/HowItWorks.svelte';
	import RoomBand from '$lib/components/RoomBand.svelte';
	import Faq from '$lib/components/Faq.svelte';

	let { data } = $props();
</script>

<svelte:head>
	<title>Memora | Keep Your Little Moments.</title>
	<meta name="description" content="Memora is an online photobooth. Take photos solo or with friends in other places, decorate them, and share with a QR code. No account needed." />
</svelte:head>

<section class="mx-auto grid max-w-6xl items-center gap-8 px-5 pb-4 pt-10 lg:grid-cols-[1.05fr_1fr] lg:pt-14">
	<div>
		<p class="font-hand text-3xl font-bold text-plum-soft">Capture. Create. Share.</p>
		<h1 class="mt-1 text-[clamp(3rem,8vw,5.5rem)] font-black leading-[0.95]">Make memories together.</h1>
		<p class="mt-5 max-w-lg text-lg text-plum-soft">
			Your online photobooth studio for solo shots or friends in different places. Customize, decorate, and keep your
			best moments.
		</p>

		<div class="mt-8 grid gap-4 sm:grid-cols-2">
			<a href="/studio" class="group relative flex items-center gap-4 rounded-lg border-2 border-pink bg-blush p-4 shadow-paper transition-transform hover:-translate-y-0.5">
				<span class="grid h-12 w-12 shrink-0 place-items-center rounded-full bg-pink" aria-hidden="true">
					<svg viewBox="0 0 24 24" class="h-6 w-6" fill="none" stroke="#392936" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="8" r="4" /><path d="M4 21c1-4.5 4-6.5 8-6.5s7 2 8 6.5" /></svg>
				</span>
				<span class="flex-1">
					<span class="block font-display text-lg font-black">Start a solo booth</span>
					<span class="block text-sm text-plum-soft">Take photos, edit and download.</span>
				</span>
				<svg viewBox="0 0 20 20" class="h-5 w-5 transition-transform group-hover:translate-x-1" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 10h12M11 5l5 5-5 5" /></svg>
			</a>

			<a href="/room/create" class="group relative flex items-center gap-4 rounded-lg border-2 border-lavender bg-lavender/40 p-4 shadow-paper transition-transform hover:-translate-y-0.5">
				<span class="absolute -top-3 right-4 rounded-md bg-butter px-2.5 py-0.5 text-xs font-extrabold">2 / 4 / 8 people</span>
				<span class="grid h-12 w-12 shrink-0 place-items-center rounded-full bg-lavender" aria-hidden="true">
					<svg viewBox="0 0 24 24" class="h-6 w-6" fill="none" stroke="#392936" stroke-width="2" stroke-linecap="round"><circle cx="9" cy="9" r="3.5" /><circle cx="17" cy="10" r="2.8" /><path d="M2.5 20c.8-3.6 3.3-5.5 6.5-5.5s5.7 1.9 6.5 5.5M16 14.8c3 0 4.8 1.6 5.5 4.7" /></svg>
				</span>
				<span class="flex-1">
					<span class="block font-display text-lg font-black">Create a room</span>
					<span class="block text-sm text-plum-soft">Invite friends with a room code.</span>
				</span>
				<svg viewBox="0 0 20 20" class="h-5 w-5 transition-transform group-hover:translate-x-1" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 10h12M11 5l5 5-5 5" /></svg>
			</a>
		</div>
		{#if data.settings?.maintenanceMode}
			<p role="status" class="mt-3 text-sm font-bold text-danger">New sessions and rooms are paused while maintenance runs. Photos you already made stay available.</p>
		{/if}
	</div>

	<HeroCollage />
</section>

<Features />
<TemplatesSection categories={data.categories} templates={data.templates} />
<HowItWorks />
<RoomBand minutes={data.settings?.roomExpirationMinutes ?? null} />
<Faq settings={data.settings} />
