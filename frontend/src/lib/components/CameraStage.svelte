<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { CameraError, captureFrame, createShutter, openCamera, problemText, stopStream, type CameraProblem } from '$lib/studio/camera';
	import { studioApi } from '$lib/studio/api';

	type Shot = { url: string; blob: Blob; state: 'saving' | 'saved' | 'failed'; error: string };
	type Props = {
		slots: number[];
		total: number;
		countdown: number;
		facing: 'user' | 'environment';
		mirror: boolean;
		sound: boolean;
		ensureSession: () => Promise<string | null>;
		ondone: () => void;
		onback: () => void;
		onsound?: (on: boolean) => void;
		backLabel?: string;
		/** Where a photo goes. Solo sessions use the default, rooms pass their own. */
		upload?: (sessionId: string, slot: number, blob: Blob) => ReturnType<typeof studioApi.upload>;
	};
	let { slots, total, countdown, facing: initialFacing, mirror: initialMirror, sound: initialSound, ensureSession, ondone, onback, onsound, backLabel = 'Back to settings', upload = studioApi.upload }: Props = $props();

	let video: HTMLVideoElement;
	let stream: MediaStream | null = null;
	let facing = $state<'user' | 'environment'>('user');
	let mirror = $state(true);
	let sound = $state(true);
	let problem = $state<CameraProblem | null>(null);
	let starting = $state(true);
	let ratio = $state(4 / 3);
	let running = $state(false);
	let count = $state<number | null>(null);
	let currentSlot = $state<number | null>(null);
	let flashing = $state(false);
	let announce = $state('');
	let shots = $state<Record<number, Shot>>({});
	let sid: string | null = null;
	let runId = 0;
	const pending = new Set<Promise<unknown>>();
	const shutter = createShutter();

	const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));
	const allSaved = () => slots.every((s) => shots[s]?.state === 'saved');

	async function start() {
		starting = true;
		problem = null;
		stopStream(stream);
		stream = null;
		try {
			stream = await openCamera(facing);
			video.srcObject = stream;
			await video.play().catch(() => {});
		} catch (e) {
			problem = e instanceof CameraError ? e.problem : 'other';
		}
		starting = false;
	}

	onMount(() => {
		facing = initialFacing;
		mirror = initialMirror;
		sound = initialSound;
		void start();
	});
	onDestroy(() => {
		runId++;
		stopStream(stream);
		for (const s of Object.values(shots)) URL.revokeObjectURL(s.url);
	});

	function onMeta() {
		if (video.videoWidth && video.videoHeight) ratio = video.videoWidth / video.videoHeight;
	}

	async function switchCamera() {
		facing = facing === 'user' ? 'environment' : 'user';
		mirror = facing === 'user';
		await start();
	}

	function setShot(slot: number, blob: Blob) {
		if (shots[slot]) URL.revokeObjectURL(shots[slot].url);
		shots[slot] = { url: URL.createObjectURL(blob), blob, state: 'saving', error: '' };
	}

	function save(slot: number) {
		const shot = shots[slot];
		if (!sid || !shot) return Promise.resolve();
		shot.state = 'saving';
		const p = upload(sid, slot, shot.blob).then((r) => {
			if (r.ok) shot.state = 'saved';
			else {
				shot.state = 'failed';
				shot.error = r.message;
			}
		});
		pending.add(p);
		void p.finally(() => pending.delete(p));
		return p;
	}

	async function retry(slot: number) {
		await save(slot);
		if (allSaved() && !running) ondone();
	}

	function stop() {
		runId++;
		running = false;
		count = null;
		currentSlot = null;
	}

	async function sequence() {
		if (running || starting || problem) return;
		const id = ++runId;
		running = true;
		shutter.prepare();
		sid = await ensureSession();
		if (!sid) {
			running = false;
			return;
		}
		for (const slot of slots.filter((s) => shots[s]?.state !== 'saved')) {
			currentSlot = slot;
			for (let n = countdown; n > 0; n--) {
				if (id !== runId) return;
				count = n;
				announce = String(n);
				await wait(1000);
			}
			if (id !== runId) return;
			count = null;
			if (!video.videoWidth) {
				announce = 'The camera is not ready yet.';
				continue;
			}
			try {
				const blob = await captureFrame(video, mirror);
				if (sound) shutter.play();
				flashing = true;
				setTimeout(() => (flashing = false), 450);
				announce = 'Photo taken';
				setShot(slot, blob);
				void save(slot);
			} catch {
				announce = 'The photo could not be captured. Try again.';
			}
			await wait(1400);
		}
		if (id !== runId) return;
		running = false;
		currentSlot = null;
		await Promise.allSettled([...pending]);
		if (allSaved()) ondone();
	}

	const label = (slot: number) => `Photo ${slot + 1} of ${total}`;
