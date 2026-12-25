import Konva from 'konva';
import { effectiveAdjust, hashString, isNeutral, makeFilter } from './filters';
import { newId, type Doc, type El, type PhotoEl, type Resolver, type ShapeEl, type StickerEl, type TextEl } from './types';

export type Listeners = {
	onChange?: (doc: Doc) => void; // any visible change, including slider drags
	onCommit?: (doc: Doc) => void; // a finished change. This is what gets saved.
	onSelect?: (id: string | null) => void;
	onHistory?: (canUndo: boolean, canRedo: boolean) => void;
	onZoom?: (zoom: number) => void;
	onEditText?: (id: string) => void;
};

const MAX_HISTORY = 100;
const LAYOUT_KEYS = new Set(['x', 'y', 'rotation', 'locked', 'hidden']);
const images = new Map<string, Promise<HTMLImageElement>>();

export function loadImage(url: string): Promise<HTMLImageElement> {
	let p = images.get(url);
	if (!p) {
		p = new Promise((resolve, reject) => {
			const img = new Image();
			img.crossOrigin = 'anonymous';
			img.onload = () => resolve(img);
			img.onerror = () => {
				images.delete(url);
				reject(new Error('Image failed to load'));
			};
			img.src = url;
		});
		images.set(url, p);
	}
	return p;
}

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));
const cssFamily = (f: string) => `"${f.replace(/["\\]/g, '')}", sans-serif`;

function roundedPath(ctx: Konva.Context, w: number, h: number, r: number) {
	ctx.beginPath();
	ctx.moveTo(r, 0);
	ctx.lineTo(w - r, 0);
	ctx.quadraticCurveTo(w, 0, w, r);
	ctx.lineTo(w, h - r);
	ctx.quadraticCurveTo(w, h, w - r, h);
	ctx.lineTo(r, h);
	ctx.quadraticCurveTo(0, h, 0, h - r);
	ctx.lineTo(0, r);
	ctx.quadraticCurveTo(0, 0, r, 0);
	ctx.closePath();
}

/** Where the visible part of a photo sits inside the source image. */
export function cropRect(sw: number, sh: number, boxW: number, boxH: number, zoom: number, ox: number, oy: number) {
	const aspect = boxW / boxH;
	let cw = sw / sh > aspect ? sh * aspect : sw;
	let ch = sw / sh > aspect ? sh : sw / aspect;
	cw /= Math.max(1, zoom);
	ch /= Math.max(1, zoom);
	const cx = sw / 2 + clamp(ox, -1, 1) * ((sw - cw) / 2);
	const cy = sh / 2 + clamp(oy, -1, 1) * ((sh - ch) / 2);
	return { x: clamp(cx - cw / 2, 0, sw - cw), y: clamp(cy - ch / 2, 0, sh - ch), width: cw, height: ch };
}

export class EditorEngine {
	doc!: Doc;
	selectedId: string | null = null;
	zoom = 1;

	private stage!: Konva.Stage;
	private bg!: Konva.Layer;
	private main!: Konva.Layer;
	private ui!: Konva.Layer;
	private tr!: Konva.Transformer;
	private nodes = new Map<string, Konva.Group>();
	private history: string[] = [];
	private hi = -1;
	private token = 0;
	private fontsReady = new Set<string>();

	private pending = new Set<Promise<unknown>>();
	private cachePixelRatio = 2;

	constructor(private container: HTMLElement, private resolver: Resolver, private on: Listeners = {}, private viewport?: HTMLElement, opts: { cachePixelRatio?: number } = {}) {
		this.cachePixelRatio = opts.cachePixelRatio ?? 2;
	}

	private track<T>(p: Promise<T>): Promise<T> {
		this.pending.add(p);
		void p.finally(() => this.pending.delete(p));
		return p;
	}

	/** Resolves when every image started so far has loaded and been drawn. */
	async whenIdle() {
		while (this.pending.size) await Promise.allSettled([...this.pending]);
	}

	// ---- setup

