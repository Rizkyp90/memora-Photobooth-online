<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import CameraStage from '$lib/components/CameraStage.svelte';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import TemplatePreview from '$lib/components/TemplatePreview.svelte';
	import { studioApi } from '$lib/studio/api';
	import type { Backdrop, PhotoSession, Template } from '$lib/types';

	const id = page.params.id as string;
	let session = $state<PhotoSession | null>(null);
	let phase = $state<'loading' | 'missing' | 'ready'>('loading');
	let templates = $state<Template[]>([]);
	let backdrops = $state<Backdrop[]>([]);
	let retaking = $state<number | null>(null);
	let error = $state('');
	let busy = $state(false);
	let sound = $state(true);

	const expires = $derived(session ? new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(session.expiresAt)) : '');
	const fitting = $derived(templates.filter((t) => t.frame && t.frame.slots.length === session?.photoCount));
	const complete = $derived(!!session && Array.from({ length: session.photoCount }, (_, i) => i).every((i) => session!.photos.some((p) => p.slot === i)));

	async function load() {
		const r = await studioApi.get(id);
		if (!r.ok) { phase = 'missing'; return; }
		session = r.data;
		phase = 'ready';
	}

	onMount(async () => {
		sound = localStorage.getItem('memora.sound') !== 'off';
		await load();
		const [t, b] = await Promise.all([fetch('/api/templates').then((r) => r.json()).catch(() => null), fetch('/api/backdrops').then((r) => r.json()).catch(() => null)]);
		templates = t?.data ?? [];
		backdrops = b?.data ?? [];
	});

	async function choose(sel: { templateSlug?: string; backdropId?: number }) {
		busy = true; error = '';
		const r = await studioApi.select(id, sel);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		session = r.data;
	}
	async function removeAll() {
		busy = true;
		const r = await studioApi.remove(id);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		await goto('/studio');
	}
	async function retaken() { retaking = null; await load(); }
	const photoFor = (slot: number) => session?.photos.find((p) => p.slot === slot);
</script>

<svelte:head><title>Your photos | Memora</title></svelte:head>

<section class="mx-auto max-w-5xl px-5 py-10">
	{#if phase === 'loading'}
		<p role="status" class="text-plum-soft">Loading your photos</p>
	{:else if phase === 'missing'}
		<div class="mx-auto max-w-md text-center">
			<h1 class="text-3xl font-black">This session is not available</h1>
			<p class="mt-3 text-plum-soft">It may have expired, been deleted, or been started in a different browser. Photos are only kept for a short time and stay private to the browser that took them.</p>
			<a href="/studio" class="btn btn-plum mt-6">Start a new session</a>
		</div>
	{:else if session && retaking !== null}
		<h1 class="mb-5 text-center text-3xl font-black">Retake photo {retaking + 1}</h1>
		<CameraStage slots={[retaking]} total={session.photoCount} countdown={session.countdownSeconds} facing="user" mirror={true} {sound}
			ensureSession={async () => id} ondone={retaken} onback={() => (retaking = null)} backLabel="Cancel" />
	{:else if session}
		<h1 class="text-4xl font-black sm:text-5xl">Your photos</h1>
		<p class="mt-2 text-plum-soft">Kept until {expires}, then removed automatically.</p>

		<ul class="mt-6 grid grid-cols-2 gap-4 sm:grid-cols-4">
			{#each Array.from({ length: session.photoCount }, (_, i) => i) as slot}
				<li>
					<div class="aspect-[4/3] overflow-hidden rounded-md border border-line bg-white shadow-paper">
						{#if photoFor(slot)}
							<img src={photoFor(slot)?.previewUrl} alt="Photo {slot + 1}" class="h-full w-full object-cover" />
						{:else}
							<div class="grid h-full place-items-center px-2 text-center text-sm text-plum-soft">Photo {slot + 1} is missing</div>
						{/if}
					</div>
					<div class="mt-2 flex flex-wrap gap-2">
						<button class="btn btn-ghost btn-sm" onclick={() => (retaking = slot)}>{photoFor(slot) ? 'Retake' : 'Take photo'}</button>
						{#if photoFor(slot)}<a class="btn btn-ghost btn-sm" href={photoFor(slot)?.originalUrl} download="memora-photo-{slot + 1}.jpg">Download</a>{/if}
					</div>
				</li>
			{/each}
		</ul>

		<div class="mt-10 grid gap-8 md:grid-cols-2">
			<div>
				<h2 class="text-xl font-extrabold">Template</h2>
				{#if fitting.length === 0}
					<p class="mt-2 text-sm text-plum-soft">No published template fits {session.photoCount} photo{session.photoCount === 1 ? '' : 's'} yet. You can still continue and design freely.</p>
				{:else}
					<ul class="mt-3 flex gap-3 overflow-x-auto pb-2">
						<li class="w-24 shrink-0"><button type="button" disabled={busy} aria-pressed={session.templateSlug === null} onclick={() => choose({ templateSlug: '' })} class="grid h-36 w-full place-items-center rounded-md border-2 bg-white text-sm font-bold {session.templateSlug === null ? 'border-plum' : 'border-line'}">None</button></li>
						{#each fitting as t (t.id)}
							<li class="w-24 shrink-0">
								<button type="button" disabled={busy} aria-pressed={session.templateSlug === t.slug} onclick={() => choose({ templateSlug: t.slug })} class="block w-full rounded-md border-2 bg-white p-1.5 text-left {session.templateSlug === t.slug ? 'border-plum' : 'border-line'}">
									<span class="block h-28 rounded-sm bg-cream"><TemplatePreview template={t} class="mx-auto !h-full !w-auto max-w-full" /></span>
									<span class="mt-1 block truncate text-xs font-bold">{t.title}</span>
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			</div>
			{#if backdrops.length > 0}
				<div class="max-w-xs">
					<label class="label" for="bd">Backdrop</label>
					<select id="bd" class="field" disabled={busy} value={session.backdropId ?? 0} onchange={(e) => choose({ backdropId: Number((e.target as HTMLSelectElement).value) })}>
						<option value={0}>None</option>
						{#each backdrops as b}<option value={b.id}>{b.title}</option>{/each}
					</select>
				</div>
			{/if}
		</div>

		<div class="mt-6 max-w-xl"><StatusMessage {error} /></div>

		<div class="mt-8 flex flex-wrap items-center gap-3">
			<a href={complete ? `/editor/${id}` : undefined} aria-disabled={!complete} class="btn btn-plum px-6 py-3 aria-disabled:pointer-events-none aria-disabled:opacity-50">Continue to editor</a>
			<a href="/studio" class="btn btn-ghost">Start over</a>
			<a href="/gallery" class="btn btn-ghost">My gallery</a>
			<ConfirmDelete label="Delete photos now" disabled={busy} onconfirm={removeAll} />
		</div>
		{#if !complete}<p class="mt-2 text-sm text-plum-soft">Take every missing photo to continue.</p>{/if}
	{/if}
</section>
