import { apiGet } from '$lib/server';
import type { FilterPreset } from '$lib/types';

export const load = async ({ request }) => ({ items: await apiGet<FilterPreset[]>('/api/admin/filters', request.headers.get('cookie') ?? '') });