	async init(doc: Doc) {
		const touch = typeof matchMedia === 'function' && matchMedia('(pointer: coarse)').matches;
		this.stage = new Konva.Stage({ container: this.container as HTMLDivElement, width: doc.width, height: doc.height });
		this.bg = new Konva.Layer({ listening: false });
		this.main = new Konva.Layer();
		this.ui = new Konva.Layer();
		this.tr = new Konva.Transformer({
			rotationSnaps: [0, 90, 180, 270], rotationSnapTolerance: 5, flipEnabled: false, padding: 2,
			borderStroke: '#D9638B', anchorStroke: '#D9638B', anchorFill: '#ffffff', anchorSize: touch ? 18 : 10, anchorCornerRadius: 3,
			rotateAnchorOffset: touch ? 36 : 24, boundBoxFunc: (o, n) => (n.width < 20 || n.height < 20 ? o : n)
		});
		this.ui.add(this.tr);
		this.stage.add(this.bg, this.main, this.ui);
		this.stage.on('mousedown touchstart', (e) => {
			if ((e.target.getParent() as Konva.Node | null) === this.tr) return; // a handle of the selection box
			this.select(this.elementIdOf(e.target));
		});
		await this.load(doc);
		this.history = [JSON.stringify(this.doc)];
		this.hi = 0;
		this.on.onHistory?.(false, false);
	}

	/** Replaces the whole document (first load, undo, reset). */
	private async load(doc: Doc) {
		this.doc = doc;
		const token = ++this.token;
		await this.ensureFonts();
		if (token !== this.token) return;
		this.stage.size({ width: doc.width * this.zoom, height: doc.height * this.zoom });
		this.renderBackground();
		this.renderAll();
		this.on.onChange?.(this.doc);
	}

	private async ensureFonts() {
		const families = new Set(this.doc.elements.filter((e): e is TextEl => e.type === 'text').map((e) => e.fontFamily));
		await Promise.all([...families].map((f) => this.loadFont(f)));
	}

	private async loadFont(family: string) {
		if (this.fontsReady.has(family) || typeof document === 'undefined') return;
		try {
			await document.fonts.load(`16px ${cssFamily(family)}`);
		} catch {
			/* the browser falls back to a default font */
		}
		this.fontsReady.add(family);
	}

	destroy() {
		this.token++;
		this.stage?.destroy();
	}

	// ---- rendering

	private renderBackground() {
		const { width: W, height: H, background } = this.doc;
		this.bg.destroyChildren();
		this.bg.add(new Konva.Rect({ width: W, height: H, fill: background.color }));
		const url = background.backdropId ? this.resolver.backdropUrl(background.backdropId) : null;
		if (url) {
			const token = this.token;
			void this.track(
				loadImage(url)
					.then((img) => {
						if (token !== this.token) return;
						const c = cropRect(img.naturalWidth, img.naturalHeight, W, H, 1, 0, 0);
						this.bg.add(new Konva.Image({ image: img, width: W, height: H, crop: c }));
						this.bg.batchDraw();
					})
					.catch(() => {})
			);
		}
		this.bg.batchDraw();
	}

	private renderAll() {
		this.main.destroyChildren();
		this.nodes.clear();
		for (const el of this.doc.elements) this.main.add(this.createNode(el));
		this.syncTransformer();
		this.main.batchDraw();
	}

	private createNode(el: El): Konva.Group {
		const g = new Konva.Group({ id: el.id, name: 'el', x: el.x, y: el.y, rotation: el.rotation, draggable: !el.locked, visible: !el.hidden });
		this.fill(g, el);
		g.on('dragstart', () => this.select(el.id));
		g.on('dragend', () => {
			const cur = this.find(el.id);
			if (!cur) return;
			cur.x = Math.round(g.x());
			cur.y = Math.round(g.y());
			this.on.onChange?.(this.doc);
			this.commit();
		});
		g.on('transformend', () => this.onTransformEnd(el.id));
		g.on('dblclick dbltap', () => {
			if (this.find(el.id)?.type === 'text') this.on.onEditText?.(el.id);
		});
		this.nodes.set(el.id, g);
		return g;
	}

