import type { GalleryItem, GuestbookSettings, GuestbookView, GuestbookEntry, ModerationEntry, Photo, PhotoSession } from '$lib/types';

export type ApiResult<T> = { ok: true; data: T } | { ok: false; message: string; status: number };

export async function call<T>(method: string, path: string, body?: BodyInit, isJson = false, keepalive = false): Promise<ApiResult<T>> {
	try {
		const res = await fetch('/api' + path, {
			method,
			headers: { 'X-Requested-With': 'memora', ...(isJson ? { 'content-type': 'application/json' } : {}) },
			body,
			keepalive
		});
		const json = await res.json().catch(() => null);
		if (!res.ok) return { ok: false, status: res.status, message: json?.error?.message ?? 'Something went wrong. Try again.' };
		return { ok: true, data: json?.data as T };
	} catch {
		return { ok: false, status: 0, message: 'The server is not reachable. Check your connection and try again.' };
	}
}

export type SessionInput = { photoCount: number; countdownSeconds: number; templateSlug?: string; backdropId?: number | null };

export type CompositionRecord = { id: string; mode: string; canvasWidth: number; canvasHeight: number; document: unknown; version: number; updatedAt: string };

export type ShareRecord = { id: string; caption: string; visibility: 'public' | 'private'; expiresAt: string; revokedAt: string | null; createdAt: string; active: boolean; guestbook: GuestbookSettings };

export const studioApi = {
	uploadExport: (id: string, blob: Blob) => {
		const fd = new FormData();
		fd.set('file', blob, blob.type === 'image/png' ? 'result.png' : 'result.jpg');
		return call<{ saved: boolean }>('POST', `/sessions/${id}/composition/export`, fd);
	},
	createShare: (id: string, body: { caption?: string; visibility?: string }) => call<{ share: ShareRecord; token: string }>('POST', `/sessions/${id}/shares`, JSON.stringify(body), true),
	listShares: (id: string) => call<ShareRecord[]>('GET', `/sessions/${id}/shares`),
	updateShare: (id: string, shareId: string, body: { caption?: string; visibility?: string; guestbook?: Partial<GuestbookSettings> }) => call<ShareRecord>('PATCH', `/sessions/${id}/shares/${shareId}`, JSON.stringify(body), true),
	revokeShare: (id: string, shareId: string) => call<{ revoked: boolean }>('DELETE', `/sessions/${id}/shares/${shareId}`),
	getComposition: (id: string) => call<CompositionRecord>('GET', `/sessions/${id}/composition`),
	saveComposition: (id: string, body: { mode: string; document: unknown; baseVersion: number }, keepalive = false) =>
		call<{ version: number }>('PUT', `/sessions/${id}/composition`, JSON.stringify(body), true, keepalive),
	list: () => call<GalleryItem[]>('GET', '/sessions'),
	setTitle: (id: string, title: string) => call<PhotoSession>('PATCH', `/sessions/${id}`, JSON.stringify({ title }), true),
	ownerGuestbook: (id: string) => call<ModerationEntry[]>('GET', `/sessions/${id}/guestbook`),
	ownerDeleteMessage: (id: string, entryId: string) => call<{ deleted: boolean }>('DELETE', `/sessions/${id}/guestbook/${entryId}`),
	create: (input: SessionInput) => call<PhotoSession>('POST', '/sessions', JSON.stringify(input), true),
	get: (id: string) => call<PhotoSession>('GET', `/sessions/${id}`),
	select: (id: string, sel: { templateSlug?: string; backdropId?: number }) => call<PhotoSession>('PATCH', `/sessions/${id}`, JSON.stringify(sel), true),
	remove: (id: string) => call<{ deleted: boolean }>('DELETE', `/sessions/${id}`),
	deletePhoto: (id: string, photoId: string) => call<{ deleted: boolean }>('DELETE', `/sessions/${id}/photos/${photoId}`),
	upload: (id: string, slot: number, blob: Blob) => {
		const fd = new FormData();
		fd.set('slot', String(slot));
		fd.set('file', blob, 'photo.jpg');
		return call<Photo>('POST', `/sessions/${id}/photos`, fd);
	}
};

// The share token is only shown once by the server, so this browser keeps it to show the QR code again.
const shareKey = (sessionId: string) => `memora.share.${sessionId}`;
export function rememberShare(sessionId: string, shareId: string, token: string) {
	try { localStorage.setItem(shareKey(sessionId), JSON.stringify({ shareId, token })); } catch { /* ignore */ }
}
export function recallShare(sessionId: string): { shareId: string; token: string } | null {
	try { return JSON.parse(localStorage.getItem(shareKey(sessionId)) ?? 'null'); } catch { return null; }
}
export function forgetShare(sessionId: string) {
	try { localStorage.removeItem(shareKey(sessionId)); } catch { /* ignore */ }
}

export const guestbookApi = {
	get: (token: string) => call<GuestbookView>('GET', `/guestbooks/${token}`),
	post: (token: string, body: { name: string; message: string; website: string }) => call<GuestbookEntry>('POST', `/guestbooks/${token}/messages`, JSON.stringify(body), true),
	react: (token: string, id: string, emoji: string) => call<{ added: boolean }>('POST', `/guestbooks/${token}/messages/${id}/reactions`, JSON.stringify({ emoji }), true),
	report: (token: string, id: string) => call<{ reported: boolean }>('POST', `/guestbooks/${token}/messages/${id}/report`, '{}', true),
	remove: (token: string, id: string) => call<{ deleted: boolean }>('DELETE', `/guestbooks/${token}/messages/${id}`)
};
