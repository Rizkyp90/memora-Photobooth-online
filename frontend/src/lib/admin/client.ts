// Browser side helper for admin calls. The CSRF token comes from the admin layout.
let csrf = '';
export const setCsrf = (token: string) => {
	csrf = token;
};

export type Result<T> = { ok: true; data: T } | { ok: false; message: string };

async function send<T>(method: string, path: string, body?: BodyInit, isJson = false): Promise<Result<T>> {
	try {
		const res = await fetch('/api/admin' + path, {
			method,
			headers: { 'X-CSRF-Token': csrf, ...(isJson ? { 'content-type': 'application/json' } : {}) },
			body
		});
		const json = await res.json().catch(() => null);
		if (!res.ok) return { ok: false, message: json?.error?.message ?? 'Something went wrong. Try again.' };
		return { ok: true, data: json?.data as T };
	} catch {
		return { ok: false, message: 'The server is not reachable. Check your connection and try again.' };
	}
}

export const adminApi = {
	post: <T = unknown>(path: string, body: unknown) => send<T>('POST', path, JSON.stringify(body), true),
	patch: <T = unknown>(path: string, body: unknown) => send<T>('PATCH', path, JSON.stringify(body), true),
	del: (path: string) => send<{ deleted: boolean }>('DELETE', path),
	upload: <T = unknown>(path: string, form: FormData) => send<T>('POST', path, form)
};