	private fill(g: Konva.Group, el: El) {
		g.destroyChildren();
		g.add(new Konva.Rect({ width: el.width, height: el.height, fill: 'rgba(0,0,0,0)', name: 'hit' }));
		if (el.type === 'photo') this.fillPhoto(g, el);
		else if (el.type === 'sticker') this.fillSticker(g, el);
		else if (el.type === 'shape') this.fillShape(g, el);
		else this.fillText(g, el);
	}

	private fillPhoto(g: Konva.Group, el: PhotoEl) {
		const W = el.width, H = el.height;
		const r = clamp(el.radius, 0, Math.min(W, H) / 2);
		if (el.shadow) g.add(new Konva.Rect({ width: W, height: H, fill: '#ffffff', cornerRadius: r, shadowColor: '#392936', shadowBlur: 18, shadowOpacity: 0.35, shadowOffset: { x: 0, y: 6 }, listening: false }));

		const clip = new Konva.Group({ clipFunc: (ctx) => roundedPath(ctx, W, H, r), listening: false });
		clip.add(new Konva.Rect({ width: W, height: H, fill: '#FFE4EC' }));
		const flip = new Konva.Group({ x: el.flipX ? W : 0, scaleX: el.flipX ? -1 : 1 });
		const img = new Konva.Image({ image: undefined, width: W, height: H });
		flip.add(img);
		clip.add(flip);
		g.add(clip);

		const bw = clamp(el.borderWidth, 0, Math.min(W, H) / 2);
		if (bw > 0) g.add(new Konva.Rect({ x: bw / 2, y: bw / 2, width: W - bw, height: H - bw, stroke: el.borderColor, strokeWidth: bw, cornerRadius: Math.max(0, r - bw / 2), listening: false }));

		const url = this.resolver.photoUrl(el.photoId);
		if (!url) return;
		const token = this.token;
		void this.track(loadImage(url)
			.then((image) => {
				if (token !== this.token || !img.getStage()) return;
				img.image(image);
				img.crop(cropRect(image.naturalWidth, image.naturalHeight, W, H, el.zoom, el.offsetX, el.offsetY));
				const adj = effectiveAdjust(el, el.filter.slug ? this.resolver.filter(el.filter.slug) : null);
				img.clearCache();
				if (!isNeutral(adj) || adj.blur > 0.1) {
					const fs: unknown[] = [];
					if (adj.blur > 0.1) {
						fs.push(Konva.Filters.Blur);
						img.blurRadius(adj.blur);
					}
					if (!isNeutral(adj)) fs.push(makeFilter(adj, hashString(el.id)));
					img.cache({ pixelRatio: this.cachePixelRatio });
					img.filters(fs as never);
				} else img.filters([]);
				this.main.batchDraw();
			})
			.catch(() => {}));
	}

	private fillSticker(g: Konva.Group, el: StickerEl) {
		const W = el.width, H = el.height;
		const flip = new Konva.Group({ x: el.flipX ? W : 0, scaleX: el.flipX ? -1 : 1, opacity: el.opacity, listening: false });
		g.add(flip);
		const url = this.resolver.stickerUrl(el.stickerId);
		if (!url) {
			flip.add(new Konva.Rect({ width: W, height: H, stroke: '#827783', dash: [6, 4], strokeWidth: 2 }));
			return;
		}
		const token = this.token;
		void this.track(loadImage(url)
			.then((image) => {
				if (token !== this.token || !flip.getStage()) return;
				flip.add(new Konva.Image({ image, width: W, height: H }));
				this.main.batchDraw();
			})
			.catch(() => {}));
	}

