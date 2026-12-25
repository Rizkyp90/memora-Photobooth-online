import { redirect } from '@sveltejs/kit';
import { apiGet } from '$lib/server';
import type { AdminIdentity } from '$lib/types';

export const load = async ({ request }) => {
	const admin = await apiGet<AdminIdentity>('/api/admin/me', request.headers.get('cookie') ?? '');
	if (!admin) redirect(303, '/admin/login');
	return { admin };
};
