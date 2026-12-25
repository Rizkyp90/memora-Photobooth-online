import { loadImage } from './engine';
import { newId, type Doc, type ShapeEl, type ShapeKind, type StickerEl, type TextEl } from './types';

export type TextPreset = 'heading' | 'caption' | 'small';

const presets: Record<TextPreset, Partial<TextEl> & { text: string }> = {
	heading: { text: 'Our day', fontFamily: 'Nunito Variable', fontSize: 72, bold: true, align: 'center' },
	caption: { text: 'Good vibes', fontFamily: 'Caveat', fontSize: 64, bold: true, align: 'center' },
	small: { text: 'Add a note', fontFamily: 'Plus Jakarta Sans Variable', fontSize: 32, bold: false, align: 'center' }
};

export function makeText(preset: TextPreset, doc: Doc): TextEl {
	const p = presets[preset];
	const width = Math.round(doc.width * 0.7);
	return {
		id: newId(), type: 'text', x: Math.round((doc.width - width) / 2), y: Math.round(doc.height / 2), width, height: p.fontSize! * 1.2, rotation: 0, locked: false, hidden: false,
		fill: '#392936', italic: false, letterSpacing: 0, background: null, ...p
	} as TextEl;
}

export async function makeSticker(stickerId: number, url: string, doc: Doc): Promise<StickerEl> {
	const width = Math.round(doc.width * 0.22);
	let height = width;
	try {
		const img = await loadImage(url);
		height = Math.round((width * img.naturalHeight) / img.naturalWidth);
	} catch { /* keep it square */ }
	return { id: newId(), type: 'sticker', stickerId, x: Math.round((doc.width - width) / 2), y: Math.round((doc.height - height) / 2), width, height, rotation: 0, locked: false, hidden: false, flipX: false, opacity: 1 };
}

const shapeDefaults: Record<ShapeKind, Partial<ShapeEl> & { width: number; height: number }> = {
	heart: { fill: '#F8C9D8', width: 160, height: 144 },
	star: { fill: '#FFE49A', width: 150, height: 150 },
	ellipse: { fill: '#DCCBFA', width: 160, height: 160 },
	rect: { fill: '#D8EBDD', width: 220, height: 140, radius: 16 },
	tape: { fill: '#F8C9D8', width: 220, height: 56, rotation: -8, opacity: 0.85 }
};

export function makeShape(kind: ShapeKind, doc: Doc, over: Partial<ShapeEl> = {}): ShapeEl {
	const d = shapeDefaults[kind];
	return {
		id: newId(), type: 'shape', shape: kind, stroke: '#392936', strokeWidth: 0, radius: 0, opacity: 1, shadow: false, rotation: 0, locked: false, hidden: false,
		x: Math.round((doc.width - d.width) / 2), y: Math.round((doc.height - d.height) / 2), ...d, ...over
	} as ShapeEl;
}
