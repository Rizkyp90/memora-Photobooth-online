<script lang="ts">
	import { onMount } from 'svelte';
	import { exportScale, renderExport, type EditorEngine } from '$lib/editor/engine';
	import type { Doc, Resolver } from '$lib/editor/types';
	import { studioApi, type ShareRecord } from '$lib/studio/api';
	import SharePanel from '$lib/components/SharePanel.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { roomApi } from '$lib/rooms/api';

	type Props = { engine: EditorEngine; doc: Doc; sessionId: string; roomCode?: string | null; resolver: Resolver; flush: () => Promise<void>; onclose: () => void };
	let { engine, doc, sessionId, roomCode = null, resolver, flush, onclose }: Props = $props();

	let dlg: HTMLDialogElement;
	let preview = $state('');
	let format = $state<'png' | 'jpeg'>('png');
	let size = $state(2);
	let busy = $state<'' | 'download' | 'save' | 'room'>('');
	let error = $state('');
	let notice = $state('');

	let share = $state<ShareRecord | null>(null);
	let checked = $state(false);
	let saved = $state(false);

	const pixels = $derived(`${Math.round(doc.width * exportScale(doc, size))} by ${Math.round(doc.height * exportScale(doc, size))} pixels`);
	onMount(() => {
		dlg.showModal();
		preview = engine.toDataURL('image/jpeg', 0.6, 0.7);
	});

	function save(blob: Blob, ext: string) {
		const a = document.createElement('a');
		a.href = URL.createObjectURL(blob);
		a.download = `memora-${new Date().toISOString().slice(0, 10)}.${ext}`;
		a.click();
		setTimeout(() => URL.revokeObjectURL(a.href), 4000);
	}

	async function download() {
		busy = 'download'; error = ''; notice = '';
		try {
			const mime = format === 'png' ? 'image/png' : 'image/jpeg';
			save(await renderExport(doc, resolver, size, mime), format === 'png' ? 'png' : 'jpg');
			notice = 'Your image was created from the full size photos.';
			// Keep a copy in the gallery, unless that would silently change a picture people can already see.
			if (checked && !share?.active && !(await store())) notice += ' A copy is in your gallery.';
		} catch {
			error = 'The image could not be created. Try a smaller size.';
		}
		busy = '';
	}

	/** Renders the current design and stores it. Returns a message when that fails. */
	async function store(): Promise<string | null> {
		try {
			await flush();
			const up = await studioApi.uploadExport(sessionId, await renderExport(doc, resolver, 2, 'image/jpeg', 0.9));
			if (!up.ok) return up.message;
			saved = true;
			return null;
		} catch {
			return 'The image could not be created. Try again.';
		}
	}

	async function saveToGallery() {
		busy = 'save'; error = ''; notice = '';
		const problem = await store();
		if (problem) error = problem;
		else notice = share?.active ? 'Saved. The shared link now shows this version too.' : 'Saved to your gallery.';
		busy = '';
	}

	let sentToRoom = $state(false);
	/** Renders the design, stores it, and tells everyone in the room it is ready. */
	async function sendToRoom() {
		if (!roomCode) return;
		busy = 'room'; error = ''; notice = '';
		try {
			await flush();
			const up = await studioApi.uploadExport(sessionId, await renderExport(doc, resolver, 2, 'image/jpeg', 0.9));
			if (!up.ok) { error = up.message; busy = ''; return; }
			const r = await roomApi.complete(roomCode);
			if (!r.ok) { error = r.message; busy = ''; return; }
			sentToRoom = true;
			notice = 'Everyone in the room can now see and download the result.';
		} catch {
			error = 'The image could not be created. Try again.';
		}
		busy = '';
	}

</script>