	private fillShape(g: Konva.Group, el: ShapeEl) {
		const W = el.width, H = el.height;
		const common = { fill: el.fill, stroke: el.strokeWidth > 0 ? el.stroke : undefined, strokeWidth: el.strokeWidth, opacity: el.opacity, listening: false,
			...(el.shadow ? { shadowColor: '#392936', shadowBlur: 12, shadowOpacity: 0.3, shadowOffset: { x: 0, y: 4 } } : {}) };
		if (el.shape === 'ellipse') g.add(new Konva.Ellipse({ x: W / 2, y: H / 2, radiusX: W / 2, radiusY: H / 2, ...common }));
		else if (el.shape === 'star') g.add(new Konva.Star({ x: W / 2, y: H / 2, numPoints: 5, innerRadius: Math.min(W, H) * 0.22, outerRadius: Math.min(W, H) / 2, scaleX: W / Math.min(W, H), scaleY: H / Math.min(W, H), ...common }));
		else if (el.shape === 'heart') g.add(new Konva.Path({ data: 'M50 88C20 62 2 44 2 26 2 12 13 2 27 2c10 0 19 6 23 15 4-9 13-15 23-15 14 0 25 10 25 24 0 18-18 36-48 62z', scaleX: W / 100, scaleY: H / 90, ...common, strokeScaleEnabled: false }));
		else if (el.shape === 'tape') {
			const c = document.createElement('canvas');
			c.width = c.height = 24;
			const x = c.getContext('2d')!;
			x.fillStyle = el.fill;
			x.fillRect(0, 0, 24, 24);
			x.strokeStyle = 'rgba(255,255,255,0.55)';
			x.lineWidth = 6;
			for (const o of [-24, 0, 24]) { x.beginPath(); x.moveTo(o, 24); x.lineTo(o + 24, 0); x.stroke(); }
			g.add(new Konva.Rect({ width: W, height: H, fillPatternImage: c as unknown as HTMLImageElement, opacity: el.opacity, listening: false, stroke: el.strokeWidth > 0 ? el.stroke : undefined, strokeWidth: el.strokeWidth }));
		} else g.add(new Konva.Rect({ width: W, height: H, cornerRadius: clamp(el.radius, 0, Math.min(W, H) / 2), ...common }));
	}

	private fillText(g: Konva.Group, el: TextEl) {
		const pad = el.background ? 12 : 0;
		const style = [el.italic ? 'italic' : '', el.bold ? 'bold' : ''].filter(Boolean).join(' ') || 'normal';
		const t = new Konva.Text({
			width: el.width, text: el.text || ' ', fontFamily: cssFamily(el.fontFamily), fontSize: el.fontSize, fill: el.fill, align: el.align,
			fontStyle: style, letterSpacing: el.letterSpacing, lineHeight: 1.15, padding: pad, wrap: 'word', listening: false
		});
		if (el.background) g.add(new Konva.Rect({ width: el.width, height: t.height(), fill: el.background, cornerRadius: 10, listening: false }));
		g.add(t);
		el.height = Math.round(t.height());
		const hit = g.findOne('.hit') as Konva.Rect | undefined;
		hit?.height(el.height);
		if (!this.fontsReady.has(el.fontFamily)) {
			void this.loadFont(el.fontFamily).then(() => {
				if (this.find(el.id)?.type === 'text' && this.nodes.get(el.id) === g) {
					this.fill(g, this.find(el.id)!);
					this.tr.forceUpdate();
					this.main.batchDraw();
				}
			});
		}
	}

	// ---- selection

	private elementIdOf(target: Konva.Node): string | null {
		let n: Konva.Node | null = target;
		while (n && n !== (this.stage as Konva.Node)) {
			if (n.name() === 'el') return n.id();
			n = n.getParent();
		}
		return null;
	}

	select(id: string | null) {
		if (id && !this.nodes.has(id)) id = null;
		this.selectedId = id;
		this.syncTransformer();
		this.on.onSelect?.(id);
	}

