<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onDestroy, onMount } from 'svelte';
	import ParticipantList from '$lib/components/room/ParticipantList.svelte';
	import RoomCapture from '$lib/components/room/RoomCapture.svelte';
	import RoomLobby from '$lib/components/room/RoomLobby.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { connectRoom, roomApi, type EndReason, type RoomSnapshot } from '$lib/rooms/api';

	const code = (page.params.code ?? '').toUpperCase();
	let snap = $state<RoomSnapshot | null>(null);
	let ended = $state<EndReason | null>(null);
	let connected = $state(true);
	let loading = $state(true);
	let error = $state('');
	let busy = $state(false);
	let stop: (() => void) | undefined;

	const ending: Record<EndReason, { title: string; text: string }> = {
		closed: { title: 'The room was closed', text: 'The host closed this room.' },
		expired: { title: 'The room expired', text: 'Nothing happened in the room for a while, so it closed.' },
		kicked: { title: 'You are not in this room', text: 'You were removed, you left, or you were never in it.' },
		gone: { title: 'This room has ended', text: 'It closed or expired.' }
	};

	onMount(async () => {
		const r = await roomApi.get(code);
		loading = false;
		if (!r.ok) {
			if (r.status === 410) ended = 'gone';
			else if (r.status === 404) { await goto(`/room/join?code=${code}`, { replaceState: true }); return; }
			else error = r.message;
			return;
		}
		snap = r.data;
		stop = connectRoom(code, {
			state: (s) => (snap = s),
			connection: (up) => (connected = up),
			ended: (reason) => { ended = reason; stop?.(); }
		});
	});
	onDestroy(() => stop?.());

	async function compose() {
		busy = true; error = '';
		const r = await roomApi.compose(code);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		await goto(`/editor/${r.data.sessionId}`);
	}
	const leftRoom = () => goto('/');
</script>

<svelte:head><title>Room {code} | Memora</title></svelte:head>

<section class="mx-auto max-w-5xl px-5 py-8">
	{#if loading}
		<p role="status" class="text-plum-soft">Opening the room</p>
	{:else if ended}
		<div class="mx-auto max-w-md py-10 text-center">
			<h1 class="text-3xl font-black">{ending[ended].title}</h1>
			<p class="mt-3 text-plum-soft">{ending[ended].text}</p>
			<div class="mt-6 flex justify-center gap-3"><a href="/room/create" class="btn btn-plum">Create a room</a><a href="/room/join" class="btn btn-ghost">Join a room</a></div>
		</div>
	{:else if !snap}
		<StatusMessage {error} />
	{:else}
		<header class="mb-6 flex flex-wrap items-center justify-between gap-3">
			<h1 class="text-2xl font-black sm:text-3xl">Room <span class="tracking-widest">{snap.code}</span></h1>
			{#if !connected}<p role="status" class="rounded-md bg-butter/70 px-3 py-1.5 text-sm font-bold">Reconnecting</p>{/if}
		</header>

		{#if snap.status === 'waiting'}
			<RoomLobby {snap} onleft={leftRoom} />
		{:else if snap.status === 'capturing'}
			<RoomCapture {snap} />
		{:else if snap.status === 'composing'}
			<div class="mx-auto max-w-2xl space-y-6 text-center">
				{#if snap.isHost}
					<h2 class="text-3xl font-black">Everyone has submitted</h2>
					<p class="text-plum-soft">Put all the photos together and design the final frame. Your friends can see the result as soon as you send it.</p>
					<StatusMessage {error} />
					<button class="btn btn-plum px-8 py-3 text-base" disabled={busy} onclick={compose}>{busy ? 'Preparing' : snap.composed ? 'Open the editor again' : 'Arrange the final design'}</button>
				{:else}
					<h2 class="text-3xl font-black">{snap.composed ? 'The host is arranging your photos' : 'Everyone has submitted'}</h2>
					<p class="text-plum-soft">The final frame will show up here. You can leave this page open.</p>
				{/if}
				<div class="text-left"><ParticipantList people={snap.participants} per={snap.photosPerPerson} /></div>
			</div>
		{:else if snap.status === 'completed'}
			<div class="mx-auto max-w-xl space-y-5 text-center">
				<h2 class="text-3xl font-black">Your photo is ready</h2>
				<div class="mx-auto w-fit max-w-full rounded-md bg-white p-3 shadow-lift"><img src="/api/rooms/{snap.code}/result?variant=preview" alt="Everyone together in one frame" class="max-h-[70vh] w-auto max-w-full" /></div>
				<div class="flex flex-wrap justify-center gap-3">
					<a class="btn btn-plum" href="/api/rooms/{snap.code}/result?variant=full&download=1">Download</a>
					{#if snap.isHost && snap.sessionId}<a class="btn btn-ghost" href="/editor/{snap.sessionId}">Open the editor</a>{/if}
					<a class="btn btn-ghost" href="/">Back to home</a>
				</div>
				<p class="text-sm text-plum-soft">This room closes by itself soon. Download your copy now.</p>
			</div>
		{/if}
	{/if}
</section>
