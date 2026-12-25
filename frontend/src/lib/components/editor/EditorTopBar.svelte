<script lang="ts">
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	type Status = 'idle' | 'dirty' | 'saving' | 'saved' | 'error' | 'conflict';
	type Props = {
		backHref: string; canUndo: boolean; canRedo: boolean; zoom: number; status: Status; compact: boolean;
		onundo: () => void; onredo: () => void; onzoom: (delta: number) => void; onfit: () => void; onsave: () => void; onreset: () => void; onexport: () => void;
	};
	let { backHref, canUndo, canRedo, zoom, status, compact, onundo, onredo, onzoom, onfit, onsave, onreset, onexport }: Props = $props();
	const statusText: Record<Status, string> = { idle: 'Saved', saved: 'Saved', dirty: 'Unsaved changes', saving: 'Saving', error: 'Not saved. Retry', conflict: 'Changed in another tab' };
</script>

<header class="flex flex-nowrap items-center gap-2 overflow-x-auto border-b border-line bg-white px-3 py-2 [&>*]:shrink-0">
	<a href={backHref} class="btn btn-ghost btn-sm">{backHref.startsWith("/room/") ? "Room" : "Photos"}</a>
	<div class="flex gap-1" role="group" aria-label="History">
		<button class="btn btn-ghost btn-sm" disabled={!canUndo} onclick={onundo}>Undo</button>
		<button class="btn btn-ghost btn-sm" disabled={!canRedo} onclick={onredo}>Redo</button>
	</div>
	<div class="flex items-center gap-1" role="group" aria-label="Zoom">
		<button class="btn btn-ghost btn-sm" aria-label="Zoom out" onclick={() => onzoom(-0.1)}>-</button>
		<span class="w-12 text-center text-sm font-bold" aria-live="polite">{Math.round(zoom * 100)}%</span>
		<button class="btn btn-ghost btn-sm" aria-label="Zoom in" onclick={() => onzoom(0.1)}>+</button>
		<button class="btn btn-ghost btn-sm" onclick={onfit}>Fit</button>
	</div>
	<div class="ml-auto flex items-center gap-2 [&>*]:shrink-0">
		<span role="status" class="text-sm font-bold {status === 'error' || status === 'conflict' ? 'text-danger' : 'text-plum-soft'}">{statusText[status]}</span>
		<button class="btn btn-ghost btn-sm" onclick={onsave} disabled={status === 'saving' || status === 'conflict'}>Save</button>
		{#if !compact}<ConfirmDelete label="Reset design" confirmLabel="Yes, reset" onconfirm={onreset} />{/if}
		<button class="btn btn-plum btn-sm" onclick={onexport}>Export and share</button>
	</div>
</header>
