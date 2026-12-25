<script lang="ts">
	import TemplatePreview from '$lib/components/TemplatePreview.svelte';
	let { data } = $props();
	const t = $derived(data.template);
	const modes = { strip: 'Photo strip', polaroid: 'Polaroid', custom: 'Custom layout' };
</script>

<svelte:head><title>{t.title} | Memora</title></svelte:head>

<section class="mx-auto grid max-w-5xl gap-10 px-5 py-12 md:grid-cols-[1fr_1fr]">
	<div class="h-[28rem] rounded-lg border border-line bg-white p-4 shadow-paper md:h-[34rem]">
		<TemplatePreview template={t} class="mx-auto !h-full !w-auto max-w-full" />
	</div>
	<div class="self-center">
		<a href="/templates" class="text-sm font-bold underline-offset-2 hover:underline">All templates</a>
		<h1 class="mt-2 text-4xl font-black sm:text-5xl">{t.title}</h1>
		<dl class="mt-4 space-y-1 text-plum-soft">
			<div class="flex gap-2"><dt class="font-bold text-plum">Category</dt><dd>{t.categoryName ?? 'None'}</dd></div>
			<div class="flex gap-2"><dt class="font-bold text-plum">Style</dt><dd>{modes[t.mode]}</dd></div>
			<div class="flex gap-2"><dt class="font-bold text-plum">Photos</dt><dd>{t.frame?.slots.length ?? 0}</dd></div>
		</dl>
		<a href="/studio?template={t.slug}" class="btn btn-plum mt-6">Use this template</a>
	</div>
</section>
