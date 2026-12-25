# Memora

Keep Your Little Moments. An anonymous online photobooth: no accounts, no logins for visitors.

## Status: Phase 7 (memories)

| Area | State |
| --- | --- |
| Gallery, session details, titles, filters, download, delete | Built. API and browser checks passed |
| Guestbook: messages, reactions, settings, report, owner and admin moderation | Built. API and browser checks passed |
| Share page with title and guestbook link | Built |
| Rooms for 2, 4 or 8 people (phase 6) | One API run of a two person room passed after the phase 7 changes. The browser tests with three people were done in phase 6 and not repeated |
| MySQL migrations 0001 to 0005 | Applied to a real MySQL 8.0.46 server (Compose uses 8.4) |
| Docker Compose and the Dockerfiles | Written, **not run** (no Docker daemon in the build sandbox) |
| Real phones and real cameras, several real devices, flaky networks | **Not tested** |
| Retention cleanup job, admin pages for rooms, gallery and settings | **Not built** (phase 8) |

What was run for this phase: `go vet` and unit tests, 85 API checks against MySQL through the production frontend server, 23 browser checks in Chromium with a fake camera (desktop and phone sized), and `npm run check` and `npm run build`.

The Go module proxy was not reachable in the build sandbox, so the backend was built and tested against the Go libraries packaged by Ubuntu 24.04, whose versions may differ from the ones pinned in `go.mod`. Run `go vet ./... && go test ./...` in `backend/` once with the pinned versions.

### Fixed in this phase

* **Uploads over 512 KB failed** on the production frontend server (`node server.js`), because of the SvelteKit default request limit. `server.js` now sets the limit from `MAX_UPLOAD_SIZE`.
* A shared session is kept for 7 days, but its owner's cookie still ended after 24 hours. The cookie is now renewed when a link is created. Sessions shared before this update keep the old cookie.

How rooms work: the host creates a room (2, 4 or 8 people, 1 to 4 photos each, a countdown). Guests join with the code or the invite link and a display name, with no account. Everyone confirms they are ready, the host starts, and each person takes their own photos on their own device. Photos are uploaded over normal HTTP, never through the socket, and each person can retake until they submit. When the last person submits, the host numbers all photos, designs one combined frame in the editor, and sends the result to the room. The socket only carries small state snapshots.

Room design notes:

* **Names and presence live in memory only.** The database stores the room itself (code, size, status, expiry), never display names. A participant is identified by a secret in an HttpOnly cookie, and only its hash is kept.
* **One backend instance.** Live room state is in the process. A restart closes open rooms (the database is told on startup and guests see "This room has ended"). Running several backend replicas would need shared state, which is not built.
* **Reverse proxy.** The room socket needs WebSocket upgrade support. If you put another proxy in front of the site, it must pass the `Upgrade` and `Connection` headers and keep the original `Host` header, because the backend checks that `Origin` matches `Host`.
* **Frontend entry point.** The production container runs `node server.js`, a small wrapper around the SvelteKit build that also forwards `/api/rooms/<code>/ws` to the backend.

## Gallery and guestbook

* The gallery has no account behind it. It lists the sessions whose secret cookie this browser sends, so clearing cookies or switching browsers loses the list.
* A finished picture appears in the gallery after **Save to gallery**, a download, or sharing. A download does not replace the picture while a share link is live.
* The guestbook lives at `/guestbook/<share token>`, so turning a link off or letting it expire closes the guestbook too. Making a new link moves the messages and settings to it.
* Spam protection: 6 messages per 10 minutes per address, 500 per guestbook, no links, no repeated message, and a hidden honeypot field. Addresses are held in memory only.
* Reactions and reports are plain counters. A browser remembers its own to disable the button, which is a courtesy and not a strict limit. The rate limit is the real one.
* Admins hide, delete, or close a whole guestbook at `/admin/guestbooks`. Each action goes to the audit log.

Known gaps:

