---
title: The Wayfoundry CLI & Inspection
summary: A complete reference to every wayfoundry CLI command, stable exit codes, static manifest inspection, and dynamic run tracing.
status: validated
audience: workflow authors, reviewers, and operators
normative: false
requirements: ["WF-CLI-001", "WF-MANIFEST-001", "WF-EVENT-001", "WF-INSPECT-001", "WF-INSPECT-004"]
---

# The Wayfoundry CLI & Inspection

<div class="wf-prologue" markdown="1">

This guide is your day-to-day handbook for the `wayfoundry` command-line interface (CLI) and Wayfoundry's read-only inspection surfaces — from scaffolding and compiling to drawing Mermaid diagrams, inspecting live or historical runs, and scripting reliably with stable exit codes.

After reading this guide, you will know:

- Every `wayfoundry` CLI command, what it does, and when to run it.
- How static inspection (the compiled manifest) differs from dynamic inspection (the event log and run projection).
- How to read JSON vs. table output cleanly in scripts without scraping terminal colors.
- What every CLI exit code (`0` through `6`) means.
- How to trace parallel branches using causal links and step attempts.

</div>

!!! info "Explanatory, non-normative"
    This guide explains CLI usage and inspection in plain English. Official normative rules live in [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-MANIFEST-*`, `WF-EVENT-*`, `WF-INSPECT-*`) and the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-CLI-*`, `WF-SECURITY-*`).

---

## 1. Why Inspection Matters

Conventions like `flow.Chain` and folder-derived IDs save boilerplate, but conventions are only trustworthy when you can ask the framework: *"Show me exactly what you inferred."*

Wayfoundry's inspection layer is **strictly read-only** — inspecting never executes a graph, invokes a tool, or approves an action. It answers two distinct classes of questions:

- **Static inspection** (from `internal/wayfoundrygen/manifest.gen.json`): Which graphs and tools exist? Which tools or models can each graph use? Which steps can mutate external systems? Which exact Go file and line number defines each step?
- **Dynamic inspection** (from the event journal in `var/wayfoundry/runtime.db`): Which route did run `X` actually take? Which steps retried? What is currently paused in `waiting_approval`? Why did the run finish as `succeeded`, `failed`, or `outcome_unknown`?

---

## 2. Complete `wayfoundry` CLI Reference

Every command supports `--help`, writes canonical, ANSI-color-free JSON to `stdout` for automation, and writes human diagnostics to `stderr` (never printing secret values or approval tokens on either channel).

### 2.1 Scaffolding & Lifecycle Commands

| Command | What It Does |
| --- | --- |
| `wayfoundry new APP_ID PATH [--module PATH] [--pretend]` | Scaffolds a new Wayfoundry app (`go.mod`, `config/application.yaml`, `cmd/<app>/main.go`). |
| `wayfoundry generate graph CATEGORY NAME --major N [--repo PATH] [--pretend] [--force]` | Creates `app/<category>/<name>/v<N>/` with `contract.go`, `graph.go`, `nodes.go`, and `graph_test.go`. |
| `wayfoundry generate tool NAMESPACE NAME --effect EFFECT --major N [--repo PATH] [--pretend] [--force]` | Creates `app/tools/<namespace>/<name>/v<N>/` with `contract.go`, `tool.go`, and `tool_test.go`. |
| `wayfoundry generate target NAME [--consistency strong\|eventual] [--idempotency] [--repo PATH] [--pretend] [--force]` | Creates a reusable external-system capability profile at `app/targets/<name>/target.go`. |
| `wayfoundry destroy REL_DEF_DIR [--repo PATH] [--pretend] [--yes]` | Safely quarantines a definition directory into `var/wayfoundry/_quarantine/` (reversible; requires `--yes` and strictly validates paths under `app/`). |

### 2.2 Compiling, Checking, and Diagnostics

| Command | What It Does |
| --- | --- |
| `wayfoundry compile [--repo PATH] [--environment ENV] [--build-id ID]` | Statically validates `app/` and `config/` offline and atomically generates `internal/wayfoundrygen/`. |
| `wayfoundry check [--repo PATH] [--environment ENV] [--release]` | Recompiles in memory and verifies zero errors and zero stale files in `internal/wayfoundrygen/`. With `--release`, also enforces test and release gates. |
| `wayfoundry doctor [--repo PATH] [--environment ENV] [--strict]` | Checks Go version, configuration validity, durability profile, secret references, compiler health, generated-file freshness, and L2 SQLite store integrity + non-terminal run counts (`--strict` exits `2` on secret or compiler warnings). |
| `wayfoundry conformance [--repo PATH] [--environment ENV]` | Emits profile identity, specification/core pins, Go version, digests, and static conformance status. |
| `wayfoundry version` | Prints profile identity, runtime spec version, pinned core version/commit, and Go version. |

