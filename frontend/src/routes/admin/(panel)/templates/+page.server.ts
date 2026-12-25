import { apiGet } from '$lib/server';
import type { Backdrop, CategoryFull, Font, Frame, Sticker, Template } from '$lib/types';

export const load = async ({ request }) => {
	const c = request.headers.get('cookie') ?? '';
	const [items, categories, frames, backdrops, fonts, stickers] = await Promise.all([
		apiGet<Template[]>('/api/admin/templates', c),
		apiGet<CategoryFull[]>('/api/admin/categories?kind=template', c),
		apiGet<Frame[]>('/api/admin/frames', c),
		apiGet<Backdrop[]>('/api/admin/backdrops', c),
		apiGet<Font[]>('/api/admin/fonts', c),
		apiGet<Sticker[]>('/api/admin/stickers', c)
	]);
	return { items, categories: categories ?? [], frames: frames ?? [], backdrops: backdrops ?? [], fonts: fonts ?? [], stickers: stickers ?? [] };
};
