<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import type { CategoryFull } from '$lib/types';

	let { data } = $props();
	const kinds = [['template', 'Templates'], ['backdrop', 'Backdrops'], ['sticker', 'Stickers'], ['font', 'Fonts'], ['frame', 'Frames']];

	let newName = $state('');
	let error = $state('');
	let success = $state('');
	let busy = $state(false);
	let drafts = $state<Record<number, { name: string; sortOrder: number; isActive: boolean }>>({});

	$effect(() => {
		drafts = Object.fromEntries((data.categories ?? []).map((c: CategoryFull) => [c.id, { name: c.name, sortOrder: c.sortOrder, isActive: c.isActive }]));
	});

	async function run(action: () => Promise<{ ok: boolean; message?: string }>, done: string) {
		busy = true; error = ''; success = '';
		const r = await action();
		busy = false;
		if (!r.ok) { error = r.message ?? ''; return; }
		success = done;
		await invalidateAll();
	}
	const add = (e: SubmitEvent) => {
		e.preventDefault();
		run(async () => {
			const r = await adminApi.post('/categories', { kind: data.kind, name: newName });
			if (r.ok) newName = '';
			return r;
		}, 'Category added.');
	};
	const save = (id: number) => run(() => adminApi.patch(`/categories/${id}`, drafts[id]), 'Category saved.');
	const remove = (id: number) => run(() => adminApi.del(`/categories/${id}`), 'Category deleted.');
</script>

<svelte:head><title>Categories | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Categories</h1>
<nav aria-label="Category type" class="mt-4 flex flex-wrap gap-2">
	{#each kinds as [k, label]}
		<a href="/admin/categories?kind={k}" aria-current={data.kind === k ? 'page' : undefined}
			class="rounded-md border border-line bg-white px-3.5 py-1.5 text-sm font-bold hover:bg-blush aria-[current=page]:border-plum aria-[current=page]:bg-pink/50">{label}</a>
	{/each}
</nav>

<div class="mt-4 max-w-2xl space-y-3"><StatusMessage {error} {success} /></div>

<form onsubmit={add} class="mt-4 flex max-w-2xl items-end gap-3">
	<div class="flex-1"><label class="label" for="newname">New category name</label><input id="newname" class="field" bind:value={newName} maxlength="80" required /></div>
	<button class="btn btn-plum" disabled={busy}>Add</button>
</form>

{#if data.categories === null}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Categories could not be loaded. Reload the page.</p>
{:else if data.categories.length === 0}
	<p class="mt-6 text-plum-soft">No categories of this type yet. Add the first one above.</p>
{:else}
	<ul class="mt-6 max-w-3xl divide-y divide-line overflow-hidden rounded-lg border border-line bg-white">
		{#each data.categories as c (c.id)}
			{#if drafts[c.id]}
			<li class="flex flex-wrap items-end gap-3 p-4">
				<div class="min-w-40 flex-1"><label class="label" for="n{c.id}">Name</label><input id="n{c.id}" class="field" bind:value={drafts[c.id].name} maxlength="80" /></div>
				<div class="w-24"><label class="label" for="o{c.id}">Order</label><input id="o{c.id}" type="number" class="field" bind:value={drafts[c.id].sortOrder} /></div>
				<label class="flex items-center gap-2 pb-2.5 text-sm font-bold"><input type="checkbox" bind:checked={drafts[c.id].isActive} /> Active</label>
				<div class="flex gap-2 pb-0.5">
					<button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => save(c.id)}>Save</button>
					<ConfirmDelete disabled={busy} onconfirm={() => remove(c.id)} />
				</div>
			</li>
			{/if}
		{/each}
	</ul>
	<p class="mt-3 max-w-3xl text-sm text-plum-soft">Deleting a category keeps its items. They just become uncategorized.</p>
{/if}