### 2.3 Static & Dynamic Inspection Commands

| Command | What It Does |
| --- | --- |
| `wayfoundry manifest [--repo PATH] [--environment ENV] [--format json]` | Validates and prints the compiled `internal/wayfoundrygen/manifest.gen.json` on `stdout` (pass `--environment ENV` to compute runtime `configuration_digest` and per-graph `graph_configuration_digest` matching `wayfoundry inspect`). |
| `wayfoundry graph GRAPH_ID [--repo PATH] [--environment ENV] [--format mermaid\|dot\|json] [--run RUN_ID] [--allow-manifest-mismatch]` | Renders a graph diagram from the manifest (and optionally overlays execution status from a persisted `L2`/`L3` run; fails closed with exit `4` on digest mismatch unless `--allow-manifest-mismatch` is set). |
| `wayfoundry inspect RUN_ID [--repo PATH] [--environment ENV] [--format json\|table] [--checkpoints]` | Reconstructs and prints a run's current projection directly from the `L2`/`L3` event journal (`--format table` includes run summary, budgets, terminal failure details, and per-node status/retries; `--checkpoints` includes persisted checkpoints). |
| `wayfoundry runs list [--repo PATH] [--environment ENV] [--status STATUS] [--active] [--graph GRAPH_ID] [--limit N] [--format json\|table]` | Lists persisted `L2`/`L3` runs newest-first with optional environment, status, `--active` (non-terminal), graph, and limit filters. |
| `wayfoundry artifacts list [--run RUN_ID] [--repo PATH] [--environment ENV] [--format json\|table]` | Lists committed artifact references for a run (or across all runs when `--run` is omitted). |
| `wayfoundry artifacts get ARTIFACT_ID [--version N] [--run RUN_ID] [--out PATH] [--repo PATH] [--environment ENV]` | Reads and SHA-256-verifies a committed artifact's bytes, writing to `stdout` or `--out`. |
| `wayfoundry export RUN_ID --out PATH [--repo PATH] [--environment ENV] [--format dir\|zip\|tar.gz] [--include-artifacts] [--allow-manifest-mismatch]` | Exports a self-contained offline inspection bundle (`manifest.json`, `events.json`, `run-projection.json`, `approvals.json`, `operations.json`, `tool-outcomes.json`, optional `failure.json`, and with `--include-artifacts`, `artifacts.json` + verified `artifacts/` payloads) for `wayfoundry-ui --bundle`. |
| `wayfoundry events RUN_ID [--repo PATH] [--environment ENV] [--after SEQUENCE]` | Lists immutable canonical events as a top-level JSON array `[...]` for an `L2`/`L3` run, optionally resuming after a specific sequence number (contrast with Go `StreamEvents` / API envelope `{"events": [...]}`). |

### 2.4 Executing, Approving, and Resuming Runs

| Command | What It Does |
| --- | --- |
| `wayfoundry run GRAPH_ID (--input FILE\|- \| --input-json JSON) [--repo PATH] [--environment ENV] [--principal ID] [--principal-class CLASS] [--wait] [--events] [--fixed-clock RFC3339] [--deterministic-ids] [--random-seed N] [--idempotency-key KEY] [--acknowledge-l1-data-loss]` | Starts a run (relative `--input` paths fall back to `--repo`); returns after acceptance (`queued` on L2 until resumed, or `succeeded`/terminal when `--wait` is passed, exiting `6` on non-success terminal/suspended outcomes). |
| `wayfoundry approvals list [--repo PATH] [--environment ENV] [--run RUN_ID]` | Lists pending human approval records in the `L2`/`L3` store. |
| `wayfoundry approvals show APPROVAL_ID [--repo PATH] [--environment ENV]` | Shows the full approval proposal, preview, scope, and `binding_digest`. |
| `wayfoundry approvals approve\|reject APPROVAL_ID --principal ID --principal-class CLASS --reason TEXT [--resume] [--fixed-clock RFC3339] [--repo PATH] [--environment ENV]` | Records an authenticated approval or rejection decision and optionally resumes the paused run immediately. |
| `wayfoundry resume RUN_ID [--repo PATH] [--environment ENV] [--events] [--fixed-clock RFC3339]` | Resumes a queued, suspended, or approved `L2`/`L3` run from its last committed checkpoint. |
| `wayfoundry cancel RUN_ID [--repo PATH] [--environment ENV] [--principal ID] [--principal-class CLASS] [--reason TEXT] [--idempotency-key KEY] [--events]` | Durably cancels an active or waiting `L2`/`L3` run and any pending approvals. |
| `wayfoundry worker [--repo PATH] [--environment ENV] [--worker-id ID] [--concurrency N]` | Runs a distributed multi-worker lease polling loop (**requires `L3` PostgreSQL durability**). |

