<script lang="ts">
	import AssetGrid from './AssetGrid.svelte';
	import type { Backdrop } from '$lib/types';
	type Props = { backdrops: Backdrop[]; categories: { id: number; name: string }[]; current: number | null; color: string; onpick: (id: number | null) => void; oncolor: (c: string, commit: boolean) => void };
	let { backdrops, categories, current, color, onpick, oncolor }: Props = $props();
	let query = $state('');
	let category = $state<number | null>(null);
	const shown = $derived(backdrops.filter((b) => (category === null || b.categoryId === category) && b.title.toLowerCase().includes(query.trim().toLowerCase())));
</script>

<div class="space-y-4">
	<div class="flex items-end gap-3">
		<div class="flex-1"><label class="label" for="bgcolor">Background color</label>
			<input id="bgcolor" type="color" class="h-10 w-full rounded-md border border-line" value={color} oninput={(e) => oncolor(e.currentTarget.value, false)} onchange={(e) => oncolor(e.currentTarget.value, true)} /></div>
		<button type="button" class="btn btn-ghost btn-sm" disabled={current === null} onclick={() => onpick(null)}>No backdrop</button>
	</div>
	<AssetGrid {categories} {query} {category} placeholder="Search backdrops" onquery={(q) => (query = q)} oncategory={(c) => (category = c)} count={shown.length}
		emptyText={backdrops.length === 0 ? 'No backdrops are available yet.' : 'No backdrops match your search.'}>
		{#each shown as b (b.id)}
			<li><button type="button" title={b.title} aria-label="Use backdrop {b.title}" aria-pressed={current === b.id} onclick={() => onpick(b.id)} class="block aspect-[3/4] w-full overflow-hidden rounded-md border-2 {current === b.id ? 'border-plum' : 'border-line'}"><img src={b.thumbnailUrl} alt="" loading="lazy" class="h-full w-full object-cover" /></button></li>
		{/each}
	</AssetGrid>
</div>
