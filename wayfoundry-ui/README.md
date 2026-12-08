# WayFoundry-UI

**WayFoundry-UI** is the standalone, read-only web interface and CLI server for visually inspecting WayFoundry graphs and graph runs.

It compiles to a **single self-contained Go binary** with all HTML, CSS, and JavaScript embedded via `go:embed`, makes **zero external network calls**, and shares **zero Go imports** with `wayfoundry/`. It supports both canonical JSON bundles (`0.1.0-draft`) and direct, strictly read-only ingestion of WayFoundry `L2` SQLite databases (`var/wayfoundry/runtime.db`, opened with `?mode=ro` and `PRAGMA query_only = ON`), including **live runtime switching between databases and directories right from the browser UI**.

- **Go module:** `github.com/dustinnoe/wayfoundry/wayfoundry-ui`
- **Supported contract version:** `0.1.0-draft` (`manifest.json`, `events.json`, `run-projection.json`, optional `failure.json`, and `L2` SQLite `store_meta.schema_version <= 1`)
- **Runtime dependencies:** Pure Go (`modernc.org/sqlite`, zero CGO); 100% offline web assets

## Quick Start

From this directory (`wayfoundry-ui/`):

```powershell
go test ./...
go build -o wayfoundry-ui.exe ./cmd/wayfoundry-ui
```

### Start Against a WayFoundry SQLite Database or Embedded Demo

```powershell
# Start directly on a WayFoundry L2 app directory (auto-discovers var/wayfoundry/runtime.db + manifest.gen.json):
.\wayfoundry-ui.exe serve --repo ..\docs\examples\issue-triage

# Or point directly at a specific SQLite file (manifest is discovered automatically nearby):
.\wayfoundry-ui.exe serve --db ..\docs\examples\llm-call\var\wayfoundry\runtime.db

# Or launch with the embedded Issue Triage demo bundle (zero setup):
.\wayfoundry-ui.exe serve --demo

# Or inspect a static directory of canonical JSON files:
.\wayfoundry-ui.exe serve --bundle .\testdata\issue-triage --addr 127.0.0.1:8080
```

Open `http://127.0.0.1:8080` in your browser.

### Switching Databases at Runtime

While `wayfoundry-ui` is running, use the **Database or app directory** bar at the top of the page to:

- Type or paste any WayFoundry app directory, `var/wayfoundry/` directory, `.db` file, or JSON bundle path and click **Load**.
- Click **Browse…** to open the in-app directory browser, which navigates local folders and automatically highlights detected **SQLite DB** and **JSON Bundle** directories with one-click **Load** buttons.
- Use the **Recorded run** dropdown to switch between runs recorded in the active SQLite database.
- Click any **Recent source** chip to jump back and forth between databases in one click, or click **Refresh** to pick up new events from an active run.

### CLI Commands

```text
wayfoundry-ui serve [--demo | --repo DIR | --db FILE [--manifest FILE] | --bundle DIR] [--addr HOST:PORT]
wayfoundry-ui version
wayfoundry-ui help
```

## HTTP API

All database access is strictly read-only (`?mode=ro`, `PRAGMA query_only = ON`). Only `/api/v1/source` and `/api/v1/run` accept `POST` (to switch the UI's active inspection target in memory); all other write methods return `405 Method Not Allowed`.

| Endpoint | Description |
| --- | --- |
| `GET /` | Embedded offline web UI (`web/index.html`, `viewer.css`, `viewer.js`) |
| `GET /api/v1/health` | Server health (`{"status":"ok"}`) |
| `GET /api/v1/info` | Active source metadata, runs list, active run ID, and recent sources |
| `GET /api/v1/runs` | All runs recorded in the active SQLite database or bundle |
| `GET /api/v1/manifest` | Canonical application manifest JSON |
| `GET /api/v1/events[?run_id=...]` | Immutable gap-free run event journal JSON |
| `GET /api/v1/run-projection[?run_id=...]` | Materialized run projection JSON reconstructed from SQLite / bundle |
| `GET /api/v1/failure` | Optional redacted structured failure JSON (`404` when absent) |
| `GET /api/v1/fs/browse[?path=...]` | Browse local subdirectories with automatic SQLite/bundle detection |
| `POST /api/v1/source` | Switch active source at runtime (`{"mode":"demo"}` or `{"mode":"directory","path":"..."}`) |
| `POST /api/v1/run` | Switch active run ID within the current source (`{"run_id":"..."}`) |

Strict `Content-Security-Policy` headers block all remote scripts, styles, fonts, and network requests.

## Running Tests

```powershell
# Go unit tests, SQLite ingestion, runtime switching, and offline-asset guard
go test -v ./...

# Client-side schema validation, projection cross-checking, and cycle-aware layout checks
node scripts/test_viewer.cjs

# Optional headless Chromium/Edge end-to-end smoke test (tests demo + live SQLite switching)
node scripts/browser_smoke.cjs "C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe"
```

## Independent Versioning & Releases

Tag releases as `wayfoundry-ui/vX.Y.Z` to publish `github.com/dustinnoe/wayfoundry/wayfoundry-ui` and trigger `.github/workflows/release-wayfoundry-ui.yml`.
