# File relay

A private uploader with public downloads: upload one file, receive a random UUIDv4 download URL.
Uploaders can choose a lifetime from 1 hour to 30 days (one month), starting
when the upload completes. The default is 1 hour. Downloads do not extend
expiry. In production, only authorized Tailscale devices can upload. Anyone with a valid link can download.
A password-protected dashboard lists active files at `/dashboard`.

## Run with Docker Compose

```sh
cp .env.example .env
# Set DASHBOARD_USERNAME and DASHBOARD_PASSWORD in .env before starting.
docker compose up -d --build
```

Open http://localhost:13006 for the upload page. Set `PUBLIC_BASE_URL` in `.env`
to the public origin when running behind a reverse proxy. The container listens
on port 8080; Compose publishes it only on `127.0.0.1:13006`.

```sh
curl -fsS -F 'file=@test.txt' http://localhost:13006/upload
```

Successful uploads return HTTP 201 and JSON:

```json
{
  "url": "https://relay.infiniter.tech/550e8400-e29b-41d4-a716-446655440000",
  "filename": "test.txt",
  "size": 12,
  "uploaded_at": "2026-09-22T12:00:00Z",
  "expires_at": "2026-09-22T13:00:00Z"
}
```

### Optional link expiry

`POST /upload` accepts an optional multipart text field named `expires_in`.
Its value is a whole number of **seconds**, from **3600** through **2592000**,
inclusive. One month means exactly 30 days. Omitting this field preserves
the existing 1-hour default; no client update is required for old uploads.
Send exactly one `file` and at most one `expires_in`, in either order.
Invalid, empty, out-of-range, or repeated values return HTTP 400 and leave no
published file. Unknown fields and additional files are still rejected.

```sh
# Default lifetime: no extra parameter required.
curl -fsS -F 'file=@test.txt' http://localhost:13006/upload

# Keep the file for one day.
curl -fsS -F 'file=@test.txt' -F 'expires_in=86400' http://localhost:13006/upload

# Keep the file for one month (30 days).
curl -fsS -F 'file=@test.txt' -F 'expires_in=2592000' http://localhost:13006/upload
```

The response schema is unchanged. `expires_at` contains the chosen expiry,
which is persisted in the file's metadata and used by downloads, listings,
and cleanup even after a restart. Existing files retain their stored expiry.
The web uploader and Android share queue hide the duration choices behind
**Set link expiry (optional)**; selecting a duration is never required.
Deploy the updated server before using non-default durations in the new APK.

The `Location` response header also contains the download URL. Opening that URL
in a browser shows the filename, size, expiry, and an explicit **Download file**
button. This page works without JavaScript and gives mobile browsers a download
started by a user tap rather than navigating straight to an attachment. The
button links to `/download/{id}/{filename}`, with the filename URL-encoded.
For `.ipa` packages the page also offers **Save as ZIP**: an IPA is already a ZIP
archive, so this alternative serves identical bytes as `filename.ipa.zip` to
bypass app-package handling. Rename the saved file back to `.ipa` when needed.
This downloads the package; it does not install an iOS app.

Existing direct-download clients such as curl still receive file bytes at the
original UUID URL. HTML is returned only when `Accept` explicitly includes
`text/html`; `?download=1` forces file bytes with any `Accept` header. Range
requests also continue to receive file bytes at the original URL. Downloads use
`Content-Disposition: attachment` with the original filename, including an ASCII
fallback and UTF-8 filename for international names. HEAD requests and byte
ranges are supported. Unknown, expired, and missing files return HTTP 404 on
both the page and download routes.

### Video playback

Video rows in the web and Android dashboards include **Play**, which opens
`/{id}?play=1` in the browser with the file loaded into a video player. The
normal file landing page also offers **Play video**. Copy this player URL to
share playback directly. Downloads keep their existing behavior.

The player streams `/{id}?play=1&stream=1` with a video MIME type and inline
disposition. HEAD and byte ranges support seeking without downloading the full
file first. `?download=1` takes precedence and still forces an attachment.
MP4/M4V, MOV, WebM, OGV/OGG, MKV, AVI, MPEG/MPG, 3GP/3G2, and TS/MTS filenames
are recognized, case insensitively. Playback depends on the browser's format and
codec support; there is no transcoding. The player retains a download fallback.
Every player and stream request checks the existing file expiry and storage;
playback never extends availability. Non-video playback requests return 415.

The shared storage budget is 5 GB including in-progress transfers and a 16 KiB allowance per file for metadata and filesystem overhead. New uploads return HTTP 507 when full. Existing files are preserved until expiry. Filenames are limited to 1024 bytes.

