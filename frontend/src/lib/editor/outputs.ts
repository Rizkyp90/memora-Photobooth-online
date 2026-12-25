import type { Photo } from '$lib/types';
import { makeShape } from './factories';
import { defaultPhoto, topLeftAfterRotation } from './layout';
import { newId, type Doc, type El, type PhotoEl, type ShapeKind, type TextEl } from './types';

// Pure functions that turn the session's photos and a few choices into an editor document.
// The result is a normal design, so everything can still be edited afterwards.

const NUNITO = 'Nunito Variable';
const HAND = 'Caveat';
const SANS = 'Plus Jakarta Sans Variable';

function text(over: Partial<TextEl> & { text: string; x: number; y: number; width: number; fontSize: number }): TextEl {
	return { id: newId(), type: 'text', height: over.fontSize * 1.2, rotation: 0, locked: false, hidden: false, fontFamily: NUNITO, fill: '#392936', align: 'center', bold: false, italic: false, letterSpacing: 0, background: null, ...over };
}

const dateText = (d: Date) => new Intl.DateTimeFormat(undefined, { year: 'numeric', month: 'long', day: 'numeric' }).format(d);

// ---------------------------------------------------------------- photo strip

export type StripLayout = 'strip2' | 'strip3' | 'strip4' | 'grid2x2' | 'group';
export type StripDesign = 'classic' | 'pink' | 'vintage' | 'minimal' | 'pastel';
export type Ratio = '4:3' | '3:2' | '1:1' | '3:4';

export type StripParams = {
	layout: StripLayout; design: StripDesign; ratio: Ratio; border: number; spacing: number; bg: string;
	header: string; footer: string; showDate: boolean; decor: boolean; watermark: boolean;
	/** Only for the 'group' layout, which fits every participant's photos in one grid. */
	cols?: number; rows?: number;
};

type DesignSpec = {
	name: string; bg: string; border: number; spacing: number; text: string; muted: string; headerFont: string; footerFont: string;
	photo: { borderWidth: number; borderColor: string; radius: number; shadow: boolean; filter: string | null };
};

export const stripDesigns: Record<StripDesign, DesignSpec> = {
	classic: { name: 'Classic black and white', bg: '#FFFFFF', border: 36, spacing: 18, text: '#111111', muted: '#555555', headerFont: NUNITO, footerFont: NUNITO, photo: { borderWidth: 0, borderColor: '#ffffff', radius: 0, shadow: false, filter: 'black-and-white' } },
	pink: { name: 'Pink scrapbook', bg: '#FFE4EC', border: 36, spacing: 22, text: '#392936', muted: '#827783', headerFont: HAND, footerFont: HAND, photo: { borderWidth: 10, borderColor: '#ffffff', radius: 6, shadow: true, filter: null } },
	vintage: { name: 'Vintage film', bg: '#1C1A17', border: 54, spacing: 18, text: '#E8DCC0', muted: '#B9AC8F', headerFont: NUNITO, footerFont: NUNITO, photo: { borderWidth: 0, borderColor: '#ffffff', radius: 0, shadow: false, filter: 'vintage' } },
	minimal: { name: 'Minimal white', bg: '#FFFFFF', border: 40, spacing: 14, text: '#392936', muted: '#827783', headerFont: SANS, footerFont: SANS, photo: { borderWidth: 0, borderColor: '#ffffff', radius: 0, shadow: false, filter: null } },
	pastel: { name: 'Pastel cute', bg: '#DCCBFA', border: 40, spacing: 22, text: '#392936', muted: '#6A5A68', headerFont: NUNITO, footerFont: HAND, photo: { borderWidth: 8, borderColor: '#ffffff', radius: 22, shadow: false, filter: null } }
};

export function defaultStripParams(design: StripDesign = 'pink', layout: StripLayout = 'strip4'): StripParams {
	const d = stripDesigns[design];
	return { layout, design, ratio: '4:3', border: d.border, spacing: d.spacing, bg: d.bg, header: '', footer: design === 'pink' || design === 'pastel' ? 'Good vibes' : '', showDate: true, decor: true, watermark: true };
}

