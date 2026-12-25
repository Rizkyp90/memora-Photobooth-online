import { apiGet } from '$lib/server';
import type { CategoryFull } from '$lib/types';

const kinds = ['template', 'backdrop', 'sticker', 'font', 'frame'];

export const load = async ({ request, url }) => {
	const q = url.searchParams.get('kind') ?? 'template';
	const kind = kinds.includes(q) ? q : 'template';
	const categories = await apiGet<CategoryFull[]>(`/api/admin/categories?kind=${kind}`, request.headers.get('cookie') ?? '');
	return { kind, categories };
};
