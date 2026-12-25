<script lang="ts">
	import Slider from './Slider.svelte';
	import type { EditorEngine } from '$lib/editor/engine';
	import type { El, FilterPreset, PhotoEl, ShapeEl, StickerEl, TextEl } from '$lib/editor/types';
	import type { Font } from '$lib/types';

	type Props = { engine: EditorEngine | null; el: El | null; fonts: Font[]; filters: FilterPreset[]; label: (e: El) => string };
	let { engine, el, fonts, filters, label }: Props = $props();

	const builtIn = ['Nunito Variable', 'Plus Jakarta Sans Variable', 'Caveat'];
	const fontNames: Record<string, string> = { 'Nunito Variable': 'Nunito', 'Plus Jakarta Sans Variable': 'Plus Jakarta Sans', Caveat: 'Caveat (handwritten)' };

	const set = (patch: Record<string, unknown>, commit = true) => el && engine?.update(el.id, patch as never, commit);
	const live = (patch: Record<string, unknown>) => set(patch, false);
	const done = () => engine?.commit();
	const num = (e: Event, fallback = 0) => {
		const v = Number((e.currentTarget as HTMLInputElement).value);
		return Number.isFinite(v) ? v : fallback;
	};
	const photo = $derived(el?.type === 'photo' ? (el as PhotoEl) : null);
	const sticker = $derived(el?.type === 'sticker' ? (el as StickerEl) : null);
	const text = $derived(el?.type === 'text' ? (el as TextEl) : null);
	const shape = $derived(el?.type === 'shape' ? (el as ShapeEl) : null);
</script>

