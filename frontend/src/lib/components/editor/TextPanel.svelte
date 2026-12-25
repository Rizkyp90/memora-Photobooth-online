<script lang="ts">
	import type { TextPreset } from '$lib/editor/factories';
	let { onadd }: { onadd: (p: TextPreset) => void } = $props();
	const items: [TextPreset, string, string][] = [
		['heading', 'Add a heading', "font-family: 'Nunito Variable'; font-weight: 900; font-size: 1.6rem"],
		['caption', 'Add a handwritten caption', "font-family: Caveat; font-weight: 700; font-size: 1.7rem"],
		['small', 'Add small text', "font-family: 'Plus Jakarta Sans Variable'; font-size: 1rem"]
	];
</script>

<div class="space-y-2">
	{#each items as [preset, label, style]}
		<button type="button" class="w-full rounded-md border-2 border-line bg-white px-4 py-3 text-left hover:border-plum" style={style} onclick={() => onadd(preset)}>{label}</button>
	{/each}
	<p class="pt-1 text-sm text-plum-soft">Select text on the canvas to change its font, color and style.</p>
</div>
