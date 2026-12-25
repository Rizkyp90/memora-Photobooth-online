# Memora

Keep Your Little Moments. An anonymous online photobooth: no accounts and no logins for visitors.

## Status: Phase 8 (production readiness), final phase

| Area | State |
| --- | --- |
| Landing, templates, solo booth, editor, strips, Polaroid, sharing, QR, gallery, guestbook | Built in phases 1 to 7 |
| LDR rooms for 2, 4 or 8 people with WebSocket presence | Built in phase 6, rechecked through the API after the phase 8 changes |
| Retention cleanup: sessions, photos, exports, share links and rooms, including files | Built. Runs on startup and on an interval, and can be run by hand from Settings |
| Admin rooms, admin gallery, admin settings, dashboard extras | Built and exercised against the running Compose stack |
| Admin catalog: categories, backdrops, stickers, frames, templates, filters, fonts | Built in phase 2 |
| MySQL 8.4, migrations 0001 to 0005, seed data | Applied by the backend on startup |
| Docker Compose, Dockerfiles, health checks, volumes | Built and running with `docker compose up -d --build` |
| Backend unit tests, `go vet`, frontend `svelte-check`, production build | Pass |
| 42 API checks across the stack | Pass against the running Compose stack |
| Browser check of the admin screens | Pass (Chromium, desktop viewport) |
| Real phones, real cameras, several devices, flaky networks | Not tested in this environment |

## What phase 8 added

* **Retention cleanup** (`backend/internal/services/cleanup.go`). In order it removes expired sessions with their photos, exports and files; then revoked or expired share links (their guestbook entries go with them); then rooms whose row expired at least ten minutes ago and which hold no live state. Every step is idempotent, batches its deletes, and never touches an active session or an admin asset. Each run is recorded in `system_settings` (`cleanup_last_run`, `cleanup_last_report`) and shown on the dashboard.
* **Admin rooms** (`/admin/rooms`). Live rooms with participants and presence come from memory; recent rooms come from the database. Closing a room tells everyone in it over the socket and is written to the audit log.
* **Admin gallery** (`/admin/gallery`). Newest 100 sessions with real photo count, bytes, live share count, expiry, and filters for solo, group, finished and expired. Deleting a session removes its rows, files, links and guestbook in one action. Disk usage walks the two storage roots; admin assets are counted separately.
* **Admin settings** (`/admin/settings`). Branding, photo retention, share retention, room idle expiry, largest room, upload limit, accepted image formats, default link visibility and maintenance mode. Values are range checked on the server. The cleanup card shows what the next pass would remove and can run one pass immediately.
* **Dashboard**. Popular templates by use count, the five newest sessions, stored session count, sessions waiting for cleanup, last cleanup time, and a maintenance banner.
* **Maintenance mode**. Visitor state changing requests answer 503 until it is turned off. Reads, the health endpoint and the admin API keep working, so the setting can always be undone.
* **Upload format setting enforced** in the photo pipeline, not only in the browser.

## Verified in this phase

* `gofmt`, `go vet ./...` and `go test ./...` in `backend/`: unit tests for settings validation, upload formats, admin room listing and closing.
* `npm run check` reports 0 errors and 0 warnings, and `npm run build` succeeds.
* 42 API checks run through the production frontend against the Compose stack: admin login and CSRF, every admin section, settings round trip and bounds, maintenance blocking and recovery, session create, photo upload, refused uploads, composition save, export upload, share create, both share image variants, guestbook post and read, owner gallery, admin room close, retention cleanup removing rows and files, cleanup idempotence, and unauthenticated admin refusal.
* Browser check of `/admin`, `/admin/settings`, `/admin/rooms` and `/admin/gallery` with a real login.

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

## Admin credentials

There is exactly one admin, defined by `ADMIN_USERNAME` and either `ADMIN_PASSWORD` or `ADMIN_PASSWORD_HASH` (bcrypt) in `.env`. To change the password, edit `.env` and run `docker compose up -d backend`. Changing `SESSION_SECRET` signs everyone out. Login is limited to 5 attempts per 15 minutes, sessions last `ADMIN_SESSION_HOURS` (default 8), cookies are HttpOnly and SameSite Strict, and state changing admin calls need an `X-CSRF-Token` header.

## Privacy and retention

