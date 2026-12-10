# WayFoundry Monorepo

This repository is a monorepo containing two independently buildable and shippable projects plus their shared specification and documentation:

| Directory | What It Is | Go Module / Tech | Ships As |
| --- | --- | --- | --- |
| **[`wayfoundry/`](wayfoundry/README.md)** | **WayFoundry** — the convention-first Go graph language/SDK, static compiler, durable runtime (`L1`/`L2`), and CLI (`wayfoundry`). | `github.com/dustinnoe/wayfoundry/wayfoundry` (Go 1.26+) | Go library + `wayfoundry` CLI binary (tags: `wayfoundry/v*`) |
| **[`wayfoundry-ui/`](wayfoundry-ui/README.md)** | **WayFoundry-UI** — the standalone read-only interface for visually inspecting compiled graphs, run overlays, timelines, approvals, and failures. | `github.com/dustinnoe/wayfoundry/wayfoundry-ui` (Go stdlib + embedded web UI) | Single self-contained `wayfoundry-ui` binary (tags: `wayfoundry-ui/v*`) |
| **[`landing/`](landing/index.html)** | **WayFoundry Landing Page** — interactive dark-theme splash page with mouse-reactive background, live visual graph runner, and direct links into the compiled guides. | Vanilla HTML/CSS/JS (zero external runtime assets) | Combined into `site/` with `site/docs/` |
| **[`docs/`](docs/index.md)** | **Specification, Schemas & Guides** — normative `WAYFOUNDRY-RUNTIME 0.1.0-draft` specification, JSON Schema 2020-12 contracts, conformance suite, ADRs, and runnable tutorials. | Zensical + Python validation (`mkdocs.yml`) | Static documentation site (`site/docs/`) |

---

## How They Fit Together

Per WayFoundry's specification (`WF-INSPECT-001`, `WF-MANIFEST-018`), `wayfoundry` and `wayfoundry-ui` share **zero Go code or internal imports**. They communicate solely across versioned canonical JSON contracts (`0.1.0-draft`):

```mermaid
flowchart TB
    DOCS["docs/\nNormative Spec & JSON Schemas (0.1.0-draft)"]
    WF["wayfoundry/\nGraph Language, Compiler, Runtime & CLI"]
    JSON["Canonical JSON Artifacts\nmanifest.json · events.json · run-projection.json · failure.json"]
    UI["wayfoundry-ui/\nStandalone Go Server/CLI + Embedded Web UI"]

    DOCS -.->|"Defines schemas & visual rules"| WF
    DOCS -.->|"Defines schemas & visual rules"| UI
    WF -->|"Produces via compile, run, inspect & events"| JSON
    JSON -->|"Consumed read-only via --bundle or --demo"| UI
```

---

## Quick Start

### 1. Build & Run WayFoundry (Graph Language, Compiler & Runtime)

```powershell
cd wayfoundry
go test ./...
go build -o wayfoundry.exe ./cmd/wayfoundry

.\wayfoundry.exe compile --repo ..\docs\examples\hello-world
.\wayfoundry.exe check --repo ..\docs\examples\hello-world --release
.\wayfoundry.exe run hello/task/greet/v1 `
  --repo ..\docs\examples\hello-world `
  --input input.json `
  --wait `
  --fixed-clock 2026-01-01T00:00:00Z `
  --acknowledge-l1-data-loss
```

See [`wayfoundry/README.md`](wayfoundry/README.md) for full CLI and authoring details.

### 2. Build & Launch WayFoundry-UI (Graph & Run Inspector)

```powershell
cd wayfoundry-ui
go test ./...
go build -o wayfoundry-ui.exe ./cmd/wayfoundry-ui

# Explore the embedded Issue Triage multi-graph run out of the box:
.\wayfoundry-ui.exe serve --demo

# Or inspect any exported canonical JSON run bundle:
.\wayfoundry-ui.exe serve --bundle .\path\to\bundle --addr 127.0.0.1:8080
```

Then open `http://127.0.0.1:8080` in your browser. See [`wayfoundry-ui/README.md`](wayfoundry-ui/README.md) for API endpoints, bundle layout, and browser tests.

### 3. Build & Preview the Landing Page + Compiled Docs Site

```powershell
py -3.11 -m venv .venv
.\.venv\Scripts\python -m pip install -r requirements-docs.txt
.\.venv\Scripts\python scripts\build_site.py --serve --port 8080
```

Then open `http://127.0.0.1:8080/` for the interactive landing page and `http://127.0.0.1:8080/docs/` for the compiled WayFoundry Guides. The packaged `site/` directory can be deployed directly to Cloudflare Pages (`wrangler pages deploy site`), GitHub Pages, or any static host. Everything works 100% offline — `Mermaid 12.3.0` is vendored inside `docs/assets/vendor/mermaid/`.

---

## Independent Releases & CI

Each top-level area has its own path-filtered GitHub Actions workflow under `.github/workflows/`:

- `wayfoundry.yml` — runs Go tests, CLI builds, and example checks when `wayfoundry/**` or `docs/examples/**` changes.
- `wayfoundry-ui.yml` — runs Go tests, single-binary builds, and viewer JS validation when `wayfoundry-ui/**` changes.
- `docs.yml` — runs coverage generation, schema/docs validation, and strict Zensical builds when `docs/**` changes.
- `release-wayfoundry.yml` — triggered by Git tag `wayfoundry/vX.Y.Z` to publish `wayfoundry` CLI binaries and tag the Go module `github.com/dustinnoe/wayfoundry/wayfoundry@vX.Y.Z`.
- `release-wayfoundry-ui.yml` — triggered by Git tag `wayfoundry-ui/vX.Y.Z` to publish standalone `wayfoundry-ui` binaries and tag the Go module `github.com/dustinnoe/wayfoundry/wayfoundry-ui@vX.Y.Z`.

---

## Project Status

- **Specification version:** `WAYFOUNDRY-RUNTIME 0.1.0-draft`
- **Core architecture:** [`AI-HARNESS-ARCH 1.0.0` at commit `66aeb8342ca2aa459479de80969793dfd946c2e0`](https://github.com/dustinnoe/workflow-harness-architecture/blob/66aeb8342ca2aa459479de80969793dfd946c2e0/docs/architecture/AI_HARNESS_ARCHITECTURE.md)
- **Target Go version:** Go 1.26+ (specification minimum Go 1.24+)
- **License:** not yet selected (standard copyright rules apply until one is chosen).
