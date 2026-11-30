# Cronicle Go

[English](./README.md) | [简体中文](./README.zh-CN.md)

**Cronicle Go** is a standalone, single-node task scheduler and job runner rewritten in **Go + Vue 3**, inspired by [Cronicle](https://github.com/jhuckaby/Cronicle).

It compiles into a **single executable with zero external runtime dependencies** (no Node.js, no CGO, and no external database required) for both **Windows** and **Linux**, featuring an embedded Web UI, pure-Go embedded SQLite storage, native WebSocket real-time updates, and cross-platform process-tree resource monitoring.

---

## Why Cronicle Go? (Comparison with Original Cronicle)

The original Node.js Cronicle (`v0.9.x`) is powerful, but deploying and maintaining it for single-server or cross-platform (especially Windows) use cases comes with several operational pain points. **Cronicle Go** was designed to eliminate those friction points:

| Dimension | Original Cronicle (Node.js) | Cronicle Go (This Project) |
| :--- | :--- | :--- |
| **Deployment & Runtime** | Requires Node.js (`>=22.12.0`) + `npm install` + `bin/build.js` + `/opt/cronicle/bin/control.sh setup` & `start`; relies on `/opt/cronicle/` layout and PID-file shell scripts. | **Single binary, zero runtime dependencies.** Frontend (`embed.FS`) and SQLite (pure-Go WASM) are embedded inside one executable. Download or build and run directly. |
| **Windows Support** | POSIX-only (Linux/macOS). Built-in shell runner writes `.sh` scripts and `control.sh` relies on bash/`ps`, making native Windows deployment unsupported. | **First-class Windows & Linux support.** Native `cmd.exe` (`.bat` with automatic `chcp 65001` & GB18030→UTF-8 transcoding), PowerShell, `sh`/`bash`, Shebang/extension resolution, and auto-browser launch on Windows. |
| **Storage Engine** | `pixl-server-storage` stores thousands of scattered JSON files and custom paginated list indexes on disk (requiring CLI repair/migration tools) or external Couchbase/S3. | **Pure-Go embedded SQLite (`cronicle.db`, WAL mode)** for structured data, transactions, and fast history/audit queries, paired with disk `.log` files for streaming job console logs. |
| **Architecture & Startup** | Multi-server cluster machinery (UDP broadcast discovery on port `3014`, primary/backup election delay, hostname DNS & clock-sync requirements, `web_direct_connect` behind proxies). | **Streamlined standalone architecture.** Zero cluster election delay—starts immediately and handles scheduling, concurrency, queuing, and live logs cleanly in one process. |
| **Built-in Plugins & Detached Jobs** | Built-in plugins (`shell-plugin.js`, `url-plugin.js`, `test-plugin.js`) and `run-detached.js` all require a Node.js runtime. | **Native Go built-in plugins** + **self-bootstrapped `__runner` subcommand** for detached jobs that survive server restarts without Node.js. |
| **Security & Auth** | Default setup creates `admin` / `admin`. | **Generates a random 12-char `admin` password** on first boot, enforces login rate limiting, **single-admin isolation**, and scoped **personal API keys**. |
| **Web UI & Protocol** | Legacy jQuery + Chart.js 2 + Socket.IO + `/api/app/*` RPC style; English-only UI. | **Vue 3 + Vite 8 + TypeScript + Element Plus + ECharts 6**, native **WebSocket** (`/ws`), **RESTful API** (`/api/v1/*`), built-in **API Docs**, **zh-CN / en-US**, and **Auto / Light / Dark** themes. |

> **Scope Note**: Because Cronicle Go intentionally focuses on single-node reliability and zero-friction deployment, multi-server clustering, primary/backup failover, UDP auto-discovery, and direct import of legacy `pixl-server-storage` directories are out of scope (see [ADR-0001](./docs/adr/0001-standalone-single-node-architecture.md) and [ADR-0002](./docs/adr/0002-pure-go-sqlite-storage.md)).

---

## Core Features

### Scheduling & Execution Engine
- **Flexible Timing Rules**: Minute-level calendar matching (`minutes`, `hours`, `days`, `weekdays`, `months`, `years`), per-event timezone support, `null` timing for **On-Demand** events, and `{}` for every-minute schedules.
- **Crontab Import & Presets**: Parse standard 5-field Crontab expressions (`POST /api/v1/crontab/parse`) and quick timing presets (e.g., `Today 21:50`).
- **Catch Up & Time Machine**: Automatically backfill missed schedule minutes after downtime (`catch_up`), or reset an event's scheduler cursor to any custom date/time via Time Machine.
- **Concurrency & Persistent Queue**: Global `max_jobs`, category `max_children`, event `max_children`, and SQLite-backed FIFO `event_queue` (`queue` / `queue_max`) with manual queue flush.
- **Retries & Chain Reaction**: Configurable `retries` and `retry_delay`, plus downstream event chaining on success (`chain`) and failure (`chain_error`) with `chain_data` / `chain_params` propagation.
- **Detached Mode**: Executes jobs via a self-bootstrapped subcommand (`cronicle __runner`) in an independent process group so long-running jobs continue across main server restarts and re-attach on startup.
- **Unsaved Run Overrides & Event Duplication**: Duplicate any event in one click, or run an event immediately from the edit form using temporary unsaved settings.

### Built-in Native Plugins & External Plugin Protocol
- **`Shell Script` (`shellplug`, `builtin:shell`)**:
  - **Windows**: Defaults to `cmd.exe` (`.bat` with `chcp 65001` and automatic UTF-8 / GB18030 decoding to prevent garbled Chinese characters), with dropdown support for `powershell`, `sh`, `bash`, or Shebang detection.
  - **Linux**: Defaults to `/bin/sh` with Shebang (`#!`) support.
  - Supports timestamp log annotation (`annotate`) and JSON Lines (`json`) output interpretation.
- **`HTTP Request` (`urlplug`, `builtin:url`)**:
  - Supports `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `[placeholder]` variable substitution (`[id]`, `[event]`, `[event_title]`, `[hostname]`, `[now]`, `[chain_code]`, `[chain_description]`, `[chain_data/<key>]`), custom headers/body, connect/request timeouts, redirect following, SSL certificate bypass, and regex `success_match` / `error_match`.
- **`Test Plugin` (`testplug`, `builtin:test`)**:
  - Simulates job duration, real-time progress reporting, CPU/Memory burn, `Success` / `Failure` / `Crash` outcomes, and ECharts performance / Table / HTML reports.
- **Read-only Built-in Protection**: Built-in plugins (`builtin: true`) are read-only via both the Web UI and API to prevent accidental modification or deletion.
- **External Plugins**: Execute custom scripts or binaries via the `stdin`/`stdout` JSON Lines protocol (compatible with `pixl-json-stream` semantics: Job JSON on `stdin`, progress/perf/table/html/chain JSON updates on `stdout`). Automatically resolves direct script paths (including paths with spaces, `#!` Shebang, `.bat`/`.cmd`/`.ps1` on Windows, and extension fallbacks), while blocking unsafe shell pipe/redirect characters in plugin commands.

### Resource Limits, Observability & Notifications
- **Process-Tree Resource Guard**: Uses `gopsutil/v4` to monitor CPU% and RSS memory across the entire child process tree, automatically aborting jobs when exceeding `cpu_limit` / `memory_limit` for `cpu_sustain` / `memory_sustain` seconds, plus `log_max_size` enforcement.
- **Real-Time Log Viewer**: Streams live job logs over native WebSocket (`/ws`), automatically strips terminal ANSI escape sequences (`StripANSI`), supports one-click log copy and HMAC-signed log downloads, and renders ECharts performance breakdowns and CPU/Memory history trends.
- **Webhook & Modern SMTP**:
  - **Webhook**: Supports per-event, per-category, and global `universal_web_hook` targets, `[placeholder]` templates (`job_start`, `job_complete`, `job_failure`, `job_launch_failure`), `web_hook_custom_data`, and `web_hook_config_keys`. Aligns with original Cronicle payload semantics (failed jobs preserve `"action": "job_complete"` in JSON while rendering the `job_failure` text template).
  - **SMTP**: Supports `none`, `starttls`, and implicit `tls` (port 465), optional `skip_cert_verify`, and `max_emails_per_day`.

### Security, RBAC & Personal API Keys
- **Single-Admin Isolation**: Enforces a single administrator account in the system—prevents creating or promoting a second admin, and protects the sole admin from being deactivated, demoted, deleted, or self-deleted.
- **Fine-Grained RBAC**: Supports `create_events`, `edit_events`, `delete_events`, `run_events`, `abort_events`, `state_update`, and category-level access restriction (`cat_limit` + `cat_<id>`).
- **Personal API Key Management**: Every logged-in user can create and manage their own API keys in **My Account** (with masked secret toggle and one-click copy). API keys can never hold `admin` privilege, cannot manage API keys or call admin-only endpoints, and their effective privileges are computed in real time as the intersection with the owner's active status and privileges.

---

## Quick Start

### 1. Download or Build
Build single-file binaries for Windows and Linux, or compile for your current OS (see [Build from Source](#build-from-source)).

### 2. First Launch
Run the executable directly:

```bash
# Linux / macOS
./cronicle-linux-amd64

# Windows (PowerShell / CMD)
.\cronicle.exe
```

On first launch without an existing config file, Cronicle Go will:
1. Generate a default `cronicle.yaml` next to the executable (using relative paths `data`, `logs`, `queue` for effortless migration across directories or machines).
2. Initialize the SQLite database (`data/cronicle.db`), default category (`general`), and the three native built-in plugins.
3. Create the sole `admin` user with a **randomly generated 12-character password** and print it to the terminal.
4. Listen on `http://127.0.0.1:3012` (Windows opens the default browser automatically unless `--no-open` is passed; Linux never auto-opens).

---

## CLI Reference

```text
Cronicle Go 1.0.0-go

Usage:
  cronicle [flags]
  cronicle version

Flags:
  -c, --config string     Path to config file (.yaml / .yml / .json)
  -l, --listen string     Listen address (strictly 127.0.0.1 or 0.0.0.0)
  -p, --port int          HTTP/HTTPS port (default 3012)
  -d, --data-dir string   Data directory path
      --base-url string   External base URL (used in Webhook/notification links)
      --tls-cert string   TLS certificate file path
      --tls-key string    TLS private key file path
      --no-open           Do not open browser automatically on startup
      --debug             Enable debug logging (sets debug_level=9)
  -v, --version           Print version information
```

---

## Configuration

When `-c` / `--config` is not specified, Cronicle Go searches the executable directory in order: `cronicle.yaml` -> `cronicle.yml` -> `config.json`. If none exist, it creates `cronicle.yaml`.

You can also copy [`cronicle.example.yaml`](./cronicle.example.yaml) as your starting template:

```bash
cp cronicle.example.yaml cronicle.yaml
```

Key configuration notes:
- **`listen_addr`**: Strictly restricted to `127.0.0.1` (localhost only) or `0.0.0.0` (all interfaces).
- **Relative Paths**: `data_dir`, `db_path`, `log_dir`, `queue_dir`, `tls_cert_file`, and `tls_key_file` support relative paths (resolved relative to the executable directory in production builds, or the working directory in `dev` / `go run` mode).
- **`secret_key`**: Used for HMAC signing (e.g., job log tokens). If left empty or set to `CHANGE_ME`, a random key is generated on every startup; set a persistent secret in production (e.g. `openssl rand -hex 32`).
- **`open_browser`**: Omitted by default in generated configs so behavior adapts to the OS (auto-open on Windows, disabled on Linux). Set `open_browser: false` or `true` explicitly if needed (Linux still stays disabled).
- **`smtp`**: Configure `enabled`, `hostname`, `port`, `username`, `password`, `from`, `tls_mode` (`none` | `starttls` | `tls`), `skip_cert_verify`, and `max_emails_per_day`.

---

## API & WebSocket Overview

Cronicle Go exposes a clean RESTful API under `/api/v1/*` and a native WebSocket endpoint at `/ws` (full interactive endpoint docs are available inside the Web UI at `/#/admin/api-docs`):

- **Auth**: Supports Session Cookie (`cronicle_session`), `Authorization: Bearer <token>`, `X-Session-ID`, or `X-API-Key` header / `api_key` query parameter.
- **Core Endpoints**:
  - `GET /api/v1/health`, `GET /api/v1/app/config`
  - `POST /api/v1/auth/login`, `POST /api/v1/auth/register`, `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`
  - `PUT /api/v1/account`, `DELETE /api/v1/account`
  - `GET/POST/PUT/DELETE /api/v1/api-keys`
  - `GET/POST/PUT/DELETE /api/v1/events`, `POST /api/v1/events/{id}/run`, `POST /api/v1/events/{id}/flush-queue`, `GET /api/v1/events/{id}/history`, `POST /api/v1/crontab/parse`
  - `GET /api/v1/jobs/active`, `GET /api/v1/jobs/history`, `GET/PUT/DELETE /api/v1/jobs/{id}`, `POST /api/v1/jobs/{id}/abort`, `GET /api/v1/jobs/{id}/log`
  - `GET/PUT /api/v1/system/state`, `GET /api/v1/system/status`, `GET /api/v1/system/activity` (Admin), plus Admin CRUD for `/api/v1/users`, `/api/v1/categories`, and `/api/v1/plugins`.

---

## Development & Build from Source

### Prerequisites
- **Go**: `1.26+` (see [`go.mod`](./go.mod))
- **Node.js & npm**: Required only for building or developing the Vite 8 + Vue 3 frontend (not required at runtime!)

### Development Mode (HMR + Backend Live Reload)

1. Start the frontend dev server (Vite 8 on port `5173`, automatically proxying `/api` and `/ws` to `127.0.0.1:3012`):

```bash
cd frontend
npm install
npm run dev
```

2. Start the backend in another terminal using the `dev` build tag (skips embedding `frontend/dist` for fast compilation):

```bash
go run -tags dev ./cmd/cronicle --no-open --debug --data-dir ./dev_data
# Or use air (configured in .air.toml):
air
```

Access the dev UI at `http://localhost:5173`.

### Build from Source (Single-File Binaries)

Run the one-click cross-platform build script (builds `frontend/dist` first, then compiles static `CGO_ENABLED=0` binaries into `dist/`):

```powershell
# Windows (PowerShell)
.\build.ps1
```

```bash
# Linux / macOS / Git Bash
./build.sh
```

Artifacts produced in `dist/`:
- `dist/cronicle.exe` (`windows/amd64`)
- `dist/cronicle-linux-amd64` (`linux/amd64`)

---

## Project Structure

```text
cronicle-go/
├── cmd/cronicle/           # CLI entry point & detached __runner subcommand
├── internal/
│   ├── auth/               # Bcrypt, Session/APIKey auth, RBAC & login rate limiter
│   ├── config/             # YAML/JSON config loader, CLI overrides & validation
│   ├── model/              # Core domain models (Event, Job, Plugin, User, etc.)
│   ├── monitor/            # Cross-platform process-tree CPU/Memory tracking (gopsutil)
│   ├── notify/             # Webhook templates/placeholders & modern SMTP mailer
│   ├── plugin/             # Native Go plugins (Shell, URL, Test) & external JSONL runner
│   ├── scheduler/          # Minute-level scheduler, Catch Up, Chain Reaction & queue
│   ├── server/             # RESTful API (/api/v1/*), native WebSocket & SPA handler
│   └── storage/            # Pure-Go SQLite persistence & migrations
├── frontend/               # Vite 8 + Vue 3 + Pinia + Element Plus + ECharts SPA
├── docs/adr/               # Architecture Decision Records
├── embed.go / embed_dev.go # Conditional frontend static asset embedding
├── build.ps1 / build.sh    # Cross-platform single-binary build scripts
├── cronicle.example.yaml   # Sanitized configuration template
└── GLOSSARY.md             # Domain terminology glossary
```

---

## Documentation

- [Domain Glossary](./GLOSSARY.md)
- [ADR-0001: Standalone Single-Node Architecture](./docs/adr/0001-standalone-single-node-architecture.md)
- [ADR-0002: Pure-Go Embedded SQLite Storage](./docs/adr/0002-pure-go-sqlite-storage.md)
- [ADR-0003: RESTful API & Native WebSocket](./docs/adr/0003-restful-api-and-native-websocket.md)
- [ADR-0004: Native Go Plugins & Self-Bootstrapped Detached Runner](./docs/adr/0004-native-go-plugins-and-self-detached-runner.md)

---

## License

Released under the [MIT License](https://opensource.org/licenses/MIT).
