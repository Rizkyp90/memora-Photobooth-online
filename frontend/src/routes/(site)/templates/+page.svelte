<script lang="ts">
	import TemplateCard from '$lib/components/TemplateCard.svelte';
	let { data } = $props();
</script>

<svelte:head><title>Templates | Memora</title></svelte:head>

<section class="mx-auto max-w-6xl px-5 py-12">
	<h1 class="text-4xl font-black sm:text-5xl">Templates</h1>
	<p class="mt-3 max-w-xl text-lg text-plum-soft">Pick a starting look for your photo strip or polaroid. You can still change everything in the editor.</p>

	<nav aria-label="Template categories" class="mt-6 flex flex-wrap gap-2">
		<a href="/templates" aria-current={data.category === '' ? 'page' : undefined} class="rounded-md border border-line bg-white px-3.5 py-1.5 text-sm font-bold hover:bg-blush aria-[current=page]:border-plum aria-[current=page]:bg-pink/50">All</a>
		{#each data.categories as c}
			<a href="/templates?category={c.slug}" aria-current={data.category === c.slug ? 'page' : undefined} class="rounded-md border border-line bg-white px-3.5 py-1.5 text-sm font-bold hover:bg-blush aria-[current=page]:border-plum aria-[current=page]:bg-pink/50">{c.name}</a>
		{/each}
	</nav>

	{#if data.templates === null}
		<p role="alert" class="mt-8 rounded-md border border-line bg-white p-4 text-plum-soft">Templates could not be loaded. Reload the page to try again.</p>
	{:else if data.templates.length === 0}
		<div class="mt-8 rounded-lg border-2 border-dashed border-pink bg-white/70 p-8 text-center">
			<p class="text-lg font-extrabold">{data.category ? 'No templates in this category yet.' : 'No templates are published yet.'}</p>
			{#if data.category}<a href="/templates" class="btn btn-ghost mt-4">See all templates</a>{/if}
		</div>
	{:else}
		<ul class="mt-8 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
			{#each data.templates as t (t.id)}<li><TemplateCard template={t} /></li>{/each}
		</ul>
	{/if}
</section>
