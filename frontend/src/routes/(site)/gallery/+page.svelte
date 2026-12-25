<script lang="ts">
	import { onMount } from 'svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { formatDate, formatDateTime, localDay, sessionName, styleName } from '$lib/gallery';
	import { forgetShare, studioApi } from '$lib/studio/api';
	import type { GalleryItem } from '$lib/types';

	let items = $state<GalleryItem[]>([]);
	let phase = $state<'loading' | 'failed' | 'ready'>('loading');
	let error = $state('');
	let notice = $state('');
	let kind = $state('all');
	let style = $state('all');
	let day = $state('');

	const shown = $derived(
		items.filter((i) => (kind === 'all' || i.kind === kind) && (style === 'all' || (i.finished && i.mode === style)) && (!day || localDay(i.createdAt) === day))
	);
	const filtered = $derived(kind !== 'all' || style !== 'all' || day !== '');
	const reset = () => { kind = 'all'; style = 'all'; day = ''; };

	async function load() {
		phase = 'loading';
		const r = await studioApi.list();
		if (!r.ok) { error = r.message; phase = 'failed'; return; }
		error = '';
		items = r.data;
		phase = 'ready';
	}
	onMount(load);

	async function remove(id: string) {
		error = ''; notice = '';
		const r = await studioApi.remove(id);
		if (!r.ok) { error = r.message; return; }
		forgetShare(id);
		items = items.filter((i) => i.id !== id);
		notice = 'The session and its photos were deleted.';
	}
</script>

<svelte:head><title>Gallery | Memora</title></svelte:head>

<section class="mx-auto max-w-6xl px-5 py-10">
	<h1 class="text-4xl font-black sm:text-5xl">Your gallery</h1>
	<p class="mt-2 max-w-2xl text-plum-soft">Sessions made in this browser. Each one is removed after the date shown on it, so download what you want to keep.</p>

	{#if phase === 'loading'}
		<p role="status" class="mt-8 text-plum-soft">Loading your gallery</p>
	{:else if phase === 'failed'}
		<div class="mt-8 max-w-md space-y-3"><StatusMessage {error} /><button class="btn btn-ghost" onclick={load}>Try again</button></div>
	{:else}
		<div class="mt-6 max-w-2xl"><StatusMessage {error} success={notice} /></div>
		{#if items.length === 0}
			<div class="mt-6 rounded-lg border border-dashed border-line bg-white p-8 text-center">
				<h2 class="text-xl font-extrabold">Nothing here yet</h2>
				<p class="mx-auto mt-2 max-w-md text-plum-soft">Photos you take will show up here. There is no account, so they stay with this browser.</p>
				<a href="/studio" class="btn btn-plum mt-5">Start a booth</a>
			</div>
		{:else}
			<div class="mt-6 flex flex-wrap items-end gap-3">
				<div><label class="label" for="f-kind">Session</label><select id="f-kind" class="field !bg-white" bind:value={kind}><option value="all">Solo and group</option><option value="solo">Solo</option><option value="group">Group</option></select></div>
				<div><label class="label" for="f-style">Style</label><select id="f-style" class="field !bg-white" bind:value={style}><option value="all">Any style</option><option value="strip">Photo strip</option><option value="polaroid">Polaroid</option><option value="custom">Free design</option></select></div>
				<div><label class="label" for="f-day">Made on</label><input id="f-day" type="date" class="field !bg-white" bind:value={day} /></div>
				{#if filtered}<button class="btn btn-ghost" onclick={reset}>Clear filters</button>{/if}
			</div>

			{#if shown.length === 0}
				<p class="mt-8 text-plum-soft">No session matches these filters.</p>
			{:else}
				<ul class="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
					{#each shown as item (item.id)}
						<li class="flex flex-col rounded-md border border-line bg-white p-3 shadow-paper">
							<a href="/gallery/{item.id}" class="grid h-64 place-items-center overflow-hidden rounded-sm bg-cream">
								<img src={item.previewUrl} alt="{sessionName(item.title, item.kind)}, made {formatDate(item.createdAt)}" loading="lazy" class="h-full w-full min-h-0 object-contain p-1" />
							</a>
							<h2 class="mt-3 truncate text-lg font-extrabold">{sessionName(item.title, item.kind)}</h2>
							<p class="text-sm text-plum-soft">{item.kind === 'group' ? 'Group' : 'Solo'}, {item.finished ? styleName(item.mode).toLowerCase() : 'not finished'}, {formatDate(item.createdAt)}</p>
							<p class="text-sm text-plum-soft">{item.shared ? 'Shared. ' : ''}Kept until {formatDateTime(item.expiresAt)}</p>
							<div class="mt-auto flex flex-wrap gap-2 pt-3">
								<a class="btn btn-plum btn-sm" href="/gallery/{item.id}">View</a>
								{#if item.finished}
									<a class="btn btn-ghost btn-sm" href="/api/sessions/{item.id}/composition/export?variant=full&download=1">Download</a>
									<a class="btn btn-ghost btn-sm" href="/gallery/{item.id}#share">Share</a>
								{:else}
									<a class="btn btn-ghost btn-sm" href="/editor/{item.id}">Finish design</a>
								{/if}
								<ConfirmDelete onconfirm={() => remove(item.id)} />
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		{/if}
	{/if}
</section>
