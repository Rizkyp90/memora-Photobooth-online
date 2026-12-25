import { apiFetch } from '$lib/server';

type Shared = { title: string; guestbook: boolean; caption: string; visibility: 'public' | 'private'; createdAt: string; expiresAt: string; imageUrl: string; previewUrl: string };

export const load = async ({ params, request, setHeaders }) => {
	setHeaders({ 'cache-control': 'no-store', 'x-robots-tag': 'noindex' });
	const token = params.token.replace(/[^A-Za-z0-9_-]/g, '').slice(0, 80);
	// The cookie lets the owner open their own private link.
	const { status, data } = await apiFetch<Shared>(`/api/shares/${token}`, request.headers.get('cookie') ?? '');
	return { status, share: data, token };
};