* No user table, no profiles, no emails, no passwords for visitors.
* A photo session is identified by a random id plus a secret token held in an HttpOnly, SameSite Strict cookie (`ms_<id>`, path `/api`). Only the token hash is stored. State changing calls also need an `X-Requested-With: memora` header. Photos are re-encoded on upload, which removes EXIF data such as location.
* Room display names and presence live in backend memory only and are gone when the room ends.
* Request logs omit IP addresses. Rate limiter keys stay in memory.
* Defaults: sessions 24 hours, shared results 7 days, rooms 60 minutes idle, cleanup every 60 minutes. Environment values seed the database on first start; after that the admin settings page is the source of truth.
* Admins can shorten retention at any time. The next cleanup pass (or the run button) applies it to content that is already expired. Cleanup never touches active sessions or admin assets.

## Layout

```
frontend/   SvelteKit (Svelte 5, Tailwind 4, adapter-node). Proxies /api to the backend.
backend/    Go + Gin. cmd/, internal/{config,database,handlers,services,repositories,middleware,router,rooms,websocket}
            migrations/ holds embedded SQL, applied on startup under a MySQL advisory lock.
            backend/Dockerfile is the backend image used by compose.
docker/mysql/conf.d/   MySQL settings (UTC, utf8mb4)
scripts/    backup.sh and restore.sh
docs/       design-system.md, API.md
```

Storage uses two named volumes: `photo_data` (user photos and finished images) and `asset_data` (admin managed assets). They are separate on purpose, so deleting expired user content can never touch admin assets. To use host folders instead, replace the volume lines in `compose.yaml` with bind mounts and `chown 10001:10001` the folders.

## Backup and restore

```sh
./scripts/backup.sh            # writes backups/<timestamp>/{database.sql,photo_data.tar.gz,asset_data.tar.gz}
./scripts/restore.sh backups/<timestamp>
```

Both scripts assume the Compose project name `memora` and should be run from the repository root with the stack up. `mysqldump` uses `--single-transaction`, so the database copy is consistent while people use the site.

## Updating without losing photos

```sh
git pull
docker compose up -d --build   # volumes are kept, new migrations apply automatically
```

Take a backup first.

## Deployment behind a proxy

The site is designed to sit behind a reverse proxy that forwards to the frontend on port 3000. The room socket (`/api/rooms/<code>/ws`) needs WebSocket upgrade support and the original `Host` header, because the backend checks that `Origin` matches it. Set `APP_URL` to the public origin so cookies become Secure under HTTPS. Only networks listed in `TRUSTED_PROXIES` may supply the client address.

## Tests

With Go and Node installed:

```sh
cd backend && go vet ./... && go test ./...
cd frontend && npm ci && npm run check && npm run build
```

Without them, in containers:

```sh
docker run --rm -v "$PWD/backend":/src -w /src golang:1.23-alpine sh -c 'go vet ./... && go test ./...'
docker run --rm -v "$PWD/frontend":/app -w /app node:22-alpine sh -c 'npm ci && npm run check && npm run build'
```

## Development without Docker

```sh
cd frontend && npm ci && npm run dev      # needs API_URL pointing at a running backend
cd frontend && npm run check && npm run build
```

## Known gaps

* One backend instance only. Live rooms are held in process memory, so a restart closes open rooms; a second replica would need shared room state, which is not built.
* The gallery is tied to the browser. Clearing cookies or switching browsers loses the list of past sessions, by design for anonymous use.
* Room guests do not get the group session in their own gallery; only the host does. Guests download the result in the room.
* Names used in rooms are never stored, so share pages cannot list participants.
* The live editor shows 720 pixel previews; exports use the originals.
* If a participant's device drops for a long time while others wait, the host must remove them to continue.
* A browser holding about 200 live sessions at once could exceed a proxy's header limit.
* Storage is local only. An S3 adapter would implement the same `Store` interface in `internal/storage`.
* Real devices and cameras were not exercised here.

## Version notes

* The frontend uses SvelteKit 3 and Vite 8, which changed several APIs (config in `vite.config.ts`, `Handle` from `@sveltejs/kit/hooks`). TypeScript is pinned to 6 because Kit 3 requires 6 or 7.1.
* `$lib` is provided through the deprecated `alias` option and should move to `#lib` subpath imports later.
* Env names differ slightly from the brief: `PHOTO_RETENTION_HOURS` and `SHARE_RETENTION_DAYS` replace `PHOTO_RETENTION_DAYS`, because the default of 24 hours is not a whole number of days.
