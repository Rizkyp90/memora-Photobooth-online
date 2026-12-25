import { apiGet } from '$lib/server';
import type { Overview, PublicSettings } from '$lib/types';

export const load = async ({ request }) => {
	const cookie = request.headers.get('cookie') ?? '';
	const [overview, settings, health] = await Promise.all([
		apiGet<Overview>('/api/admin/overview', cookie),
		apiGet<PublicSettings>('/api/public/settings'),
		apiGet<{ status: string }>('/api/health')
	]);
	return { overview, settings, databaseOk: health?.status === 'ok' };
};
