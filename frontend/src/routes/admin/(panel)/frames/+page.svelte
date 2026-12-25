<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import { generateLayout, presetLabels, type LayoutPreset } from '$lib/admin/layouts';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import type { Frame, FrameSlot } from '$lib/types';

	let { data } = $props();

	type Form = { title: string; canvasWidth: number; canvasHeight: number; borderWidth: number; slotSpacing: number; backgroundColor: string; isActive: boolean; slots: FrameSlot[] };
	const blank = (): Form => ({ title: '', borderWidth: 30, slotSpacing: 20, backgroundColor: '#FFFFFF', isActive: true, ...generateLayout('strip4', 30, 20) });

	let editingId = $state<number | null>(null);
	let form = $state<Form>(blank());
	let preset = $state<LayoutPreset>('strip4');
	let error = $state(''); let success = $state(''); let busy = $state(false);

	function applyPreset() {
		const g = generateLayout(preset, form.borderWidth, form.slotSpacing);
		form.canvasWidth = g.canvasWidth; form.canvasHeight = g.canvasHeight; form.slots = g.slots;
	}
	function startNew() { editingId = null; form = blank(); preset = 'strip4'; error = ''; success = ''; }
	function startEdit(f: Frame) {
		editingId = f.id; error = ''; success = '';
		form = { title: f.title, canvasWidth: f.canvasWidth, canvasHeight: f.canvasHeight, borderWidth: f.borderWidth, slotSpacing: f.slotSpacing, backgroundColor: f.backgroundColor, isActive: f.isActive, slots: f.slots.map((s) => ({ ...s })) };
		window.scrollTo({ top: 0, behavior: 'smooth' });
	}
	const addSlot = () => { if (form.slots.length < 12) form.slots.push({ x: form.borderWidth, y: form.borderWidth, width: 200, height: 150, rotation: 0, aspectRatio: '4:3' }); };
	const removeSlot = (i: number) => form.slots.splice(i, 1);

	async function save(e: SubmitEvent) {
		e.preventDefault(); busy = true; error = ''; success = '';
		const r = editingId ? await adminApi.patch<Frame>(`/frames/${editingId}`, form) : await adminApi.post<Frame>('/frames', form);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		const done = editingId ? 'Frame saved.' : 'Frame created.';
		if (!editingId) startNew();
		success = done;
		await invalidateAll();
	}
	async function remove(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.del(`/frames/${id}`);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		if (editingId === id) startNew();
		success = 'Frame deleted. Templates that used it were unpublished.';
		await invalidateAll();
	}
</script>

<svelte:head><title>Frames | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Frames</h1>
<p class="mt-1 max-w-2xl text-plum-soft">A frame is a canvas with numbered photo slots. Templates combine a frame with a backdrop and stickers. Positions are in canvas pixels.</p>