export const stripSlots = (l: StripLayout) => (l === 'group' ? 0 : l === 'grid2x2' ? 4 : Number(l.slice(5)));

/** Columns and rows for a room's photos: one row per person when they took several, otherwise a tidy grid. */
export function groupGrid(total: number, perPerson: number | null) {
	if (perPerson && perPerson > 1) return { cols: perPerson, rows: Math.max(1, Math.ceil(total / perPerson)) };
	const cols = total <= 3 ? 1 : total <= 8 ? 2 : total <= 12 ? 3 : 4;
	return { cols, rows: Math.max(1, Math.ceil(total / cols)) };
}

export function buildStrip(p: StripParams, photos: Photo[], now = new Date()): Doc {
	const d = stripDesigns[p.design];
	const group = p.layout === 'group';
	const cols = group ? Math.max(1, p.cols ?? 1) : p.layout === 'grid2x2' ? 2 : 1;
	const rows = group ? Math.max(1, p.rows ?? 1) : p.layout === 'grid2x2' ? 2 : stripSlots(p.layout);
	const n = cols * rows;
	const grid = cols > 1;
	const W = grid ? 1200 : 600;
	const b = p.border, s = p.spacing;
	const slotW = Math.floor((W - 2 * b - (cols - 1) * s) / cols);
	const [rw, rh] = p.ratio.split(':').map(Number);
	const slotH = Math.round((slotW * rh) / rw);
	const header = p.header.trim(), footer = p.footer.trim();
	const headerH = header ? (grid ? 120 : 100) : 0;
	const lines = (footer ? 1 : 0) + (p.showDate ? 1 : 0) + (p.watermark ? 1 : 0);
	const footerH = lines === 0 ? 0 : 24 + (footer ? (grid ? 84 : 72) : 0) + (p.showDate ? 44 : 0) + (p.watermark ? 40 : 0);
	const gridH = rows * slotH + (rows - 1) * s;
	const top = b + headerH;
	const H = top + gridH + (footerH ? footerH + Math.round(b / 2) : b);

	const els: El[] = [];
	const shape = (kind: ShapeKind, over: Parameters<typeof makeShape>[2]) => makeShape(kind, { width: W, height: H } as Doc, over);

	if (p.design === 'vintage' && p.decor && b >= 30) {
		for (let y = 16; y < H - 30; y += 46) for (const x of [b / 2 - 10, W - b / 2 - 10]) els.push(shape('rect', { x: Math.round(x), y, width: 20, height: 28, radius: 5, fill: '#EFE6D0' }));
	}

	const rects: { x: number; y: number }[] = [];
	for (let i = 0; i < n; i++) {
		const photo = group ? photos[i] : photos[i % Math.max(1, photos.length)];
		if (!photo) continue;
		const x = b + (i % cols) * (slotW + s);
		const y = top + Math.floor(i / cols) * (slotH + s);
		rects.push({ x, y });
		const el: PhotoEl = defaultPhoto({ photoId: photo.id, slot: photo.slot, x, y, width: slotW, height: slotH, rotation: 0 });
		Object.assign(el, { borderWidth: d.photo.borderWidth, borderColor: d.photo.borderColor, radius: d.photo.radius, shadow: d.photo.shadow, filter: { slug: d.photo.filter, intensity: 100 } });
		els.push(el);
	}

	if (p.decor && rects[0]) {
		const r0 = rects[0], rl = rects[rects.length - 1];
		if (p.design === 'pink') {
			els.push(shape('tape', { x: r0.x - 6, y: r0.y + 58, width: 130, height: 38, rotation: -40, fill: '#F8C9D8' }));
			els.push(shape('tape', { x: r0.x + slotW - 120, y: r0.y - 26, width: 150, height: 42, rotation: 32, fill: '#FFE49A' }));
			els.push(shape('heart', { x: W - b - 60, y: rl.y + slotH - 24, width: 56, height: 50, fill: '#F8C9D8', rotation: 12 }));
		} else if (p.design === 'pastel') {
			els.push(shape('star', { x: 10, y: 8, width: 52, height: 52, fill: '#FFE49A', rotation: 0 }));
			els.push(shape('star', { x: W - 52, y: Math.round(H / 2), width: 40, height: 40, fill: '#FFE49A', rotation: 0 }));
			els.push(shape('heart', { x: W - b - 56, y: rl.y + slotH - 30, width: 52, height: 47, fill: '#F8C9D8', rotation: 10 }));
		}
	}

	const inner = W - 2 * b;
	if (header) els.push(text({ text: header, x: b, y: b - 4, width: inner, fontSize: grid ? 76 : 62, fontFamily: d.headerFont, fill: d.text, bold: d.headerFont !== HAND }));
	let y = top + gridH + 16;
	if (footer) {
		els.push(text({ text: footer, x: b, y, width: inner, fontSize: grid ? 66 : 56, fontFamily: d.footerFont, fill: d.text, bold: true }));
		y += grid ? 84 : 72;
	}
	if (p.showDate) {
		els.push(text({ text: dateText(now), x: b, y, width: inner, fontSize: 24, fontFamily: SANS, fill: d.muted }));
		y += 44;
	}
	if (p.watermark) els.push(text({ text: 'memora', x: b, y, width: inner, fontSize: 22, fontFamily: NUNITO, fill: d.muted, bold: true, letterSpacing: 2 }));

	return { version: 1, width: W, height: Math.round(H), background: { color: p.bg, backdropId: null }, elements: els, meta: { kind: 'strip', params: { ...p } } };
}

