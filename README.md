# WayFoundry Monorepo

This repository is a monorepo containing two independently buildable and shippable projects plus their shared specification and documentation:

| Directory | What It Is | Go Module / Tech | Ships As |
| --- | --- | --- | --- |
| **[`wayfoundry/`](wayfoundry/README.md)** | **WayFoundry** — the convention-first Go graph language/SDK, static compiler, durable runtime (`L1`/`L2`/`L3`), and CLI (`wayfoundry`). | `github.com/dustinnoe/wayfoundry/wayfoundry` (Go 1.26+) | Pre-compiled `wayfoundry` binary + Go module (`wayfoundry/v*`) |
| **[`wayfoundry-ui/`](wayfoundry-ui/README.md)** | **WayFoundry-UI** — the standalone read-only interface for visually inspecting compiled graphs, run overlays, timelines, approvals, and failures. | `github.com/dustinnoe/wayfoundry/wayfoundry-ui` (Go stdlib + embedded web UI) | Single self-contained `wayfoundry-ui` binary + Go module (`wayfoundry-ui/v*`) |
| **[`landing/`](landing/index.html)** | **WayFoundry Landing Page** — interactive dark-theme splash page with mouse-reactive background, live visual graph runner, and direct links into the compiled guides. | Vanilla HTML/CSS/JS (zero external runtime assets) | Combined into `site/` with `site/docs/` |
| **[`docs/`](docs/index.md)** | **Specification, Schemas & Guides** — normative `WAYFOUNDRY-RUNTIME 0.1.0-alpha` specification, JSON Schema 2020-12 contracts, conformance suite, ADRs, and runnable tutorials. | Zensical + Python validation (`mkdocs.yml`) | Static documentation site (`site/docs/`) |

---

## How They Fit Together

Per WayFoundry's specification (`WF-INSPECT-001`, `WF-MANIFEST-018`), `wayfoundry` and `wayfoundry-ui` share **zero Go code or internal imports**. They communicate solely across versioned canonical JSON contracts (`0.1.0-alpha`):

```mermaid
flowchart TB
    DOCS["docs/\nNormative Spec & JSON Schemas (0.1.0-alpha)"]
    WF["wayfoundry/\nGraph Language, Compiler, Runtime & CLI"]
    JSON["Canonical JSON Artifacts\nmanifest.json · events.json · run-projection.json · failure.json"]
    UI["wayfoundry-ui/\nStandalone Go Server/CLI + Embedded Web UI"]

    DOCS -.->|"Defines schemas & visual rules"| WF
    DOCS -.->|"Defines schemas & visual rules"| UI
    WF -->|"Produces via compile, run, inspect & events"| JSON
    JSON -->|"Consumed read-only via --bundle or --demo"| UI
```

---

## Download Pre-Compiled Binaries

