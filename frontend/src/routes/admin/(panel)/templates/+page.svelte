<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import TemplatePreview from '$lib/components/TemplatePreview.svelte';
	import type { Template, Frame } from '$lib/types';

	let { data } = $props();

	type El = { stickerId: number; x: number; y: number; size: number };
	type Form = { title: string; categoryId: string; frameId: string; backdropId: string; defaultFontId: string; mode: string; isPublished: boolean; elements: El[] };
	const blank = (): Form => ({ title: '', categoryId: '', frameId: '', backdropId: '', defaultFontId: '', mode: 'strip', isPublished: false, elements: [] });

	let form = $state<Form>(blank());
	let editingId = $state<number | null>(null);
	let error = $state(''); let success = $state(''); let busy = $state(false);

	const num = (v: string) => (v ? Number(v) : null);
	const corners = [[0.78, 0.02], [0.02, 0.02], [0.78, 0.9], [0.02, 0.9]];

	// A live preview built from the form, using the same renderer visitors will see.
	const preview = $derived<Template>({
		id: 0, slug: '', title: form.title || 'Preview', categoryId: null, categoryName: null, frameId: num(form.frameId), backdropId: num(form.backdropId),
		defaultFontId: null, mode: form.mode as Template['mode'], isPublished: false, usesCount: 0,
		backdropUrl: data.backdrops.find((b) => String(b.id) === form.backdropId)?.imageUrl ?? '',
		frame: (data.frames.find((f) => String(f.id) === form.frameId) as Frame | undefined) ?? null,
		elements: form.elements.map((e, i) => ({ stickerId: e.stickerId, stickerUrl: data.stickers.find((s) => s.id === e.stickerId)?.imageUrl ?? '', props: { x: e.x, y: e.y, size: e.size }, zIndex: i }))
	});

	const isOn = (id: number) => form.elements.some((e) => e.stickerId === id);
	function toggleSticker(id: number) {
		const i = form.elements.findIndex((e) => e.stickerId === id);
		if (i >= 0) { form.elements.splice(i, 1); return; }
		if (form.elements.length >= 30) return;
		const [x, y] = corners[form.elements.length % corners.length];
		form.elements.push({ stickerId: id, x, y, size: 0.18 });
	}
	function startEdit(t: Template) {
		editingId = t.id; error = ''; success = '';
		form = { title: t.title, categoryId: t.categoryId ? String(t.categoryId) : '', frameId: t.frameId ? String(t.frameId) : '', backdropId: t.backdropId ? String(t.backdropId) : '',
			defaultFontId: t.defaultFontId ? String(t.defaultFontId) : '', mode: t.mode, isPublished: t.isPublished,
			elements: t.elements.map((e) => ({ stickerId: e.stickerId, x: e.props.x ?? 0, y: e.props.y ?? 0, size: e.props.size ?? 0.15 })) };
		window.scrollTo({ top: 0, behavior: 'smooth' });
	}
	function startNew() { editingId = null; form = blank(); error = ''; }
	const payload = (f: Form) => ({ title: f.title, categoryId: num(f.categoryId), frameId: num(f.frameId), backdropId: num(f.backdropId), defaultFontId: num(f.defaultFontId), mode: f.mode, isPublished: f.isPublished,
		elements: f.elements.map((e, i) => ({ stickerId: e.stickerId, zIndex: i, props: { x: e.x, y: e.y, size: e.size } })) });

	async function save(e: SubmitEvent) {
		e.preventDefault(); busy = true; error = ''; success = '';
		const r = editingId ? await adminApi.patch(`/templates/${editingId}`, payload(form)) : await adminApi.post('/templates', payload(form));
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = editingId ? 'Template saved.' : 'Template created.';
		if (!editingId) startNew();
		await invalidateAll();
	}
	async function togglePublish(t: Template) {
		busy = true; error = ''; success = '';
		const f: Form = { title: t.title, categoryId: t.categoryId ? String(t.categoryId) : '', frameId: t.frameId ? String(t.frameId) : '', backdropId: t.backdropId ? String(t.backdropId) : '',
			defaultFontId: t.defaultFontId ? String(t.defaultFontId) : '', mode: t.mode, isPublished: !t.isPublished,
			elements: t.elements.map((e) => ({ stickerId: e.stickerId, x: e.props.x ?? 0, y: e.props.y ?? 0, size: e.props.size ?? 0.15 })) };
		const r = await adminApi.patch(`/templates/${t.id}`, payload(f));
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = f.isPublished ? 'Template published.' : 'Template unpublished.';
		await invalidateAll();
	}
	async function remove(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.del(`/templates/${id}`);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		if (editingId === id) startNew();
		success = 'Template deleted.';
		await invalidateAll();
	}
</script>

<svelte:head><title>Templates | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Templates</h1>
<p class="mt-1 max-w-2xl text-plum-soft">A template is a frame, an optional backdrop and a few decorative stickers. Only published templates appear for visitors, and publishing needs a frame.</p>