* Nothing deletes expired data yet (phase 8). Expired sessions are hidden and cannot be opened, but their files and messages stay on disk.
* Room guests do not get the group session in their own gallery, only the host does. Guests download the result in the room.
* The share page does not list participant names, because names are never stored.
* A browser that holds about 200 live sessions at once could exceed the proxy's header limit.
* The live editor shows 720 pixel previews. Exports use the originals.
* If a participant's device drops for a long time while others wait, the host must remove them to continue.

## Run it

```sh
cp .env.example .env
# edit .env: set strong values for MYSQL_*, ADMIN_PASSWORD and SESSION_SECRET
#   openssl rand -base64 48
docker compose up -d --build
docker compose ps
docker compose logs -f
docker compose down          # stops containers, keeps all data
```

Open http://localhost:3000 and the admin at http://localhost:3000/admin.
Never run `docker compose down -v` unless you want to erase the database and every photo.

`APP_ENV=production` refuses to start with the example secrets. For a local trial set `APP_ENV=development`.

Backend note: the first build runs `go mod tidy` to create `go.sum`. Run `go mod tidy` in `backend/` once and commit the result for reproducible builds.

## Admin credentials

There is exactly one admin, defined by `ADMIN_USERNAME` and either `ADMIN_PASSWORD` or `ADMIN_PASSWORD_HASH` (bcrypt) in `.env`. To change it, edit `.env` and run `docker compose up -d backend`. Changing `SESSION_SECRET` signs everyone out. Login is limited to 5 attempts per 15 minutes, sessions last 8 hours, cookies are HttpOnly and SameSite Strict, and state changing admin calls need an `X-CSRF-Token` header.

## Privacy model

* No user table, no profiles, no emails, no passwords for visitors.
* A photo session is identified by a random id plus a secret token held in an HttpOnly, SameSite Strict cookie (`ms_<id>`, path `/api`). Only the token hash is stored. State changing calls also need an `X-Requested-With: memora` header. Photos are re-encoded on upload, which removes EXIF data such as location.
* Request logs omit IP addresses. The rate limiter keeps addresses in memory only.
* Retention defaults: sessions 24 hours, shared results 7 days, rooms 60 minutes idle. They are stored in `system_settings` and can be set in `.env` before first start. The cleanup job that enforces them is **phase 8 and not built yet**, so nothing expires automatically today.

## Layout

```
frontend/   SvelteKit (Svelte 5, Tailwind 4, adapter-node). Proxies /api to the backend.
backend/    Go + Gin. cmd/, internal/{config,database,handlers,services,repositories,middleware,router,websocket}
            migrations/ holds embedded SQL, applied on startup under a MySQL advisory lock.
docker/mysql/conf.d/   MySQL settings (UTC, utf8mb4)
scripts/    backup.sh and restore.sh
docs/       design-system.md, API.md
```

Storage uses two named volumes: `photo_data` (user photos, compositions, thumbnails) and `asset_data` (admin managed assets). They are separate on purpose, so deleting expired user content can never touch admin assets. To use host folders instead, replace the volume lines in `compose.yaml` with bind mounts and `chown 10001:10001` the folders.

## Backup and restore

```sh
./scripts/backup.sh            # writes backups/<timestamp>/{database.sql,photo_data.tar.gz,asset_data.tar.gz}
./scripts/restore.sh backups/<timestamp>
```

## Updating without losing photos

```sh
git pull
docker compose up -d --build   # volumes are kept, new migrations apply automatically
```

Take a backup first.

## Tests

```sh
cd backend && go vet ./... && go test ./...
cd frontend && npm run check && npm run build
```

## Development without Docker

```sh
cd frontend && npm ci && npm run dev      # needs API_URL pointing at a running backend
cd frontend && npm run check && npm run build
```

## Version notes

* The frontend uses SvelteKit 3 and Vite 8, which changed several APIs (config in `vite.config.ts`, `Handle` from `@sveltejs/kit/hooks`). TypeScript is pinned to 6 because Kit 3 requires 6 or 7.1.
* `$lib` is provided through the deprecated `alias` option and should move to `#lib` subpath imports later.
* Env names differ slightly from the brief: `PHOTO_RETENTION_HOURS` and `SHARE_RETENTION_DAYS` replace `PHOTO_RETENTION_DAYS`, because the default of 24 hours is not a whole number of days.
