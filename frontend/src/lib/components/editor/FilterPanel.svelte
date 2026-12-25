<script lang="ts">
	import type { FilterPreset, PhotoEl } from '$lib/editor/types';
	type Props = { filters: FilterPreset[]; photo: PhotoEl | null; photoCount: number; onapply: (slug: string | null, all: boolean) => void };
	let { filters, photo, photoCount, onapply }: Props = $props();
</script>

<div class="space-y-3">
	{#if photoCount === 0}
		<p class="text-sm text-plum-soft">Add a photo to the canvas to use filters.</p>
	{:else}
		<p class="text-sm text-plum-soft">{photo ? 'Pick a look for the selected photo. Change its strength under Edit.' : 'Select a photo on the canvas, or apply a look to all photos.'}</p>
		<ul class="grid grid-cols-2 gap-2">
			<li><button type="button" disabled={!photo} aria-pressed={photo?.filter.slug === null} onclick={() => onapply(null, false)} class="w-full rounded-md border-2 border-line bg-white px-3 py-2.5 text-sm font-bold disabled:opacity-50 aria-pressed:border-plum aria-pressed:bg-pink/60">None</button></li>
			{#each filters as f (f.slug)}
				<li><button type="button" disabled={!photo} aria-pressed={photo?.filter.slug === f.slug} onclick={() => onapply(f.slug, false)} class="w-full rounded-md border-2 border-line bg-white px-3 py-2.5 text-sm font-bold disabled:opacity-50 aria-pressed:border-plum aria-pressed:bg-pink/60">{f.title}</button></li>
			{/each}
		</ul>
		{#if filters.length === 0}<p class="text-sm text-plum-soft">No filters are available yet.</p>{/if}
		<div class="flex flex-wrap gap-2 border-t border-line pt-3">
			<span class="w-full text-sm font-bold">All photos</span>
			<select class="field !w-auto flex-1" aria-label="Filter for all photos" onchange={(e) => { const v = e.currentTarget.value; if (v !== '?') onapply(v || null, true); e.currentTarget.value = '?'; }}>
				<option value="?">Choose a filter</option><option value="">None</option>{#each filters as f}<option value={f.slug}>{f.title}</option>{/each}
			</select>
		</div>
	{/if}
</div>
