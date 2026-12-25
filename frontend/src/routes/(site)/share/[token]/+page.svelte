<script lang="ts">
	import { onMount } from 'svelte';
	let { data } = $props();
	// The owner's session cookie only travels to /api, so the server render cannot see it.
	// For a private link the browser asks again, and the cookie goes along.
	let override = $state<NonNullable<typeof data.share> | null>(null);
	$effect(() => {
		void data.token;
		override = null;
	});
	onMount(async () => {
		if (data.status !== 403) return;
		const r = await fetch(`/api/shares/${data.token}`).catch(() => null);
		if (r?.ok) override = (await r.json()).data;
	});
	const s = $derived(override ?? data.share);
	const fmt = (d: string) => new Intl.DateTimeFormat(undefined, { dateStyle: 'long' }).format(new Date(d));
	const status = $derived(override ? 200 : data.status);
	const problem = $derived(
		status === 410 ? { title: 'This link is no longer available', text: 'It has expired, or the person who shared it turned it off.' }
		: status === 403 ? { title: 'This link is private', text: 'Its owner has made it visible only in their own browser.' }
		: status === 404 ? { title: 'We could not find this link', text: 'Check that the address is complete, or ask for a new QR code.' }
		: { title: 'This page is not available right now', text: 'Please try again in a moment.' }
	);
</script>

<svelte:head>
	<title>{s?.title || s?.caption ? `${s.title || s.caption} | Memora` : 'Shared on Memora'}</title>
	<meta name="robots" content="noindex" />
	{#if s}
		<meta property="og:title" content={s.caption || 'A photo made on Memora'} />
		<meta property="og:image" content={s.previewUrl} />
		<meta name="twitter:card" content="summary_large_image" />
	{/if}
</svelte:head>

<section class="mx-auto max-w-3xl px-5 py-12">
	{#if s}
		<div class="mx-auto w-fit max-w-full rounded-md bg-white p-3 shadow-lift">
			<img src={s.previewUrl} alt={s.caption || 'A photo result made on Memora'} class="max-h-[75vh] w-auto max-w-full" />
		</div>
		<div class="mx-auto mt-6 max-w-lg text-center">
			<h1 class="break-words text-3xl font-black">{s.title || 'Shared with you'}</h1>
			{#if s.caption}<p class="mt-1 break-words font-hand text-3xl font-bold">{s.caption}</p>{/if}
			<p class="mt-2 text-sm text-plum-soft">Made on {fmt(s.createdAt)}. Available until {fmt(s.expiresAt)}.</p>
			<div class="mt-5 flex flex-wrap justify-center gap-3">
				<a class="btn btn-plum" href="{s.imageUrl}&download=1">Download</a>
				{#if s.guestbook}<a class="btn btn-ghost" href="/guestbook/{data.token}">Guestbook</a>{/if}
				<a class="btn btn-ghost" href="/studio">Make your own</a>
			</div>
		</div>
	{:else}
		<div class="mx-auto max-w-md py-10 text-center">
			<h1 class="text-3xl font-black">{problem.title}</h1>
			<p class="mt-3 text-plum-soft">{problem.text}</p>
			<a href="/studio" class="btn btn-plum mt-6">Make your own</a>
		</div>
	{/if}
</section>
