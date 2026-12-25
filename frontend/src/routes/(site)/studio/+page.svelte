<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import CameraStage from '$lib/components/CameraStage.svelte';
	import TemplatePreview from '$lib/components/TemplatePreview.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { studioApi } from '$lib/studio/api';
	import { formatRetention } from '$lib/format';

	let { data } = $props();

	let phase = $state<'setup' | 'camera'>('setup');
	let photoCount = $state(4);
	let countdown = $state(3);
	let facing = $state<'user' | 'environment'>('user');
	let sound = $state(true);
	let templateSlug = $state('');
	let backdropId = $state('');
	let error = $state('');
	let sessionId: string | null = null;

	const selected = $derived(data.templates.find((t) => t.slug === templateSlug) ?? null);
	const count = $derived(selected?.frame ? selected.frame.slots.length : photoCount);
	const usable = (t: (typeof data.templates)[number]) => !!t.frame && t.frame.slots.length >= 1 && t.frame.slots.length <= 4;

	onMount(() => {
		sound = localStorage.getItem('memora.sound') !== 'off';
		const pre = data.templates.find((t) => t.slug === data.preselect);
		if (pre && usable(pre)) templateSlug = pre.slug;
	});

	function pickTemplate(slug: string) {
		templateSlug = templateSlug === slug ? '' : slug;
	}
	function saveSound(on: boolean) {
		sound = on;
		try { localStorage.setItem('memora.sound', on ? 'on' : 'off'); } catch { /* ignore */ }
	}

	// The session is created on the first capture, so visitors who only look around leave nothing behind.
	async function ensureSession(): Promise<string | null> {
		if (sessionId) return sessionId;
		const r = await studioApi.create({ photoCount: count, countdownSeconds: countdown, templateSlug: templateSlug || undefined, backdropId: backdropId ? Number(backdropId) : null });
		if (!r.ok) { error = r.message; phase = 'setup'; return null; }
		sessionId = r.data.id;
		return sessionId;
	}
	const done = () => goto(`/studio/${sessionId}`);
	function open() { error = ''; sessionId = null; phase = 'camera'; }
</script>

<svelte:head><title>Studio | Memora</title></svelte:head>

<section class="mx-auto max-w-5xl px-5 py-10">
	{#if phase === 'setup'}
		<h1 class="text-4xl font-black sm:text-5xl">Solo studio</h1>
		<p class="mt-2 max-w-xl text-lg text-plum-soft">Set up your session, then open the camera. Nothing is taken until you press the button.</p>

		<form onsubmit={(e) => { e.preventDefault(); open(); }} class="mt-8 grid gap-8 lg:grid-cols-[1fr_320px]">
			<div class="space-y-7">
				<fieldset>
					<legend class="label">Number of photos</legend>
					<div class="flex gap-2" role="radiogroup">
						{#each [1, 2, 3, 4] as n}
							<label class="cursor-pointer">
								<input type="radio" class="peer sr-only" name="count" value={n} checked={count === n} disabled={!!selected} onchange={() => (photoCount = n)} />
								<span class="grid h-12 w-14 place-items-center rounded-md border-2 border-line bg-white font-display text-lg font-black peer-checked:border-plum peer-checked:bg-pink/60 peer-disabled:opacity-50 peer-focus-visible:outline peer-focus-visible:outline-[3px] peer-focus-visible:outline-offset-2 peer-focus-visible:outline-rose">{n}</span>
							</label>
						{/each}
					</div>
					{#if selected}<p class="mt-2 text-sm text-plum-soft">This template uses {count} photo{count === 1 ? '' : 's'}.</p>{/if}
				</fieldset>

				<fieldset>
					<legend class="label">Countdown</legend>
					<div class="flex gap-2" role="radiogroup">
						{#each [3, 5, 10] as n}
							<label class="cursor-pointer">
								<input type="radio" class="peer sr-only" name="countdown" value={n} checked={countdown === n} onchange={() => (countdown = n)} />
								<span class="grid h-12 min-w-20 place-items-center rounded-md border-2 border-line bg-white px-3 font-bold peer-checked:border-plum peer-checked:bg-pink/60 peer-focus-visible:outline peer-focus-visible:outline-[3px] peer-focus-visible:outline-offset-2 peer-focus-visible:outline-rose">{n} seconds</span>
							</label>
						{/each}
					</div>
				</fieldset>

				<fieldset>
					<legend class="label">Camera</legend>
					<div class="flex gap-2" role="radiogroup">
						{#each [['user', 'Front camera'], ['environment', 'Back camera']] as [v, l]}
							<label class="cursor-pointer">
								<input type="radio" class="peer sr-only" name="facing" value={v} checked={facing === v} onchange={() => (facing = v as 'user' | 'environment')} />
								<span class="grid h-12 place-items-center rounded-md border-2 border-line bg-white px-4 font-bold peer-checked:border-plum peer-checked:bg-pink/60 peer-focus-visible:outline peer-focus-visible:outline-[3px] peer-focus-visible:outline-offset-2 peer-focus-visible:outline-rose">{l}</span>
							</label>
						{/each}
					</div>
				</fieldset>

				<fieldset>
					<legend class="label">Template (optional)</legend>
					{#if data.templates.length === 0}
						<p class="text-sm text-plum-soft">No templates are published yet. You can pick a look later.</p>
					{:else}
						<ul class="flex gap-3 overflow-x-auto pb-2">
							{#each data.templates as t (t.id)}
								<li class="w-28 shrink-0">
									<button type="button" aria-pressed={templateSlug === t.slug} disabled={!usable(t)} onclick={() => pickTemplate(t.slug)}
										class="block w-full rounded-md border-2 bg-white p-1.5 text-left disabled:opacity-50 {templateSlug === t.slug ? 'border-plum' : 'border-line'}">
										<span class="block h-28 rounded-sm bg-cream"><TemplatePreview template={t} class="mx-auto !h-full !w-auto max-w-full" /></span>
										<span class="mt-1 block truncate text-xs font-bold">{t.title}</span>
										<span class="block text-xs text-plum-soft">{usable(t) ? `${t.frame?.slots.length} photos` : 'Too many photos'}</span>
									</button>
								</li>
							{/each}
						</ul>
					{/if}
				</fieldset>

				{#if data.backdrops.length > 0}
					<div class="max-w-xs">
						<label class="label" for="backdrop">Backdrop (optional)</label>
						<select id="backdrop" class="field" bind:value={backdropId}>
							<option value="">Choose later</option>
							{#each data.backdrops as b}<option value={String(b.id)}>{b.title}</option>{/each}
						</select>
					</div>
				{/if}
			</div>

			<aside class="h-fit rounded-lg border border-line bg-white p-5 shadow-paper">
				<h2 class="text-xl font-extrabold">Ready?</h2>
				<p class="mt-2 text-sm text-plum-soft">
					Your browser will ask to use the camera. Photos stay private to this browser and are removed after
					{#if data.settings}{formatRetention(data.settings.photoRetentionHours)}{:else}a short time{/if}. You can delete them sooner.
				</p>
				<div class="mt-4"><StatusMessage {error} /></div>
				<button class="btn btn-plum mt-4 w-full py-3 text-base">Open camera</button>
			</aside>
		</form>
	{:else}
		<h1 class="mb-5 text-center text-3xl font-black">Say cheese</h1>
		<CameraStage slots={Array.from({ length: count }, (_, i) => i)} total={count} {countdown} {facing} mirror={facing === 'user'} {sound}
			{ensureSession} ondone={done} onback={() => (phase = 'setup')} onsound={saveSound} />
	{/if}
</section>