The limit is **200 MB (200,000,000 bytes)** per file, including files exactly at
the limit. Larger files return HTTP 413. Requests must contain exactly one
multipart `file` field, with an optional `expires_in` text field. The full
request has an additional 1 MiB allowance for multipart headers and fields.
At most four uploads are accepted concurrently; additional
uploads return HTTP 503 with `Retry-After: 5`.

## nixpi

The checkout lives at `/home/infiniter/services/file-relay`. Its `.env` contains:

```sh
PUBLIC_BASE_URL=https://relay.infiniter.tech
DASHBOARD_USERNAME=admin
DASHBOARD_PASSWORD=your-password
```

Start and stop manually:

```sh
cd ~/services/file-relay
docker compose up -d --build
docker compose logs -f
docker compose down
```

Keep the application on loopback. It trusts its reverse proxy to restrict
access. The public nginx host in `nix-hosts` permits only GET/HEAD for
downloads, playback and required assets. A separate loopback listener behind
Tailscale Serve checks the account and browser origin. Open the private HTTPS
origin for uploads and the dashboard. Keep `PUBLIC_BASE_URL` on the public
domain so recipients need no Tailscale account.

```sh
curl -fsS -F 'file=@test.txt' https://nixpi.tail6650cb.ts.net:8445/upload
```

Files and metadata live in the `relay-data` Docker volume at `/data`, surviving
container replacement and `docker compose down`. `docker compose down -v`
deletes that volume and all uploads. Only one relay instance should use it.
Expired files are removed every minute and at startup. Expired links stop
working immediately, even before cleanup. Cleanup runs only while the app runs;
after downtime, it removes expired files on the next startup. Incomplete uploads
are removed on error or startup after a crash.

## Dashboard

Open `/dashboard` and sign in using the browser's username/password prompt.
Credentials come from `DASHBOARD_USERNAME` and `DASHBOARD_PASSWORD`; both must
be nonempty or dashboard requests return HTTP 503. Credentials are checked on
every dashboard and `/api/files` request using HTTP Basic authentication.
Use HTTPS outside local development. After changing `.env`, run
`docker compose up -d` to recreate the container with the new credentials.
Browsers remember Basic authentication for the session; close the private
browsing session to clear it when using a shared machine.

The dashboard shows one row per active file, its size, and a live progress bar
for its remaining lifetime. It includes filename search, sorting, copy/download
actions, active file and storage totals, and automatic refresh every 15 seconds.
Expired files disappear immediately from the listing, even before disk cleanup.
Older uploads keep their original expiry; each row uses its stored lifetime.
The uploader's optional expiry control selects the lifetime of new files.

## Web appearance

The upload page and dashboard automatically follow the system/browser light or
dark preference, including changes while the page is open. Shared CSS color
variables in `web/assets/styles/base.css` define the light palette and a
`@media (prefers-color-scheme: dark)` override. `color-scheme: light dark` and
the matching HTML meta tag also adapt native controls and the initial canvas.
No JavaScript listener or saved theme preference is needed.

## Development

The Android Expo app is in [`mobile/`](mobile/README.md). It mirrors the
dashboard and accepts files through Android's **Share → File Relay** action.
See its README for local development and signed APK build instructions.

Go 1.26 or later, standard library only:

```sh
go test -race .
go vet .
node --test web/tests/*.test.js
PUBLIC_BASE_URL=http://localhost:8080 go run .
```

`DATA_DIR` defaults to `./data` outside Docker. `GET /healthz` reports liveness.
Uploads stream to temporary files and become visible only after completion.
The final Docker image is a non-root static Go binary with a read-only root
filesystem and a writable data volume.

## Code layout

| Location | Responsibility |
| --- | --- |
| `main.go`, `config.go`, `server.go` | Entry point, environment validation, server lifecycle and healthcheck |
| `handler.go`, `auth.go`, `assets.go` | Routes, security headers, dashboard authentication and embedded web assets |
| `upload.go`, `retention.go`, `download.go`, `files.go` | Multipart uploads, optional lifetime validation, attachment downloads and active-file API |
| `relay.go`, `storage.go` | Relay state, persisted metadata, startup recovery and expiry cleanup |
| `web/` | HTML and module entry points; feature controllers/views and shared styles in `web/assets/` |
| `mobile/src/` | Expo routes, screen composition, dashboard components, device hooks and services |

Go tests sit alongside the responsibility they exercise. The web code uses
native ES modules without a bundler or dependencies; its module graph is embedded
in the Go binary. Docker excludes the mobile checkout and copies only server
sources and web assets. Root Go checks target this single-package service so
they do not traverse third-party Go snippets under `mobile/node_modules`.
