<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import type { FilterPreset } from '$lib/types';

	let { data } = $props();
	type Draft = { title: string; params: string; defaultIntensity: number; sortOrder: number; isActive: boolean };
	let drafts = $state<Record<number, Draft>>({});
	let errors = $state<Record<number, string>>({});
	let neu = $state<Draft>({ title: '', params: '{\n  "brightness": 0,\n  "contrast": 0,\n  "saturation": 0\n}', defaultIntensity: 100, sortOrder: 0, isActive: true });
	let error = $state(''); let success = $state(''); let busy = $state(false);

	$effect(() => {
		drafts = Object.fromEntries((data.items ?? []).map((f: FilterPreset) => [f.id, { title: f.title, params: JSON.stringify(f.params, null, 2), defaultIntensity: f.defaultIntensity, sortOrder: f.sortOrder, isActive: f.isActive }]));
	});

	function parse(d: Draft): Record<string, unknown> | null {
		try {
			const v = JSON.parse(d.params);
			return v && typeof v === 'object' && !Array.isArray(v) ? v : null;
		} catch { return null; }
	}
	async function save(id: number) {
		errors[id] = ''; success = ''; error = '';
		const d = drafts[id]; const params = parse(d);
		if (!params) { errors[id] = 'Settings must be a valid JSON object.'; return; }
		busy = true;
		const r = await adminApi.patch(`/filters/${id}`, { ...d, params });
		busy = false;
		if (!r.ok) { errors[id] = r.message; return; }
		success = 'Filter saved.';
		await invalidateAll();
	}
	async function create(e: SubmitEvent) {
		e.preventDefault(); error = ''; success = '';
		const params = parse(neu);
		if (!params) { error = 'Settings must be a valid JSON object.'; return; }
		busy = true;
		const r = await adminApi.post('/filters', { ...neu, params });
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = 'Filter added.'; neu.title = '';
		await invalidateAll();
	}
	async function remove(id: number) {
		busy = true; error = ''; success = '';
		const r = await adminApi.del(`/filters/${id}`);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		success = 'Filter deleted.';
		await invalidateAll();
	}
</script>

<svelte:head><title>Filters | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Filters</h1>
<p class="mt-1 max-w-2xl text-plum-soft">Presets that visitors can apply in the editor. Settings are values such as brightness, contrast, saturation and sepia between minus 1 and 1. Intensity is the starting strength from 0 to 100.</p>
<div class="mt-4 max-w-3xl"><StatusMessage {error} {success} /></div>

{#if data.items === null}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Filters could not be loaded. Reload the page.</p>
{:else}
	<ul class="mt-4 grid max-w-5xl gap-4 lg:grid-cols-2">
		{#each data.items as f (f.id)}
			{#if drafts[f.id]}
			<li class="space-y-3 rounded-lg border border-line bg-white p-4 {drafts[f.id].isActive ? '' : 'opacity-70'}">
				<div class="grid grid-cols-[1fr_90px] gap-3">
					<div><label class="label" for="t{f.id}">Name</label><input id="t{f.id}" class="field" bind:value={drafts[f.id].title} maxlength="80" /></div>
					<div><label class="label" for="o{f.id}">Order</label><input id="o{f.id}" type="number" class="field" bind:value={drafts[f.id].sortOrder} /></div>
				</div>
				<div><label class="label" for="i{f.id}">Default intensity: {drafts[f.id].defaultIntensity}</label><input id="i{f.id}" type="range" min="0" max="100" class="w-full accent-rose" bind:value={drafts[f.id].defaultIntensity} /></div>
				<div><label class="label" for="p{f.id}">Settings</label><textarea id="p{f.id}" rows="4" class="field font-mono text-sm" bind:value={drafts[f.id].params}></textarea></div>
				<StatusMessage error={errors[f.id]} />
				<div class="flex flex-wrap items-center justify-between gap-2">
					<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" bind:checked={drafts[f.id].isActive} /> Available to visitors</label>
					<div class="flex gap-2"><button class="btn btn-plum btn-sm" disabled={busy} onclick={() => save(f.id)}>Save</button><ConfirmDelete disabled={busy} onconfirm={() => remove(f.id)} /></div>
				</div>
			</li>
			{/if}
		{/each}
	</ul>

	<h2 class="mt-10 text-xl font-extrabold">Add a filter</h2>
	<form onsubmit={create} class="mt-3 max-w-xl space-y-3 rounded-lg border border-line bg-white p-4">
		<div><label class="label" for="nt">Name</label><input id="nt" class="field" bind:value={neu.title} maxlength="80" required /></div>
		<div><label class="label" for="np">Settings</label><textarea id="np" rows="4" class="field font-mono text-sm" bind:value={neu.params}></textarea></div>
		<button class="btn btn-plum" disabled={busy}>Add filter</button>
	</form>
{/if}
