# Changelog

All notable changes to WayFoundry and WayFoundry-UI are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases adhere to Semantic Versioning (`v0.x.y-alpha.N`, `v0.x.y-beta.N`, `v1.0.0`).

## [Unreleased]

## [v0.1.0-beta.2] - 2026-12-25

### Fixed

- **WayFoundry-UI Contract Sync:**
  - Updated `wayfoundry-ui/web/viewer.js` fixture validation allowlists to accept the full `0.1.0-alpha` schema surface emitted by `wayfoundry` (`graph_definition_digest` and `graph_configuration_digest` on manifests and run projections, `principal`, `idempotency_key`, `cancelled_by`, `cancel_reason`, `suspension_failure`, `budgets`, `checkpoints`, `parent_node_id`, `item_key`, `retry_count`, `export-meta.json`, and `waiting_approval`/`suspended` statuses on paused graph instances and node visits).
  - Hardened `.github/workflows/integration.yml` to run `viewer.js`'s `validateFixtures()` against live `wayfoundry` SQLite (`--repo`) and exported bundle (`--bundle`) outputs in CI, and added regression coverage in `wayfoundry-ui/scripts/test_viewer.cjs`.

### Changed

- Added linked Bash (Linux/macOS) and PowerShell (Windows) CLI examples across documentation and READMEs.

## [v0.1.0-beta.1] - 2026-12-25

Promotes WayFoundry and WayFoundry-UI from alpha pre-releases to the first public **Beta** release (published as GitHub **Latest**, no longer marked Pre-release) after passing Rounds 4 and 5 of 10-agent isolated alpha testing with 0 P0/P1 blockers.

### Fixed

- **Security & Secret Redaction (P1):**
  - Redacted literal plaintext secrets in `WF-CONFIG-004` diagnostics across `config.ValidateSecretRef`, `providers.ResolveSecret`, `wayfoundry compile/check/run`, and `wayfoundry doctor` stdout JSON so accidental credentials or PostgreSQL DSNs never enter stderr, stdout, or CI logs.
- **Engine, Recovery & Concurrency (P1/P2):**
  - Required `FailureData.Retryable` before suspending under `outage_policy: suspend`, ensuring non-retryable `tool.FailureDependency` errors fail immediately instead of suspending.
  - Closed open node visits and graph instances (emitting paired `node.completed`/`graph.completed` events) and recorded elapsed `budgets.wall_clock_ms_used` when startup recovery expires a suspended run's wall-clock deadline (`WALL_CLOCK_EXHAUSTED`).
  - Rejected external edges entering `flow.Parallel` join or branch nodes (`WF-FLOW-002`), added support for chained sequential `flow.Parallel` regions, surfaced root cause on `RUN_ALREADY_TERMINAL`, reflected `suspended` node status in run projections, and seeded `ctx.RandomUint64` from `crypto/rand` by default when no explicit seed is provided.
- **Compiler, Digests & Validation:**
  - Included graph-scoped policies in base manifest `graph_configuration_digest`, reported runtime digests from `compile` and `manifest --environment`, emitted `WF-FLOW-006` on recursive `flow.Call` cycles and `WF-FILE-016` warnings on orphan prompts, guarded cascading `WF-FILE-028` diagnostics, enforced JSON max nesting depth 512 in `canon.DecodeStrict`, and hardened `wayfoundry new` (default `--module`, `<=63`-char `APP_ID`, existing-repo guard).
- **CLI Hygiene & Fail-Fast Validation:**
  - Routed unknown top-level command usage output (`wayfoundry <unknown>`) to `stderr` so `stdout` stays empty on all CLI error paths.
  - Added fail-fast CLI validation for `--principal-class`, `--idempotency-key`, `worker --concurrency`, `export` directory-over-file collisions, `resume` on succeeded runs (exit `2`), unreachable PostgreSQL stores (exit `5`), and fail-closed `approvals approve` on suspended incompatible runs.

### Added

- **Public Go SDK & CLI Operations:**
  - Declared `runtime.RunRecord`, `runtime.BudgetUsage`, and `runtime.Clock` directly in package `runtime`, marshaled `RunRecord.InputJSON`/`OutputJSON` as raw JSON (backwards-compatible with legacy base64), and added `runtime.LoadConfig` / `AdapterConfig`.
  - Added `--input-json` on `wayfoundry run`, `wayfoundry inspect --checkpoints`, `wayfoundry runs list --active --environment`, `wayfoundry doctor --strict` (with `non_terminal_runs` summary), and `wayfoundry manifest --environment`.
- **Release & Testing:**
  - Added comprehensive Round 4 and Round 5 regression suites (`wayfoundry/tests/alpha_round4_fixes_test.go`, `wayfoundry/tests/alpha_round5_fixes_test.go`) and scoped GitHub release notes generation with explicit `previous_tag_name`.

