<script lang="ts">
	import type { Photo } from '$lib/types';
	type Props = { photos: Photo[]; onCanvas: Set<string>; onadd: (p: Photo) => void };
	let { photos, onCanvas, onadd }: Props = $props();
</script>

<div class="space-y-3">
	<p class="text-sm text-plum-soft">Your original photos are never changed. Editing only changes how they appear in this design.</p>
	<ul class="grid grid-cols-2 gap-3">
		{#each photos as p (p.id)}
			<li>
				<img src={p.previewUrl} alt="Photo {p.slot + 1}" class="aspect-[4/3] w-full rounded-md border border-line object-cover" />
				<button type="button" class="btn btn-ghost btn-sm mt-1.5 w-full" onclick={() => onadd(p)}>{onCanvas.has(p.id) ? 'Add another copy' : 'Add to canvas'}</button>
			</li>
		{/each}
	</ul>
</div>