	private syncTransformer() {
		const el = this.selectedId ? this.find(this.selectedId) : undefined;
		const node = el ? this.nodes.get(el.id) : undefined;
		if (!el || !node || el.locked || el.hidden) {
			this.tr.nodes([]);
		} else {
			const corners = ['top-left', 'top-right', 'bottom-left', 'bottom-right'];
			this.tr.keepRatio(el.type === 'text' || el.type === 'sticker');
			this.tr.enabledAnchors(el.type === 'photo' || el.type === 'shape' ? [...corners, 'top-center', 'bottom-center', 'middle-left', 'middle-right'] : corners);
			this.tr.nodes([node]);
		}
		this.ui.batchDraw();
	}

	find(id: string): El | undefined {
		return this.doc.elements.find((e) => e.id === id);
	}
	get selected(): El | undefined {
		return this.selectedId ? this.find(this.selectedId) : undefined;
	}

	// ---- editing

	private onTransformEnd(id: string) {
		const el = this.find(id);
		const node = this.nodes.get(id);
		if (!el || !node) return;
		const sx = Math.abs(node.scaleX());
		const sy = Math.abs(node.scaleY());
		node.scale({ x: 1, y: 1 });
		el.x = Math.round(node.x());
		el.y = Math.round(node.y());
		el.rotation = Math.round(node.rotation() * 10) / 10;
		if (el.type === 'text') {
			el.fontSize = clamp(Math.round(el.fontSize * sx), 8, 400);
			el.width = Math.max(40, Math.round(el.width * sx));
		} else {
			el.width = Math.max(20, Math.round(el.width * sx));
			el.height = Math.max(20, Math.round(el.height * sy));
		}
		this.fill(node, el);
		this.tr.forceUpdate();
		this.main.batchDraw();
		this.on.onChange?.(this.doc);
		this.commit();
	}

	update(id: string, patch: Partial<PhotoEl> | Partial<StickerEl> | Partial<TextEl> | Partial<ShapeEl>, commit = true) {
		const el = this.find(id);
		const node = this.nodes.get(id);
		if (!el || !node) return;
		Object.assign(el, patch);
		node.setAttrs({ x: el.x, y: el.y, rotation: el.rotation, draggable: !el.locked, visible: !el.hidden });
		if (Object.keys(patch).some((k) => !LAYOUT_KEYS.has(k))) this.fill(node, el);
		this.syncTransformer();
		this.tr.forceUpdate();
		this.main.batchDraw();
		this.on.onChange?.(this.doc);
		if (commit) this.commit();
	}

	add(el: El, select = true) {
		this.doc.elements.push(el);
		this.main.add(this.createNode(el));
		this.main.batchDraw();
		if (select) this.select(el.id);
		this.on.onChange?.(this.doc);
		this.commit();
	}

	remove(id: string) {
		const node = this.nodes.get(id);
		if (!node) return;
		node.destroy();
		this.nodes.delete(id);
		this.doc.elements = this.doc.elements.filter((e) => e.id !== id);
		if (this.selectedId === id) this.select(null);
		this.main.batchDraw();
		this.on.onChange?.(this.doc);
		this.commit();
	}

	duplicate(id: string) {
		const el = this.find(id);
		if (!el) return;
		const copy = JSON.parse(JSON.stringify(el)) as El;
		copy.id = newId();
		copy.x += 24;
		copy.y += 24;
		copy.locked = false;
		this.add(copy);
	}

	reorder(id: string, how: 'forward' | 'backward' | 'front' | 'back') {
		const arr = this.doc.elements;
		const i = arr.findIndex((e) => e.id === id);
		if (i < 0) return;
		const [el] = arr.splice(i, 1);
		const j = how === 'front' ? arr.length : how === 'back' ? 0 : how === 'forward' ? Math.min(arr.length, i + 1) : Math.max(0, i - 1);
		arr.splice(j, 0, el);
		for (const e of arr) this.nodes.get(e.id)?.moveToTop();
		this.main.batchDraw();
		this.on.onChange?.(this.doc);
		this.commit();
	}

	nudge(dx: number, dy: number) {
		const el = this.selected;
		if (el && !el.locked) this.update(el.id, { x: el.x + dx, y: el.y + dy });
	}

