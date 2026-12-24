# Changelog

All notable changes to WayFoundry and WayFoundry-UI are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases adhere to Semantic Versioning (`v0.x.y-alpha.N`, `v1.0.0-beta.N`, `v1.0.0`).

## [Unreleased]

## [v0.1.0-alpha.4] - 2026-12-24

### Fixed

- **Parallel execution & concurrency (P0):**
  - Enforced `.OnBranchOutcomes(...)` at runtime in `flow.Parallel`: unhandled `failed`, `partially_completed`, and `outcome_unknown` branch outcomes now propagate directly instead of entering `Join` and succeeding (`WF-AUTHOR-014`, `WF-AUTHOR-018`).
  - Scoped `graph_instance_id` per concurrent `flow.Call` branch (including `call_node_id` matching and active-attempt instance claiming) and held `runState.mu` across all event-append store commits, preventing sequence-mismatch aborts and wedged `running` runs during nested parallel subgraph calls.
  - Released the parent concurrency semaphore slot while awaiting child `flow.Call` graphs so `WAYFOUNDRY_LIMITS_CONCURRENCY=1` and nested parallel regions no longer deadlock (`WF-SCHEDULE-007`).
- **Digest, provenance & audit integrity (P1):**
  - Resolved the `v0.1.0-alpha.3` `configuration_digest` regression so `wayfoundry compile`, `manifest.gen.json`, `doctor`, `conformance`, and `run` produce identical digests when no environment overlay is active.
  - Aligned `approval.definition_digest` with `run.definition_digest` and `manifest.gen.json` while keeping per-graph `binding_digest` stability across side-by-side `--major` upgrades.
  - Hydrated upstream `operation_ids` from persisted `effect.intent_recorded` events on resume so committed artifact `provenance.operation_ids` survives `waiting_approval` and `suspended` checkpoints.
  - Preserved committed `build_id` metadata during `check`, `doctor`, `conformance`, and `run` freshness checks (`wayfoundry check --build-id` also supported).
  - Updated `graph --run` and `export` to verify per-graph `graph_definition_digest` so unchanged `v1` runs remain inspectable and exportable after adding side-by-side `--major 2` graphs.
- **Compiler soundness & validation (P1):**
  - Made `wayfoundry compile` atomic on error by rolling back bootstrapped `internal/wayfoundrygen/bindings/**/binding.gen.go` files when compilation fails.
  - Parsed Go 1.13+ underscore numeric literals (such as `120_000`) in `flow.LimitSet`, `flow.Collection.Max`, and `flow.Loop.MaxVisits`.
  - Rejected ambiguous unconditional outgoing edges on non-router nodes and non-join outgoing edges on `flow.Parallel` branch nodes (`WF-AUTHOR-046`), duplicate parallel branch handlers (`WF-FLOW-002`), and `flow.Finish` or acyclic `flow.Loop` headers (`WF-FLOW-006`).
  - Extended static handler analysis across same-package helper functions and enforced static `WF-DSL-011` checks for mutating tools in parallel/collection regions without `.IndependentEffects()`.
  - Rejected multi-document YAML (`---`) across `config/*.yaml`, enforced `config/models.yaml` parameter bounds (`temperature`, `top_p`, `max_output_tokens`, `seed`), aligned `adapters` key validation with JSON Schema, and skipped `WF-RECOVERY-012` approval-wait `wall_clock` warnings on `decision: trusted_waiver` rules.
  - Deduplicated `[WF-COMPILER-002]` Go typechecking diagnostics and validated `wayfoundry new --module` Go module paths.
- **Operations, recovery & CLI ergonomics (P1/P2):**
  - Stopped appending no-op `recovery.started`/`recovery.completed` events to untouched `queued` and cleanly `suspended` runs during unrelated CLI commands.
  - Extended `wayfoundry doctor` to check L2 SQLite `runtime.db` integrity (`PRAGMA quick_check`) and `schema_version`, and unified `WF-CLI-002` exit codes across `run`, `resume`, `runs list`, `doctor`, and `worker`.
  - Moved `wayfoundry cancel` in-process so it works on apps with custom Go `Adapter` interfaces, added `--fixed-clock` support, and returned exit code `2` when cancelling an already-terminal run.
  - Populated `budgets.wall_clock_ms_used` on checkpoints, suspensions, and completed runs; surfaced suspension failures in `inspect` (table & JSON) and `recovery.completed` events; displayed per-node attempt counts in `inspect`; and included redacted panic values and file:line locations on recovered handler/tool panics.
  - Added `--version` and `-v` flags to both `wayfoundry` and `wayfoundry-ui`.
  - Auto-stripped Windows UTF-8 BOM and reported line/column offsets on invalid `--input` JSON; named missing required flags (`--input`, `--effect`, `--out`); validated `approvals` subcommands before parsing flags; enforced `--principal`/`--principal-class` authorization on `artifact.Restricted` downloads (`WF-ARTIFACT-005`); and replaced raw SQLite `UNIQUE` errors on repeated `--deterministic-ids` runs.
  - Rendered `flow.Collection` fan-out/fan-in edges, `flow.Loop` bounds, and terminal failure indicators in Mermaid and Graphviz DOT outputs.

### Added

- `flowtest.NewToolContext`, `flowtest.NewPreviewContext`, and `flowtest.WithAdapter` (plus attempt, deadline, operation ID, idempotency key, effects, and scopes options) for isolated `tool_test.go` unit testing without booting `runtime.Open`.
- Standalone release-archive `README.md` generation and Windows PowerShell `Get-FileHash` verification instructions in GitHub Releases.
- [Upgrading in Production](docs/operate/upgrading-in-production.md) and [Scheduled & Batch Workflows](docs/operate/scheduled-and-batch.md) operator guides.

## [v0.1.0-alpha.3] - 2026-12-24

### Added

- `wayfoundry runs list`, `wayfoundry cancel`, `wayfoundry artifacts list|get`, `wayfoundry export --include-artifacts`, richer `wayfoundry inspect --format table`, and the `wayfoundry/flowtest` unit-testing package.
- Multi-module release tags (`wayfoundry/v0.1.0-alpha.3`, `wayfoundry-ui/v0.1.0-alpha.3`) and Go module anchoring of `wayfoundry/runtime` in scaffolded `cmd/<app>/main.go`.

### Fixed

- Symlink-resolved `PWD` alignment when invoking `go build` / `go/packages`, trailing CLI flags after positional arguments, `destroy` path-traversal guard, and model/tool outage `suspend` recovery.

## [v0.1.0-alpha.2] - 2026-12-22

### Added

- Initial L3 PostgreSQL multi-worker support, `wayfoundry-ui` standalone execution viewer, and `outage_policy: suspend` durability.

## [v0.1.0-alpha.1] - 2026-12-20

### Added

- Initial public alpha release of the WayFoundry compiler, Go DSL, L1/L2 runtime, and conformance suite.
