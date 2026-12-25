import { apiGet } from '$lib/server';
import type { AdminGalleryData } from '$lib/types';

const filters = ['all', 'solo', 'group', 'finished', 'expired'];

export const load = async ({ request, url }) => {
	const q = url.searchParams.get('filter') ?? 'all';
	const filter = filters.includes(q) ? q : 'all';
	const gallery = await apiGet<AdminGalleryData>(`/api/admin/gallery?filter=${filter}`, request.headers.get('cookie') ?? '');
	return { filter, gallery };
};