</script>

<div class="mx-auto max-w-3xl">
	<div class="relative mx-auto overflow-hidden rounded-lg bg-plum shadow-paper" style="aspect-ratio: {ratio}; width: min(100%, {72 * ratio}vh)">
		<!-- svelte-ignore a11y_media_has_caption -->
		<video bind:this={video} autoplay playsinline muted onloadedmetadata={onMeta} class="h-full w-full object-cover" style:transform={mirror ? 'scaleX(-1)' : 'none'} aria-label="Camera preview"></video>

		{#if starting && !problem}
			<div class="absolute inset-0 grid place-items-center bg-plum/80 text-cream" role="status">Starting camera</div>
		{/if}

		{#if count !== null}
			{#key count}
				<div class="pointer-events-none absolute inset-0 grid place-items-center" aria-hidden="true">
					<span class="pop-in font-display text-[clamp(6rem,28vw,12rem)] font-black leading-none text-white drop-shadow-[0_4px_12px_rgba(57,41,54,0.55)]">{count}</span>
				</div>
			{/key}
		{/if}

		{#if flashing}<div class="flash pointer-events-none absolute inset-0 bg-white" aria-hidden="true"></div>{/if}

		{#if problem}
			<div class="absolute inset-0 grid place-items-center overflow-auto bg-cream p-6 text-center" role="alert">
				<div class="max-w-sm">
					<h2 class="text-2xl font-black">{problemText[problem].title}</h2>
					<p class="mt-2 text-plum-soft">{problemText[problem].body}</p>
					<div class="mt-5 flex flex-wrap justify-center gap-2">
						{#if problem !== 'insecure' && problem !== 'unsupported'}<button class="btn btn-plum" onclick={start}>Try again</button>{/if}
						<button class="btn btn-ghost" onclick={onback}>{backLabel}</button>
					</div>
				</div>
			</div>
		{/if}
	</div>

	<p class="sr-only" aria-live="assertive">{announce}</p>

	<ol class="mt-4 flex justify-center gap-3" aria-label="Photo progress">
		{#each slots as slot}
			<li class="w-20 sm:w-24">
				<div class="relative aspect-[4/3] overflow-hidden rounded-md border-2 {currentSlot === slot ? 'border-rose' : 'border-line'} {shots[slot] ? '' : 'border-dashed bg-white'}">
					{#if shots[slot]}
						<img src={shots[slot].url} alt="" class="h-full w-full object-cover" />
						{#if shots[slot].state === 'saving'}<span class="absolute inset-x-0 bottom-0 bg-plum/70 py-0.5 text-center text-[0.7rem] font-bold text-cream">Saving</span>{/if}
						{#if shots[slot].state === 'failed'}<span class="absolute inset-x-0 bottom-0 bg-danger py-0.5 text-center text-[0.7rem] font-bold text-white">Not saved</span>{/if}
					{:else}
						<span class="grid h-full place-items-center font-display text-xl font-black text-mauve">{slot + 1}</span>
					{/if}
				</div>
				{#if shots[slot]?.state === 'failed'}
					<button class="btn btn-ghost btn-sm mt-1 w-full" onclick={() => retry(slot)} title={shots[slot].error}>Retry</button>
				{:else}
					<p class="mt-1 text-center text-xs text-plum-soft">{label(slot)}</p>
				{/if}
			</li>
		{/each}
	</ol>

	<div class="mt-5 flex flex-wrap items-center justify-center gap-3">
		{#if running}
			<button class="btn btn-ghost" onclick={stop}>Stop</button>
		{:else}
			<button class="btn btn-plum px-7 py-3 text-base" onclick={sequence} disabled={starting || !!problem}>
				{slots.length > 1 ? 'Start countdown' : 'Take photo'}
			</button>
		{/if}
		<button class="btn btn-ghost" onclick={switchCamera} disabled={running || starting}>Switch camera</button>
		<button class="btn btn-ghost" onclick={onback} disabled={running}>{backLabel}</button>
	</div>

	<div class="mt-4 flex flex-wrap justify-center gap-5 text-sm font-bold">
		<label class="flex items-center gap-2"><input type="checkbox" bind:checked={mirror} disabled={running} /> Mirror</label>
		<label class="flex items-center gap-2"><input type="checkbox" bind:checked={sound} onchange={() => onsound?.(sound)} /> Shutter sound</label>
	</div>
	{#if slots.length > 1}<p class="mt-3 text-center text-sm text-plum-soft">Each photo is taken {countdown} seconds after the last. You can retake any of them afterwards.</p>{/if}
</div>
