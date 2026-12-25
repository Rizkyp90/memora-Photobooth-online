import { apiGet } from '$lib/server';
import type { Category, Template } from '$lib/types';

export const load = async ({ url }) => {
	const category = (url.searchParams.get('category') ?? '').replace(/[^a-z0-9-]/g, '');
	const [templates, categories] = await Promise.all([
		apiGet<Template[]>(`/api/templates${category ? `?category=${category}` : ''}`),
		apiGet<Category[]>('/api/categories?kind=template')
	]);
	return { templates, categories: categories ?? [], category };
};
