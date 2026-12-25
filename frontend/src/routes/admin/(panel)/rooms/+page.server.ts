import { apiGet } from '$lib/server';
import type { AdminRoomsData } from '$lib/types';

export const load = async ({ request }) => {
	const rooms = await apiGet<AdminRoomsData>('/api/admin/rooms', request.headers.get('cookie') ?? '');
	return { rooms };
};
