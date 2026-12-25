import { error } from '@sveltejs/kit';
import { apiBase } from '$lib/server';
import type { Template } from '$lib/types';

export const load = async ({ params }) => {
	let res: Response;
	try {
		res = await fetch(`${apiBase()}/api/templates/${encodeURIComponent(params.slug)}`, { signal: AbortSignal.timeout(4000) });
	} catch {
		error(503, 'Templates are temporarily unavailable.');
	}
	if (res.status === 404) error(404, 'That template does not exist or is not published.');
	if (!res.ok) error(503, 'Templates are temporarily unavailable.');
	const body = (await res.json()) as { data: Template };
	return { template: body.data };
};
