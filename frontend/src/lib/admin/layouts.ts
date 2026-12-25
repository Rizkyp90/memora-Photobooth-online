import type { FrameSlot } from '$lib/types';

export type LayoutPreset = 'strip2' | 'strip3' | 'strip4' | 'grid2x2';

export const presetLabels: Record<LayoutPreset, string> = {
	strip2: '2 photo vertical strip',
	strip3: '3 photo vertical strip',
	strip4: '4 photo vertical strip',
	grid2x2: '2 by 2 grid'
};

/** Builds canvas size and 4:3 slots for a classic layout. */
export function generateLayout(preset: LayoutPreset, border: number, spacing: number) {
	if (preset === 'grid2x2') {
		const width = 1200;
		const slotW = Math.floor((width - border * 2 - spacing) / 2);
		const slotH = Math.round((slotW * 3) / 4);
		const footer = 140;
		const slots: FrameSlot[] = [];
		for (let r = 0; r < 2; r++)
			for (let c = 0; c < 2; c++)
				slots.push({ x: border + c * (slotW + spacing), y: border + r * (slotH + spacing), width: slotW, height: slotH, rotation: 0, aspectRatio: '4:3' });
		return { canvasWidth: width, canvasHeight: border * 2 + slotH * 2 + spacing + footer, slots };
	}
	const n = Number(preset.replace('strip', ''));
	const width = 600;
	const slotW = width - border * 2;
	const slotH = Math.round((slotW * 3) / 4);
	const footer = 120;
	const slots: FrameSlot[] = [];
	for (let i = 0; i < n; i++)
		slots.push({ x: border, y: border + i * (slotH + spacing), width: slotW, height: slotH, rotation: 0, aspectRatio: '4:3' });
	return { canvasWidth: width, canvasHeight: border * 2 + n * slotH + (n - 1) * spacing + footer, slots };
}
