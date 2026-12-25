<script lang="ts">
	import type { Snippet } from 'svelte';
	type Cat = { id: number; name: string };
	type Props = { categories: Cat[]; query: string; category: number | null; placeholder: string; onquery: (q: string) => void; oncategory: (id: number | null) => void; children: Snippet; count: number; emptyText: string };
	let { categories, query, category, placeholder, onquery, oncategory, children, count, emptyText }: Props = $props();
</script>

<div class="space-y-3">
	<input class="field" type="search" {placeholder} aria-label={placeholder} value={query} oninput={(e) => onquery(e.currentTarget.value)} />
	{#if categories.length}
		<div class="flex flex-wrap gap-1.5" role="group" aria-label="Categories">
			<button type="button" aria-pressed={category === null} class="rounded-md border border-line px-2.5 py-1 text-xs font-bold aria-pressed:border-plum aria-pressed:bg-pink/60" onclick={() => oncategory(null)}>All</button>
			{#each categories as c}
				<button type="button" aria-pressed={category === c.id} class="rounded-md border border-line px-2.5 py-1 text-xs font-bold aria-pressed:border-plum aria-pressed:bg-pink/60" onclick={() => oncategory(c.id)}>{c.name}</button>
			{/each}
		</div>
	{/if}
	{#if count === 0}
		<p class="text-sm text-plum-soft">{emptyText}</p>
	{:else}
		<ul class="grid grid-cols-3 gap-2">{@render children()}</ul>
	{/if}
</div>
