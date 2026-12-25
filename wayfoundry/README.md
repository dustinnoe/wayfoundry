# WayFoundry

WayFoundry is a convention-first Go framework, static compiler, durable runtime (`L1`/`L2`/`L3`), and CLI for building **durable, inspectable workflow graphs**.

- **Go module:** `github.com/dustinnoe/wayfoundry/wayfoundry`
- **Specification version:** `WAYFOUNDRY-RUNTIME 0.1.0-alpha`
- **Target Go version:** Go 1.26+ (specification minimum Go 1.24+)
- **Documentation & specification:** [`../docs/`](../docs/index.md)
- **Visual inspection interface:** [`../wayfoundry-ui/`](../wayfoundry-ui/README.md)

## Quick Start

Scaffold and compile a new application (with `wayfoundry` on `PATH`):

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

Or build from source in this directory (`wayfoundry/`):

**Bash (Linux / macOS):**

```bash
go test ./...
go build -o wayfoundry ./cmd/wayfoundry
```

**PowerShell (Windows):**

```powershell
go test ./...
go build -o wayfoundry.exe ./cmd/wayfoundry
```

Compile, verify, and run the deterministic Hello World tutorial in `../docs/examples/hello-world`:

**Bash (Linux / macOS):**

```bash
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
.\wayfoundry.exe compile --repo ..\docs\examples\hello-world
.\wayfoundry.exe check --repo ..\docs\examples\hello-world --release
'{"name":"Ada"}' | .\wayfoundry.exe run hello/task/greet/v1 `
  --repo ..\docs\examples\hello-world `
  --input - `
  --wait `
  --fixed-clock 2026-01-01T00:00:00Z `
  --acknowledge-l1-data-loss
```

> **PowerShell tip:** Piping JSON to `--input -` works across every PowerShell version. If you pass `--input-json` directly on Windows PowerShell 5.1 or PowerShell `<7.3`, escape inner quotes as `--input-json '{\"name\":\"Ada\"}'`.

Running `wayfoundry compile` automatically generates `internal/wayfoundrygen/` inside your application directory (manifest, contract schemas, typed bindings, and registry).

## Package Layout

- `wayfoundry.go` — Profile constants (`0.1.0-alpha`) and semantic contract wrapper types (`Option`, `URI`, `UUID`, `Decimal`).
- `flow/` — Explicit workflow graph authoring DSL (`Orchestrator`, `Task`, `ContextGraph`, `Chain`, `Edges`, `Parallel`, `Loop`, `Finish`).
- `tool/` — Governed tool declaration API (`Pure`, `Read`, `Write`, `Communicate`, `Destroy`, resource scopes, retry policies).
- `model/` — Logical model call contracts and providers (including Ollama).
- `artifact/` — Content-addressed, sensitivity-classified run artifacts.
- `runtime/` & `generated/` — Application runtime startup and compiled registry interfaces.
- `cmd/wayfoundry/` — The `wayfoundry` CLI (`new`, `generate`, `destroy`, `compile`, `check`, `manifest`, `graph`, `run`, `runs`, `cancel`, `inspect`, `export`, `artifacts`, `events`, `approvals`, `resume`, `worker`, `doctor`, `conformance`, `version`).
- `internal/` — Static compiler, config loader, manifest validator, execution engine, recovery projections, `L1`/`L2` SQLite & `L3` PostgreSQL stores, and deterministic DOT/Mermaid/JSON visualizers.
- `tests/` — End-to-end compiler, runtime capability, governance, and CLI test suites.

## Exporting a Run Bundle for WayFoundry-UI

Export canonical JSON files from any compiled `L2` WayFoundry application for read-only inspection in `wayfoundry-ui`:

**Bash (Linux / macOS):**

```bash
./wayfoundry export <RUN_ID> --repo ../docs/examples/issue-triage --out bundle
```

**PowerShell (Windows):**

```powershell
.\wayfoundry.exe export <RUN_ID> --repo ..\docs\examples\issue-triage --out bundle
```

## Pre-Compiled Downloads & Synchronized Releases

Download pre-compiled binaries for Linux, macOS, and Windows (`amd64` / `arm64`) from [GitHub Releases](https://github.com/dustinnoe/wayfoundry/releases), or install via Go:

```bash
go install github.com/dustinnoe/wayfoundry/wayfoundry/cmd/wayfoundry@v0.1.0-beta.1
```

Releases are cut on a synchronized SemVer 2.0.0 cadence by pushing root tag `vX.Y.Z[-prerelease]`, which triggers [`.github/workflows/release.yml`](../.github/workflows/release.yml) to publish both `wayfoundry` and `wayfoundry-ui` binaries together and sync the `wayfoundry/vX.Y.Z[-prerelease]` Go module tag. See [`../RELEASING.md`](../RELEASING.md) for details.
