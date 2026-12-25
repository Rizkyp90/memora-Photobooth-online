// The editor document. It is plain JSON, saved as is, and never contains pixels:
// photos, stickers and backdrops are referenced by id, so editing cannot damage the originals.

export type FilterChoice = { slug: string | null; intensity: number };

type Base = { id: string; x: number; y: number; width: number; height: number; rotation: number; locked: boolean; hidden: boolean };

export type PhotoEl = Base & {
	type: 'photo';
	photoId: string;
	slot: number;
	flipX: boolean;
	zoom: number; // 1 fills the box, higher crops closer
	offsetX: number; // -1 to 1, moves the visible part
	offsetY: number;
	borderWidth: number;
	borderColor: string;
	radius: number;
	shadow: boolean;
	brightness: number; // -1 to 1
	contrast: number;
	saturation: number;
	filter: FilterChoice;
};

export type StickerEl = Base & { type: 'sticker'; stickerId: number; flipX: boolean; opacity: number };

export type TextEl = Base & {
	type: 'text';
	text: string;
	fontFamily: string;
	fontSize: number;
	fill: string;
	align: 'left' | 'center' | 'right';
	bold: boolean;
	italic: boolean;
	letterSpacing: number;
	background: string | null;
};

export type ShapeKind = 'rect' | 'ellipse' | 'star' | 'heart' | 'tape';

export type ShapeEl = Base & {
	type: 'shape';
	shape: ShapeKind;
	fill: string;
	stroke: string;
	strokeWidth: number;
	radius: number;
	opacity: number;
	shadow: boolean;
};

export type El = PhotoEl | StickerEl | TextEl | ShapeEl;

export type Doc = {
	version: 1;
	width: number;
	height: number;
	background: { color: string; backdropId: number | null };
	elements: El[];
	/** Which output layout generated this design, so its settings can be shown again. */
	meta?: { kind: 'strip' | 'polaroid'; params: Record<string, unknown> };
};

export type FilterPreset = { slug: string; title: string; params: Record<string, unknown>; defaultIntensity: number };

/** How the engine finds the files behind ids. Returns null when the asset no longer exists. */
export interface Resolver {
	photoUrl(photoId: string): string | null;
	stickerUrl(stickerId: number): string | null;
	backdropUrl(backdropId: number): string | null;
	filter(slug: string): FilterPreset | null;
}

export const newId = () => 'e' + Math.random().toString(36).slice(2, 10);