### Changed

- Promoted beta/RC tags (`-beta*`, `-rc*`) to publish as GitHub **Latest** (`prerelease: false`, `make_latest: true`) in `.github/workflows/release.yml`, keeping only `-alpha*` / `-dryrun*` tags marked as Pre-release.
- Moved the hero CLI quickstart one-liner from `landing/index.html` into the repository `README.md` / `wayfoundry/README.md`, and synchronized authoring, configuration, runtime API, and recovery guides.

## [v0.1.0-alpha.5] - 2026-12-24

### Fixed

- **Runtime, governance & durability (P1):**
  - Fixed past `--fixed-clock` timestamps immediately expiring `tool.Context.Cancellation()` by using relative remaining timeouts (`context.WithTimeout`) instead of wall-clock `context.WithDeadline`.
  - Made `flow.Collection` fail closed by default on unhandled item failures, added opt-in `.OnBranchOutcomes(...)` (matching `flow.Parallel`), and emitted `item_key` on collection `node.started`/`node.completed` events and `RunProjection.NodeVisits`.
  - Recorded `approval: "waived"`, `waiver_rule_id`, and `policy_digest` on `effect.started` events and `OperationRecord.WaiverRuleID` for `decision: trusted_waiver` operations.
  - Closed open `node_visits` and `graph_instances` (`status: "cancelled"`), cleared active sets, and recorded `cancelled_by` / `cancel_reason` on `CancelRun`.
  - Enforced pre-acceptance `StartRun` authorization when explicit `config/policies.yaml` grants are configured so unauthorized principal classes fail before `run.created`.
  - Returned `RUN_ALREADY_TERMINAL` from `Engine.ResumeRun` on terminal runs while preserving CLI `wayfoundry resume` exit code `6` recorded-summary output.
  - Surfaced `budget_exhausted` (`RETRIES_EXHAUSTED`, preserving original `Cause`) when run-wide `limits.retries` cuts off retryable failures before `MaxToolRetries`, and populated `provenance.input_artifact_ids` on derived artifacts committed after `artifact.ReadJSON`/`ReadBytes`.
- **Configuration, schemas & website (P1):**
  - Added strict raw-AST YAML type validation in `DecodeStrictYAML` (rejecting `!!null` scalars and bool/int coercion into string fields) and enforced `secret://env/<VAR>` format (`WF-CONFIG-004`), mapping unset secret env var errors to exit code `2`.
  - Synced `event-data.schema.json`, `graph-manifest.schema.json`, `run-projection.schema.json`, and `application-config.schema.json` with all emitted event fields, per-graph digests, and projection metadata.
  - Wrapped `go install` commands on `landing/index.html` in `<!--email_off-->` comments to prevent Cloudflare email obfuscation and aligned Quickstart Tab 3 + hero command with `./my-triage-app`.
- **CLI, store, compiler & documentation polish (P1/P2):**
  - Handled uninitialized `L2` stores gracefully (`runs list`, `artifacts list`, and `approvals list` exit `0` with `[]`; lookup/cancel/resume/export commands return `RUN_NOT_FOUND` exit `2` without creating `runtime.db`) and validated `--input` contracts before opening SQLite.
  - Enabled in-process `wayfoundry approvals approve|reject` (without `--resume`) for custom-adapter apps with `local`/`substantial` auth provenance, added content-hashed temp runner binary caching, and added SQLite secondary indexes on `runs`, `checkpoints`, `operations`, `approvals`, `tool_outcomes`, and `artifacts`.
  - Decoded `arguments_json` and `outcome_output_json` in exported `operations.json`, recorded `manifest_mismatch` + `export-meta.json` (supported by `wayfoundry-ui` bundles), and reported both `artifact_count` and `exported_artifact_count`.
  - Emitted per-graph `graph_definition_digest` and `graph_configuration_digest` in `manifest.gen.json`, rejected duplicate parallel edges (`WF-FLOW-002`), deduplicated multi-line Windows `WF-COMPILER-002` errors, added line/column tracking + empty-template rejection to prompt parsing (`WF-FILE-017`/`018`), listed allowed `--effect` values on `WF-GENERATOR-013`, connected terminal failure nodes in Mermaid/DOT outputs, and synchronized CLI help and operator/authoring docs.

### Added

- `flow.Collection(...).OnBranchOutcomes(...)` opt-in partial-failure handling for collection joins.
- `runtime.ValidateRunInput(...)` for pre-store input contract validation.
- Comprehensive Round 3 regression and event-schema conformance test suite (`wayfoundry/tests/alpha_round3_fixes_test.go`).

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
