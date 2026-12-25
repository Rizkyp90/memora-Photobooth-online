export const apiBase = () => process.env.API_URL ?? 'http://localhost:8080';

type Envelope<T> = { data?: T; error?: { code: string; message: string } };

/** Server side call to the backend. Returns null when it fails, so pages can show an honest fallback. */
export async function apiGet<T>(path: string, cookie?: string): Promise<T | null> {
	try {
		const res = await fetch(apiBase() + path, {
			headers: cookie ? { cookie } : {},
			signal: AbortSignal.timeout(4000)
		});
		if (!res.ok) return null;
		const body = (await res.json()) as Envelope<T>;
		return body.data ?? null;
	} catch {
		return null;
	}
}

/** Like apiGet, but keeps the HTTP status so pages can tell "gone" from "missing". */
export async function apiFetch<T>(path: string, cookie?: string): Promise<{ status: number; data: T | null }> {
	try {
		const res = await fetch(apiBase() + path, { headers: cookie ? { cookie } : {}, signal: AbortSignal.timeout(4000) });
		const body = (await res.json().catch(() => null)) as { data?: T } | null;
		return { status: res.status, data: res.ok ? (body?.data ?? null) : null };
	} catch {
		return { status: 503, data: null };
	}
}
