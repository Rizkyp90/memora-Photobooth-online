# API

All responses use `{ "data": ... }` or `{ "error": { "code", "message" } }`. The browser reaches the API through the frontend at `/api/*`.
Admin routes need the session cookie. State changing admin requests also need the `X-CSRF-Token` returned by login or `/api/admin/me`.

## Public

| Method and path | Purpose |
| --- | --- |
| GET /api/health | Database ping. 200 or 503 |
| GET /api/public/settings | Branding, retention, room and upload limits, accepted image formats, default link visibility and maintenance state |
| GET /api/categories?kind= | Active categories. kind: template, backdrop, sticker, font, frame |
| GET /api/backdrops?category=&q= | Active backdrops, each with `imageUrl` and `thumbnailUrl` |
| GET /api/stickers?category=&q= | Active stickers. `q` matches title and tags |
| GET /api/fonts | Active fonts with `fileUrl` |
| GET /api/filters | Active filter presets with `params` and `defaultIntensity` |
| GET /api/frames | Active frames with slots |
| GET /api/templates?category= | Published templates with frame, backdrop URL and decorative stickers |
| GET /api/templates/:slug | One published template |
| GET /api/assets/:id/file | Admin managed file. Immutable, cacheable. Storage paths are never exposed |

## Photo sessions (anonymous)

A session is created with `POST /api/sessions` and the response sets an HttpOnly cookie `ms_<id>` (SameSite Strict, path `/api`) that proves access. The token is never in a response body or a URL. All other session routes need that cookie, and a missing session, a wrong cookie and an expired session all answer 404. State changing calls need the header `X-Requested-With: memora`.

| Method and path | Purpose |
| --- | --- |
| POST /api/sessions | Body `{photoCount 1 to 4, countdownSeconds 3, 5 or 10, templateSlug?, backdropId?}`. A template decides the photo count. Limited to 20 per 10 minutes |
| GET /api/sessions | The gallery: every session this browser holds a cookie for that has at least one photo, newest first. `{id, kind, mode, title, createdAt, expiresAt, photoCount, finished, shared, previewUrl}` |
| GET /api/sessions/:id | Session with its photos |
| PATCH /api/sessions/:id | Body `{templateSlug?, backdropId?, title?}`. An empty value or id 0 clears. Titles are at most 80 characters. The template must be published and have exactly the session's photo count |
| DELETE /api/sessions/:id | Deletes the session, its photos and their files immediately |
| POST /api/sessions/:id/photos | Multipart `slot`, `file`. Replaces the photo in that slot and deletes the old files. Limited to 80 per 10 minutes |
| DELETE /api/sessions/:id/photos/:photoId | Removes one photo |
| GET /api/sessions/:id/photos/:photoId/file?variant=preview or original | The image. `original` is sent as a download |

| GET /api/sessions/:id/composition | The saved design: `{mode, canvasWidth, canvasHeight, document, version}`. 404 until the first save |
| PUT /api/sessions/:id/composition | Body `{mode, document, baseVersion}`. `baseVersion` 0 creates it. Any other value must equal the stored version or the answer is 409 (changed elsewhere). Returns `{version}`. Body at most 512 KB |

The design document is JSON (`version 1`, canvas size, background and a list of `photo`, `sticker` and `text` items). It refers to photos, stickers and backdrops by id and never contains pixels. The server checks size limits, at most 150 items, unique safe ids, finite bounded coordinates, text length, and that every photo belongs to the session.

| POST /api/sessions/:id/composition/export | Multipart `file`: the finished PNG or JPEG rendered by the browser (at most 6000 pixels a side and 30 megapixels, within `MAX_UPLOAD_SIZE`). Stores it plus a 900 pixel preview and replaces any earlier export |
| GET /api/sessions/:id/composition/export?variant=preview or full&download=1 | The owner's copy of the export |
| POST /api/sessions/:id/shares | Body `{caption?, visibility? public or private}`. Needs an export. Returns `{share, token}`. The token is shown once and only its hash is stored. A new link turns off earlier ones and moves the session expiry out to the link's expiry |
| GET /api/sessions/:id/shares | The shares of this design (no tokens) |
| PATCH /api/sessions/:id/shares/:shareId | Change `caption`, `visibility` or `guestbook {enabled?, public?, allowAnonymous?, acceptingMessages?}` |
| GET /api/sessions/:id/guestbook | All messages for the owner, with `hidden` and `reports` |
| DELETE /api/sessions/:id/guestbook/:messageId | Delete a message |
| DELETE /api/sessions/:id/shares/:shareId | Turn a link off |

