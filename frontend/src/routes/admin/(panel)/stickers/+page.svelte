<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import { formatBytes } from '$lib/format';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';

	let { data } = $props();
	let title = $state(''); let tags = $state(''); let categoryId = $state(''); let isActive = $state(true);
	let file = $state<File | null>(null); let previewUrl = $state('');
	let error = $state(''); let success = $state(''); let busy = $state(false);
	let fileInput: HTMLInputElement;
	let editing = $state<number | null>(null);
	let draft = $state({ title: '', tags: '', categoryId: '', isActive: true });
	let filter = $state('');

	const visible = $derived((data.items ?? []).filter((s) => (s.title + ' ' + s.tags.join(' ')).toLowerCase().includes(filter.trim().toLowerCase())));

	function pick(e: Event) {
		error = '';
		const f = (e.target as HTMLInputElement).files?.[0] ?? null;
		if (f && f.size > data.maxUploadBytes) { error = `That file is ${formatBytes(f.size)}. The limit is ${formatBytes(data.maxUploadBytes)}.`; file = null; previewUrl = ''; return; }
		file = f; previewUrl = f ? URL.createObjectURL(f) : '';
	}
	async function upload(e: SubmitEvent) {
		e.preventDefault();
		if (!file) { error = 'Choose a transparent PNG or WebP to upload.'; return; }
		busy = true; error = ''; success = '';
		const fd = new FormData();
		fd.set('file', file); fd.set('title', title); fd.set('tags', tags); fd.set('categoryId', categoryId); fd.set('isActive', String(isActive));
		const r = await adminApi.upload('/stickers', fd);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = 'Sticker uploaded.';
		title = ''; tags = ''; categoryId = ''; file = null; previewUrl = ''; fileInput.value = '';
		await invalidateAll();
	}
	function edit(s: NonNullable<typeof data.items>[number]) {
		editing = s.id;
		draft = { title: s.title, tags: s.tags.join(', '), categoryId: s.categoryId ? String(s.categoryId) : '', isActive: s.isActive };
	}
	async function save(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.patch(`/stickers/${id}`, { title: draft.title, tags: draft.tags.split(','), categoryId: draft.categoryId ? Number(draft.categoryId) : null, isActive: draft.isActive });
		busy = false;
		if (!r.ok) { error = r.message; return; }
		editing = null; success = 'Sticker saved.';
		await invalidateAll();
	}
	async function remove(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.del(`/stickers/${id}`);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = 'Sticker deleted.';
		await invalidateAll();
	}
</script>

<svelte:head><title>Stickers | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Stickers</h1>
<p class="mt-1 text-plum-soft">Transparent PNG or WebP images up to {formatBytes(data.maxUploadBytes)}.</p>

<form onsubmit={upload} class="mt-5 grid max-w-4xl gap-4 rounded-lg border border-line bg-white p-5 md:grid-cols-[140px_1fr]">
	<div class="checker grid aspect-square place-items-center overflow-hidden rounded-md border border-dashed border-pink">
		{#if previewUrl}<img src={previewUrl} alt="Selected sticker preview" class="max-h-full max-w-full object-contain" />{:else}<span class="px-2 text-center text-sm text-plum-soft">Preview appears here</span>{/if}
	</div>
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="sm:col-span-2"><label class="label" for="file">Image</label><input id="file" type="file" accept="image/png,image/webp" class="field" bind:this={fileInput} onchange={pick} required /></div>
		<div><label class="label" for="title">Title</label><input id="title" class="field" bind:value={title} maxlength="120" required /></div>
		<div><label class="label" for="cat">Category</label><select id="cat" class="field" bind:value={categoryId}><option value="">No category</option>{#each data.categories as c}<option value={c.id}>{c.name}</option>{/each}</select></div>
		<div class="sm:col-span-2"><label class="label" for="tags">Tags, separated by commas</label><input id="tags" class="field" bind:value={tags} placeholder="love, pink, cute" /></div>
		<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={isActive} /> Visible to visitors</label>
		<div class="sm:text-right"><button class="btn btn-plum" disabled={busy}>{busy ? 'Uploading' : 'Upload sticker'}</button></div>
		<div class="sm:col-span-2"><StatusMessage {error} {success} /></div>
	</div>
</form>

{#if data.items === null}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Stickers could not be loaded. Reload the page.</p>
{:else if data.items.length === 0}
	<p class="mt-8 text-plum-soft">No stickers yet. Upload the first one above.</p>
{:else}
	<div class="mt-8 max-w-xs"><label class="label" for="filter">Search by title or tag</label><input id="filter" class="field" bind:value={filter} /></div>
	<ul class="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
		{#each visible as s (s.id)}
			<li class="overflow-hidden rounded-lg border border-line bg-white {s.isActive ? '' : 'opacity-60'}">
				<div class="checker grid aspect-square place-items-center p-3"><img src={s.imageUrl} alt={s.title} loading="lazy" class="max-h-full max-w-full object-contain" /></div>
				<div class="space-y-3 p-4">
					{#if editing === s.id}
						<div><label class="label" for="et{s.id}">Title</label><input id="et{s.id}" class="field" bind:value={draft.title} maxlength="120" /></div>
						<div><label class="label" for="eg{s.id}">Tags</label><input id="eg{s.id}" class="field" bind:value={draft.tags} /></div>
						<div><label class="label" for="ec{s.id}">Category</label><select id="ec{s.id}" class="field" bind:value={draft.categoryId}><option value="">No category</option>{#each data.categories as c}<option value={String(c.id)}>{c.name}</option>{/each}</select></div>
						<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={draft.isActive} /> Visible</label>
						<div class="flex gap-2"><button class="btn btn-plum btn-sm" disabled={busy} onclick={() => save(s.id)}>Save</button><button class="btn btn-ghost btn-sm" onclick={() => (editing = null)}>Cancel</button></div>
					{:else}
						<div><p class="font-extrabold">{s.title}</p><p class="text-sm text-plum-soft">{s.categoryName ?? 'No category'}{s.tags.length ? ', ' + s.tags.join(', ') : ''}</p></div>
						<div class="flex gap-2"><button class="btn btn-ghost btn-sm" onclick={() => edit(s)}>Edit</button><ConfirmDelete disabled={busy} onconfirm={() => remove(s.id)} /></div>
					{/if}
				</div>
			</li>
		{/each}
	</ul>
{/if}