	setBackground(patch: Partial<Doc['background']>, commit = true) {
		Object.assign(this.doc.background, patch);
		this.renderBackground();
		this.on.onChange?.(this.doc);
		if (commit) this.commit();
	}

	/** Refreshes every photo after presets or assets changed. */
	rerenderAll() {
		this.renderAll();
	}

	// ---- history

	commit() {
		const snap = JSON.stringify(this.doc);
		if (snap === this.history[this.hi]) return;
		this.history.splice(this.hi + 1);
		this.history.push(snap);
		if (this.history.length > MAX_HISTORY) this.history.shift();
		this.hi = this.history.length - 1;
		this.on.onHistory?.(this.hi > 0, false);
		this.on.onCommit?.(this.doc);
	}

	private async restore(snap: string) {
		const keep = this.selectedId;
		await this.load(JSON.parse(snap) as Doc);
		this.select(keep);
		this.on.onHistory?.(this.hi > 0, this.hi < this.history.length - 1);
		this.on.onCommit?.(this.doc);
	}
	get canUndo() { return this.hi > 0; }
	get canRedo() { return this.hi < this.history.length - 1; }
	async undo() {
		if (this.canUndo) await this.restore(this.history[--this.hi]);
	}
	async redo() {
		if (this.canRedo) await this.restore(this.history[++this.hi]);
	}

	/** Starts over from a fresh document. This is a normal history step, so it can be undone. */
	async replace(doc: Doc) {
		this.select(null);
		await this.load(doc);
		this.commit();
	}

	// ---- view and export

	setZoom(z: number) {
		this.zoom = clamp(z, 0.1, 4);
		this.stage.size({ width: this.doc.width * this.zoom, height: this.doc.height * this.zoom });
		this.stage.scale({ x: this.zoom, y: this.zoom });
		this.on.onZoom?.(this.zoom);
	}

	fit() {
		const box = this.viewport ?? this.container.parentElement;
		if (!box) return;
		const pad = 24;
		this.setZoom(Math.min((box.clientWidth - pad) / this.doc.width, (box.clientHeight - pad) / this.doc.height, 2));
	}

	async toBlob(mime: 'image/png' | 'image/jpeg', scale: number, quality = 0.92): Promise<Blob> {
		this.tr.visible(false);
		const blob = (await this.stage.toBlob({ pixelRatio: scale / this.zoom, mimeType: mime, quality })) as Blob | null;
		this.tr.visible(true);
		if (!blob) throw new Error('The image could not be created.');
		return blob;
	}

	/** Renders the canvas at `scale` times its logical size, without selection handles. */
	toDataURL(mime: 'image/png' | 'image/jpeg' = 'image/png', scale = 1, quality = 0.92): string {
		this.tr.visible(false);
		this.ui.batchDraw();
		const url = this.stage.toDataURL({ pixelRatio: scale / this.zoom, mimeType: mime, quality });
		this.tr.visible(true);
		this.ui.batchDraw();
		return url;
	}
}

/** The largest scale that keeps the image within browser and server limits. */
export function exportScale(doc: Doc, wanted: number): number {
	const w = doc.width, h = doc.height;
	return Math.max(0.25, Math.min(wanted, 6000 / Math.max(w, h), Math.sqrt(25_000_000 / (w * h))));
}

/**
 * Renders a document off screen with the original full size photos, so the result is
 * sharp. The live editor keeps using small previews to stay fast.
 */
export async function renderExport(doc: Doc, resolver: Resolver, wanted: number, mime: 'image/png' | 'image/jpeg', quality = 0.92): Promise<Blob> {
	const scale = exportScale(doc, wanted);
	const holder = document.createElement('div');
	const engine = new EditorEngine(holder, resolver, {}, undefined, { cachePixelRatio: scale });
	try {
		await engine.init(JSON.parse(JSON.stringify(doc)) as Doc);
		await engine.whenIdle();
		return await engine.toBlob(mime, scale, quality);
	} finally {
		engine.destroy();
	}
}
