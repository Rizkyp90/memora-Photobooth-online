<script lang="ts">
	import type { Template } from '$lib/types';
	let { template, class: cls = '' }: { template: Template; class?: string } = $props();
	const f = $derived(template.frame);
</script>

{#if f}
	<svg viewBox="0 0 {f.canvasWidth} {f.canvasHeight}" class="block h-full w-full {cls}" role="img" aria-label="Preview of {template.title}">
		<rect width={f.canvasWidth} height={f.canvasHeight} fill={f.backgroundColor} />
		{#if template.backdropUrl}
			<image href={template.backdropUrl} width={f.canvasWidth} height={f.canvasHeight} preserveAspectRatio="xMidYMid slice" />
		{/if}
		{#each f.slots as s, i}
			<g transform="rotate({s.rotation} {s.x + s.width / 2} {s.y + s.height / 2})">
				<rect x={s.x} y={s.y} width={s.width} height={s.height} fill="#FFE4EC" stroke="#F8C9D8" stroke-width="4" />
				<text x={s.x + s.width / 2} y={s.y + s.height / 2} text-anchor="middle" dominant-baseline="middle" font-size={Math.min(s.width, s.height) / 4} fill="#C98AA0" font-family="sans-serif" font-weight="700">{i + 1}</text>
			</g>
		{/each}
		{#each template.elements as e}
			<image href={e.stickerUrl} x={(e.props.x ?? 0) * f.canvasWidth} y={(e.props.y ?? 0) * f.canvasHeight} width={(e.props.size ?? 0.15) * f.canvasWidth} height={(e.props.size ?? 0.15) * f.canvasWidth} preserveAspectRatio="xMidYMid meet" />
		{/each}
	</svg>
{:else}
	<div class="grid h-full w-full place-items-center bg-blush text-sm text-plum-soft">No frame</div>
{/if}
