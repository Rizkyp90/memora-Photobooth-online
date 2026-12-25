import { apiGet } from '$lib/server';
import type { Category, Template } from '$lib/types';

export const load = async () => {
	const [categories, templates] = await Promise.all([apiGet<Category[]>('/api/categories?kind=template'), apiGet<Template[]>('/api/templates')]);
	return { categories, templates };
};
