<script lang="ts">
	import TemplateCard from './TemplateCard.svelte';
	import type { Category, Template } from '$lib/types';
	let { categories, templates }: { categories: Category[] | null; templates: Template[] | null } = $props();
</script>

<section class="mx-auto max-w-6xl px-5 pt-16" aria-labelledby="templates-title">
	<div class="flex items-end justify-between gap-4">
		<h2 id="templates-title" class="text-3xl font-black">Popular templates</h2>
		<a href="/templates" class="btn btn-ghost">View all templates</a>
	</div>

	{#if categories === null}
		<p class="mt-5 rounded-md border border-line bg-white p-4 text-plum-soft" role="status">
			Template categories could not be loaded. Reload the page to try again.
		</p>
	{:else}
		<ul class="mt-5 flex flex-wrap gap-2" aria-label="Template categories">
			{#each categories as c}
				<li>
					<a href="/templates?category={c.slug}" class="inline-block rounded-md border border-line bg-white px-3.5 py-1.5 text-sm font-bold hover:bg-blush">{c.name}</a>
				</li>
			{/each}
		</ul>
		{#if templates && templates.length > 0}
			<ul class="mt-5 flex snap-x gap-4 overflow-x-auto pb-3" aria-label="Popular templates">
				{#each templates.slice(0, 8) as t (t.id)}<li class="w-56 shrink-0 snap-start"><TemplateCard template={t} /></li>{/each}
			</ul>
		{:else}
			<div class="mt-5 flex items-center gap-5 rounded-lg border-2 border-dashed border-pink bg-white/70 p-6">
				<div class="hidden h-20 w-24 shrink-0 rotate-[-3deg] rounded-sm bg-blush sm:block" aria-hidden="true"></div>
				<div>
					<p class="text-lg font-extrabold">No templates are published yet.</p>
					<p class="mt-1 text-plum-soft">Published templates show up here with a preview and a Use template button.</p>
				</div>
			</div>
		{/if}
	{/if}
</section>
