<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import { formatBytes } from '$lib/format';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';

	let { data } = $props();
	let title = $state(''); let description = $state(''); let categoryId = $state(''); let isActive = $state(true);
	let file = $state<File | null>(null); let previewUrl = $state('');
	let error = $state(''); let success = $state(''); let busy = $state(false);
	let fileInput: HTMLInputElement;
	let editing = $state<number | null>(null);
	let draft = $state({ title: '', description: '', categoryId: '', isActive: true });
	let filter = $state('');

	const visible = $derived((data.items ?? []).filter((b) => b.title.toLowerCase().includes(filter.trim().toLowerCase())));

	function pick(e: Event) {
		error = '';
		const f = (e.target as HTMLInputElement).files?.[0] ?? null;
		if (f && f.size > data.maxUploadBytes) { error = `That file is ${formatBytes(f.size)}. The limit is ${formatBytes(data.maxUploadBytes)}.`; file = null; previewUrl = ''; return; }
		file = f;
		previewUrl = f ? URL.createObjectURL(f) : '';
	}

	async function upload(e: SubmitEvent) {
		e.preventDefault();
		if (!file) { error = 'Choose an image to upload.'; return; }
		busy = true; error = ''; success = '';
		const fd = new FormData();
		fd.set('file', file); fd.set('title', title); fd.set('description', description);
		fd.set('categoryId', categoryId); fd.set('isActive', String(isActive));
		const r = await adminApi.upload('/backdrops', fd);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = 'Backdrop uploaded.';
		title = ''; description = ''; categoryId = ''; file = null; previewUrl = ''; fileInput.value = '';
		await invalidateAll();
	}

	function edit(b: NonNullable<typeof data.items>[number]) {
		editing = b.id;
		draft = { title: b.title, description: b.description, categoryId: b.categoryId ? String(b.categoryId) : '', isActive: b.isActive };
	}
	async function save(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.patch(`/backdrops/${id}`, { title: draft.title, description: draft.description, categoryId: draft.categoryId ? Number(draft.categoryId) : null, isActive: draft.isActive });
		busy = false;
		if (!r.ok) { error = r.message; return; }
		editing = null; success = 'Backdrop saved.';
		await invalidateAll();
	}
	async function remove(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.del(`/backdrops/${id}`);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = 'Backdrop deleted.';
		await invalidateAll();
	}
</script>

<svelte:head><title>Backdrops | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Backdrops</h1>
<p class="mt-1 text-plum-soft">Backgrounds that people can pick in the editor. PNG, JPEG or WebP up to {formatBytes(data.maxUploadBytes)}.</p>

<form onsubmit={upload} class="mt-5 grid max-w-4xl gap-4 rounded-lg border border-line bg-white p-5 md:grid-cols-[180px_1fr]">
	<div>
		<div class="aspect-[4/3] overflow-hidden rounded-md border border-dashed border-pink bg-blush">
			{#if previewUrl}<img src={previewUrl} alt="Selected backdrop preview" class="h-full w-full object-cover" />{:else}<div class="grid h-full place-items-center px-2 text-center text-sm text-plum-soft">Preview appears here</div>{/if}
		</div>
	</div>
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="sm:col-span-2"><label class="label" for="file">Image</label><input id="file" type="file" accept="image/png,image/jpeg,image/webp" class="field" bind:this={fileInput} onchange={pick} required /></div>
		<div><label class="label" for="title">Title</label><input id="title" class="field" bind:value={title} maxlength="120" required /></div>
		<div><label class="label" for="cat">Category</label>
			<select id="cat" class="field" bind:value={categoryId}><option value="">No category</option>{#each data.categories as c}<option value={c.id}>{c.name}</option>{/each}</select></div>
		<div class="sm:col-span-2"><label class="label" for="desc">Description</label><input id="desc" class="field" bind:value={description} maxlength="500" /></div>
		<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={isActive} /> Visible to visitors</label>
		<div class="sm:text-right"><button class="btn btn-plum" disabled={busy}>{busy ? 'Uploading' : 'Upload backdrop'}</button></div>
		<div class="sm:col-span-2"><StatusMessage {error} {success} /></div>
	</div>
</form>

{#if data.items === null}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Backdrops could not be loaded. Reload the page.</p>
{:else if data.items.length === 0}
	<p class="mt-8 text-plum-soft">No backdrops yet. Upload the first one above.</p>
{:else}
	<div class="mt-8 max-w-xs"><label class="label" for="filter">Search by title</label><input id="filter" class="field" bind:value={filter} /></div>
	<ul class="mt-4 grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
		{#each visible as b (b.id)}
			<li class="overflow-hidden rounded-lg border border-line bg-white {b.isActive ? '' : 'opacity-60'}">
				<div class="aspect-[4/3] bg-blush"><img src={b.thumbnailUrl} alt={b.title} loading="lazy" class="h-full w-full object-cover" /></div>
				<div class="space-y-3 p-4">
					{#if editing === b.id}
						<div><label class="label" for="et{b.id}">Title</label><input id="et{b.id}" class="field" bind:value={draft.title} maxlength="120" /></div>
						<div><label class="label" for="ed{b.id}">Description</label><input id="ed{b.id}" class="field" bind:value={draft.description} maxlength="500" /></div>
						<div><label class="label" for="ec{b.id}">Category</label><select id="ec{b.id}" class="field" bind:value={draft.categoryId}><option value="">No category</option>{#each data.categories as c}<option value={String(c.id)}>{c.name}</option>{/each}</select></div>
						<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={draft.isActive} /> Visible to visitors</label>
						<div class="flex gap-2"><button class="btn btn-plum btn-sm" disabled={busy} onclick={() => save(b.id)}>Save</button><button class="btn btn-ghost btn-sm" onclick={() => (editing = null)}>Cancel</button></div>
					{:else}
						<div><p class="font-extrabold">{b.title}</p><p class="text-sm text-plum-soft">{b.categoryName ?? 'No category'}{b.isActive ? '' : ', hidden'}</p></div>
						<div class="flex gap-2"><button class="btn btn-ghost btn-sm" onclick={() => edit(b)}>Edit</button><ConfirmDelete disabled={busy} onconfirm={() => remove(b.id)} /></div>
					{/if}
				</div>
			</li>
		{/each}
	</ul>
{/if}
