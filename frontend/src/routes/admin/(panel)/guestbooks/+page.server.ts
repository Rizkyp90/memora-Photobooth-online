import { apiGet } from '$lib/server';
import type { AdminGuestbookEntry } from '$lib/types';

const filters = ['all', 'reported', 'hidden'];

export const load = async ({ request, url }) => {
	const q = url.searchParams.get('filter') ?? 'all';
	const filter = filters.includes(q) ? q : 'all';
	const entries = await apiGet<AdminGuestbookEntry[]>(`/api/admin/guestbook/messages?filter=${filter}`, request.headers.get('cookie') ?? '');
	return { filter, entries };
};