!!! warning "Non-Interactive Commands Fail Closed"
    Wayfoundry CLI commands never pause waiting for interactive terminal prompts. Destructive actions like `wayfoundry destroy` require both an explicit target path and `--yes`, making unattended CI scripts safe by default.

---

## 3. Stable Exit Codes for Scripts and CI

Every `wayfoundry` command shares one fixed exit code table (`WF-CLI-002`) so shell scripts and CI pipelines never have to parse error strings:

| Exit Code | Category | Typical Cause |
| --- | --- | --- |
| **`0`** | Success | Command completed cleanly (or a waited run ended `succeeded`). |
| **`1`** | Unexpected internal failure | Internal I/O or runtime error. |
| **`2`** | Input / validation / not-found failure | Bad CLI flag, invalid YAML, invalid JSON input, compile validation error, or missing run/approval/artifact ID (`RUN_NOT_FOUND`). |
| **`3`** | Authorization / policy failure | Caller lacks permission or an approval decision was denied. |
| **`4`** | Compatibility / staleness failure | Stale `internal/wayfoundrygen/` files, corrupt manifest, or incompatible resume digest. |
| **`5`** | Dependency / storage unavailable | Cannot open `L2` SQLite store or inspect an out-of-process `L1` run. |
| **`6`** | Run failure / suspended | A `--wait` run ended in `failed`, `partially_completed`, `outcome_unknown`, `cancelled`, or `suspended`. |

---

## 4. How to Read an Inspection Trace

When troubleshooting a real run, follow this simple checklist:

1. **Check the fingerprints first:** Verify `definition_digest` on the run projection against `manifest.gen.json` so you know you are viewing the exact build that ran.
2. **Trace causal order, not just timestamps:** Parallel branches (`flow.Parallel`, `flow.Collection`) overlap in wall-clock time. Follow `causation_event_id` links and gap-free `sequence` numbers (`1, 2, 3, ...`) to see what triggered what.
3. **Distinguish nodes from retries and attempts:** Tool and model retries execute within the same `node_attempt_id` (tracked via `node.retry_scheduled` events and `retry_count` on `node_visits` + `budgets.retries_used`), while loop re-entries or restarts create new `node_visits`.
4. **Watch for explicit gaps:** If sensitive fields were redacted or older events were trimmed by retention rules, Wayfoundry inserts explicit redaction metadata or `observation.gap` markers instead of silently omitting history.

### 4.1 Sample Canonical Event Envelope

`wayfoundry events <RUN_ID>` writes a top-level JSON array (`[...]`) where each element follows `docs/reference/schemas/event-envelope.schema.json`:

```json
{
  "schema_version": "0.1.0-alpha",
  "event_id": "019a9f51-...",
  "run_id": "019a9f51-...",
  "sequence": 4,
  "occurred_at": "2026-01-01T00:00:00Z",
  "type": "node.completed",
  "subject": { "kind": "node", "id": "acme/task/greet/v1#prepare" },
  "execution": {
    "graph_id": "acme/task/greet/v1",
    "graph_instance_id": "019a9f51-...",
    "node_id": "acme/task/greet/v1#prepare",
    "node_attempt_id": "019a9f51-...",
    "attempt": 1
  },
  "data": { "status": "succeeded", "node_attempt": 1 },
  "causation_event_id": "019a9f51-...",
  "correlation_id": "019a9f51-...",
  "redaction": { "classification": "internal", "redacted_fields": [] }
}
```

---

## 5. What Can Fail During Inspection?

- **App has not compiled yet:** `wayfoundry manifest` and `wayfoundry graph` require a valid `internal/wayfoundrygen/manifest.gen.json` produced by `wayfoundry compile`.
- **Inspecting an `L1` run from another command:** `L1` runs live only inside the running process's memory. To inspect an `L1` run's events from the CLI, pass `--wait --events` to `wayfoundry run`; for post-run inspection with `wayfoundry inspect` and `wayfoundry events`, use `L2` durability.
- **Line-number drift:** Comparing an older archived manifest against newer edited Go files on disk can show shifted line numbers.
- **Waiting vs. failed:** A run paused at `waiting_approval` is healthy and waiting for a human decision — check `wayfoundry approvals list` rather than assuming it crashed.

---

## 6. Specification Reference and Next Steps

- **Normative specifications:** [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-MANIFEST-*`, `WF-EVENT-*`, `WF-INSPECT-*`), [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-CLI-*`, `WF-SECURITY-*`), and the [Manifest & Event JSON Schemas](../reference/schemas/index.md).
- **Requirement evidence:** [CLI & Inspection requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-inspection) in the Requirement Evidence Catalog.
- **Continue reading:** See how applications call Wayfoundry programmatically in the [Runtime API Guide](runtime-api.md), or explore a recorded trace visually in the [Interactive Run Viewer](../operate/run-viewer.md).
