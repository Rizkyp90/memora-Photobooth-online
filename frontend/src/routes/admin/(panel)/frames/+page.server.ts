import { apiGet } from '$lib/server';
import type { Frame } from '$lib/types';

export const load = async ({ request }) => ({ items: await apiGet<Frame[]>('/api/admin/frames', request.headers.get('cookie') ?? '') });