// ---------------------------------------------------------------- polaroid

export type PolaroidLayout = 'single' | 'double' | 'quad' | 'free';
export type PolaroidParams = { layout: PolaroidLayout; frameColor: string; bg: string; caption: string; showDate: boolean; tape: boolean; decor: boolean };

export const defaultPolaroidParams = (): PolaroidParams => ({ layout: 'single', frameColor: '#FFFFFF', bg: '#FFE4EC', caption: 'Good vibes', showDate: true, tape: true, decor: true });
export const polaroidSlots = (l: PolaroidLayout) => ({ single: 1, double: 2, quad: 4, free: 1 })[l];

type Card = { cx: number; cy: number; cw: number; rot: number };

const cards: Record<PolaroidLayout, { w: number; h: number; cards: Card[] }> = {
	single: { w: 800, h: 1000, cards: [{ cx: 400, cy: 490, cw: 600, rot: -2 }] },
	double: { w: 1200, h: 800, cards: [{ cx: 330, cy: 400, cw: 480, rot: -4 }, { cx: 870, cy: 420, cw: 480, rot: 3 }] },
	quad: { w: 1200, h: 1300, cards: [{ cx: 330, cy: 360, cw: 480, rot: -3 }, { cx: 870, cy: 340, cw: 480, rot: 2.5 }, { cx: 330, cy: 950, cw: 480, rot: 2 }, { cx: 870, cy: 970, cw: 480, rot: -2.5 }] },
	free: { w: 1200, h: 1200, cards: [{ cx: 420, cy: 470, cw: 520, rot: -6 }, { cx: 810, cy: 430, cw: 440, rot: 5 }, { cx: 450, cy: 900, cw: 480, rot: 4 }, { cx: 860, cy: 900, cw: 420, rot: -4 }] }
};

/** Free layout fills as many cards as there are photos. */
export const freeCount = (photoCount: number) => Math.min(4, Math.max(1, photoCount));

