<script lang="ts">
	import TemplatePreview from './TemplatePreview.svelte';
	import type { Template } from '$lib/types';
	let { template }: { template: Template } = $props();
</script>

<article class="flex h-full flex-col rounded-lg border border-line bg-white p-3 shadow-paper">
	<a href="/templates/{template.slug}" class="block h-56 rounded-md bg-cream p-2" aria-label="Preview {template.title}">
		<TemplatePreview {template} class="mx-auto !h-full !w-auto max-w-full" />
	</a>
	<h3 class="mt-3 text-lg font-extrabold">{template.title}</h3>
	<p class="text-sm text-plum-soft">{template.categoryName ?? 'Template'}</p>
	<div class="mt-3 flex gap-2 pt-1">
		<a href="/templates/{template.slug}" class="btn btn-ghost btn-sm flex-1">Preview</a>
		<a href="/studio?template={template.slug}" class="btn btn-plum btn-sm flex-1">Use template</a>
	</div>
</article>
