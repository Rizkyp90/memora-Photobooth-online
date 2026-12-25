import type { FilterPreset, PhotoEl } from './types';

export type Adjust = { brightness: number; contrast: number; saturation: number; sepia: number; hue: number; tint: string | null; tintAmount: number; grain: number; blur: number };

const num = (v: unknown) => (typeof v === 'number' && Number.isFinite(v) ? v : 0);

/** Combines the sliders with a preset scaled by its intensity. */
export function effectiveAdjust(el: Pick<PhotoEl, 'brightness' | 'contrast' | 'saturation' | 'filter'>, preset: FilterPreset | null): Adjust {
	const k = preset ? Math.max(0, Math.min(1, el.filter.intensity / 100)) : 0;
	const p = preset?.params ?? {};
	return {
		brightness: el.brightness + num(p.brightness) * k,
		contrast: el.contrast + num(p.contrast) * k,
		saturation: el.saturation + num(p.saturation) * k,
		sepia: num(p.sepia) * k,
		hue: num(p.hue) * k,
		tint: typeof p.tint === 'string' && /^#[0-9a-f]{6}$/i.test(p.tint) ? p.tint : null,
		tintAmount: 0.35 * k,
		grain: num(p.grain) * k,
		blur: num(p.blur) * k * 8
	};
}

export const isNeutral = (a: Adjust) =>
	Math.abs(a.brightness) < 0.001 && Math.abs(a.contrast) < 0.001 && Math.abs(a.saturation) < 0.001 && a.sepia < 0.001 && Math.abs(a.hue) < 0.1 && !(a.tint && a.tintAmount > 0.001) && a.grain < 0.001;

function hexToRgb(hex: string): [number, number, number] {
	const n = parseInt(hex.slice(1), 16);
	return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

/** A Konva filter function. Pure pixel math, with a seeded noise so grain does not flicker between renders. */
export function makeFilter(a: Adjust, seed: number) {
	const [tr, tg, tb] = a.tint ? hexToRgb(a.tint) : [0, 0, 0];
	const rad = (a.hue * Math.PI) / 180;
	const cos = Math.cos(rad);
	const sin = Math.sin(rad);
	const hueM = [
		0.213 + cos * 0.787 - sin * 0.213, 0.715 - cos * 0.715 - sin * 0.715, 0.072 - cos * 0.072 + sin * 0.928,
		0.213 - cos * 0.213 + sin * 0.143, 0.715 + cos * 0.285 + sin * 0.14, 0.072 - cos * 0.072 - sin * 0.283,
		0.213 - cos * 0.213 - sin * 0.787, 0.715 - cos * 0.715 + sin * 0.715, 0.072 + cos * 0.928 + sin * 0.072
	];
	const contrast = 1 + a.contrast;
	const sat = 1 + a.saturation;
	const add = a.brightness * 255;
	const grain = a.grain * 60;

	return function (imageData: ImageData) {
		const d = imageData.data;
		let s = seed >>> 0 || 1;
		for (let i = 0; i < d.length; i += 4) {
			let r = d[i], g = d[i + 1], b = d[i + 2];
			if (a.hue) {
				const nr = r * hueM[0] + g * hueM[1] + b * hueM[2];
				const ng = r * hueM[3] + g * hueM[4] + b * hueM[5];
				const nb = r * hueM[6] + g * hueM[7] + b * hueM[8];
				r = nr; g = ng; b = nb;
			}
			if (a.sepia) {
				const sr = r * 0.393 + g * 0.769 + b * 0.189;
				const sg = r * 0.349 + g * 0.686 + b * 0.168;
				const sb = r * 0.272 + g * 0.534 + b * 0.131;
				r += (sr - r) * a.sepia; g += (sg - g) * a.sepia; b += (sb - b) * a.sepia;
			}
			if (sat !== 1) {
				const gray = 0.299 * r + 0.587 * g + 0.114 * b;
				r = gray + (r - gray) * sat; g = gray + (g - gray) * sat; b = gray + (b - gray) * sat;
			}
			if (contrast !== 1) {
				r = (r - 128) * contrast + 128; g = (g - 128) * contrast + 128; b = (b - 128) * contrast + 128;
			}
			r += add; g += add; b += add;
			if (a.tint) {
				r += (tr - r) * a.tintAmount; g += (tg - g) * a.tintAmount; b += (tb - b) * a.tintAmount;
			}
			if (grain) {
				s = (s * 1664525 + 1013904223) >>> 0;
				const n = ((s >>> 8) / 16777216 - 0.5) * grain;
				r += n; g += n; b += n;
			}
			d[i] = r < 0 ? 0 : r > 255 ? 255 : r;
			d[i + 1] = g < 0 ? 0 : g > 255 ? 255 : g;
			d[i + 2] = b < 0 ? 0 : b > 255 ? 255 : b;
		}
	};
}

export function hashString(s: string): number {
	let h = 2166136261;
	for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619);
	return h >>> 0;
}
