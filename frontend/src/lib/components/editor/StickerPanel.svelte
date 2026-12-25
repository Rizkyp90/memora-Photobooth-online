<script lang="ts">
	import AssetGrid from './AssetGrid.svelte';
	import type { Sticker } from '$lib/types';
	type Props = { stickers: Sticker[]; categories: { id: number; name: string }[]; onadd: (s: Sticker) => void };
	let { stickers, categories, onadd }: Props = $props();
	let query = $state('');
	let category = $state<number | null>(null);
	const shown = $derived(stickers.filter((s) => (category === null || s.categoryId === category) && (s.title + ' ' + s.tags.join(' ')).toLowerCase().includes(query.trim().toLowerCase())));
</script>

<AssetGrid {categories} {query} {category} placeholder="Search stickers" onquery={(q) => (query = q)} oncategory={(c) => (category = c)} count={shown.length}
	emptyText={stickers.length === 0 ? 'No stickers are available yet.' : 'No stickers match your search.'}>
	{#each shown as s (s.id)}
		<li><button type="button" title={s.title} aria-label="Add sticker {s.title}" onclick={() => onadd(s)} class="checker block aspect-square w-full overflow-hidden rounded-md border-2 border-line p-1 hover:border-plum"><img src={s.imageUrl} alt="" loading="lazy" class="h-full w-full object-contain" /></button></li>
	{/each}
</AssetGrid>
