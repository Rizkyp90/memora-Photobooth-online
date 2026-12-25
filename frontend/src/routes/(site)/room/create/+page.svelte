<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount, untrack } from 'svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { roomApi } from '$lib/rooms/api';

	let { data } = $props();
	const maxCapacity = untrack(() => Math.min(8, Math.max(2, data.settings?.maxRoomCapacity ?? 8)));
	const capacityOptions = [2, 4, 8].filter((n) => n <= maxCapacity);
	let name = $state('');
	let capacity = $state(capacityOptions.includes(4) ? 4 : capacityOptions[0]);
	let per = $state(1);
	let countdown = $state(3);
	let busy = $state(false);
	let error = $state('');

	onMount(() => { name = localStorage.getItem('memora.name') ?? ''; });

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		busy = true; error = '';
		const r = await roomApi.create({ hostName: name, capacity, photosPerPerson: per, countdownSeconds: countdown });
		busy = false;
		if (!r.ok) { error = r.message; return; }
		try { localStorage.setItem('memora.name', name.trim()); } catch { /* ignore */ }
		await goto(`/room/${r.data.code}`);
	}
	const chip = 'grid min-h-12 place-items-center rounded-md border-2 border-line bg-white px-4 font-display text-lg font-black peer-checked:border-plum peer-checked:bg-pink/60 peer-focus-visible:outline peer-focus-visible:outline-[3px] peer-focus-visible:outline-offset-2 peer-focus-visible:outline-rose';
</script>

<svelte:head><title>Create a room | Memora</title></svelte:head>

<section class="mx-auto max-w-2xl px-5 py-10">
	<h1 class="text-4xl font-black sm:text-5xl">Create a room</h1>
	<p class="mt-2 text-lg text-plum-soft">Invite friends from anywhere. Everyone takes their own photos, and you combine them into one frame.</p>

	<form onsubmit={submit} class="mt-8 space-y-7">
		<div class="max-w-sm"><label class="label" for="name">Your name in the room</label><input id="name" class="field" bind:value={name} maxlength="24" required autocomplete="nickname" />
			<p class="mt-1 text-xs text-plum-soft">Only people in the room see it, and it is forgotten when the room ends.</p></div>

		<fieldset><legend class="label">How many people</legend>
			<div class="flex gap-2" role="radiogroup">
				{#each capacityOptions as n}<label class="cursor-pointer"><input type="radio" class="peer sr-only" name="cap" value={n} checked={capacity === n} onchange={() => (capacity = n)} /><span class={chip}>{n}</span></label>{/each}
			</div>
		</fieldset>
		<fieldset><legend class="label">Photos each</legend>
			<div class="flex gap-2" role="radiogroup">
				{#each [1, 2, 3, 4] as n}<label class="cursor-pointer"><input type="radio" class="peer sr-only" name="per" value={n} checked={per === n} onchange={() => (per = n)} /><span class={chip}>{n}</span></label>{/each}
			</div>
		</fieldset>
		<fieldset><legend class="label">Countdown</legend>
			<div class="flex gap-2" role="radiogroup">
				{#each [3, 5, 10] as n}<label class="cursor-pointer"><input type="radio" class="peer sr-only" name="cd" value={n} checked={countdown === n} onchange={() => (countdown = n)} /><span class={chip}>{n} s</span></label>{/each}
			</div>
		</fieldset>

		<StatusMessage {error} />
		{#if data.settings?.maintenanceMode}
			<p role="status" class="text-sm font-bold text-danger">Creating rooms is paused while maintenance runs. Try again later.</p>
		{/if}
		<button class="btn btn-plum px-8 py-3 text-base" disabled={busy || data.settings?.maintenanceMode}>{busy ? 'Creating' : 'Create room'}</button>
		<p class="text-sm text-plum-soft">You get a room code and an invite link. {#if data.settings}The room closes after {data.settings.roomExpirationMinutes} minutes without activity.{/if}</p>
	</form>
</section>
