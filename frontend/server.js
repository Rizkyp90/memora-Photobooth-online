// Production entry. It serves the SvelteKit app and also forwards room WebSocket
// connections to the backend, which SvelteKit's own request handling cannot do.
import http from 'node:http';

// SvelteKit rejects request bodies over 512 KB unless told otherwise, which is smaller
// than a single photo. Allow the upload limit plus room for the multipart wrapping.
// The backend still enforces the real limit.
function bodyLimit() {
	const m = /^\s*(\d+)\s*(KB|MB)?\s*$/i.exec(process.env.MAX_UPLOAD_SIZE ?? '10MB');
	const unit = { kb: 1024, mb: 1024 * 1024 }[m?.[2]?.toLowerCase()] ?? 1;
	return (m ? Number(m[1]) * unit : 10 * 1024 * 1024) + 2 * 1024 * 1024;
}
process.env.BODY_SIZE_LIMIT ??= String(bodyLimit());
// Imported after the line above, because the handler reads the limit when it loads.
const { handler } = await import('./build/handler.js');

const port = Number(process.env.PORT ?? 3000);
const host = process.env.HOST ?? '0.0.0.0';
const api = new URL(process.env.API_URL ?? 'http://localhost:8080');
const roomSocket = /^\/api\/rooms\/[A-Za-z0-9]{4,12}\/ws(\?.*)?$/;

const server = http.createServer(handler);

server.on('upgrade', (req, socket) => {
	if (!roomSocket.test(req.url ?? '')) return socket.destroy();

	const upstream = http.request({
		host: api.hostname,
		port: api.port || 80,
		path: req.url,
		method: 'GET',
		// The Host header stays as the browser sent it, so the backend can compare it with Origin.
		headers: { ...req.headers, 'x-forwarded-for': req.socket.remoteAddress ?? '' }
	});

	upstream.on('upgrade', (res, upSocket, head) => {
		const lines = [`HTTP/1.1 101 Switching Protocols`];
		for (const [k, v] of Object.entries(res.headers)) for (const one of [].concat(v ?? [])) lines.push(`${k}: ${one}`);
		socket.write(lines.join('\r\n') + '\r\n\r\n');
		if (head?.length) socket.write(head);
		upSocket.pipe(socket);
		socket.pipe(upSocket);
		const end = () => { socket.destroy(); upSocket.destroy(); };
		socket.on('error', end).on('close', end);
		upSocket.on('error', end).on('close', end);
	});
	// The backend refused (not in the room, room ended): pass the status back and hang up.
	upstream.on('response', (res) => {
		socket.write(`HTTP/1.1 ${res.statusCode} ${res.statusMessage}\r\nConnection: close\r\n\r\n`);
		socket.destroy();
		res.resume();
	});
	upstream.on('error', () => socket.destroy());
	upstream.end();
});

server.listen(port, host, () => console.log(`Listening on http://${host}:${port}`));
