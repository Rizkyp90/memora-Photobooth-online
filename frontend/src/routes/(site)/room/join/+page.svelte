<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { roomApi, type RoomPreview } from '$lib/rooms/api';

	let code = $state('');
	let name = $state('');
	let preview = $state<RoomPreview | null>(null);
	let error = $state('');
	let busy = $state(false);

	const clean = (v: string) => v.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 8);

	async function lookup() {
		error = ''; preview = null;
		code = clean(code);
		if (code.length !== 8) { error = 'A room code has 8 letters and numbers.'; return; }
		busy = true;
		const r = await roomApi.preview(code);
		busy = false;
		if (!r.ok) { error = r.status === 404 ? 'No room has that code. Check it and try again.' : r.message; return; }
		preview = r.data;
	}

	async function join(e: SubmitEvent) {
		e.preventDefault();
		busy = true; error = '';
		const r = await roomApi.join(code, name);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		try { localStorage.setItem('memora.name', name.trim()); } catch { /* ignore */ }
		await goto(`/room/${code}`);
	}

	onMount(() => {
		name = localStorage.getItem('memora.name') ?? '';
		const fromLink = page.url.searchParams.get('code');
		if (fromLink) { code = fromLink; void lookup(); }
	});
</script>

<svelte:head><title>Join a room | Memora</title></svelte:head>

<section class="mx-auto max-w-xl px-5 py-10">
	<h1 class="text-4xl font-black sm:text-5xl">Join a room</h1>
	<p class="mt-2 text-lg text-plum-soft">Enter the code your friend shared, or open their invite link.</p>

	<form onsubmit={(e) => { e.preventDefault(); void lookup(); }} class="mt-8 flex items-end gap-3">
		<div class="flex-1"><label class="label" for="code">Room code</label>
			<input id="code" class="field font-display text-2xl font-black uppercase tracking-[0.2em]" bind:value={code} oninput={() => { code = clean(code); preview = null; }} maxlength="8" autocomplete="off" autocapitalize="characters" spellcheck="false" /></div>
		<button class="btn btn-ghost" disabled={busy}>Find room</button>
	</form>

	<div class="mt-4"><StatusMessage {error} /></div>

	{#if preview}
		<div class="mt-6 rounded-lg border border-line bg-white p-5 shadow-paper">
			<h2 class="text-xl font-extrabold">{preview.hostName}'s room</h2>
			<p class="mt-1 text-plum-soft">{preview.joined} of {preview.capacity} people are in.</p>
			{#if preview.joinable}
				<form onsubmit={join} class="mt-5 space-y-4">
					<div><label class="label" for="name">Your name in the room</label><input id="name" class="field" bind:value={name} maxlength="24" required autocomplete="nickname" />
						<p class="mt-1 text-xs text-plum-soft">No account needed. Your name is forgotten when the room ends.</p></div>
					<button class="btn btn-plum w-full py-3 text-base" disabled={busy}>{busy ? 'Joining' : 'Join room'}</button>
				</form>
			{:else}
				<p role="status" class="mt-4 rounded-md bg-butter/60 p-3 font-semibold">{preview.reason}</p>
			{/if}
		</div>
	{/if}
	<p class="mt-8 text-sm text-plum-soft">Want to host? <a class="font-bold underline" href="/room/create">Create a room</a>.</p>
</section>
