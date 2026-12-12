# jobtrack

**Tracks your job applications straight from Gmail.** Sync job-related email, let jobtrack classify it (applied, interview, offer, rejected), and see your whole pipeline in one place. Self-hosted, with no account and no cloud.

> **Privacy:** jobtrack runs on your machine and stores everything in a local SQLite file. Gmail access is read-only and the refresh token is encrypted at rest. Your email never leaves your machine, except for the excerpts you choose to send to an LLM provider you configure (optional; a local model keeps everything on-device).

<p align="center">
  <img src="docs/screenshots/applications-light.png" alt="jobtrack applications page, light mode" width="49%">
  <img src="docs/screenshots/applications-dark.png" alt="jobtrack applications page, dark mode" width="49%">
</p>

*Screenshots use the built-in fictional demo data.*

## Try it in 30 seconds (no Gmail needed)

Demo mode loads a throwaway database of made-up applications. Gmail sync and LLM actions are switched off, so nothing can touch a real mailbox.

```bash
docker compose -f docker-compose.demo.yml up --build
```

Open [http://localhost:8080](http://localhost:8080). Without Docker (needs Go and Node):

```bash
cd web && npm install && npm run build && cd ..
make demo        # same as: DEMO_MODE=1 DB_PATH=./data/demo.db go run ./cmd/jobtrack
```

Demo mode refuses to seed a database that already holds a real Gmail account, so keep it on its own `DB_PATH`.

**Stack:** Go (Gin, SQLite, Goose) · React (Vite, Tailwind, TanStack Query) · Gmail OAuth + API

## Features

- **Gmail OAuth** — Read-only access (`gmail.readonly`), encrypted refresh tokens in SQLite
- **Sync** — Full sync (90-day window) and incremental sync via Gmail History API; manual **Sync now** from the UI
- **Classification** — Regex rules for applied, rejection, interview, offer, recruiter outreach; filters for LinkedIn noise and weak rejections
- **Applications** — One home page with status filters, a "needs attention" list (replies owed, upcoming interviews), a "Ghosted" filter for applications with no reply in 14 days, sorting by activity or applied date, and a detail view with timeline and messages
- **Optional LLM review** — Re-check classification and company/role extraction with any OpenAI-compatible model (local or hosted)
- **Light and dark themes**
- **Manual cleanup** — Split a message into its own application, remove unrelated mail, delete a listing (ignored messages are not re-grouped on sync)
- **Settings** — Gmail search query, sync interval (stored in DB), classification rules CRUD
- **Stats** — Totals, response rate, counts by status

## Set up Google OAuth (one time)

jobtrack reads your mailbox through the Gmail API, so you create your own free OAuth client in Google Cloud. Nothing is shared with anyone else, and the app stays in "Testing" mode for personal use.

1. **Create a project.** Open the [Google Cloud console](https://console.cloud.google.com/), click the project picker, then **New project**. Name it anything (for example `jobtrack`).
2. **Enable the Gmail API.** Go to **APIs & Services → Library**, search for **Gmail API** and click **Enable**.
3. **Configure the consent screen.** Go to **APIs & Services → OAuth consent screen** (shown as **Google Auth Platform** in newer consoles) and click **Get started**.
   - App name: `jobtrack`. User support email: your address.
   - Audience: **External**. Contact email: your address. Accept the policy and create.
4. **Add the Gmail scope.** Open **Data Access** (or **Scopes** on the older screen), click **Add or remove scopes**, search for `gmail.readonly` (`https://www.googleapis.com/auth/gmail.readonly`), tick it, then save. jobtrack only needs read access.
5. **Add yourself as a test user.** Open **Audience** (or **Test users** on the older screen), make sure the publishing status is **Testing**, click **Add users**, enter the Gmail address you want to track, and save. Only addresses on this list can sign in while the app is in Testing mode, and Google allows up to 100.
6. **Create the OAuth client.** Go to **Clients** (or **Credentials → Create credentials → OAuth client ID**) and choose:
   - Application type: **Web application**
   - Name: `jobtrack`
   - **Authorized redirect URIs:** add `http://localhost:8080/auth/callback`
   - If you run it somewhere else, also add that exact URL, for example `https://jobtrack.example.com/auth/callback`. It must match `GOOGLE_REDIRECT_URL` character for character, including `http` or `https` and the port.
7. **Copy the credentials.** Click **Create** and copy the **Client ID** and **Client secret** into `.env` as `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`. Treat the secret like a password and never commit it.

**What to expect in Testing mode**

- On first sign-in Google shows **"Google hasn't verified this app"**. That is normal for your own project. Click **Advanced → Go to jobtrack (unsafe)** and continue, since you wrote the app and own the project.
- Google expires refresh tokens for apps in Testing mode after **7 days**. When sync stops with an authorization error, click **Connect Gmail** again. Publishing the app removes the limit, but Google then requires verification for the `gmail.readonly` scope, which is usually not worth it for personal use.

| Error | Cause and fix |
|-------|---------------|
| `redirect_uri_mismatch` | The redirect URI in the Cloud console differs from `GOOGLE_REDIRECT_URL`. Make them identical. |
| `access_denied` / "app not verified" and no way past it | Your address is not in the **Test users** list. Add it in step 5. |
| `invalid_grant` or sync stops after about a week | Testing-mode token expired. Reconnect Gmail. |
| "Gmail API has not been used in project…" | Enable the Gmail API in step 2, wait a minute and retry. |

## Prerequisites

- Go **1.27+**
- Node.js **20+** (for the web UI in dev)
- A [Google Cloud](https://console.cloud.google.com/) project with **Gmail API** enabled and an **OAuth 2.0 Web client** ([setup steps](#set-up-google-oauth-one-time))
- Authorized redirect URI: `http://localhost:8080/auth/callback` (dev). See [Set up Google OAuth](#set-up-google-oauth-one-time) for the full steps, including adding yourself as a test user

## Quick start

Run the backend and frontend in **two terminals**. Steps below are the same on all platforms; only shell syntax differs.

### 1. Clone and configure

<details>
<summary><strong>Windows</strong> (PowerShell)</summary>

```powershell
cd path\to\jobtrack
Copy-Item .env.example .env
notepad .env
```

Generate `TOKEN_ENC_KEY` and `SESSION_SECRET` (run twice, paste into `.env`):

```powershell
[Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Maximum 256 }))
```

Or, if [OpenSSL](https://slproweb.com/products/Win32OpenSSL.html) is on your `PATH`:

```powershell
openssl rand -base64 32
```

</details>

<details>
<summary><strong>Linux &amp; macOS</strong></summary>

```bash
cd path/to/jobtrack
cp .env.example .env
${EDITOR:-nano} .env
```

Generate secrets (run twice):

```bash
openssl rand -base64 32
```

</details>

Fill in Google OAuth values in `.env` (see [Environment variables](#environment-variables)).

**Never commit `.env` or `data/`** — they are in `.gitignore`.

### 2. Backend

From the repository root:

| Platform | Command |
|----------|---------|
| **Windows** (PowerShell) | `go run ./cmd/jobtrack` |
| **Linux / macOS** | `go run ./cmd/jobtrack` |

Migrations run on startup. Database: `./data/jobtrack.db` (created automatically).

Optional build:

```powershell
# Windows (PowerShell)
go build -o bin/jobtrack.exe ./cmd/jobtrack
.\bin\jobtrack.exe
```

```bash
# Linux / macOS
go build -o bin/jobtrack ./cmd/jobtrack
./bin/jobtrack
```

### 3. Frontend (development)

Second terminal:

| Platform | Commands |
|----------|----------|
| **Windows** (PowerShell) | `cd web; npm install; npm run dev` |
| **Linux / macOS** | `cd web && npm install && npm run dev` |

Open [http://localhost:5173](http://localhost:5173). Vite proxies `/api` and `/auth` to **http://localhost:8080**.

Production UI build:

```powershell
# Windows (PowerShell)
cd web; npm run build
```

```bash
# Linux / macOS
cd web && npm run build
```

Output: `web/dist/`.

### 4. Connect Gmail

1. Open **Connect** / sign in with Google.
2. After redirect, click **Sync now** in the top bar.
3. Review your pipeline on the **Applications** page.

### Troubleshooting by platform

| Issue | Windows (PowerShell) | Linux / macOS |
|-------|---------|----------------|
| Port 8080 in use | `Get-NetTCPConnection -LocalPort 8080` then stop the process in Task Manager, or change `PORT` in `.env` | `lsof -i :8080` then `kill <pid>`, or change `PORT` |
| `make` not found | Use `go run ./cmd/jobtrack` directly, or install Make via [Git for Windows](https://git-scm.com/download/win) / Chocolatey | Install `make` (`apt install make`, `brew install make`) or use `go` commands below |
| Go module cache errors | `go clean -modcache` then `go mod download` | Same |

Script on Windows: `scripts/fix-go-cache.ps1` if present in the repo.

## Docker

The image builds the UI and the Go binary, and serves both on one port.

```bash
cp .env.example .env   # fill in Google OAuth, TOKEN_ENC_KEY, SESSION_SECRET
docker compose up --build
```

Open [http://localhost:8080](http://localhost:8080). The SQLite DB lives in the `jobtrack-data` volume. Keep `GOOGLE_REDIRECT_URL=http://localhost:8080/auth/callback` (or your public HTTPS URL, registered in Google Cloud). Session cookies are `Secure` on any host other than localhost, so serve non-local deployments over HTTPS.

## LLM providers

Optional LLM re-classification works with any OpenAI-compatible API. Configure it in **Settings → LLM classification** (presets are provided):

| Provider | Base URL | Example model |
|----------|----------|---------------|
| LM Studio (local) | `http://localhost:1234/v1` | the model id shown in LM Studio |
| NVIDIA API | `https://integrate.api.nvidia.com/v1` | `mistralai/mistral-large-4-1t-a52b` (API key `nvapi-…`) |

Cloud providers receive email excerpts (subject, sender, body text); use a local model if that is not acceptable. If a provider rejects optional request fields (`response_format`, `reasoning_effort`), the client retries without them automatically.

## Environment variables

| Variable | Required | Description |
|----------|----------|-------------|
| `GOOGLE_CLIENT_ID` | Yes | OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | Yes | OAuth client secret |
| `GOOGLE_REDIRECT_URL` | Yes | Callback URL (default `http://localhost:8080/auth/callback`) |
| `TOKEN_ENC_KEY` | Yes | Base64-encoded 32-byte AES key for refresh tokens |
| `SESSION_SECRET` | Yes | Base64 session signing secret (≥32 bytes decoded) |
| `PORT` | No | HTTP port (default `8080`) |
| `BIND_ALL` | No | `true` to listen on `0.0.0.0` (required in Docker; set in `docker-compose.yml`) |
| `DEMO_MODE` | No | `1` runs on fictional seeded data; Google credentials and secrets are not required |
| `FRONTEND_URL` | No | Post-login redirect in dev (default `http://localhost:5173`) |
| `SYNC_INTERVAL_MINUTES` | No | Background sync interval at process start (default from env) |
| `APP_ENV` | No | `dev` or `prod` |
| `LOG_LEVEL` / `LOG_FORMAT` | No | Zerolog level and `console` / `json` |
| `GMAIL_UNITS_PER_MIN` | No | Gmail quota pacing (default `2500`) |
| `DB_PATH` | No | SQLite file (default `./data/jobtrack.db`) |
| `WEB_DIST` | No | Built SPA directory served by the backend (default `web/dist`) |
| `GMAIL_CONCURRENCY` | No | Parallel message fetches (default `3`) |

Gmail search scope is configurable in **Settings** (`gmail_query`). If empty, a built-in default query is used (see `internal/config/gmail_query.go`).

## Makefile (Linux & macOS)

On **Linux** and **macOS**, from the repo root:

```bash
make dev      # go run ./cmd/jobtrack
make demo     # fictional data, no Google setup
make build    # bin/jobtrack
make test     # go test ./...
make vet      # go vet ./...
make migrate  # goose up (requires goose CLI + existing DB)
```

**Windows:** `make` is optional. Use the equivalents:

| Make target | Windows (PowerShell) |
|-------------|-------------------|
| `make dev` | `go run ./cmd/jobtrack` |
| `make build` | `go build -o bin/jobtrack.exe ./cmd/jobtrack` |
| `make test` | `go test ./...` |
| `make vet` | `go vet ./...` |

## Project layout

```text
cmd/jobtrack/          Entrypoint
internal/
  api/                 HTTP routes, handlers, middleware
  auth/                Google OAuth
  classify/            Rules, grouping, post-sync processor
  config/              Env loading
  crypto/              Token encryption
  gmail/               Client, MIME, retries, quota
  store/               SQLite + queries
  sync/                Background sync worker
migrations/            Goose SQL migrations
web/                   React SPA (Vite)
data/                  Local SQLite (gitignored)
```

## API (authenticated)

Session cookie after OAuth. Main routes:

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/api/health` | Health check |
| GET | `/api/auth/status` | Connection status |
| POST | `/api/sync` | Trigger sync |
| GET | `/api/sync/status` | Sync progress |
| GET/PATCH | `/api/applications` | List / filter |
| GET/PATCH/DELETE | `/api/applications/:id` | Detail / update / delete listing |
| POST | `/api/applications/merge` | Merge duplicates |
| POST | `/api/applications/:id/messages/:mid/split` | New application from one message |
| DELETE | `/api/applications/:id/messages/:mid` | Remove message from tracking |
| GET/POST/PATCH/DELETE | `/api/rules` | Classification rules |
| GET/PATCH | `/api/settings` | Gmail query, sync interval |
| GET | `/api/stats` | Dashboard metrics |

Auth: `GET /auth/login`, `GET /auth/callback`, `POST /auth/logout`.

## Production notes

- Set `APP_ENV=prod`, `LOG_FORMAT=json`, and a strong `FRONTEND_URL` if the UI is served separately.
- Embed or reverse-proxy the built SPA (`web/dist`) in front of the Go server when not using Vite dev.
- Rotate OAuth client secret and encryption keys if `.env` or the DB is ever exposed.
- The SQLite DB contains encrypted OAuth tokens and email excerpts — treat `data/` as sensitive.

## Development

**Tests and frontend build** — same Go/npm commands on every OS:

| Task | Windows (PowerShell) | Linux / macOS |
|------|----------------------|---------------|
| Go tests | `go test ./...` | `go test ./...` |
| Go vet | `go vet ./...` | `go vet ./...` |
| Web build | `cd web; npm run build` | `cd web && npm run build` |
| Web lint (if configured) | `cd web; npm run lint` | `cd web && npm run lint` |

Install tooling:

| Tool | Windows (PowerShell) | Linux (Debian/Ubuntu) | macOS |
|------|---------|------------------------|-------|
| Go | [go.dev/dl](https://go.dev/dl/) | `sudo apt install golang` or official tarball | `brew install go` |
| Node.js | [nodejs.org](https://nodejs.org/) or `winget install OpenJS.NodeJS.LTS` | [nodejs.org](https://nodejs.org/) or `fnm` / `nvm` | `brew install node` |

## License

No license file yet — add one before public distribution if you intend to open-source the project.

## License

[MIT](LICENSE). Release notes are in [CHANGELOG.md](CHANGELOG.md).
