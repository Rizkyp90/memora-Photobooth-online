import type { Handle } from '@sveltejs/kit/hooks';

// Headers that must not be copied between the browser and the backend.
const SKIP = new Set(['connection', 'keep-alive', 'transfer-encoding', 'te', 'trailer', 'upgrade', 'host', 'content-length']);

/**
 * Same origin proxy. The browser only talks to this server, which forwards
 * /api/* to the backend inside the Docker network. This keeps the admin cookie
 * first party and means the backend port never needs to be public.
 */
export const handle: Handle = async ({ event, resolve }) => {
	const { pathname, search } = event.url;

	if (pathname === '/healthz') return new Response('ok');

	if (pathname.startsWith('/api/')) {
		const headers = new Headers();
		for (const [key, value] of event.request.headers) {
			if (!SKIP.has(key.toLowerCase())) headers.set(key, value);
		}
		// Replace any client supplied value so rate limiting cannot be spoofed.
		// Behind the Cloudflare tunnel the address comes from X-Forwarded-For
		// (ADDRESS_HEADER); direct local calls without that header fall back to
		// the socket address instead of failing the request.
		let clientAddress = '';
		try {
			clientAddress = event.getClientAddress();
		} catch {
			clientAddress = '';
		}
		headers.set('x-forwarded-for', clientAddress);

		const hasBody = event.request.method !== 'GET' && event.request.method !== 'HEAD';
		try {
			const res = await fetch((process.env.API_URL ?? 'http://localhost:8080') + pathname + search, {
				method: event.request.method,
				headers,
				body: hasBody ? await event.request.arrayBuffer() : undefined,
				redirect: 'manual'
			});
			const out = new Headers(res.headers);
			out.delete('content-encoding');
			out.delete('content-length');
			return new Response(res.body, { status: res.status, headers: out });
		} catch {
			return new Response(
				JSON.stringify({ error: { code: 'backend_unreachable', message: 'The server is not reachable right now.' } }),
				{ status: 502, headers: { 'content-type': 'application/json' } }
			);
		}
	}

	return resolve(event);
};
