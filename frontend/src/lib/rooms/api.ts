import { call, type ApiResult } from '$lib/studio/api';
import type { Photo } from '$lib/types';

export type RoomStatus = 'waiting' | 'capturing' | 'composing' | 'completed' | 'closed' | 'expired';
export type Person = { id: string; name: string; host: boolean; online: boolean; status: 'waiting' | 'ready' | 'capturing' | 'submitted' | 'completed'; photos: number; isMe: boolean };
export type RoomSnapshot = {
	code: string; capacity: number; photosPerPerson: number; countdownSeconds: number; status: RoomStatus; locked: boolean; composed: boolean; resultReady: boolean;
	expiresAt: string; me: string; isHost: boolean; sessionId: string | null; participants: Person[];
};
export type RoomPreview = { code: string; capacity: number; joined: number; hostName: string; status: RoomStatus; locked: boolean; expiresAt: string; joinable: boolean; reason: string };

const j = (b: unknown) => JSON.stringify(b);
const post = <T>(code: string, path: string, body: unknown = {}) => call<T>('POST', `/rooms/${code}${path}`, j(body), true);

export const roomApi = {
	create: (b: { hostName: string; capacity: number; photosPerPerson: number; countdownSeconds: number }) => call<RoomSnapshot>('POST', '/rooms', j(b), true),
	join: (code: string, displayName: string) => call<RoomSnapshot>('POST', '/rooms/join', j({ code, displayName }), true),
	preview: (code: string) => call<RoomPreview>('GET', `/rooms/${code}/preview`),
	get: (code: string) => call<RoomSnapshot>('GET', `/rooms/${code}`),
	ready: (code: string, ready: boolean) => post<RoomSnapshot>(code, '/ready', { ready }),
	config: (code: string, photosPerPerson: number, countdownSeconds: number) => post<RoomSnapshot>(code, '/config', { photosPerPerson, countdownSeconds }),
	lock: (code: string, locked: boolean) => post<RoomSnapshot>(code, '/lock', { locked }),
	kick: (code: string, participantId: string) => post<RoomSnapshot>(code, '/kick', { participantId }),
	start: (code: string) => post<RoomSnapshot>(code, '/start'),
	submit: (code: string) => post<RoomSnapshot>(code, '/submit'),
	leave: (code: string) => post<{ left: boolean }>(code, '/leave'),
	close: (code: string) => post<{ closed: boolean }>(code, '/close'),
	compose: (code: string) => post<{ sessionId: string }>(code, '/compose'),
	complete: (code: string) => post<RoomSnapshot>(code, '/complete'),
	photos: (code: string) => call<Photo[]>('GET', `/rooms/${code}/photos`),
	upload: (code: string, slot: number, blob: Blob): Promise<ApiResult<Photo>> => {
		const fd = new FormData();
		fd.set('slot', String(slot));
		fd.set('file', blob, 'photo.jpg');
		return call<Photo>('POST', `/rooms/${code}/photos`, fd);
	}
};

export type EndReason = 'closed' | 'expired' | 'kicked' | 'gone';

/**
 * Keeps a live view of the room. State arrives as full snapshots. If the connection
 * drops it retries with a growing delay, and the first message after reconnecting is
 * a fresh snapshot, so nothing is missed. Returns a function that stops everything.
 */
export function connectRoom(code: string, on: { state: (s: RoomSnapshot) => void; connection: (up: boolean) => void; ended: (r: EndReason) => void }): () => void {
	let ws: WebSocket | null = null;
	let stopped = false;
	let attempts = 0;
	let everConnected = false;
	let timer: ReturnType<typeof setTimeout> | undefined;

	const finish = (r: EndReason) => {
		stopped = true;
		on.ended(r);
	};

	function open() {
		if (stopped) return;
		let opened = false;
		ws = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/rooms/${code}/ws`);
		ws.onopen = () => {
			opened = true;
			everConnected = true;
			attempts = 0;
			on.connection(true);
		};
		ws.onmessage = (e) => {
			try {
				const ev = JSON.parse(e.data) as { type: string; room?: RoomSnapshot; reason?: string };
				if (ev.type === 'state' && ev.room) on.state(ev.room);
				else if (ev.type === 'kicked') finish('kicked');
				else if (ev.type === 'closed') finish(ev.reason === 'expired' ? 'expired' : 'closed');
			} catch { /* ignore a malformed message */ }
		};
		ws.onclose = async () => {
			on.connection(false);
			if (stopped) return;
			if (!opened) {
				// Could not connect at all: find out whether the room is still there for us.
				const r = await roomApi.get(code);
				if (!r.ok && r.status === 410) return finish('gone');
				// Once connected, a room that has vanished means the server restarted. Removal is announced first.
				if (!r.ok && r.status === 404) return finish(everConnected ? 'gone' : 'kicked');
			}
			attempts++;
			timer = setTimeout(open, Math.min(10000, 400 * 2 ** attempts));
		};
		ws.onerror = () => ws?.close();
	}
	open();

	return () => {
		stopped = true;
		clearTimeout(timer);
		ws?.close();
	};
}
