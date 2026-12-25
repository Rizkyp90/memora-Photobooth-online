<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import { formatBytes } from '$lib/format';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';

	let { data } = $props();
	const categories = ['sans', 'rounded', 'handwritten', 'serif', 'display'];
	let family = $state(''); let category = $state('sans'); let isActive = $state(true); let file = $state<File | null>(null);
	let error = $state(''); let success = $state(''); let busy = $state(false);
	let fileInput: HTMLInputElement;
	let editing = $state<number | null>(null);
	let draft = $state({ family: '', category: 'sans', isActive: true });

	// Load each uploaded font so the sample text really uses it.
	$effect(() => {
		for (const f of data.items ?? []) {
			const name = `memora-font-${f.id}`;
			if ([...document.fonts].some((x) => x.family === name)) continue;
			new FontFace(name, `url(${f.fileUrl})`).load().then((ff) => document.fonts.add(ff)).catch(() => {});
		}
	});

	function pick(e: Event) {
		error = '';
		const f = (e.target as HTMLInputElement).files?.[0] ?? null;
		if (f && f.size > data.maxUploadBytes) { error = `That file is ${formatBytes(f.size)}. The limit is ${formatBytes(data.maxUploadBytes)}.`; file = null; return; }
		file = f;
	}
	async function upload(e: SubmitEvent) {
		e.preventDefault();
		if (!file) { error = 'Choose a font file to upload.'; return; }
		busy = true; error = ''; success = '';
		const fd = new FormData();
		fd.set('file', file); fd.set('family', family); fd.set('category', category); fd.set('isActive', String(isActive));
		const r = await adminApi.upload('/fonts', fd);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = 'Font uploaded.'; family = ''; file = null; fileInput.value = '';
		await invalidateAll();
	}
	async function save(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.patch(`/fonts/${id}`, draft);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		editing = null; success = 'Font saved.';
		await invalidateAll();
	}
	async function remove(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.del(`/fonts/${id}`);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = 'Font deleted.';
		await invalidateAll();
	}
</script>

<svelte:head><title>Fonts | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Fonts</h1>
<p class="mt-1 text-plum-soft">WOFF2, WOFF, TTF or OTF files up to {formatBytes(data.maxUploadBytes)}. Only upload fonts you have the right to use on a website.</p>

<form onsubmit={upload} class="mt-5 grid max-w-3xl gap-3 rounded-lg border border-line bg-white p-5 sm:grid-cols-2">
	<div class="sm:col-span-2"><label class="label" for="file">Font file</label><input id="file" type="file" accept=".woff2,.woff,.ttf,.otf" class="field" bind:this={fileInput} onchange={pick} required /></div>
	<div><label class="label" for="family">Font name</label><input id="family" class="field" bind:value={family} maxlength="80" required /></div>
	<div><label class="label" for="cat">Category</label><select id="cat" class="field" bind:value={category}>{#each categories as c}<option value={c}>{c}</option>{/each}</select></div>
	<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={isActive} /> Visible to visitors</label>
	<div class="sm:text-right"><button class="btn btn-plum" disabled={busy}>{busy ? 'Uploading' : 'Upload font'}</button></div>
	<div class="sm:col-span-2"><StatusMessage {error} {success} /></div>
</form>

{#if data.items === null}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Fonts could not be loaded. Reload the page.</p>
{:else if data.items.length === 0}
	<p class="mt-8 text-plum-soft">No fonts uploaded yet. The editor will use the built in fonts until you add some.</p>
{:else}
	<ul class="mt-8 max-w-3xl divide-y divide-line overflow-hidden rounded-lg border border-line bg-white">
		{#each data.items as f (f.id)}
			<li class="p-4 {f.isActive ? '' : 'opacity-60'}">
				{#if editing === f.id}
					<div class="grid gap-3 sm:grid-cols-2">
						<div><label class="label" for="ef{f.id}">Font name</label><input id="ef{f.id}" class="field" bind:value={draft.family} maxlength="80" /></div>
						<div><label class="label" for="ec{f.id}">Category</label><select id="ec{f.id}" class="field" bind:value={draft.category}>{#each categories as c}<option value={c}>{c}</option>{/each}</select></div>
						<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={draft.isActive} /> Visible</label>
						<div class="flex gap-2"><button class="btn btn-plum btn-sm" disabled={busy} onclick={() => save(f.id)}>Save</button><button class="btn btn-ghost btn-sm" onclick={() => (editing = null)}>Cancel</button></div>
					</div>
				{:else}
					<div class="flex flex-wrap items-center justify-between gap-3">
						<div>
							<p class="text-sm text-plum-soft">{f.family}, {f.category}{f.isActive ? '' : ', hidden'}</p>
							<p class="text-2xl" style="font-family: 'memora-font-{f.id}', sans-serif">The quick brown fox jumps over the lazy dog</p>
						</div>
						<div class="flex gap-2">
							<button class="btn btn-ghost btn-sm" onclick={() => { editing = f.id; draft = { family: f.family, category: f.category, isActive: f.isActive }; }}>Edit</button>
							<ConfirmDelete disabled={busy} onconfirm={() => remove(f.id)} />
						</div>
					</div>
				{/if}
			</li>
		{/each}
	</ul>
{/if}
