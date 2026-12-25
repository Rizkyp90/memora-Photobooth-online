<script lang="ts">
	import { buildPolaroid, buildStrip, defaultPolaroidParams, defaultStripParams, freeCount, polaroidSlots, stripDesigns, stripSlots, type PolaroidLayout, type PolaroidParams, type StripDesign, type StripLayout, type StripParams } from '$lib/editor/outputs';
	import type { Doc } from '$lib/editor/types';
	import type { Photo } from '$lib/types';

	type Props = { photos: Photo[]; doc: Doc | null; onapply: (doc: Doc) => void; group?: { cols: number; rows: number } | null };
	let { photos, doc, onapply, group = null }: Props = $props();

	let kind = $state<'strip' | 'polaroid'>('strip');
	let strip = $state<StripParams>(defaultStripParams());
	let polaroid = $state<PolaroidParams>(defaultPolaroidParams());
	let loaded = false;

	// Show the settings of the layout that made the current design.
	$effect(() => {
		if (loaded || !doc?.meta) return;
		loaded = true;
		kind = doc.meta.kind;
		if (doc.meta.kind === 'strip') strip = { ...strip, ...(doc.meta.params as StripParams) };
		else polaroid = { ...polaroid, ...(doc.meta.params as PolaroidParams) };
	});

	const stripLayouts: [StripLayout, string][] = [['strip2', '2 photos'], ['strip3', '3 photos'], ['strip4', '4 photos'], ['grid2x2', '2 by 2']];
	const polaroidLayouts: [PolaroidLayout, string][] = [['single', 'Single'], ['double', 'Two photos'], ['quad', 'Four photos'], ['free', 'Scrapbook']];
	const enoughStrip = (l: StripLayout) => photos.length >= stripSlots(l);
	// only the four fixed layouts appear in the picker

	const enoughPolaroid = (l: PolaroidLayout) => photos.length >= (l === 'free' ? 1 : polaroidSlots(l));

	function pickDesign(d: StripDesign) {
		const spec = stripDesigns[d];
		strip = { ...strip, design: d, border: spec.border, spacing: spec.spacing, bg: spec.bg, footer: strip.footer || (d === 'pink' || d === 'pastel' ? 'Good vibes' : '') };
	}
	const ordered = $derived([...photos].sort((a, b) => a.slot - b.slot));
	const apply = () => onapply(group ? buildStrip({ ...strip, layout: 'group', cols: group.cols, rows: group.rows }, ordered) : kind === 'strip' ? buildStrip(strip, photos) : buildPolaroid(polaroid, photos));
	const chip = 'rounded-md border-2 border-line bg-white px-3 py-2 text-sm font-bold disabled:opacity-40 aria-pressed:border-plum aria-pressed:bg-pink/60';
</script>

