<script lang="ts">
	import type { El } from '$lib/editor/types';
	type Props = { elements: El[]; selectedId: string | null; label: (e: El) => string; onselect: (id: string) => void; ontoggle: (id: string, key: 'locked' | 'hidden') => void; onmove: (id: string, how: 'forward' | 'backward') => void };
	let { elements, selectedId, label, onselect, ontoggle, onmove }: Props = $props();
	const reversed = $derived([...elements].reverse());
</script>

{#if elements.length === 0}
	<p class="text-sm text-plum-soft">Nothing on the canvas yet.</p>
{:else}
	<ul class="space-y-1.5" aria-label="Layers, top first">
		{#each reversed as e (e.id)}
			<li class="flex items-center gap-1 rounded-md border-2 bg-white p-1 {selectedId === e.id ? 'border-plum' : 'border-line'} {e.hidden ? 'opacity-60' : ''}">
				<button type="button" class="min-w-0 flex-1 truncate px-2 py-1.5 text-left text-sm font-bold" onclick={() => onselect(e.id)}>{label(e)}</button>
				<button type="button" class="btn btn-ghost btn-sm !px-2" aria-label="Move {label(e)} up" onclick={() => onmove(e.id, 'forward')}>Up</button>
				<button type="button" class="btn btn-ghost btn-sm !px-2" aria-label="Move {label(e)} down" onclick={() => onmove(e.id, 'backward')}>Down</button>
				<button type="button" class="btn btn-ghost btn-sm !px-2" aria-pressed={e.hidden} aria-label="{e.hidden ? 'Show' : 'Hide'} {label(e)}" onclick={() => ontoggle(e.id, 'hidden')}>{e.hidden ? 'Show' : 'Hide'}</button>
				<button type="button" class="btn btn-ghost btn-sm !px-2" aria-pressed={e.locked} aria-label="{e.locked ? 'Unlock' : 'Lock'} {label(e)}" onclick={() => ontoggle(e.id, 'locked')}>{e.locked ? 'Unlock' : 'Lock'}</button>
			</li>
		{/each}
	</ul>
{/if}
