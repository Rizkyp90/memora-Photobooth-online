import { apiGet } from '$lib/server';
import type { Backdrop, CategoryFull, PublicSettings } from '$lib/types';

export const load = async ({ request }) => {
	const cookie = request.headers.get('cookie') ?? '';
	const [items, categories, settings] = await Promise.all([
		apiGet<Backdrop[]>('/api/admin/backdrops', cookie),
		apiGet<CategoryFull[]>('/api/admin/categories?kind=backdrop', cookie),
		apiGet<PublicSettings>('/api/public/settings')
	]);
	return { items, categories: categories ?? [], maxUploadBytes: settings?.maxUploadBytes ?? 10 * 1024 * 1024 };
};
