import { apiGet } from '$lib/server';
import type { Font, PublicSettings } from '$lib/types';

export const load = async ({ request }) => {
	const cookie = request.headers.get('cookie') ?? '';
	const [items, settings] = await Promise.all([apiGet<Font[]>('/api/admin/fonts', cookie), apiGet<PublicSettings>('/api/public/settings')]);
	return { items, maxUploadBytes: settings?.maxUploadBytes ?? 10 * 1024 * 1024 };
};
