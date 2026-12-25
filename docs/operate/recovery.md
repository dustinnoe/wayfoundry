---
title: Persistence, Checkpoints, and Recovery
summary: How L2 SQLite checkpoints, staged artifacts, owner epochs, and crash-mid-tool-call recovery let workflows resume safely without duplicating side effects.
status: validated
audience: operators, runtime implementers, and authors of effectful workflows
normative: false
requirements: ["WF-PERSIST-001", "WF-PERSIST-005", "WF-PERSIST-006", "WF-PERSIST-008", "WF-PERSIST-031", "WF-PERSIST-039", "WF-PROFILE-001", "WF-EFFECT-010", "WF-EFFECT-014", "WF-RECOVERY-001", "WF-RECOVERY-008", "WF-MIGRATION-001", "WF-FAULT-001", "WF-AUTHOR-063"]
---

# Persistence, Checkpoints, and Recovery

<div class="wf-prologue" markdown="1">

This guide explains how Wayfoundry saves workflow progress to disk in `L2` mode, resumes paused or interrupted runs on the exact same `run_id`, and handles the hardest problem in workflow engineering: crashing right in the middle of an external API call.

After reading this guide, you will know:

- What a Wayfoundry checkpoint stores — and why completed parallel branches are never re-run after a crash.
- The complete state machine of a Wayfoundry run from `Running` through `WaitingApproval`, `Suspended`, and terminal outcomes.
- How Wayfoundry resolves crashes mid-tool-call (`Idempotency`, `Reconcile`, or `NeverAutoRetry` → `outcome_unknown`).
- How SQLite Write-Ahead Logging (WAL), staged artifact commits, and **owner epochs** protect disk state from corruption or stale processes.
- What happens when your code or config changes while an `L2` run is paused.

</div>

