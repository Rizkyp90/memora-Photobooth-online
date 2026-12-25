<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { formatDateTime } from '$lib/gallery';
	import { guestbookApi } from '$lib/studio/api';
	import type { GuestbookView } from '$lib/types';

	const token = (page.params.token ?? '').replace(/[^A-Za-z0-9_-]/g, '').slice(0, 80);
	const reactions = [['heart', '❤️', 'Heart'], ['laugh', '😂', 'Laugh'], ['love', '😍', 'Love'], ['party', '🥳', 'Party'], ['clap', '👏', 'Clap']];
	const paper = ['bg-white', 'bg-blush', 'bg-butter/50', 'bg-mint'];

	let book = $state<GuestbookView | null>(null);
	let status = $state(0);
	let name = $state('');
	let message = $state('');
	let website = $state('');
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	// What this browser already reacted to or reported. Nothing about it is stored on the server.
	let done = $state<string[]>([]);
	const KEY = 'memora.guestbook';

	const problem = $derived(
		status === 410 ? { title: 'This link is no longer available', text: 'It has expired, or the person who shared it turned it off.' }
		: status === 403 ? { title: 'This guestbook is private', text: 'Its owner has made the link visible only in their own browser.' }
		: status === 404 ? { title: 'There is no guestbook here', text: 'It may be switched off, or the address is not complete.' }
		: { title: 'This page is not available right now', text: 'Please try again in a moment.' }
	);
	// Spread colours by id so a note keeps its colour when new ones arrive.
	const tone = (id: string) => paper[parseInt(id.slice(0, 2), 16) % paper.length];

	async function load() {
		const r = await guestbookApi.get(token);
		if (r.ok) { book = r.data; status = 200; } else status = r.status || 503;
	}
	onMount(() => {
		try { done = JSON.parse(localStorage.getItem(KEY) ?? '[]'); } catch { /* storage may be unavailable */ }
		void load();
	});
	function remember(mark: string) {
		done = [...done, mark].slice(-500);
		try { localStorage.setItem(KEY, JSON.stringify(done)); } catch { /* ignore */ }
	}

	async function send(e: SubmitEvent) {
		e.preventDefault();
		busy = true; error = ''; notice = '';
		const r = await guestbookApi.post(token, { name, message, website });
		busy = false;
		if (!r.ok) { error = r.message; return; }
		message = '';
		notice = book?.readable ? 'Your message is in the guestbook.' : 'Your message was sent. Only the owner can read it.';
		await load();
	}
	async function react(id: string, key: string) {
		error = ''; notice = '';
		remember(`${id}:${key}`);
		const r = await guestbookApi.react(token, id, key);
		if (!r.ok) { error = r.message; done = done.filter((d) => d !== `${id}:${key}`); return; }
		const entry = book?.entries.find((x) => x.id === id);
		if (entry) entry.reactions[key] = (entry.reactions[key] ?? 0) + 1;
	}
	async function report(id: string) {
		error = ''; notice = '';
		const r = await guestbookApi.report(token, id);
		if (!r.ok) { error = r.message; return; }
		remember(`${id}:report`);
		notice = 'Thank you. A moderator can now review that message.';
	}
	async function remove(id: string) {
		error = ''; notice = '';
		const r = await guestbookApi.remove(token, id);
		if (!r.ok) { error = r.message; return; }
		notice = 'Message deleted.';
		await load();
	}
</script>

<svelte:head><title>Guestbook | Memora</title><meta name="robots" content="noindex" /></svelte:head>