## Public share links

| Method and path | Purpose |
| --- | --- |
| GET /api/shares/:token | `{title, guestbook, caption, visibility, createdAt, expiresAt, imageUrl, previewUrl}`. 404 unknown, 410 expired or turned off, 403 private (unless the viewer holds the session cookie). Limited to 240 per minute |
| GET /api/shares/:token/image?variant=preview or full&download=1 | The image. Storage paths are never exposed |

Uploads must be PNG, JPEG or WebP (at most 6000 pixels a side and 24 megapixels), and only formats that are enabled in Admin settings are accepted. They are re-encoded as JPEG, the stored original is at most 2400 pixels on its longest side, and a 720 pixel preview is made.

While maintenance mode is on, every state changing request outside `/api/admin` answers 503 with code `maintenance`. Reads, the health check and the admin API keep working.

## Guestbook

Reached with the share token. It follows the link: 410 when the link is off or expired, 403 when the link is private (except for the owner), 404 when the guestbook is off or closed by an admin. State changing calls need `X-Requested-With: memora`.

| Method and path | Purpose |
| --- | --- |
| GET /api/guestbooks/:token | Settings, `isOwner`, and `entries`. A private guestbook returns no entries to visitors |
| POST /api/guestbooks/:token/messages | Body `{name, message, website}`. `website` must be empty. Name up to 40, message up to 500 characters, no links. 6 per 10 minutes |
| POST /api/guestbooks/:token/messages/:messageId/reactions | Body `{emoji}`: heart, laugh, love, party or clap. 60 per 10 minutes |
| POST /api/guestbooks/:token/messages/:messageId/report | Body `{}`. 10 per 10 minutes |
| DELETE /api/guestbooks/:token/messages/:messageId | Owner only |

## Rooms (anonymous, in memory)

A participant proves who they are with the cookie `mp_<CODE>` (HttpOnly, SameSite Strict, path `/api`), set when they create or join. State changing calls need the header `X-Requested-With: memora`. A room that has closed or expired answers 410. Someone who is not in the room, or was removed, gets 404. Room codes are 8 characters from an alphabet without 0, O, 1 and I.

| Method and path | Who | Purpose |
| --- | --- | --- |
| POST /api/rooms | anyone | Body `{hostName, capacity 2/4/8, photosPerPerson 1 to 4, countdownSeconds 3/5/10}`. Returns the host's snapshot. Also sets the host's session cookie so the host can open the editor. 10 per 10 minutes |
| GET /api/rooms/:code/preview | anyone | `{capacity, joined, hostName, status, locked, joinable, reason}` |
| POST /api/rooms/join | anyone | Body `{code, displayName}`. Refused when full, locked, started or over. Names are unique in a room, case insensitive |
| GET /api/rooms/:code | member | The room as that person sees it |
| GET /api/rooms/:code/ws | member | WebSocket. Server messages: `state` (a full snapshot), `kicked`, `closed`. The first message is the current snapshot. The browser only sends keepalives |
| POST /api/rooms/:code/ready | guest | `{ready}` while waiting |
| POST /api/rooms/:code/config, /lock | host | Settings and lock. Changing settings clears everyone's ready state |
| POST /api/rooms/:code/kick | host | `{participantId}` |
| POST /api/rooms/:code/start | host | Needs 2 or more people, everyone online and ready |
| POST /api/rooms/:code/photos | member | Multipart `slot`, `file`. Taking a slot again replaces it. Not allowed after submitting |
| GET /api/rooms/:code/photos, /photos/:id/file | member | Their own photos only |
| POST /api/rooms/:code/submit | member | Locks their photos. Sending it twice is harmless. When everyone has submitted the room moves to `composing` |
| POST /api/rooms/:code/compose | host | Numbers all photos in order and returns `{sessionId}` for the editor |
| POST /api/rooms/:code/complete | host | Needs a saved final image (upload it with `POST /api/sessions/:id/composition/export`). Everyone can then read the result |
| GET /api/rooms/:code/result?variant=preview or full&download=1 | member | The finished image, once completed |
| POST /api/rooms/:code/leave, /close | guest, host | Leave, or close the room for everyone |