!!! info "Explanatory, non-normative"
    This guide explains persistence and recovery in plain English. Official normative rules live in [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-PERSIST-*`, `WF-RECOVERY-*`, `WF-EFFECT-*`, `WF-MIGRATION-*`, `WF-FAULT-*`, `WF-PROFILE-*`) and the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md).

---

## 1. What a Checkpoint Saves

In **`L2`** mode, Wayfoundry saves a verified checkpoint inside `var/wayfoundry/runtime.db` at every safe boundary (step completion, parallel branch completion, approval pause, and external tool effect). Think of it like a save file in a video game that records:

- **Isolated graph states:** Each active parent and child graph's serialized `State` (kept completely separate).
- **Ready work & completed work:** Exactly which steps already finished, which parallel branches already completed, and which ready steps are next in deterministic structural order (never ordered by random UUIDs or wall-clock timestamps).
- **Remaining budgets:** Remaining wall-clock deadline, transition count, model/tool call counts, and retry budget.
- **Integrity pins:** Exact `last_event_id`, `snapshot_digest`, `definition_digest`, and `configuration_digest`.

!!! tip "Parallel Branches Never Redo Finished Work"
    Because Wayfoundry checkpoints each parallel branch's result individually, if `SearchCode` finishes and your process loses power while `SearchDocs` is still running, restarting **reuses `SearchCode`'s saved result**, finishes `SearchDocs`, and then runs the join step cleanly.

---

## 2. The Run State Machine

Resuming always keeps the **exact same `run_id`**. A paused approval wakes only after an authenticated decision, and terminal runs never restart:

```mermaid
stateDiagram-v2
    [*] --> Running
    Running --> WaitingApproval: paused for human approval
    Running --> Suspended: process restarted or interrupted
    WaitingApproval --> Running: human approved
    Suspended --> Queued: compatible code & config verified
    Queued --> Running: scheduler picks up run
    Running --> Succeeded: valid Output returned
    Running --> Empty: valid empty completion
    Running --> Failed: structured failure
    Running --> PartiallyCompleted: some work preserved, rest failed
    Running --> OutcomeUnknown: external effect uncertain
    Running --> Cancelled: stopped cleanly
    Succeeded --> [*]
    Empty --> [*]
    Failed --> [*]
    PartiallyCompleted --> [*]
    OutcomeUnknown --> [*]
    Cancelled --> [*]
```

*Figure: State transitions of a durable `L2` run. Every terminal outcome is final and permanent.*

---

## 3. Surviving a Crash Mid-Tool-Call

Picture the scariest moment in distributed workflows:

```text
call remote API -> remote API succeeds -> our server crashes -> we never saved the reply
```

If an engine blindly retries, you get duplicate tickets or double-charged credit cards. If it blindly marks the step failed, it hides a real external change that actually happened.

Wayfoundry avoids both traps by writing the tool **intent** (with a stable logical `operation_id`, `first_started_at`, and resolved target capabilities) to SQLite **before** calling the adapter. When the server restarts and sees a started, unacknowledged external operation, it obeys the tool's declared **`tool.Target(...)`** profile (shared from `app/targets/<name>/target.go` with optional per-tool overrides, or the legacy shorthand options):

| Target / Tool Declaration | What Recovery Does | Result |
| --- | --- | --- |
| **`tool.IdempotencyKey(...)`** (within `tool.Retention`) | Retries using the **exact same persisted idempotency key**. If downtime exceeds `Retention`, refuses blind replay and falls back to `VerifyWith` (or `outcome_unknown`). | Remote API deduplicates the request and returns the original outcome cleanly without risking stale-key duplicates. |
| **`tool.StrongConsistency()` + `tool.VerifyWith(fn)`** | Runs the tool's **read-only** reconcile handler (`Reconciled`, `Absent`, `ReconcilePending`, or `ReconcileUnknown`). | Adopts proved outcome, safely runs if proved `Absent`, re-probes on `Pending`, or reports `outcome_unknown`. |
| **`tool.EventualConsistency(window, MaxProbes)` + `tool.VerifyWith(fn)`** | Runs immediate probe #1 during startup recovery; if `ReconcilePending`, leaves the run `suspended` so `ResumeRun` finishes bounded backoff probes without blocking boot. **Forbids `Absent` from auto-retrying the write.** | Converges cleanly to `Reconciled` once remote replicas settle, or lands honestly in `outcome_unknown` if the settle window/probe budget runs out — zero duplicate writes. |
| **`tool.Unverifiable()` / `tool.NeverAutoRetry()`** (default) | Does **not** re-call the mutating API. | Ends honestly as **`outcome_unknown`** with safe diagnostic evidence for an operator. |

Read-only (`pure`, `read`) tools and AI model calls are automatically eligible for up to 2 retries on transient errors within the run-wide `32` retry ceiling. Built-in HTTP model providers also honor `Retry-After` headers on `429`/`5xx` responses (up to 60 seconds inline).

When `outage_policy: suspend` is enabled (globally in `config/application.yaml` / `config/environments/<env>.yaml`, or per profile in `config/models.yaml`) under `L2` or `L3`:

- **Tool outages:** Exhausting retries or reconciliation probes on a recoverable outage (retryable `dependency`, `timeout`, or `rate_limited`) checkpoints settled work and suspends the run (`reason: dependency_outage`) for later `ResumeRun`. Non-retryable `dependency` errors fail immediately, and `never_auto_retry` tools still end as `outcome_unknown`.
- **LLM provider outages:** Exhausting `retry_ceiling` (or receiving a `Retry-After` cooldown longer than 60 seconds) on retryable provider errors (`rate_limited`, `timeout`, `unavailable`) checkpoints settled work and suspends the run (`reason: model_outage`) as long as remaining `wall_clock`, `model_calls`, token, and cost budgets allow a future attempt. Non-retryable errors (`refused`, `invalid_response`, `internal`, schema validation failures, and budget exhaustion) always fail immediately rather than suspending.

---

## 4. Storage Integrity: SQLite WAL, Staged Artifacts, and Owner Epochs

### 4.1 Atomic SQLite WAL Transactions (`var/wayfoundry/runtime.db`)

`L2` metadata persistence uses SQLite configured with **Write-Ahead Logging (WAL)**, strict synchronous commits, and foreign keys so event appends, checkpoint snapshots, approval records, and ready-work updates commit atomically at each boundary.

### 4.2 Staged Artifacts (`var/wayfoundry/artifacts/`)

When a step calls `artifact.CommitJSON` or `artifact.CommitBytes`, Wayfoundry writes the complete bytes to a temporary file, flushes (`fsync`), computes the SHA-256 digest, and atomically moves it into place **before** publishing an `ArtifactRef` into `State` or the event log. Every later read re-verifies both SHA-256 digest and byte size — a mismatch is flagged immediately as corruption/tampering.

### 4.3 Owner Epoch Fencing

What if an old process stalls during garbage collection, a new process starts and takes over `var/wayfoundry/runtime.db`, and then the old process wakes up late and tries to write?

Wayfoundry acquires an exclusive **owner epoch** (a monotonically increasing turn number) at startup. Any stale process carrying an older epoch is immediately fenced out and rejected before it can corrupt events, checkpoints, or tool records.

---

## 5. Code Changes, Migrations, and `L1` vs. `L2`

### 5.1 Pinned Definitions on Resume (`pinned_definition`)

Every `L2` run pins the per-graph `graph_definition_digest` and `graph_configuration_digest` it started with. Cosmetic edits (comments, whitespace, Go doc comments) and side-by-side major versions (`wayfoundry generate graph ... --major 2`) keep existing `v1` digests stable so paused `v1` runs resume cleanly. If you make a breaking edit to `graph.go`, contracts, or `limits` on an active graph while a run is paused in `waiting_approval` or `suspended`, `wayfoundry resume <RUN_ID>` refuses to resume against mismatched code (exit code `4`, `INCOMPATIBLE_DEFINITION`). Note that terminal runs (`succeeded`, `empty`, `failed`, `cancelled`, `partially_completed`, `outcome_unknown`) are immutable and cannot be resumed — fix the bug and start a new run instead (`outage_policy: suspend` enables checkpoint resume across recoverable dependency/model outages). See [Upgrading in Production](upgrading-in-production.md) for a step-by-step rollout checklist.

### 5.2 Honest `L1` Behavior

In `L1` mode, checkpointing is fixed to `none` and resume policy is `restart_only`. Everything lives in memory and disappears permanently when the process exits. Never deploy `L1` when you need crash recovery or multi-hour human approvals.

---

## 6. What Can Fail?

- **L1 process exit:** All active runs, events, approvals, and artifacts disappear immediately.
- **Incompatible code or config change:** Resume rejects the digest mismatch cleanly instead of loading old state into incompatible Go structs.
- **Corrupt or missing disk files:** Startup verifies the SQLite schema, WAL integrity, artifact directory, `last_event_id`, and `snapshot_digest`, halting cleanly before scheduling work if damage is detected.
- **Stale worker process:** Fenced by owner epoch before any stale write or late adapter response can overwrite committed history.
- **Expired wall-clock deadline:** Remember that absolute run deadlines continue ticking while a run is paused in `waiting_approval` or suspended during downtime (`WF-RECOVERY-012`). Ensure `limits.wall_clock` exceeds your approval validity window (the compiler warns on human approval rules when `approval.validity > limits.wall_clock`). Note that `wayfoundry run --wait` exits with code `6` whenever a run finishes in a non-success status or pauses in `suspended` (while `waiting_approval` exits `0`). In deterministic tests using `--fixed-clock` on `wayfoundry run`, pass the matching `--fixed-clock` to `wayfoundry approvals approve|reject`, `wayfoundry resume`, and `wayfoundry cancel` as well.

---

## 7. Specification Reference and Next Steps

- **Normative specifications:** [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-PERSIST-*`, `WF-RECOVERY-*`, `WF-EFFECT-*`, `WF-MIGRATION-*`, `WF-FAULT-*`, `WF-PROFILE-*`), [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), and the [Checkpoint](../reference/schemas/checkpoint.schema.json) & [Resume Record](../reference/schemas/resume-record.schema.json) schemas.
- **Requirement evidence:** [Persistence, Checkpoints, and Recovery requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-recovery) in the Requirement Evidence Catalog.
- **Continue reading:** See how events, artifacts, and run projections power debugging and visual tools in [Observability, Artifacts, and Visualization](observability-and-visualization.md).
