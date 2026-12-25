<script lang="ts">
	import { onMount } from 'svelte';
	import CameraStage from '$lib/components/CameraStage.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ParticipantList from './ParticipantList.svelte';
	import { roomApi, type RoomSnapshot } from '$lib/rooms/api';
	import type { Photo } from '$lib/types';

	let { snap }: { snap: RoomSnapshot } = $props();
	let photos = $state<Photo[]>([]);
	let retake = $state<number | null>(null);
	let paused = $state(false);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);
	let sound = $state(true);

	const me = $derived(snap.participants.find((p) => p.isMe)!);
	const all = $derived(Array.from({ length: snap.photosPerPerson }, (_, i) => i));
	const missing = $derived(all.filter((i) => !photos.some((p) => p.slot === i)));
	const photoOf = (slot: number) => photos.find((p) => p.slot === slot);
	const waitingFor = $derived(snap.participants.filter((p) => p.status !== 'submitted'));

	async function load() {
		const r = await roomApi.photos(snap.code);
		if (r.ok) photos = r.data;
		loaded = true;
	}
	onMount(() => {
		sound = localStorage.getItem('memora.sound') !== 'off';
		void load();
	});
	const doneTaking = async () => { retake = null; paused = false; await load(); };
	async function submit() {
		busy = true; error = '';
		const r = await roomApi.submit(snap.code);
		busy = false;
		if (!r.ok) error = r.message;
	}
</script>

{#if !loaded}
	<p role="status" class="text-plum-soft">Loading your photos</p>
{:else if me.status === 'submitted'}
	<section class="mx-auto max-w-2xl space-y-6 text-center">
		<h2 class="text-3xl font-black">Your photos are in</h2>
		<p class="text-plum-soft">Waiting for {waitingFor.map((p) => p.name).join(', ') || 'everyone'}. This page updates by itself.</p>
		<ul class="mx-auto flex max-w-md justify-center gap-3">
			{#each all as slot}<li class="w-24 overflow-hidden rounded-md border border-line bg-white shadow-paper">{#if photoOf(slot)}<img src={photoOf(slot)?.previewUrl} alt="Your photo {slot + 1}" class="aspect-[4/3] w-full object-cover" />{/if}</li>{/each}
		</ul>
		<div class="text-left"><ParticipantList people={snap.participants} per={snap.photosPerPerson} showProgress /></div>
	</section>
{:else if retake !== null}
	{#key retake}
		<CameraStage slots={[retake]} total={snap.photosPerPerson} countdown={snap.countdownSeconds} facing="user" mirror={true} {sound}
			ensureSession={async () => snap.code} upload={(code, slot, blob) => roomApi.upload(code, slot, blob)} ondone={doneTaking} onback={() => (retake = null)} backLabel="Cancel" />
	{/key}
{:else if missing.length > 0 && !paused}
	<h2 class="mb-5 text-center text-3xl font-black">Say cheese</h2>
	{#key missing.join()}
		<CameraStage slots={missing} total={snap.photosPerPerson} countdown={snap.countdownSeconds} facing="user" mirror={true} {sound}
			ensureSession={async () => snap.code} upload={(code, slot, blob) => roomApi.upload(code, slot, blob)} ondone={doneTaking} onback={() => (paused = true)} backLabel="Pause" />
	{/key}
{:else}
	<section class="mx-auto max-w-2xl space-y-6 text-center">
		<h2 class="text-3xl font-black">{missing.length > 0 ? 'Paused' : 'Happy with your photos?'}</h2>
		<p class="text-plum-soft">{missing.length > 0 ? 'Open the camera again when you are ready.' : 'You can retake any of them. Once you submit, they are locked in and the host can use them.'}</p>
		<ul class="grid grid-cols-2 gap-4 sm:grid-cols-4">
			{#each all as slot}
				<li>
					<div class="aspect-[4/3] overflow-hidden rounded-md border border-line bg-white shadow-paper">
						{#if photoOf(slot)}<img src={photoOf(slot)?.previewUrl} alt="Your photo {slot + 1}" class="h-full w-full object-cover" />{:else}<div class="grid h-full place-items-center text-sm text-plum-soft">Missing</div>{/if}
					</div>
					<button class="btn btn-ghost btn-sm mt-2" onclick={() => (retake = slot)}>{photoOf(slot) ? 'Retake' : 'Take photo'}</button>
				</li>
			{/each}
		</ul>
		<StatusMessage {error} />
		<div class="flex flex-wrap justify-center gap-3">
			{#if missing.length > 0}<button class="btn btn-plum" onclick={() => (paused = false)}>Open camera</button>{:else}<button class="btn btn-plum px-8 py-3 text-base" disabled={busy} onclick={submit}>{busy ? 'Submitting' : 'Submit photos'}</button>{/if}
		</div>
	</section>
{/if}
