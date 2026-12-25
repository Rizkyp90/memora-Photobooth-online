import { apiGet } from '$lib/server';
import type { PublicSettings } from '$lib/types';

export const load = async () => ({ settings: await apiGet<PublicSettings>('/api/public/settings') });
