import { apiGet } from '$lib/server';
import type { Backdrop, Template } from '$lib/types';

export const load = async ({ url }) => {
	const [templates, backdrops] = await Promise.all([apiGet<Template[]>('/api/templates'), apiGet<Backdrop[]>('/api/backdrops')]);
	return { templates: templates ?? [], backdrops: backdrops ?? [], preselect: url.searchParams.get('template') ?? '' };
};
