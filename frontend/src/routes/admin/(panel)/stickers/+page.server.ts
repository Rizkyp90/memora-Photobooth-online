import { apiGet } from '$lib/server';
import type { CategoryFull, PublicSettings, Sticker } from '$lib/types';

export const load = async ({ request }) => {
	const cookie = request.headers.get('cookie') ?? '';
	const [items, categories, settings] = await Promise.all([
		apiGet<Sticker[]>('/api/admin/stickers', cookie),
		apiGet<CategoryFull[]>('/api/admin/categories?kind=sticker', cookie),
		apiGet<PublicSettings>('/api/public/settings')
	]);
	return { items, categories: categories ?? [], maxUploadBytes: settings?.maxUploadBytes ?? 10 * 1024 * 1024 };
};