export function buildPolaroid(p: PolaroidParams, photos: Photo[], now = new Date()): Doc {
	const spec = cards[p.layout];
	const list = p.layout === 'free' ? spec.cards.slice(0, freeCount(photos.length)) : spec.cards;
	const doc: Doc = { version: 1, width: spec.w, height: spec.h, background: { color: p.bg, backdropId: null }, elements: [], meta: { kind: 'polaroid', params: { ...p } } };
	const shape = (kind: ShapeKind, over: Parameters<typeof makeShape>[2]) => makeShape(kind, doc, over);

	list.forEach((c, i) => {
		const photo = photos[i % Math.max(1, photos.length)];
		if (!photo) return;
		const pad = Math.round(c.cw * 0.07), side = c.cw - 2 * pad, bottom = Math.round(c.cw * 0.26), ch = pad + side + bottom;
		const t = (c.rot * Math.PI) / 180;
		// Place a piece given in card coordinates, then rotate it with the card around the card centre.
		const place = (lx: number, ly: number, w: number, h: number) => {
			const dx = lx + w / 2 - c.cw / 2, dy = ly + h / 2 - ch / 2;
			return topLeftAfterRotation(c.cx + dx * Math.cos(t) - dy * Math.sin(t), c.cy + dx * Math.sin(t) + dy * Math.cos(t), w, h, c.rot);
		};
		const at = (lx: number, ly: number, w: number, h: number) => ({ ...place(lx, ly, w, h), width: w, height: h, rotation: c.rot });

		doc.elements.push(shape('rect', { ...at(0, 0, c.cw, ch), fill: p.frameColor, radius: 4, shadow: true }));
		doc.elements.push(Object.assign(defaultPhoto({ photoId: photo.id, slot: photo.slot, ...at(pad, pad, side, side) })));
		if (p.layout !== 'free' && p.caption.trim()) doc.elements.push(text({ text: p.caption.trim(), ...at(pad, pad + side + bottom * 0.1, side, bottom * 0.5), fontSize: Math.round(c.cw * 0.1), fontFamily: HAND, bold: true }));
		if (p.showDate) doc.elements.push(text({ text: dateText(now), ...at(pad, ch - bottom * 0.3, side, bottom * 0.2), fontSize: Math.max(16, Math.round(c.cw * 0.04)), fontFamily: SANS, fill: '#8A7B86', align: p.layout === 'free' ? 'center' : 'right' }));
		if (p.tape) doc.elements.push(shape('tape', { ...at(c.cw / 2 - 70, -20, 140, 40), rotation: c.rot + (i % 2 ? 6 : -6), fill: i % 2 ? '#FFE49A' : '#F8C9D8' }));
	});

	if (p.layout === 'free' && p.caption.trim()) doc.elements.push(text({ text: p.caption.trim(), x: 100, y: 20, width: spec.w - 200, fontSize: 76, fontFamily: HAND, bold: true }));
	if (p.decor) {
		const spots: [ShapeKind, number, number, number, string][] = p.layout === 'single'
			? [['heart', 70, 70, 90, '#F8C9D8'], ['star', 640, 840, 90, '#FFE49A'], ['star', 90, 880, 56, '#FFE49A']]
			: [['heart', spec.w - 130, 30, 80, '#F8C9D8'], ['star', 40, spec.h - 110, 80, '#FFE49A'], ['heart', spec.w - 120, spec.h - 120, 70, '#F8C9D8']];
		for (const [k, x, y, size, fill] of spots) doc.elements.push(shape(k, { x, y, width: size, height: Math.round(size * (k === 'heart' ? 0.9 : 1)), fill, rotation: k === 'heart' ? -10 : 12 }));
	}
	return doc;
}

/** The first design for a room: everyone's photos in one grid, in the order they were numbered. */
export function buildGroupDoc(photos: Photo[], perPerson: number | null): Doc {
	const sorted = [...photos].sort((a, b) => a.slot - b.slot);
	const { cols, rows } = groupGrid(sorted.length, perPerson);
	return buildStrip({ ...defaultStripParams('pink', 'group'), layout: 'group', cols, rows, footer: 'Better together' }, sorted);
}
