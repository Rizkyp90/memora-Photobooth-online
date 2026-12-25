import { apiGet } from '$lib/server';
import type { AdminSettings, CleanupStatus } from '$lib/types';

export const load = async ({ request }) => {
	const cookie = request.headers.get('cookie') ?? '';
	const [settings, cleanup] = await Promise.all([
		apiGet<AdminSettings>('/api/admin/settings', cookie),
		apiGet<CleanupStatus>('/api/admin/cleanup', cookie)
	]);
	return { settings, cleanup };
};