<div class="space-y-4">
	{#if group}
		<p class="text-sm text-plum-soft">Everyone's photos are placed in one grid of {group.cols} by {group.rows}. Pick a design for it.</p>
	{:else}
	<div class="grid grid-cols-2 gap-2" role="group" aria-label="Output type">
		<button type="button" class={chip} aria-pressed={kind === 'strip'} onclick={() => (kind = 'strip')}>Photo strip</button>
		<button type="button" class={chip} aria-pressed={kind === 'polaroid'} onclick={() => (kind = 'polaroid')}>Polaroid</button>
	</div>
	{/if}

	{#if kind === 'strip' || group}
		{#if !group}<fieldset class="space-y-2"><legend class="label">Layout</legend>
			<div class="grid grid-cols-2 gap-2">
				{#each stripLayouts as [l, name]}<button type="button" class={chip} disabled={!enoughStrip(l)} aria-pressed={strip.layout === l} onclick={() => (strip.layout = l)}>{name}</button>{/each}
			</div>
			{#if stripLayouts.some(([l]) => !enoughStrip(l))}<p class="text-xs text-plum-soft">Layouts that need more photos than you have are turned off.</p>{/if}
		</fieldset>{/if}
		<fieldset class="space-y-2"><legend class="label">Design</legend>
			<div class="grid grid-cols-1 gap-2">
				{#each Object.entries(stripDesigns) as [id, d]}
					<button type="button" class="{chip} flex items-center gap-3 text-left" aria-pressed={strip.design === id} onclick={() => pickDesign(id as StripDesign)}>
						<span class="h-6 w-6 shrink-0 rounded-sm border border-line" style="background:{d.bg}"></span>{d.name}
					</button>
				{/each}
			</div>
		</fieldset>
		<div class="grid grid-cols-2 gap-2">
			<div><label class="label" for="s-ratio">Photo shape</label><select id="s-ratio" class="field !p-2" bind:value={strip.ratio}><option value="4:3">Landscape 4:3</option><option value="3:2">Wide 3:2</option><option value="1:1">Square</option><option value="3:4">Portrait 3:4</option></select></div>
			<div><label class="label" for="s-bg">Background</label><input id="s-bg" type="color" class="h-10 w-full rounded-md border border-line" bind:value={strip.bg} /></div>
			<div><label class="label" for="s-border">Border {strip.border}</label><input id="s-border" type="range" min="10" max="90" class="w-full accent-rose" bind:value={strip.border} /></div>
			<div><label class="label" for="s-space">Spacing {strip.spacing}</label><input id="s-space" type="range" min="0" max="60" class="w-full accent-rose" bind:value={strip.spacing} /></div>
		</div>
		<div><label class="label" for="s-head">Header text</label><input id="s-head" class="field" maxlength="40" bind:value={strip.header} placeholder="Optional" /></div>
		<div><label class="label" for="s-foot">Footer caption</label><input id="s-foot" class="field" maxlength="60" bind:value={strip.footer} placeholder="Optional" /></div>
		<div class="space-y-1.5 text-sm font-bold">
			<label class="flex items-center gap-2"><input type="checkbox" bind:checked={strip.showDate} /> Show the date</label>
			<label class="flex items-center gap-2"><input type="checkbox" bind:checked={strip.decor} /> Decorations</label>
			<label class="flex items-center gap-2"><input type="checkbox" bind:checked={strip.watermark} /> Memora mark</label>
		</div>
	{:else}
		<fieldset class="space-y-2"><legend class="label">Layout</legend>
			<div class="grid grid-cols-2 gap-2">
				{#each polaroidLayouts as [l, name]}<button type="button" class={chip} disabled={!enoughPolaroid(l)} aria-pressed={polaroid.layout === l} onclick={() => (polaroid.layout = l)}>{name}</button>{/each}
			</div>
			{#if polaroid.layout === 'free'}<p class="text-xs text-plum-soft">Uses {freeCount(photos.length)} of your photos, loosely arranged.</p>{/if}
		</fieldset>
		<div class="grid grid-cols-2 gap-2">
			<div><label class="label" for="p-frame">Frame color</label><input id="p-frame" type="color" class="h-10 w-full rounded-md border border-line" bind:value={polaroid.frameColor} /></div>
			<div><label class="label" for="p-bg">Background</label><input id="p-bg" type="color" class="h-10 w-full rounded-md border border-line" bind:value={polaroid.bg} /></div>
		</div>
		<div><label class="label" for="p-cap">{polaroid.layout === 'free' ? 'Headline' : 'Caption'}</label><input id="p-cap" class="field" maxlength="40" bind:value={polaroid.caption} placeholder="Optional" /></div>
		<div class="space-y-1.5 text-sm font-bold">
			<label class="flex items-center gap-2"><input type="checkbox" bind:checked={polaroid.showDate} /> Date stamp</label>
			<label class="flex items-center gap-2"><input type="checkbox" bind:checked={polaroid.tape} /> Washi tape</label>
			<label class="flex items-center gap-2"><input type="checkbox" bind:checked={polaroid.decor} /> Small stickers</label>
		</div>
	{/if}

	<button type="button" class="btn btn-plum w-full" onclick={apply}>Apply layout</button>
	<p class="text-xs text-plum-soft">This rebuilds the design from your photos. You can undo it, and everything stays editable afterwards.</p>
</div>