<form onsubmit={save} class="mt-5 grid max-w-6xl gap-6 rounded-lg border border-line bg-white p-5 lg:grid-cols-[1fr_260px]">
	<div class="min-w-0 space-y-4">
		<h2 class="text-xl font-extrabold">{editingId ? 'Edit frame' : 'New frame'}</h2>
		<div class="grid gap-3 sm:grid-cols-2">
			<div class="sm:col-span-2"><label class="label" for="title">Title</label><input id="title" class="field" bind:value={form.title} maxlength="120" required /></div>
			<div><label class="label" for="preset">Starting layout</label>
				<div class="flex gap-2"><select id="preset" class="field" bind:value={preset}>{#each Object.entries(presetLabels) as [k, l]}<option value={k}>{l}</option>{/each}</select>
				<button type="button" class="btn btn-ghost whitespace-nowrap" onclick={applyPreset}>Apply</button></div>
				<p class="mt-1 text-xs text-plum-soft">Applying replaces the canvas size and all slots.</p></div>
			<div><label class="label" for="bg">Background color</label><div class="flex gap-2"><input type="color" class="h-11 w-14 rounded-md border border-line" bind:value={form.backgroundColor} aria-label="Pick background color" /><input id="bg" class="field" bind:value={form.backgroundColor} maxlength="7" /></div></div>
			<div><label class="label" for="cw">Canvas width</label><input id="cw" type="number" class="field" bind:value={form.canvasWidth} min="200" max="4000" /></div>
			<div><label class="label" for="ch">Canvas height</label><input id="ch" type="number" class="field" bind:value={form.canvasHeight} min="200" max="6000" /></div>
			<div><label class="label" for="bw">Border</label><input id="bw" type="number" class="field" bind:value={form.borderWidth} min="0" max="200" /></div>
			<div><label class="label" for="sp">Spacing</label><input id="sp" type="number" class="field" bind:value={form.slotSpacing} min="0" max="200" /></div>
		</div>

		<div>
			<div class="mb-2 flex items-center justify-between"><h3 class="font-extrabold">Photo slots ({form.slots.length})</h3><button type="button" class="btn btn-ghost btn-sm" onclick={addSlot} disabled={form.slots.length >= 12}>Add slot</button></div>
			<div class="overflow-x-auto">
				<table class="w-full min-w-[520px] text-sm">
					<thead><tr class="text-left text-plum-soft"><th class="pb-1 pr-2">#</th><th class="pr-2">X</th><th class="pr-2">Y</th><th class="pr-2">Width</th><th class="pr-2">Height</th><th class="pr-2">Rotate</th><th></th></tr></thead>
					<tbody>
						{#each form.slots as s, i}
							<tr>
								<td class="py-1 pr-2 font-bold">{i + 1}</td>
								<td class="pr-2"><input type="number" class="field !p-1.5" aria-label="Slot {i + 1} x" bind:value={s.x} /></td>
								<td class="pr-2"><input type="number" class="field !p-1.5" aria-label="Slot {i + 1} y" bind:value={s.y} /></td>
								<td class="pr-2"><input type="number" class="field !p-1.5" aria-label="Slot {i + 1} width" bind:value={s.width} /></td>
								<td class="pr-2"><input type="number" class="field !p-1.5" aria-label="Slot {i + 1} height" bind:value={s.height} /></td>
								<td class="pr-2"><input type="number" class="field !p-1.5" aria-label="Slot {i + 1} rotation" bind:value={s.rotation} /></td>
								<td><button type="button" class="btn btn-ghost btn-sm" onclick={() => removeSlot(i)} disabled={form.slots.length <= 1} aria-label="Remove slot {i + 1}">Remove</button></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>

		<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={form.isActive} /> Available to templates</label>
		<StatusMessage {error} {success} />
		<div class="flex gap-2">
			<button class="btn btn-plum" disabled={busy}>{busy ? 'Saving' : editingId ? 'Save frame' : 'Create frame'}</button>
			{#if editingId}<button type="button" class="btn btn-ghost" onclick={startNew}>Cancel editing</button>{/if}
		</div>
	</div>

	<div>
		<p class="label">Live preview</p>
		<div class="rounded-md border border-line bg-cream p-3">
			<svg viewBox="0 0 {form.canvasWidth} {form.canvasHeight}" class="mx-auto block max-h-[480px] w-full" role="img" aria-label="Frame preview">
				<rect width={form.canvasWidth} height={form.canvasHeight} fill={/^#[0-9a-f]{6}$/i.test(form.backgroundColor) ? form.backgroundColor : '#ffffff'} stroke="#F0E2E7" stroke-width="4" />
				{#each form.slots as s, i}
					<g transform="rotate({s.rotation} {s.x + s.width / 2} {s.y + s.height / 2})">
						<rect x={s.x} y={s.y} width={s.width} height={s.height} fill="#FFE4EC" stroke="#F8C9D8" stroke-width="4" />
						<text x={s.x + s.width / 2} y={s.y + s.height / 2} text-anchor="middle" dominant-baseline="middle" font-size={Math.max(12, Math.min(s.width, s.height) / 4)} fill="#C98AA0" font-family="sans-serif" font-weight="700">{i + 1}</text>
					</g>
				{/each}
			</svg>
		</div>
	</div>
</form>

<h2 class="mt-10 text-xl font-extrabold">Saved frames</h2>
{#if data.items === null}
	<p role="alert" class="mt-3 rounded-md bg-blush p-4 font-semibold text-danger">Frames could not be loaded. Reload the page.</p>
{:else if data.items.length === 0}
	<p class="mt-3 text-plum-soft">No frames yet. Create the first one above.</p>
{:else}
	<ul class="mt-4 grid max-w-6xl gap-4 sm:grid-cols-2 lg:grid-cols-4">
		{#each data.items as f (f.id)}
			<li class="rounded-lg border border-line bg-white p-3 {f.isActive ? '' : 'opacity-60'}">
				<div class="mx-auto h-44 rounded-md bg-cream p-2">
					<svg viewBox="0 0 {f.canvasWidth} {f.canvasHeight}" class="mx-auto block h-full max-w-full" role="img" aria-label="{f.title} layout">
						<rect width={f.canvasWidth} height={f.canvasHeight} fill={f.backgroundColor} stroke="#F0E2E7" stroke-width="6" />
						{#each f.slots as s}<rect x={s.x} y={s.y} width={s.width} height={s.height} fill="#FFE4EC" stroke="#F8C9D8" stroke-width="6" />{/each}
					</svg>
				</div>
				<p class="mt-2 font-extrabold">{f.title}</p>
				<p class="text-sm text-plum-soft">{f.slots.length} slots, {f.canvasWidth} by {f.canvasHeight}{f.isActive ? '' : ', hidden'}</p>
				<div class="mt-2 flex gap-2"><button class="btn btn-ghost btn-sm" onclick={() => startEdit(f)}>Edit</button><ConfirmDelete disabled={busy} onconfirm={() => remove(f.id)} /></div>
			</li>
		{/each}
	</ul>
{/if}
