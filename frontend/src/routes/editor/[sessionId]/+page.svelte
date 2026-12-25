<script lang="ts">
	import { onDestroy, onMount, tick } from 'svelte';
	import { page } from '$app/state';
	import type { EditorEngine } from '$lib/editor/engine';
	import { buildInitialDoc, defaultPhoto, reconcilePhotos } from '$lib/editor/layout';
	import { makeShape, makeSticker, makeText, type TextPreset } from '$lib/editor/factories';
	import { buildGroupDoc, groupGrid } from '$lib/editor/outputs';
	import type { Doc, El, FilterPreset, PhotoEl, Resolver, ShapeKind } from '$lib/editor/types';
	import { studioApi } from '$lib/studio/api';
	import type { Backdrop, Category, Font, Photo, PhotoSession, Sticker, Template } from '$lib/types';
	import EditorTopBar from '$lib/components/editor/EditorTopBar.svelte';
	import BackdropPanel from '$lib/components/editor/BackdropPanel.svelte';
	import StickerPanel from '$lib/components/editor/StickerPanel.svelte';
	import TextPanel from '$lib/components/editor/TextPanel.svelte';
	import FilterPanel from '$lib/components/editor/FilterPanel.svelte';
	import PhotosPanel from '$lib/components/editor/PhotosPanel.svelte';
	import LayersPanel from '$lib/components/editor/LayersPanel.svelte';
	import PropertiesPanel from '$lib/components/editor/PropertiesPanel.svelte';
	import LayoutPanel from '$lib/components/editor/LayoutPanel.svelte';
	import ShapePanel from '$lib/components/editor/ShapePanel.svelte';
	import ExportDialog from '$lib/components/editor/ExportDialog.svelte';

	const id = page.params.sessionId as string;
	type Tab = 'photos' | 'layout' | 'backdrop' | 'stickers' | 'shapes' | 'text' | 'filters' | 'layers' | 'edit';
	type Status = 'idle' | 'dirty' | 'saving' | 'saved' | 'error' | 'conflict';

	let phase = $state<'loading' | 'missing' | 'ready'>('loading');
	let session = $state<PhotoSession | null>(null);
	let backdrops = $state<Backdrop[]>([]);
	let stickers = $state<Sticker[]>([]);
	let fonts = $state<Font[]>([]);
	let filters = $state<FilterPreset[]>([]);
	let backdropCats = $state<Category[]>([]);
	let stickerCats = $state<Category[]>([]);

	let host: HTMLDivElement | undefined = $state();
	let engine = $state<EditorEngine | null>(null);
	let doc = $state.raw<Doc | null>(null);
	let selectedId = $state<string | null>(null);
	let canUndo = $state(false);
	let canRedo = $state(false);
	let zoom = $state(1);
	let autoFit = true;
	let desktop = $state(true);
	let tab = $state<Tab>('photos');
	let sheetOpen = $state(true);
	let resizeObserver: ResizeObserver | undefined;
	let status = $state<Status>('idle');
	let saveError = $state('');
	let exporting = $state(false);

	const selected = $derived(doc?.elements.find((e) => e.id === selectedId) ?? null);
	const selectedPhoto = $derived(selected?.type === 'photo' ? (selected as PhotoEl) : null);
	const photoCount = $derived(doc?.elements.filter((e) => e.type === 'photo').length ?? 0);
	const onCanvas = $derived(new Set(doc?.elements.flatMap((e) => (e.type === 'photo' ? [e.photoId] : [])) ?? []));

	const label = (e: El) =>
		e.type === 'photo' ? `Photo ${e.slot + 1}` : e.type === 'sticker' ? (stickers.find((s) => s.id === e.stickerId)?.title ?? 'Missing sticker') : e.type === 'shape' ? ({ rect: 'Box', ellipse: 'Circle', star: 'Star', heart: 'Heart', tape: 'Tape' }[e.shape] ?? 'Shape') : e.text.trim().slice(0, 24) || 'Text';

	// ---- saving

	let version = 0;
	let dirty = false;
	let saving = false;
	let timer: ReturnType<typeof setTimeout> | undefined;

	function scheduleSave() {
		dirty = true;
		if (status !== 'conflict') status = 'dirty';
		clearTimeout(timer);
		timer = setTimeout(() => void save(), 1200);
	}

	async function save() {
		if (!engine || saving || !dirty || status === 'conflict') return;
		clearTimeout(timer);
		saving = true;
		dirty = false;
		status = 'saving';
		const r = await studioApi.saveComposition(id, { mode: engine.doc.meta?.kind ?? session?.mode ?? 'strip', document: engine.doc, baseVersion: version });
		saving = false;
		if (r.ok) {
			version = r.data.version;
			saveError = '';
			if (dirty) scheduleSave();
			else status = 'saved';
		} else if (r.status === 409) {
			status = 'conflict';
			saveError = 'This design was changed in another tab or window. Reload to continue with the latest version.';
		} else if (r.status === 404) {
			status = 'error';
			saveError = 'This session has expired, so changes can no longer be saved.';
		} else {
			dirty = true;
			status = 'error';
			saveError = r.message;
		}
	}
	const saveNow = () => {
		dirty = dirty || status === 'error';
		void save();
	};

	// ---- setup

	const resolver = {
		photoUrl: (pid: string) => session?.photos.find((p) => p.id === pid)?.previewUrl ?? null,
		stickerUrl: (sid: number) => stickers.find((s) => s.id === sid)?.imageUrl ?? null,
		backdropUrl: (bid: number) => backdrops.find((b) => b.id === bid)?.imageUrl ?? null,
		filter: (slug: string) => filters.find((f) => f.slug === slug) ?? null
	};

	// Exports use the full size originals so the result is sharp.
	const exportResolver: Resolver = {
		...resolver,
		photoUrl: (pid: string) => session?.photos.find((p) => p.id === pid)?.originalUrl ?? null
	};

	const get = <T,>(url: string): Promise<T | null> => fetch(url).then((r) => r.json()).then((j) => (j?.data ?? null) as T | null).catch(() => null);

	async function startEngine(initial: Doc, changed: boolean) {
		const { EditorEngine } = await import('$lib/editor/engine');
		phase = 'ready';
		await tick();
		if (!host) return;
		const viewport = host.parentElement?.parentElement ?? undefined;
		engine = new EditorEngine(host, resolver, {
			onChange: (d) => (doc = JSON.parse(JSON.stringify(d))),
			onCommit: () => scheduleSave(),
			onSelect: (sid) => {
				selectedId = sid;
				if (sid && !desktop && tab !== 'edit') {
					tab = 'edit';
					sheetOpen = true;
				}
			},
			onHistory: (u, r) => ((canUndo = u), (canRedo = r)),
			onZoom: (z) => (zoom = z),
			onEditText: () => void tick().then(() => document.getElementById('text-content')?.focus())
		}, viewport);
		await engine.init(initial);
		engine.fit();
		if (viewport) {
			resizeObserver = new ResizeObserver(() => autoFit && engine?.fit());
			resizeObserver.observe(viewport);
		}
		canUndo = engine.canUndo;
		if (changed) {
			dirty = true;
			await save();
		} else status = 'saved';
	}

	onMount(() => {
		const mq = matchMedia('(min-width: 1024px)');
		desktop = mq.matches;
		const onMq = () => {
			desktop = mq.matches;
			void tick().then(() => engine?.fit());
		};
		mq.addEventListener('change', onMq);
		window.addEventListener('keydown', onKey);
		window.addEventListener('beforeunload', flush);

		void (async () => {
			const s = await studioApi.get(id);
			if (!s.ok) return void (phase = 'missing');
			session = s.data;
			const [bd, st, fo, fi, bc, sc, tpl, comp] = await Promise.all([
				get<Backdrop[]>('/api/backdrops'), get<Sticker[]>('/api/stickers'), get<Font[]>('/api/fonts'), get<FilterPreset[]>('/api/filters'),
				get<Category[]>('/api/categories?kind=backdrop'), get<Category[]>('/api/categories?kind=sticker'),
				s.data.templateSlug ? get<Template>(`/api/templates/${s.data.templateSlug}`) : Promise.resolve(null),
				studioApi.getComposition(id)
			]);
			backdrops = bd ?? []; stickers = st ?? []; fonts = fo ?? []; filters = fi ?? []; backdropCats = bc ?? []; stickerCats = sc ?? [];
			for (const f of fonts) new FontFace(f.family, `url(${f.fileUrl})`).load().then((ff) => document.fonts.add(ff)).catch(() => {});

			let initial: Doc, changed = false;
			if (comp.ok) {
				initial = comp.data.document as Doc;
				version = comp.data.version;
				changed = reconcilePhotos(initial, s.data);
			} else if (comp.status === 404) {
				initial = s.data.kind === 'group' ? buildGroupDoc(s.data.photos, s.data.perPerson) : await buildInitialDoc(s.data, tpl, resolver.stickerUrl);
				changed = true;
			} else return void (phase = 'missing');
			await startEngine(initial, changed);
		})();

		return () => {
			mq.removeEventListener('change', onMq);
			resizeObserver?.disconnect();
			window.removeEventListener('keydown', onKey);
			window.removeEventListener('beforeunload', flush);
		};
	});

	function flush() {
		if (dirty && engine && status !== 'conflict') void studioApi.saveComposition(id, { mode: engine.doc.meta?.kind ?? session?.mode ?? 'strip', document: engine.doc, baseVersion: version }, true);
	}
	onDestroy(() => {
		flush();
		clearTimeout(timer);
		engine?.destroy();
	});

	// ---- actions

	function onKey(e: KeyboardEvent) {
		const t = e.target as HTMLElement;
		if (t.closest('input, textarea, select, [contenteditable]') && e.key !== 'Escape') return;
		if (!engine) return;
		const mod = e.ctrlKey || e.metaKey;
		if (mod && e.key.toLowerCase() === 'z') { e.preventDefault(); void (e.shiftKey ? engine.redo() : engine.undo()); }
		else if (mod && e.key.toLowerCase() === 'y') { e.preventDefault(); void engine.redo(); }
		else if (mod && e.key.toLowerCase() === 'd' && selectedId) { e.preventDefault(); engine.duplicate(selectedId); }
		else if ((e.key === 'Delete' || e.key === 'Backspace') && selectedId) { e.preventDefault(); engine.remove(selectedId); }
		else if (e.key === 'Escape') engine.select(null);
		else if (e.key.startsWith('Arrow') && selectedId) {
			e.preventDefault();
			const step = e.shiftKey ? 10 : 1;
			engine.nudge(e.key === 'ArrowLeft' ? -step : e.key === 'ArrowRight' ? step : 0, e.key === 'ArrowUp' ? -step : e.key === 'ArrowDown' ? step : 0);
		}
	}

	const setZoom = (d: number) => { autoFit = false; engine?.setZoom((engine?.zoom ?? 1) + d); };
	const fit = () => { autoFit = true; engine?.fit(); };

	async function addSticker(s: Sticker) {
		if (!engine || !doc) return;
		engine.add(await makeSticker(s.id, s.imageUrl, engine.doc));
	}
	function addText(p: TextPreset) {
		if (engine) engine.add(makeText(p, engine.doc));
		void tick().then(() => document.getElementById('text-content')?.focus());
	}
	function addPhoto(p: Photo) {
		if (!engine) return;
		const w = Math.round(engine.doc.width * 0.5);
		const h = Math.round((w * p.height) / p.width);
		engine.add(defaultPhoto({ photoId: p.id, slot: p.slot, x: Math.round((engine.doc.width - w) / 2), y: Math.round((engine.doc.height - h) / 2), width: w, height: h, rotation: 0 }));
	}
	function applyFilter(slug: string | null, all: boolean) {
		if (!engine || !doc) return;
		const targets = all ? doc.elements.filter((e): e is PhotoEl => e.type === 'photo') : selectedPhoto ? [selectedPhoto] : [];
		targets.forEach((p, i) => engine!.update(p.id, { filter: { slug, intensity: p.filter.intensity || 100 } }, i === targets.length - 1));
	}
	async function reset() {
		if (!engine || !session) return;
		const tpl = session.templateSlug ? await get<Template>(`/api/templates/${session.templateSlug}`) : null;
		await engine.replace(session.kind === 'group' ? buildGroupDoc(session.photos, session.perPerson) : await buildInitialDoc(session, tpl, resolver.stickerUrl));
		engine.fit();
	}
	async function flushSave() {
		dirty = dirty || status === 'dirty';
		await save();
		while (saving) await new Promise((r) => setTimeout(r, 50));
	}
	async function applyLayout(next: Doc) {
		if (!engine) return;
		await engine.replace(next);
		autoFit = true;
		engine.fit();
	}
	function addShape(kind: ShapeKind) {
		if (engine) engine.add(makeShape(kind, engine.doc));
	}

	const tabs: [Tab, string][] = [['photos', 'Photos'], ['layout', 'Layout'], ['backdrop', 'Backdrop'], ['stickers', 'Stickers'], ['shapes', 'Shapes'], ['text', 'Text'], ['filters', 'Filters'], ['layers', 'Layers']];
	const mobileTabs: [Tab, string][] = [...tabs, ['edit', 'Edit']];
