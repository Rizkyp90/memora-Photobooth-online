<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { tick } from 'svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import SharePanel from '$lib/components/SharePanel.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { formatDateTime, sessionName, styleName } from '$lib/gallery';
	import { forgetShare, studioApi } from '$lib/studio/api';
	import type { ModerationEntry, PhotoSession } from '$lib/types';

	const id = $derived(page.params.id as string);
	let session = $state<PhotoSession | null>(null);
	let phase = $state<'loading' | 'missing' | 'ready'>('loading');
	let finished = $state(false);
	let mode = $state('strip');
	let stamp = $state('');
	let title = $state('');
	let messages = $state<ModerationEntry[]>([]);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	async function load(sid: string) {
		phase = 'loading';
		const r = await studioApi.get(sid);
		if (!r.ok) { phase = 'missing'; return; }
		session = r.data;
		title = r.data.title;
		mode = r.data.mode;
		const c = await studioApi.getComposition(sid);
		finished = false;
		if (c.ok) {
			const full = c.data as typeof c.data & { hasExport: boolean };
			finished = full.hasExport;
			mode = full.mode;
			stamp = full.updatedAt;
		}
		await loadMessages(sid);
		phase = 'ready';
		await tick();
		if (location.hash === '#share') document.getElementById('share')?.scrollIntoView();
	}
	async function loadMessages(sid: string) {
		const r = await studioApi.ownerGuestbook(sid);
		if (r.ok) messages = r.data;
	}
	$effect(() => { void load(id); });

	// The share panel creates links, which moves the expiry date.
	async function shareChanged() {
		const r = await studioApi.get(id);
		if (r.ok) session = r.data;
		await loadMessages(id);
	}
	async function rename(e: SubmitEvent) {
		e.preventDefault();
		busy = true; error = ''; notice = '';
		const r = await studioApi.setTitle(id, title);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		session = r.data;
		title = r.data.title;
		notice = 'Title saved.';
	}
	async function removeMessage(entry: string) {
		error = ''; notice = '';
		const r = await studioApi.ownerDeleteMessage(id, entry);
		if (!r.ok) { error = r.message; return; }
		messages = messages.filter((m) => m.id !== entry);
		notice = 'Message deleted.';
	}
	async function remove() {
		busy = true;
		const r = await studioApi.remove(id);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		forgetShare(id);
		await goto('/gallery');
	}
</script>

<svelte:head><title>{session ? sessionName(session.title, session.kind) : 'Gallery'} | Memora</title></svelte:head>

<section class="mx-auto max-w-5xl px-5 py-10">
	<a href="/gallery" class="text-sm font-bold underline">Back to gallery</a>
	{#if phase === 'loading'}
		<p role="status" class="mt-6 text-plum-soft">Loading</p>
	{:else if phase === 'missing'}
		<div class="mx-auto max-w-md py-10 text-center">
			<h1 class="text-3xl font-black">This session is not available</h1>
			<p class="mt-3 text-plum-soft">It may have expired, been deleted, or been made in a different browser.</p>
			<a href="/studio" class="btn btn-plum mt-6">Start a booth</a>
		</div>
	{:else if session}
		<h1 class="mt-3 break-words text-4xl font-black">{sessionName(session.title, session.kind)}</h1>
		<p class="mt-2 text-plum-soft">{session.kind === 'group' ? 'Group' : 'Solo'} session, {finished ? styleName(mode).toLowerCase() : 'not finished'}. Made {formatDateTime(session.createdAt)}. Kept until {formatDateTime(session.expiresAt)}.</p>

		<div class="mt-6 grid items-start gap-8 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
			<div class="space-y-4">
				{#if finished}
					<div class="mx-auto w-fit max-w-full rounded-md bg-white p-3 shadow-lift">
						<img src="/api/sessions/{id}/composition/export?variant=preview&v={encodeURIComponent(stamp)}" alt="Your finished design" class="max-h-[70vh] w-auto max-w-full" />
					</div>
				{:else}
					<div class="rounded-lg border border-dashed border-line bg-white p-8 text-center">
						<p class="text-plum-soft">There is no finished picture yet. Open the editor, then choose Save to gallery.</p>
					</div>
				{/if}
				<div class="flex flex-wrap justify-center gap-3">
					{#if finished}<a class="btn btn-plum" href="/api/sessions/{id}/composition/export?variant=full&download=1">Download</a>{/if}
					<a class="btn {finished ? 'btn-ghost' : 'btn-plum'}" href="/editor/{id}">Open the editor</a>
				</div>
			</div>

			<div class="space-y-6">
				<form onsubmit={rename} class="flex items-end gap-2">
					<div class="min-w-0 flex-1"><label class="label" for="title">Title</label><input id="title" class="field" maxlength="80" bind:value={title} placeholder="Name this memory" /></div>
					<button class="btn btn-ghost" disabled={busy || title === session.title}>Save</button>
				</form>
				<StatusMessage {error} success={notice} />
				<div id="share">
					{#if finished}
						{#key id}<SharePanel sessionId={id} onchange={shareChanged} />{/key}
					{:else}
						<p class="border-t border-line pt-5 text-sm text-plum-soft">You can share this session once it has a finished picture.</p>
					{/if}
				</div>
			</div>
		</div>

		{#if messages.length > 0}
			<section class="mt-10" aria-labelledby="msg-title">
				<h2 id="msg-title" class="text-2xl font-black">Guestbook messages</h2>
				<ul class="mt-4 divide-y divide-line rounded-lg border border-line bg-white">
					{#each messages as m (m.id)}
						<li class="flex flex-wrap items-start justify-between gap-3 p-4">
							<div class="min-w-0 flex-1">
								<p class="text-sm text-plum-soft"><strong class="text-plum">{m.author}</strong>, {formatDateTime(m.createdAt)}{m.reports > 0 ? `. Reported ${m.reports} ${m.reports === 1 ? 'time' : 'times'}` : ''}{m.hidden ? '. Hidden by a moderator' : ''}</p>
								<p class="whitespace-pre-line break-words">{m.message}</p>
							</div>
							<ConfirmDelete onconfirm={() => removeMessage(m.id)} />
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		<section class="mt-10" aria-labelledby="ph-title">
			<h2 id="ph-title" class="text-2xl font-black">Original photos</h2>
			<ul class="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-4">
				{#each session.photos as p, i (p.id)}
					<li>
						<img src={p.previewUrl} alt="Photo {i + 1}" loading="lazy" class="aspect-[4/3] w-full rounded-md border border-line bg-white object-cover shadow-paper" />
						<a class="btn btn-ghost btn-sm mt-2" href={p.originalUrl} download="memora-photo-{i + 1}.jpg">Download</a>
					</li>
				{/each}
			</ul>
		</section>

		<div class="mt-10 border-t border-line pt-5">
			<ConfirmDelete label="Delete this session" disabled={busy} onconfirm={remove} />
			<p class="mt-2 text-sm text-plum-soft">Removes the photos, the finished picture, its link and its guestbook at once.</p>
		</div>
	{/if}
</section>