<dialog bind:this={dlg} {onclose} aria-labelledby="export-title" class="m-auto w-[min(94vw,760px)] max-h-[92vh] overflow-auto rounded-lg border border-line bg-cream p-0 text-plum shadow-lift backdrop:bg-plum/50">
	<div class="flex items-center justify-between border-b border-line bg-white px-5 py-3">
		<h2 id="export-title" class="text-xl font-black">Export and share</h2>
		<button class="btn btn-ghost btn-sm" onclick={() => dlg.close()}>Close</button>
	</div>

	<div class="grid gap-6 p-5 md:grid-cols-[220px_1fr]">
		<div>
			<p class="label">Preview</p>
			<div class="rounded-md border border-line bg-white p-2"><img src={preview} alt="Preview of your design" class="mx-auto max-h-80 w-auto max-w-full" /></div>
		</div>

		<div class="space-y-6">
			<section aria-labelledby="dl-title" class="space-y-3">
				<h3 id="dl-title" class="text-lg font-extrabold">Download</h3>
				<div class="flex gap-2" role="radiogroup" aria-label="Format">
					{#each [['png', 'PNG'], ['jpeg', 'JPEG']] as [v, l]}<label class="cursor-pointer"><input type="radio" class="peer sr-only" name="fmt" value={v} checked={format === v} onchange={() => (format = v as 'png' | 'jpeg')} /><span class="grid h-10 min-w-20 place-items-center rounded-md border-2 border-line bg-white px-3 font-bold peer-checked:border-plum peer-checked:bg-pink/60 peer-focus-visible:outline peer-focus-visible:outline-[3px] peer-focus-visible:outline-rose">{l}</span></label>{/each}
				</div>
				<div class="flex flex-wrap gap-2" role="radiogroup" aria-label="Size">
					{#each [[1, 'Small'], [2, 'Standard'], [3, 'High']] as [v, l]}<label class="cursor-pointer"><input type="radio" class="peer sr-only" name="size" value={v} checked={size === v} onchange={() => (size = v as number)} /><span class="grid h-10 min-w-20 place-items-center rounded-md border-2 border-line bg-white px-3 font-bold peer-checked:border-plum peer-checked:bg-pink/60 peer-focus-visible:outline peer-focus-visible:outline-[3px] peer-focus-visible:outline-rose">{l}</span></label>{/each}
				</div>
				<p class="text-sm text-plum-soft">{pixels}. {format === 'png' ? 'PNG keeps every detail.' : 'JPEG makes a smaller file.'}</p>
				<button class="btn btn-plum" disabled={busy !== ''} onclick={download}>{busy === 'download' ? 'Preparing image' : `Download ${format.toUpperCase()}`}</button>
			</section>

			{#if roomCode}
				<section aria-labelledby="room-title" class="space-y-3 border-t border-line pt-5">
					<h3 id="room-title" class="text-lg font-extrabold">Send to the room</h3>
					<p class="text-sm text-plum-soft">Your friends see this design on their screens and can download it. You can send an updated version later.</p>
					<button class="btn btn-plum" disabled={busy !== ''} onclick={sendToRoom}>{busy === 'room' ? 'Sending' : sentToRoom ? 'Send the latest version' : 'Send to everyone in the room'}</button>
				</section>
			{/if}

			<section aria-labelledby="keep-title" class="space-y-3 border-t border-line pt-5">
				<h3 id="keep-title" class="text-lg font-extrabold">Keep it in your gallery</h3>
				<p class="text-sm text-plum-soft">The finished picture is kept with your photos until the session expires.</p>
				<div class="flex flex-wrap items-center gap-3">
					<button class="btn btn-ghost" disabled={busy !== ''} onclick={saveToGallery}>{busy === 'save' ? 'Saving' : 'Save to gallery'}</button>
					{#if saved}<a class="text-sm font-bold underline" href="/gallery/{sessionId}">View in gallery</a>{/if}
				</div>
			</section>

			<SharePanel {sessionId} prepare={store} bind:share bind:checked />
			<StatusMessage {error} success={notice} />
		</div>
	</div>
</dialog>