<section class="mx-auto max-w-5xl px-5 py-10">
	{#if status === 0}
		<p role="status" class="text-plum-soft">Opening the guestbook</p>
	{:else if !book}
		<div class="mx-auto max-w-md py-10 text-center">
			<h1 class="text-3xl font-black">{problem.title}</h1>
			<p class="mt-3 text-plum-soft">{problem.text}</p>
			<a href="/studio" class="btn btn-plum mt-6">Make your own</a>
		</div>
	{:else}
		<h1 class="text-4xl font-black sm:text-5xl">Guestbook</h1>
		{#if book.title || book.caption}<p class="mt-1 break-words font-hand text-3xl font-bold">{book.title || book.caption}</p>{/if}
		<p class="mt-1 text-sm text-plum-soft">Open until {formatDateTime(book.expiresAt)}.</p>

		<div class="mt-6 grid items-start gap-8 md:grid-cols-[280px_minmax(0,1fr)]">
			<aside class="space-y-5">
				<a href="/share/{token}" class="mx-auto block w-fit rounded-md bg-white p-2.5 shadow-lift"><img src={book.previewUrl} alt="The shared design" class="max-h-80 w-auto max-w-full" /></a>
				{#if book.acceptingMessages}
					<form onsubmit={send} class="space-y-3">
						<h2 class="text-xl font-extrabold">Leave a message</h2>
						<div><label class="label" for="g-name">Your name {book.allowAnonymous ? '(optional)' : ''}</label><input id="g-name" class="field !bg-white" maxlength="40" required={!book.allowAnonymous} bind:value={name} autocomplete="off" /></div>
						<div><label class="label" for="g-msg">Message</label><textarea id="g-msg" class="field !bg-white" rows="4" maxlength="500" required bind:value={message}></textarea><p class="text-right text-xs text-plum-soft">{[...message].length} of 500</p></div>
						<div class="hidden" aria-hidden="true"><label>Website <input tabindex="-1" autocomplete="off" bind:value={website} /></label></div>
						<button class="btn btn-plum w-full" disabled={busy}>{busy ? 'Sending' : 'Sign the guestbook'}</button>
						{#if !book.public}<p class="text-sm text-plum-soft">Only the owner can read what is written here.</p>{/if}
					</form>
				{:else}
					<p class="rounded-md bg-butter/50 p-3 text-sm">This guestbook is not taking new messages.</p>
				{/if}
			</aside>

			<div>
				<div class="mb-4"><StatusMessage {error} success={notice} /></div>
				{#if !book.readable}
					<p class="text-plum-soft">The messages are private.</p>
				{:else if book.entries.length === 0}
					<p class="text-plum-soft">No messages yet. {book.acceptingMessages ? 'Be the first to write one.' : ''}</p>
				{:else}
					<ul class="gap-5 sm:columns-2">
						{#each book.entries as m, i (m.id)}
							<li class="relative mb-6 break-inside-avoid rounded-sm border border-line p-4 pt-5 shadow-paper {tone(m.id)} {i % 2 ? 'sm:rotate-[0.6deg]' : 'sm:-rotate-[0.6deg]'}">
								<span class="washi absolute -top-2 left-1/2 h-4 w-16 -translate-x-1/2" aria-hidden="true"></span>
								<p class="whitespace-pre-line break-words">{m.message}</p>
								<p class="mt-2 break-words font-hand text-2xl font-bold leading-tight">{m.author}</p>
								<p class="text-xs text-plum-soft">{formatDateTime(m.createdAt)}</p>
								<div class="mt-3 flex flex-wrap gap-1.5">
									{#each reactions as [key, emoji, label]}
										<button type="button" class="rounded-md border border-line bg-white px-2 py-1 text-sm hover:bg-blush disabled:border-plum disabled:bg-pink/60" disabled={done.includes(`${m.id}:${key}`)} aria-label="{label}, {m.reactions[key] ?? 0}" onclick={() => react(m.id, key)}>{emoji}{#if m.reactions[key]}<span class="ml-1 font-bold">{m.reactions[key]}</span>{/if}</button>
									{/each}
								</div>
								<div class="mt-2">
									{#if book.isOwner}
										<ConfirmDelete onconfirm={() => remove(m.id)} />
									{:else}
										<button type="button" class="text-xs text-plum-soft underline disabled:no-underline" disabled={done.includes(`${m.id}:report`)} onclick={() => report(m.id)}>{done.includes(`${m.id}:report`) ? 'Reported' : 'Report'}</button>
									{/if}
								</div>
							</li>
						{/each}
					</ul>
				{/if}
			</div>
		</div>
	{/if}
</section>