Room status: `waiting`, `capturing`, `composing`, `completed`, `closed`, `expired`. Person status: `waiting`, `ready`, `capturing`, `submitted`, `completed`, with `online` reported separately (shown as "Disconnected" when false).

## Admin

| Method and path | Purpose |
| --- | --- |
| POST /api/admin/login | Body `{username, password}`. Limited to 5 attempts per 15 minutes |
| POST /api/admin/logout | Revokes the session |
| GET /api/admin/me, GET /api/admin/overview | Identity and dashboard numbers, recent sessions, popular templates, cleanup time and maintenance state |
| GET /api/admin/rooms | `{live: [...], recent: [...]}`. Live rooms include participants and their presence, taken from memory |
| POST /api/admin/rooms/:code/close | Ends a live room for everyone, or marks an already ended row closed |
| GET /api/admin/gallery?filter=all, solo, group, finished or expired | Newest 100 stored sessions with photo count, bytes, live share count, plus `storage` totals |
| GET /api/admin/storage | Disk usage only |
| DELETE /api/admin/gallery/:id | Deletes a session, its photos, exports and share links, and their files. Catalog assets are untouched |
| GET, PATCH /api/admin/settings | Branding, retention in hours and days, room expiry, room capacity, upload bytes, accepted formats, default link visibility, maintenance. Every value is range checked |
| GET /api/admin/cleanup | Last cleanup report and what the next pass would remove |
| POST /api/admin/cleanup/run | Runs one retention pass now and returns `{sessions, files, rooms, shares, errors}` |
| GET /api/admin/guestbook/messages?filter=all, reported or hidden | Latest 200 messages |
| PATCH /api/admin/guestbook/messages/:messageId | Body `{hidden}`. Restoring also clears reports |
| DELETE /api/admin/guestbook/messages/:messageId | Delete a message |
| POST /api/admin/guestbook/links/:shareId/block | Body `{blocked}`. Closes the guestbook of that picture for all of its links |
| GET, POST /api/admin/categories, PATCH, DELETE /api/admin/categories/:id | Categories |
| GET, POST /api/admin/backdrops, PATCH, DELETE .../:id | POST is multipart: `file`, `title`, `description`, `categoryId`, `isActive` |
| GET, POST /api/admin/stickers, PATCH, DELETE .../:id | POST is multipart: `file`, `title`, `tags` (comma separated), `categoryId`, `isActive` |
| GET, POST /api/admin/fonts, PATCH, DELETE .../:id | POST is multipart: `file`, `family`, `category`, `isActive` |
| GET, POST /api/admin/filters, PATCH, DELETE .../:id | JSON: `title`, `params` (object), `defaultIntensity` 0 to 100, `sortOrder`, `isActive` |
| GET, POST /api/admin/frames, PATCH, DELETE .../:id | JSON with `slots` (1 to 12, inside the canvas). Deleting a frame unpublishes templates that use it |
| GET, POST /api/admin/templates, PATCH, DELETE .../:id | JSON. Publishing requires a frame. `elements` are decorative stickers with `props` x, y, size as canvas fractions |

Uploads are checked by content, not by file name: PNG, JPEG or WebP for images (at most 8000 pixels a side), WOFF2, WOFF, TTF or OTF for fonts, and the size limit from `MAX_UPLOAD_SIZE`. SVG is rejected on purpose. Backdrops wider than 480 pixels get a JPEG thumbnail.

Errors: 400 invalid input, 401 not signed in, 403 missing CSRF token, 404 not found, 409 duplicate or still in use, 413 file too large, 429 too many login attempts.
