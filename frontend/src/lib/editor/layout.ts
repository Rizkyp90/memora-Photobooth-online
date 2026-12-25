import { generateLayout } from '$lib/admin/layouts';
import type { PhotoSession, Template } from '$lib/types';
import { loadImage } from './engine';
import { newId, type Doc, type El, type PhotoEl, type StickerEl } from './types';

export const defaultPhoto = (p: Pick<PhotoEl, 'photoId' | 'slot' | 'x' | 'y' | 'width' | 'height' | 'rotation'>): PhotoEl => ({
	id: newId(), type: 'photo', locked: false, hidden: false, flipX: false, zoom: 1, offsetX: 0, offsetY: 0, borderWidth: 0, borderColor: '#ffffff',
	radius: 0, shadow: false, brightness: 0, contrast: 0, saturation: 0, filter: { slug: null, intensity: 100 }, ...p
});

// Konva rotates around the top left corner, templates rotate slots around their center.
export function topLeftAfterRotation(cx: number, cy: number, w: number, h: number, deg: number) {
	const t = (deg * Math.PI) / 180;
	return { x: Math.round(cx - ((w / 2) * Math.cos(t) - (h / 2) * Math.sin(t))), y: Math.round(cy - ((w / 2) * Math.sin(t) + (h / 2) * Math.cos(t))) };
}

/** The starting design: the template's frame, or a plain layout, with the session's photos in the slots. */
export async function buildInitialDoc(session: PhotoSession, template: Template | null, stickerUrl: (id: number) => string | null): Promise<Doc> {
	let width: number, height: number, color = '#FFFFFF';
	let slots: { x: number; y: number; width: number; height: number; rotation: number }[];

	if (template?.frame) {
		({ canvasWidth: width, canvasHeight: height, backgroundColor: color, slots } = template.frame);
	} else if (session.photoCount === 1) {
		width = 800; height = 1000;
		slots = [{ x: 40, y: 40, width: 720, height: 720, rotation: 0 }];
	} else {
		const g = generateLayout(`strip${Math.min(4, Math.max(2, session.photoCount))}` as 'strip2' | 'strip3' | 'strip4', 30, 20);
		width = g.canvasWidth; height = g.canvasHeight; slots = g.slots;
	}

	const elements: El[] = [];
	slots.forEach((s, i) => {
		const photo = session.photos.find((p) => p.slot === i);
		if (!photo) return;
		const pos = topLeftAfterRotation(s.x + s.width / 2, s.y + s.height / 2, s.width, s.height, s.rotation);
		elements.push(defaultPhoto({ photoId: photo.id, slot: i, x: pos.x, y: pos.y, width: s.width, height: s.height, rotation: s.rotation }));
	});

	for (const e of template?.elements ?? []) {
		const url = stickerUrl(e.stickerId);
		const w = Math.round((e.props.size ?? 0.15) * width);
		let h = w;
		if (url) {
			try {
				const img = await loadImage(url);
				h = Math.round((w * img.naturalHeight) / img.naturalWidth);
			} catch { /* keep it square */ }
		}
		const st: StickerEl = { id: newId(), type: 'sticker', stickerId: e.stickerId, x: Math.round((e.props.x ?? 0) * width), y: Math.round((e.props.y ?? 0) * height), width: w, height: h, rotation: 0, locked: false, hidden: false, flipX: false, opacity: 1 };
		elements.push(st);
	}

	return { version: 1, width, height, background: { color, backdropId: session.backdropId ?? template?.backdropId ?? null }, elements };
}

/**
 * A retake replaces a photo with a new id. Point photo items at the current photo
 * of their slot, and drop items whose photo no longer exists. Returns true if anything changed.
 */
export function reconcilePhotos(doc: Doc, session: PhotoSession): boolean {
	let changed = false;
	doc.elements = doc.elements.filter((el) => {
		if (el.type !== 'photo' || session.photos.some((p) => p.id === el.photoId)) return true;
		const current = session.photos.find((p) => p.slot === el.slot);
		changed = true;
		if (!current) return false;
		el.photoId = current.id;
		return true;
	});
	return changed;
}