<form onsubmit={save} class="mt-5 grid max-w-6xl gap-6 rounded-lg border border-line bg-white p-5 lg:grid-cols-[1fr_260px]">
	<div class="min-w-0 space-y-4">
		<h2 class="text-xl font-extrabold">{editingId ? 'Edit template' : 'New template'}</h2>
		<div class="grid gap-3 sm:grid-cols-2">
			<div class="sm:col-span-2"><label class="label" for="title">Title</label><input id="title" class="field" bind:value={form.title} maxlength="120" required /></div>
			<div><label class="label" for="cat">Category</label><select id="cat" class="field" bind:value={form.categoryId}><option value="">No category</option>{#each data.categories as c}<option value={String(c.id)}>{c.name}</option>{/each}</select></div>
			<div><label class="label" for="mode">Mode</label><select id="mode" class="field" bind:value={form.mode}><option value="strip">Photo strip</option><option value="polaroid">Polaroid</option><option value="custom">Custom</option></select></div>
			<div><label class="label" for="frame">Frame</label><select id="frame" class="field" bind:value={form.frameId}><option value="">No frame yet</option>{#each data.frames as f}<option value={String(f.id)}>{f.title}</option>{/each}</select></div>
			<div><label class="label" for="bd">Backdrop</label><select id="bd" class="field" bind:value={form.backdropId}><option value="">Plain background</option>{#each data.backdrops as b}<option value={String(b.id)}>{b.title}</option>{/each}</select></div>
			<div class="sm:col-span-2"><label class="label" for="font">Default font</label><select id="font" class="field" bind:value={form.defaultFontId}><option value="">Built in font</option>{#each data.fonts as f}<option value={String(f.id)}>{f.family}</option>{/each}</select></div>
		</div>

		<fieldset>
			<legend class="label">Decorative stickers ({form.elements.length})</legend>
			{#if data.stickers.length === 0}
				<p class="text-sm text-plum-soft">Upload stickers first to decorate templates.</p>
			{:else}
				<ul class="flex flex-wrap gap-2">
					{#each data.stickers as s}
						<li><button type="button" aria-pressed={isOn(s.id)} title={s.title} onclick={() => toggleSticker(s.id)} class="checker h-14 w-14 overflow-hidden rounded-md border-2 p-1 {isOn(s.id) ? 'border-plum' : 'border-line'}"><img src={s.imageUrl} alt={s.title} class="h-full w-full object-contain" /></button></li>
					{/each}
				</ul>
			{/if}
			{#if form.elements.length}
				<table class="mt-3 w-full max-w-md text-sm">
					<thead><tr class="text-left text-plum-soft"><th>Sticker</th><th>X</th><th>Y</th><th>Size</th></tr></thead>
					<tbody>
						{#each form.elements as e}
							<tr>
								<td class="py-1 pr-2">{data.stickers.find((s) => s.id === e.stickerId)?.title}</td>
								<td class="pr-2"><input type="number" step="0.01" min="0" max="1" class="field !p-1.5" aria-label="X position" bind:value={e.x} /></td>
								<td class="pr-2"><input type="number" step="0.01" min="0" max="1" class="field !p-1.5" aria-label="Y position" bind:value={e.y} /></td>
								<td><input type="number" step="0.01" min="0.05" max="0.6" class="field !p-1.5" aria-label="Size" bind:value={e.size} /></td>
							</tr>
						{/each}
					</tbody>
				</table>
				<p class="mt-1 text-xs text-plum-soft">Positions and size are fractions of the canvas width, from 0 to 1.</p>
			{/if}
		</fieldset>

		<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={form.isPublished} /> Published</label>
		<StatusMessage {error} {success} />
		<div class="flex gap-2">
			<button class="btn btn-plum" disabled={busy}>{busy ? 'Saving' : editingId ? 'Save template' : 'Create template'}</button>
			{#if editingId}<button type="button" class="btn btn-ghost" onclick={startNew}>Cancel editing</button>{/if}
		</div>
	</div>
	<div>
		<p class="label">Live preview</p>
		<div class="h-80 rounded-md border border-line bg-cream p-3"><TemplatePreview template={preview} class="mx-auto !h-full !w-auto max-w-full" /></div>
	</div>
</form>

<h2 class="mt-10 text-xl font-extrabold">All templates</h2>
{#if data.items === null}
	<p role="alert" class="mt-3 rounded-md bg-blush p-4 font-semibold text-danger">Templates could not be loaded. Reload the page.</p>
{:else if data.items.length === 0}
	<p class="mt-3 text-plum-soft">No templates yet. Create a frame first, then a template above.</p>
{:else}
	<ul class="mt-4 grid max-w-6xl gap-4 sm:grid-cols-2 lg:grid-cols-4">
		{#each data.items as t (t.id)}
			<li class="rounded-lg border border-line bg-white p-3">
				<div class="h-52 rounded-md bg-cream p-2"><TemplatePreview template={t} class="mx-auto !h-full !w-auto max-w-full" /></div>
				<p class="mt-2 font-extrabold">{t.title}</p>
				<p class="text-sm text-plum-soft">{t.categoryName ?? 'No category'}, {t.mode}, <span class="font-bold {t.isPublished ? 'text-emerald-700' : ''}">{t.isPublished ? 'published' : 'draft'}</span></p>
				<div class="mt-2 flex flex-wrap gap-2">
					<button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => togglePublish(t)}>{t.isPublished ? 'Unpublish' : 'Publish'}</button>
					<button class="btn btn-ghost btn-sm" onclick={() => startEdit(t)}>Edit</button>
					<ConfirmDelete disabled={busy} onconfirm={() => remove(t.id)} />
				</div>
			</li>
		{/each}
	</ul>
{/if}
