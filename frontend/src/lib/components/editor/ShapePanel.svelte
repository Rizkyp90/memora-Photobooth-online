<script lang="ts">
	import type { ShapeKind } from '$lib/editor/types';
	let { onadd }: { onadd: (k: ShapeKind) => void } = $props();
	const items: [ShapeKind, string, string][] = [
		['heart', 'Heart', 'M50 88C20 62 2 44 2 26 2 12 13 2 27 2c10 0 19 6 23 15 4-9 13-15 23-15 14 0 25 10 25 24 0 18-18 36-48 62z'],
		['star', 'Star', 'M50 5l13 30 33 3-25 22 8 32-29-17-29 17 8-32L4 38l33-3z'],
		['ellipse', 'Circle', 'M50 10a40 40 0 1 0 .01 0z'],
		['rect', 'Rounded box', 'M18 20h64a8 8 0 0 1 8 8v44a8 8 0 0 1-8 8H18a8 8 0 0 1-8-8V28a8 8 0 0 1 8-8z'],
		['tape', 'Washi tape', 'M8 36h84v28H8z']
	];
</script>

<div class="space-y-3">
	<p class="text-sm text-plum-soft">Add a shape, then change its color, outline and shadow under Edit.</p>
	<ul class="grid grid-cols-3 gap-2">
		{#each items as [kind, label, path]}
			<li>
				<button type="button" class="w-full rounded-md border-2 border-line bg-white p-2 hover:border-plum" aria-label="Add {label}" onclick={() => onadd(kind)}>
					<svg viewBox="0 0 100 100" class="mx-auto h-12 w-12" aria-hidden="true"><path d={path} fill={kind === 'star' ? '#FFE49A' : kind === 'ellipse' ? '#DCCBFA' : kind === 'rect' ? '#D8EBDD' : '#F8C9D8'} stroke="#392936" stroke-width="2" /></svg>
					<span class="mt-1 block text-xs font-bold">{label}</span>
				</button>
			</li>
		{/each}
	</ul>
</div>