{#if !el}
	<p class="text-sm text-plum-soft">Select something on the canvas to edit it. Tap an empty area to deselect.</p>
{:else}
	<div class="space-y-5">
		<div>
			<h3 class="font-display text-lg font-extrabold">{label(el)}</h3>
			<div class="mt-2 flex flex-wrap gap-1.5">
				<button class="btn btn-ghost btn-sm" onclick={() => engine?.duplicate(el.id)}>Duplicate</button>
				<button class="btn btn-ghost btn-sm" onclick={() => engine?.remove(el.id)}>Delete</button>
				<button class="btn btn-ghost btn-sm" aria-pressed={el.locked} onclick={() => set({ locked: !el.locked })}>{el.locked ? 'Unlock' : 'Lock'}</button>
				<button class="btn btn-ghost btn-sm" aria-pressed={el.hidden} onclick={() => set({ hidden: !el.hidden })}>{el.hidden ? 'Show' : 'Hide'}</button>
			</div>
			<div class="mt-1.5 flex flex-wrap gap-1.5">
				<button class="btn btn-ghost btn-sm" onclick={() => engine?.reorder(el.id, 'front')}>To front</button>
				<button class="btn btn-ghost btn-sm" onclick={() => engine?.reorder(el.id, 'forward')}>Forward</button>
				<button class="btn btn-ghost btn-sm" onclick={() => engine?.reorder(el.id, 'backward')}>Backward</button>
				<button class="btn btn-ghost btn-sm" onclick={() => engine?.reorder(el.id, 'back')}>To back</button>
			</div>
			{#if el.locked}<p class="mt-2 text-sm text-plum-soft">This item is locked. Unlock it to move or resize it.</p>{/if}
		</div>

		<fieldset class="space-y-3" disabled={el.locked}>
			<legend class="mb-1 font-extrabold">Position and size</legend>
			<div class="grid grid-cols-2 gap-2">
				<div><label class="label" for="p-x">X</label><input id="p-x" type="number" class="field !p-2" value={el.x} onchange={(e) => set({ x: num(e) })} /></div>
				<div><label class="label" for="p-y">Y</label><input id="p-y" type="number" class="field !p-2" value={el.y} onchange={(e) => set({ y: num(e) })} /></div>
				<div><label class="label" for="p-w">Width</label><input id="p-w" type="number" min="20" class="field !p-2" value={el.width} onchange={(e) => set({ width: Math.max(20, num(e, el.width)) })} /></div>
				{#if text}
					<div><label class="label" for="p-fs">Font size</label><input id="p-fs" type="number" min="8" max="400" class="field !p-2" value={text.fontSize} onchange={(e) => set({ fontSize: Math.min(400, Math.max(8, num(e, text.fontSize))) })} /></div>
				{:else}
					<div><label class="label" for="p-h">Height</label><input id="p-h" type="number" min="20" class="field !p-2" value={el.height} onchange={(e) => set({ height: Math.max(20, num(e, el.height)) })} /></div>
				{/if}
			</div>
			<Slider label="Rotation" value={el.rotation} min={-180} max={180} oninput={(v) => live({ rotation: v })} oncommit={done} />
		</fieldset>

		{#if photo}
			<fieldset class="space-y-3" disabled={el.locked}>
				<legend class="mb-1 font-extrabold">Crop</legend>
				<Slider label="Zoom" value={photo.zoom} min={1} max={3} step={0.01} oninput={(v) => live({ zoom: v })} oncommit={done} />
				<Slider label="Move left or right" value={photo.offsetX} min={-1} max={1} step={0.01} oninput={(v) => live({ offsetX: v })} oncommit={done} />
				<Slider label="Move up or down" value={photo.offsetY} min={-1} max={1} step={0.01} oninput={(v) => live({ offsetY: v })} oncommit={done} />
				<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" checked={photo.flipX} onchange={(e) => set({ flipX: e.currentTarget.checked })} /> Flip horizontally</label>
			</fieldset>
			<fieldset class="space-y-3" disabled={el.locked}>
				<legend class="mb-1 font-extrabold">Frame</legend>
				<Slider label="Border" value={photo.borderWidth} min={0} max={40} oninput={(v) => live({ borderWidth: v })} oncommit={done} />
				<div><label class="label" for="p-bc">Border color</label><input id="p-bc" type="color" class="h-10 w-full rounded-md border border-line" value={photo.borderColor} oninput={(e) => live({ borderColor: e.currentTarget.value })} onchange={done} /></div>
				<Slider label="Rounded corners" value={photo.radius} min={0} max={120} oninput={(v) => live({ radius: v })} oncommit={done} />
				<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" checked={photo.shadow} onchange={(e) => set({ shadow: e.currentTarget.checked })} /> Shadow</label>
			</fieldset>
			<fieldset class="space-y-3" disabled={el.locked}>
				<legend class="mb-1 font-extrabold">Look</legend>
				<div>
					<label class="label" for="p-f">Filter</label>
					<select id="p-f" class="field" value={photo.filter.slug ?? ''} onchange={(e) => set({ filter: { slug: e.currentTarget.value || null, intensity: photo.filter.intensity } })}>
						<option value="">None</option>{#each filters as f}<option value={f.slug}>{f.title}</option>{/each}
					</select>
				</div>
				{#if photo.filter.slug}<Slider label="Filter strength" value={photo.filter.intensity} min={0} max={100} oninput={(v) => live({ filter: { slug: photo.filter.slug, intensity: v } })} oncommit={done} />{/if}
				<Slider label="Brightness" value={photo.brightness} min={-1} max={1} step={0.01} oninput={(v) => live({ brightness: v })} oncommit={done} />
				<Slider label="Contrast" value={photo.contrast} min={-1} max={1} step={0.01} oninput={(v) => live({ contrast: v })} oncommit={done} />
				<Slider label="Saturation" value={photo.saturation} min={-1} max={1} step={0.01} oninput={(v) => live({ saturation: v })} oncommit={done} />
				<button class="btn btn-ghost btn-sm" onclick={() => set({ brightness: 0, contrast: 0, saturation: 0, filter: { slug: null, intensity: 100 } })}>Reset look</button>
			</fieldset>
		{/if}

		{#if sticker}
			<fieldset class="space-y-3" disabled={el.locked}>
				<legend class="mb-1 font-extrabold">Sticker</legend>
				<Slider label="Opacity" value={sticker.opacity} min={0.1} max={1} step={0.01} oninput={(v) => live({ opacity: v })} oncommit={done} />
				<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" checked={sticker.flipX} onchange={(e) => set({ flipX: e.currentTarget.checked })} /> Flip horizontally</label>
			</fieldset>
		{/if}

		{#if shape}
			<fieldset class="space-y-3" disabled={el.locked}>
				<legend class="mb-1 font-extrabold">Shape</legend>
				<div><label class="label" for="sh-fill">Color</label><input id="sh-fill" type="color" class="h-10 w-full rounded-md border border-line" value={shape.fill} oninput={(e) => live({ fill: e.currentTarget.value })} onchange={done} /></div>
				<Slider label="Opacity" value={shape.opacity} min={0.1} max={1} step={0.01} oninput={(v) => live({ opacity: v })} oncommit={done} />
				<div><label class="label" for="sh-stroke">Outline color</label><input id="sh-stroke" type="color" class="h-10 w-full rounded-md border border-line" value={shape.stroke} oninput={(e) => live({ stroke: e.currentTarget.value })} onchange={done} /></div>
				<Slider label="Outline width" value={shape.strokeWidth} min={0} max={20} oninput={(v) => live({ strokeWidth: v })} oncommit={done} />
				{#if shape.shape === 'rect'}<Slider label="Rounded corners" value={shape.radius} min={0} max={200} oninput={(v) => live({ radius: v })} oncommit={done} />{/if}
				<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" checked={shape.shadow} onchange={(e) => set({ shadow: e.currentTarget.checked })} /> Shadow</label>
			</fieldset>
		{/if}

		{#if text}
			<fieldset class="space-y-3" disabled={el.locked}>
				<legend class="mb-1 font-extrabold">Text</legend>
				<div><label class="label" for="text-content">Words</label><textarea id="text-content" rows="3" maxlength="500" class="field" value={text.text} oninput={(e) => live({ text: e.currentTarget.value })} onchange={done}></textarea></div>
				<div>
					<label class="label" for="p-font">Font</label>
					<select id="p-font" class="field" value={text.fontFamily} onchange={(e) => set({ fontFamily: e.currentTarget.value })}>
						{#each builtIn as f}<option value={f}>{fontNames[f]}</option>{/each}
						{#each fonts as f}<option value={f.family}>{f.family}</option>{/each}
					</select>
				</div>
				<div class="grid grid-cols-[1fr_auto] items-end gap-3">
					<div><label class="label" for="p-color">Color</label><input id="p-color" type="color" class="h-10 w-full rounded-md border border-line" value={text.fill} oninput={(e) => live({ fill: e.currentTarget.value })} onchange={done} /></div>
					<div class="flex gap-1.5" role="group" aria-label="Style">
						<button class="btn btn-ghost btn-sm !font-black" aria-pressed={text.bold} aria-label="Bold" onclick={() => set({ bold: !text.bold })}>B</button>
						<button class="btn btn-ghost btn-sm !italic" aria-pressed={text.italic} aria-label="Italic" onclick={() => set({ italic: !text.italic })}>I</button>
					</div>
				</div>
				<div class="flex gap-1.5" role="group" aria-label="Alignment">
					{#each ['left', 'center', 'right'] as a}<button class="btn btn-ghost btn-sm flex-1 capitalize" aria-pressed={text.align === a} onclick={() => set({ align: a })}>{a}</button>{/each}
				</div>
				<Slider label="Letter spacing" value={text.letterSpacing} min={-5} max={30} step={0.5} oninput={(v) => live({ letterSpacing: v })} oncommit={done} />
				<div class="flex items-center gap-3">
					<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" checked={text.background !== null} onchange={(e) => set({ background: e.currentTarget.checked ? '#FFE4EC' : null })} /> Background</label>
					{#if text.background !== null}<input type="color" aria-label="Background color" class="h-9 w-16 rounded-md border border-line" value={text.background} oninput={(e) => live({ background: e.currentTarget.value })} onchange={done} />{/if}
				</div>
			</fieldset>
		{/if}
	</div>
{/if}