</script>

<svelte:head><title>Editor | Memora</title></svelte:head>

{#snippet panel(which: Tab)}
	{#if which === 'photos' && session}<PhotosPanel photos={session.photos} {onCanvas} onadd={addPhoto} />
	{:else if which === 'layout' && session}<LayoutPanel photos={session.photos} {doc} onapply={applyLayout} group={session.kind === 'group' ? groupGrid(session.photos.length, session.perPerson) : null} />
	{:else if which === 'shapes'}<ShapePanel onadd={addShape} />
	{:else if which === 'backdrop' && doc}<BackdropPanel {backdrops} categories={backdropCats} current={doc.background.backdropId} color={doc.background.color} onpick={(b) => engine?.setBackground({ backdropId: b })} oncolor={(c, commit) => engine?.setBackground({ color: c }, commit)} />
	{:else if which === 'stickers'}<StickerPanel {stickers} categories={stickerCats} onadd={addSticker} />
	{:else if which === 'text'}<TextPanel onadd={addText} />
	{:else if which === 'filters'}<FilterPanel {filters} photo={selectedPhoto} {photoCount} onapply={applyFilter} />
	{:else if which === 'layers' && doc}<LayersPanel elements={doc.elements} {selectedId} {label} onselect={(i) => engine?.select(i)} ontoggle={(i, k) => { const e = engine?.find(i); if (e) engine?.update(i, { [k]: !e[k] }); }} onmove={(i, how) => engine?.reorder(i, how)} />
	{:else if which === 'edit'}<PropertiesPanel {engine} el={selected} {fonts} {filters} {label} />{/if}
{/snippet}

{#if phase === 'loading'}
	<p role="status" class="p-8 text-plum-soft">Opening your photos</p>
{:else if phase === 'missing'}
	<div class="mx-auto max-w-md p-10 text-center">
		<h1 class="text-3xl font-black">This session is not available</h1>
		<p class="mt-3 text-plum-soft">It may have expired, been deleted, or been started in a different browser.</p>
		<a href="/studio" class="btn btn-plum mt-6">Start a new session</a>
	</div>
{:else}
	<div class="flex h-dvh flex-col bg-cream">
		<EditorTopBar backHref={session?.roomCode ? `/room/${session.roomCode}` : `/studio/${id}`} {canUndo} {canRedo} {zoom} {status} compact={!desktop}
			onundo={() => engine?.undo()} onredo={() => engine?.redo()} onzoom={setZoom} onfit={fit} onsave={saveNow} onreset={reset} onexport={() => (exporting = true)} />
		{#if saveError}<p role="alert" class="bg-blush px-4 py-2 text-sm font-semibold text-danger">{saveError} {#if status === 'conflict'}<button class="underline" onclick={() => location.reload()}>Reload</button>{/if}</p>{/if}

		<div class="grid min-h-0 flex-1 {desktop ? 'grid-cols-[300px_1fr_300px]' : ''}">
			{#if desktop}
				<aside class="flex min-h-0 flex-col border-r border-line bg-white">
					<div class="flex flex-wrap gap-1 border-b border-line p-2" role="tablist" aria-label="Tools">
						{#each tabs as [t, name]}<button role="tab" aria-selected={tab === t} class="rounded-md px-2.5 py-1.5 text-sm font-bold hover:bg-blush aria-selected:bg-pink/60" onclick={() => (tab = t)}>{name}</button>{/each}
					</div>
					<div class="min-h-0 flex-1 overflow-y-auto p-3" role="tabpanel">{@render panel(tab === 'edit' ? 'photos' : tab)}</div>
				</aside>
			{/if}

			<main class="relative min-h-0 min-w-0 overflow-auto bg-blush/40" aria-label="Canvas">
				<div class="flex min-h-full min-w-full items-center justify-center p-3">
					<div bind:this={host} class="shrink-0 bg-white shadow-lift" data-testid="canvas"></div>
				</div>
			</main>

			{#if desktop}
				<aside class="min-h-0 overflow-y-auto border-l border-line bg-white p-3" aria-label="Properties">{@render panel('edit')}</aside>
			{/if}
		</div>

		{#if !desktop}
			{#if sheetOpen}
				<div class="max-h-[36vh] overflow-y-auto border-t border-line bg-white p-3" role="tabpanel">{@render panel(tab)}</div>
			{/if}
			<div class="flex overflow-x-auto border-t border-line bg-white" role="tablist" aria-label="Tools">
				{#each mobileTabs as [t, name]}
					<button role="tab" aria-selected={tab === t && sheetOpen} class="min-w-[4.5rem] flex-1 px-2 py-3 text-sm font-bold aria-selected:bg-pink/60" onclick={() => { if (tab === t) sheetOpen = !sheetOpen; else { tab = t; sheetOpen = true; } void tick().then(() => engine?.fit()); }}>{name}</button>
				{/each}
			</div>
		{/if}
	</div>
{#if exporting && engine && doc}<ExportDialog {engine} {doc} sessionId={id} roomCode={session?.roomCode ?? null} resolver={exportResolver} flush={flushSave} onclose={() => (exporting = false)} />{/if}
{/if}