Pre-compiled, zero-dependency executables for **Linux**, **macOS**, and **Windows** (`amd64` and `arm64`) are published together on the [GitHub Releases](https://github.com/dustinnoe/wayfoundry/releases) page alongside SHA-256 `checksums.txt`, SPDX SBOMs, and GitHub SLSA build provenance attestations.

**Bash (Linux / macOS):**

```bash
# Verify downloaded archive integrity (example: v0.1.0-beta.2)
sha256sum -c checksums.txt --ignore-missing
gh attestation verify wayfoundry_v0.1.0-beta.2_linux_amd64.tar.gz --repo dustinnoe/wayfoundry
```

**PowerShell (Windows):**

```powershell
# Windows PowerShell checksum verification (prints True when verified)
$expected = (Select-String "wayfoundry_v0.1.0-beta.2_windows_amd64.zip" .\checksums.txt).Line.Split()[0]
(Get-FileHash .\wayfoundry_v0.1.0-beta.2_windows_amd64.zip -Algorithm SHA256).Hash -ieq $expected
```

Or install directly via Go (Go 1.26+):

```bash
go install github.com/dustinnoe/wayfoundry/wayfoundry/cmd/wayfoundry@v0.1.0-beta.2
go install github.com/dustinnoe/wayfoundry/wayfoundry-ui/cmd/wayfoundry-ui@v0.1.0-beta.2
```

> **Beta notice:** Release binaries are currently unsigned (macOS Gatekeeper and Windows SmartScreen may prompt on first run).

---

## Quick Start

### 1. Scaffold & Compile a New App (With `wayfoundry` on `PATH`)

**Bash (Linux / macOS):**

```bash
wayfoundry new my_triage_app ./my-triage-app --module example.com/my-triage-app \
  && wayfoundry generate graph task greet --major 1 --repo ./my-triage-app \
  && go -C ./my-triage-app mod tidy \
  && wayfoundry compile --repo ./my-triage-app
```

**PowerShell (Windows):**

```powershell
wayfoundry new my_triage_app ./my-triage-app --module example.com/my-triage-app
wayfoundry generate graph task greet --major 1 --repo ./my-triage-app
go -C ./my-triage-app mod tidy
wayfoundry compile --repo ./my-triage-app
```

Run and inspect your compiled `L2` workflow locally:

**Bash (Linux / macOS):**

```bash
# Inline JSON input:
wayfoundry run my_triage_app/task/greet/v1 --repo ./my-triage-app --input-json '{"message":"hello"}' --wait

# Or pass JSON via stdin/file:
printf '%s\n' '{"message":"hello"}' | wayfoundry run my_triage_app/task/greet/v1 --repo ./my-triage-app --input - --wait

wayfoundry runs list --repo ./my-triage-app
wayfoundry inspect <RUN_ID> --repo ./my-triage-app
```

**PowerShell (Windows):**

```powershell
# Pipe JSON via stdin (works identically on Windows PowerShell 5.1 and PowerShell 7+):
'{"message":"hello"}' | wayfoundry run my_triage_app/task/greet/v1 --repo ./my-triage-app --input - --wait

wayfoundry runs list --repo ./my-triage-app
wayfoundry inspect <RUN_ID> --repo ./my-triage-app
```

> **PowerShell tip:** Piping JSON to `--input -` works across every PowerShell version. If you pass `--input-json` directly on Windows PowerShell 5.1 or PowerShell `<7.3` (which strip unescaped quotes in native arguments), escape inner quotes as `--input-json '{\"message\":\"hello\"}'`.

### 2. Build & Run WayFoundry From Source

**Bash (Linux / macOS):**

```bash
cd wayfoundry
go test ./...
go build -o wayfoundry ./cmd/wayfoundry

./wayfoundry compile --repo ../docs/examples/hello-world
./wayfoundry check --repo ../docs/examples/hello-world --release
./wayfoundry run hello/task/greet/v1 \
  --repo ../docs/examples/hello-world \
  --input-json '{"name":"Ada"}' \
  --wait \
  --fixed-clock 2026-01-01T00:00:00Z \
  --acknowledge-l1-data-loss
```

**PowerShell (Windows):**

```powershell
cd wayfoundry
go test ./...
go build -o wayfoundry.exe ./cmd/wayfoundry

.\wayfoundry.exe compile --repo ..\docs\examples\hello-world
.\wayfoundry.exe check --repo ..\docs\examples\hello-world --release
'{"name":"Ada"}' | .\wayfoundry.exe run hello/task/greet/v1 `
  --repo ..\docs\examples\hello-world `
  --input - `
  --wait `
  --fixed-clock 2026-01-01T00:00:00Z `
  --acknowledge-l1-data-loss
```

See [`wayfoundry/README.md`](wayfoundry/README.md) for full CLI and authoring details.

### 3. Build & Launch WayFoundry-UI (Graph & Run Inspector)

**Bash (Linux / macOS):**

```bash
cd wayfoundry-ui
go test ./...
go build -o wayfoundry-ui ./cmd/wayfoundry-ui

# Explore the embedded Issue Triage multi-graph run out of the box:
./wayfoundry-ui serve --demo

# Or inspect a local L2 SQLite repo or any exported canonical JSON run bundle:
./wayfoundry-ui serve --repo ../my-triage-app --addr 127.0.0.1:8080
./wayfoundry-ui serve --bundle ./path/to/bundle --addr 127.0.0.1:8080
```

**PowerShell (Windows):**

```powershell
cd wayfoundry-ui
go test ./...
go build -o wayfoundry-ui.exe ./cmd/wayfoundry-ui

# Explore the embedded Issue Triage multi-graph run out of the box:
.\wayfoundry-ui.exe serve --demo

# Or inspect a local L2 SQLite repo or any exported canonical JSON run bundle:
.\wayfoundry-ui.exe serve --repo ..\my-triage-app --addr 127.0.0.1:8080
.\wayfoundry-ui.exe serve --bundle .\path\to\bundle --addr 127.0.0.1:8080
```

Then open `http://127.0.0.1:8080` in your browser. See [`wayfoundry-ui/README.md`](wayfoundry-ui/README.md) for API endpoints, bundle layout, and browser tests.

### 4. Build & Preview the Landing Page + Compiled Docs Site

**Bash (Linux / macOS):**

```bash
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements-docs.txt
.venv/bin/python scripts/build_site.py --serve --port 8080
```

**PowerShell (Windows):**

```powershell
py -3.11 -m venv .venv
.\.venv\Scripts\python -m pip install -r requirements-docs.txt
.\.venv\Scripts\python scripts\build_site.py --serve --port 8080
```

Then open `http://127.0.0.1:8080/` for the interactive landing page and `http://127.0.0.1:8080/docs/` for the compiled WayFoundry Guides. The packaged `site/` directory can be deployed directly to Cloudflare Pages (`wrangler pages deploy site`), GitHub Pages, or any static host. Everything works 100% offline — `Mermaid 12.3.0` is vendored inside `docs/assets/vendor/mermaid/`.

---

## Releases & CI/CD

GitHub Actions workflows under `.github/workflows/`:

- `wayfoundry.yml` — runs `gofmt`, `go mod tidy -diff`, `go vet`, `govulncheck`, cross-OS tests (`ubuntu`/`macos`/`windows`), live PostgreSQL L3 conformance, and all tutorial example checks.
- `wayfoundry-ui.yml` — runs zero-import isolation checks, `gofmt`, `go vet`, `govulncheck`, cross-OS Go + viewer JS tests, and headless Chromium E2E smoke tests.
- `integration.yml` — runs cross-module contract integration (`wayfoundry` L2 run + bundle export ingested live by `wayfoundry-ui`).
- `docs.yml` — runs requirement coverage checks, schema/docs validation, and strict Zensical static site builds.
- `deploy-site.yml` — reusable + manually dispatchable workflow that validates, builds `site/`, and deploys the landing page and docs to Cloudflare Pages (`https://wayfoundry.dev`).
- `release.yml` — triggered by SemVer tag `vX.Y.Z[-prerelease]` (or `workflow_dispatch` dry-run) to gate, cross-compile 6 targets for both `wayfoundry` and `wayfoundry-ui`, run native Linux/macOS/Windows smoke tests, generate SBOMs + SLSA attestations, sync Go subpath tags (`wayfoundry/v*` & `wayfoundry-ui/v*`), publish a unified GitHub Release, and deploy the website & docs to Cloudflare Pages. See [`RELEASING.md`](RELEASING.md) for the release runbook.

---

## Project Status

- **Release status:** Beta (`v0.1.0-beta.*` SemVer 2.0.0 releases)
- **Specification & wire-contract version:** `WAYFOUNDRY-RUNTIME 0.1.0-alpha`
- **Core architecture:** [`AI-HARNESS-ARCH 1.0.0` at commit `66aeb8342ca2aa459479de80969793dfd946c2e0`](https://github.com/dustinnoe/workflow-harness-architecture/blob/66aeb8342ca2aa459479de80969793dfd946c2e0/docs/architecture/AI_HARNESS_ARCHITECTURE.md)
- **Target Go version:** Go 1.26+ (toolchain pinned to Go 1.27.5; specification minimum Go 1.24+)
- **License:** [Apache-2.0](LICENSE)
