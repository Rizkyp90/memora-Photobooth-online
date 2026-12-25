export type CameraProblem = 'insecure' | 'unsupported' | 'denied' | 'notfound' | 'busy' | 'other';

export class CameraError extends Error {
	constructor(public problem: CameraProblem) {
		super(problem);
	}
}

export const problemText: Record<CameraProblem, { title: string; body: string }> = {
	insecure: { title: 'This page is not secure', body: 'Browsers only allow camera access on secure pages. Open Memora with https, or use localhost while testing.' },
	unsupported: { title: 'Camera not supported', body: 'This browser cannot use the camera for web pages. Try a recent version of Chrome, Safari, Firefox or Edge.' },
	denied: { title: 'Camera access is blocked', body: 'Allow the camera for this site from the lock icon in the address bar or in your browser settings, then try again.' },
	notfound: { title: 'No camera found', body: 'Memora could not find a camera on this device. Connect one and try again.' },
	busy: { title: 'The camera is in use', body: 'Another app or browser tab is using the camera. Close it and try again.' },
	other: { title: 'The camera could not start', body: 'Something went wrong while starting the camera. Reload the page and try again.' }
};

function classify(e: unknown): CameraProblem {
	const name = (e as DOMException)?.name;
	if (name === 'NotAllowedError' || name === 'SecurityError' || name === 'PermissionDeniedError') return 'denied';
	if (name === 'NotFoundError' || name === 'DevicesNotFoundError') return 'notfound';
	if (name === 'NotSupportedError') return 'unsupported';
	if (name === 'NotReadableError' || name === 'TrackStartError' || name === 'AbortError') return 'busy';
	return 'other';
}

export async function openCamera(facing: 'user' | 'environment'): Promise<MediaStream> {
	if (!window.isSecureContext) throw new CameraError('insecure');
	if (!navigator.mediaDevices?.getUserMedia) throw new CameraError('unsupported');
	try {
		return await navigator.mediaDevices.getUserMedia({
			video: { facingMode: { ideal: facing }, width: { ideal: 1280 }, height: { ideal: 960 } },
			audio: false
		});
	} catch (e) {
		if ((e as DOMException)?.name === 'OverconstrainedError') {
			try {
				return await navigator.mediaDevices.getUserMedia({ video: true, audio: false });
			} catch (e2) {
				throw new CameraError(classify(e2));
			}
		}
		throw new CameraError(classify(e));
	}
}

export function stopStream(stream: MediaStream | null) {
	stream?.getTracks().forEach((t) => t.stop());
}

/** Draws the current video frame. With mirror on, the saved photo matches what the person saw. */
export function captureFrame(video: HTMLVideoElement, mirror: boolean): Promise<Blob> {
	const scale = Math.min(1, 1920 / Math.max(video.videoWidth, video.videoHeight));
	const w = Math.round(video.videoWidth * scale);
	const h = Math.round(video.videoHeight * scale);
	const canvas = document.createElement('canvas');
	canvas.width = w;
	canvas.height = h;
	const ctx = canvas.getContext('2d');
	if (!ctx) return Promise.reject(new Error('Canvas is not available'));
	if (mirror) {
		ctx.translate(w, 0);
		ctx.scale(-1, 1);
	}
	ctx.drawImage(video, 0, 0, w, h);
	return new Promise((resolve, reject) => canvas.toBlob((b) => (b ? resolve(b) : reject(new Error('Capture failed'))), 'image/jpeg', 0.92));
}

/** A short synthesized click, so no audio file is needed. Created on a user gesture. */
export function createShutter() {
	let ctx: AudioContext | null = null;
	return {
		prepare() {
			try {
				ctx ??= new AudioContext();
				void ctx.resume();
			} catch {
				ctx = null;
			}
		},
		play() {
			if (!ctx) return;
			const len = Math.floor(ctx.sampleRate * 0.09);
			const buf = ctx.createBuffer(1, len, ctx.sampleRate);
			const data = buf.getChannelData(0);
			for (let i = 0; i < len; i++) data[i] = (Math.random() * 2 - 1) * Math.pow(1 - i / len, 3);
			const src = ctx.createBufferSource();
			src.buffer = buf;
			const gain = ctx.createGain();
			gain.gain.value = 0.5;
			src.connect(gain).connect(ctx.destination);
			src.start();
		}
	};
}
