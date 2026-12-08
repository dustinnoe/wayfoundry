---
title: The Life of a Run
summary: Trace how Go source code becomes a compiled manifest, an accepted run, a checkpointed execution, and an inspectable terminal outcome.
status: validated
audience: workflow authors, operators, and visualization builders
normative: false
requirements: ["WF-COMPILER-001", "WF-API-003", "WF-EVENT-001", "WF-PERSIST-001", "WF-RECOVERY-001", "WF-SCHEDULE-009", "WF-STATE-005", "WF-LIMIT-001", "WF-LIMIT-004"]
---

# The Life of a Run

<div class="wf-prologue" markdown="1">

This guide walks through the complete lifecycle of a Wayfoundry workflow — from writing Go files on your laptop to compiling, accepting a run, enforcing budgets, pausing for human approvals, recovering after a restart, and recording a final outcome.

After reading this guide, you will know:

- The exact boundary between **compile time** (what can happen) and **run time** (what did happen).
- How every stage of a run is stored and tracked across `app/`, `internal/wayfoundrygen/`, and `var/wayfoundry/`.
- How deterministic scheduling, retries, and default resource limits protect every run.
- The difference between `L1` (in-memory) and `L2` (restart-recoverable) execution.
- The five honest terminal outcomes a graph can return — and why Wayfoundry never hides uncertainty.

</div>

!!! info "Explanatory, non-normative"
    This guide explains the execution lifecycle in plain English. Authoritative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-API-*`, `WF-SCHEDULE-*`, `WF-LIMIT-*`, `WF-ERROR-*`), [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-EVENT-*`), and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-PERSIST-*`, `WF-RECOVERY-*`).

---

## 1. Two Halves of the Lifecycle: Compile Time and Run Time

Every Wayfoundry workflow travels through two distinct phases:

```text
write code -> discover -> compile -> inspect -> start -> run -> pause/resume -> finish
                               \                   \
                         manifest map          event log + checkpoints
```

- **Compile time** answers: *"What is this workflow allowed to do?"*
- **Run time** answers: *"What actually happened during this specific execution?"*

Reading raw Go files cannot tell you which branch run `#42` took at 2:00 AM, and reading plain text logs cannot show you which branches existed in the graph but were skipped. Separating the static map from the append-only event log means diagrams, live progress views, audit queries, and crash recovery all share one consistent source of truth.

```mermaid
sequenceDiagram
    autonumber
    participant Author
    participant Compiler
    participant Runtime
    participant Journal
    participant Operator
    Author->>Compiler: wayfoundry compile (Go graphs + YAML config)
    Compiler-->>Author: Manifest map, schemas, bindings, and registry
    Author->>Runtime: Start run with validated Input
    Runtime->>Journal: Record run.created, steps, and L2 checkpoints
    Runtime-->>Operator: Pause at waiting_approval if policy requires it
    Operator->>Runtime: Approve or reject with verified identity
    Runtime->>Journal: Resume same run, finish, and record terminal outcome
```

*Figure: The compiler builds the static blueprint; the runtime appends events and checkpoints to the journal. When policy pauses a run for human approval, the operator approves the exact operation and the same run picks up where it left off.*

---

## 2. Where Each Stage Lives on Disk

| Stage | Where You See It | Who Writes It? |
| --- | --- | --- |
| **1. Authoring** | Go packages and prompts in `app/`; YAML settings in `config/`. | You (or `wayfoundry generate`) |
| **2. Compiling** | Generated Go wiring, bindings, schemas, and `manifest.gen.json` in `internal/wayfoundrygen/`. | `wayfoundry compile` (automatically) |
| **3. Accepting & Running** | Private graph `State` and scheduler ready queue inside the runtime process. | Wayfoundry runtime |
| **4. Checkpointing (`L2`)** | Atomic SQLite tables (`var/wayfoundry/runtime.db`) and staged artifact files (`var/wayfoundry/artifacts/`). | Wayfoundry runtime |
| **5. Recording History** | Append-only, gap-free event envelopes tagged with run, graph, node, attempt, and causation IDs. | Wayfoundry runtime |
| **6. Inspecting** | `wayfoundry inspect`, `wayfoundry events`, `wayfoundry graph`, Runtime API, and the web Run Viewer. | Read-only tooling |

---

## 3. Step-by-Step Journey of a Run

### 3.1 Discovery, Compilation, and Fingerprinting

When you run `wayfoundry compile`:

1. **Discovery** walks `app/` and maps folder paths to durable IDs (`acme/orchestrator/issue-triage/v1`).
2. **Static validation** checks types, topology, bounds, and permissions without running any handler code.
3. **Fingerprinting** computes two canonical SHA-256 digests:
   - `definition_digest` — covers your graphs, tools, contracts, prompt templates, and compiled semantics (ignoring non-semantic formatting and ordinary comments).
   - `configuration_digest` — covers your resolved, secret-redacted settings.

Every run pins both digests when it starts so a paused run can never silently resume on incompatible code or settings.

### 3.2 Run Acceptance

Starting a run (`wayfoundry run` or `StartRun`) is a strict acceptance gate:

1. Wayfoundry verifies that the requested `graph_id` exists in the compiled registry and matches the active build.
2. It validates `Input` against the graph's JSON Schema contract.
3. It checks caller authorization, effective limits, and storage health.
4. It assigns a unique `workflow_id` and `run_id` (UUIDv7) and commits `run.created` before returning acceptance.

If you start a run with an **idempotency key** and retry the exact same request after a network hiccup, Wayfoundry returns the original run rather than launching a duplicate.

### 3.3 Deterministic Step Scheduling

Once accepted, the scheduler executes ready steps according to strict rules:

- **Sequential by default:** Steps execute one at a time in graph order.
- **Explicit concurrency only:** Work runs concurrently only inside declared `flow.Parallel` or `flow.Collection` regions. Each concurrent branch receives an isolated copy of `State`, and branch results always merge in the exact declared order.
- **Deterministic queue ordering:** Ready work is ordered by its structural position in the graph — never by random UUIDs or clock timestamps.
- **No join-local early exit in 0.1:** All branches of a `flow.Parallel` or `flow.Collection` run to completion (or their own terminal state) before the join step evaluates.

### 3.4 Tool Gates and Human Approvals

Whenever a step invokes a tool — whether directly from Go or via an AI model — the runtime runs the same security pipeline:

1. Validate tool `Input` against its contract.
2. Confirm the graph declared `flow.Uses(...)` and its category permits the tool's effect.
3. Resolve and normalize the tool's `resource_scopes` template.
4. Evaluate `config/policies.yaml` (**allow**, **deny**, or **require approval**).
5. If approval is required, persist the intent and approval record, emit `approval.requested`, and pause the run in `waiting_approval`.
6. Once an authorized human approves (and `binding_digest` confirms nothing changed), execute the tool under one stable logical `operation_id` and record its honest outcome.

### 3.5 Checkpoints and Durability (`L1` vs. `L2`)

| Profile | Storage Backend | Checkpoint Policy | Resume Policy | Best Used For |
| --- | --- | --- | --- | --- |
| **`L1`** | Built-in in-memory store (no `storage:` block allowed) | `none` | `restart_only` | Unit tests, deterministic local experiments, ephemeral jobs. Outside `test`, requires `--acknowledge-l1-data-loss`. |
| **`L2`** (default) | Local SQLite (WAL mode) + local filesystem (`var/wayfoundry/`) | `node_boundaries` | `pinned_definition` | Real local and single-node workflows that pause for approvals or need crash recovery. |

In `L2` mode, Wayfoundry saves an atomic checkpoint at every step boundary, parallel branch completion, approval pause, and external tool effect. If the process crashes or restarts, resuming picks up the **exact same `run_id`** without re-running completed steps or branches.

---

## 4. Built-In Safety Budgets and Retry Rules

Every Wayfoundry run starts with finite guardrails out of the box so a buggy prompt or slow API can never run forever:

| Resource Limit | Default Value | Notes |
| --- | --- | --- |
| `wall_clock` | **15 minutes** (`900000 ms`) | Absolute deadline — continues ticking across approval waits, suspension, and downtime. |
| `transitions` | **256** | Maximum node-to-node step transitions in one run. |
| `model_calls` | **32** | Maximum structured AI model invocations. |
| `tool_calls` | **64** | Maximum tool invocations. |
| `retries` | **32** | Run-wide ceiling across all retry attempts combined. |
| `concurrency` | **4** | Maximum parallel branches executing simultaneously. |
| Serialized state size | **1 MiB** | Store large payloads as run-owned artifacts (`artifact.CommitJSON` / `CommitBytes`) instead of inside `State`. |

### 4.1 Automatic Retry Policy

- **Read-only tools (`pure`, `read`) and AI model calls** receive up to **2 automatic retries** on retryable transient errors (each retry debits the run-wide `32` retry ceiling).
- **Mutating tools (`write`, `communicate`, `destroy`)** are **never** retried automatically unless the tool explicitly declares `tool.Idempotency(...)` or `tool.Reconcile(...)`.

You can tighten any limit in `config/application.yaml`, an environment overlay, or `flow.Limits(...)` inside `graph.go`, but configuration can never relax safety ceilings or exceed a parent graph's remaining budget.

---

## 5. Honest Terminal Outcomes

Every Wayfoundry graph ends in exactly one of **five domain outcomes** (plus `cancelled` when an operator stops a run cleanly with no unresolved external effect):

| Terminal Status | Meaning |
| --- | --- |
| **`succeeded`** | The graph reached `flow.Finish` and returned a contract-valid `Output`. |
| **`empty`** | The graph finished normally with no qualifying domain result (for example, a search found zero matches) and no error. |
| **`failed`** | The graph encountered a structured failure (`validation`, `policy`, `dependency`, `budget`, etc.) and did not report success. |
| **`partially_completed`** | Some promised work completed and was preserved, while remaining work failed. |
| **`outcome_unknown`** | A reachable external side effect timed out or crashed mid-call and Wayfoundry cannot prove whether it committed. |
| **`cancelled`** | An operator stopped pursuit cleanly before any external effect was left uncertain. (Cancellation never claims prior external writes were rolled back.) |

!!! warning "Cancellation Cannot Erase Uncertainty"
    If an operator cancels a run while a `write` tool is already in flight and its remote result cannot be verified, the run terminates as **`outcome_unknown`** — never a misleading `cancelled` or `succeeded`.

---

## 6. What Can Fail Along the Way?

- **Bad input or output:** Rejected by contract schema validation (`CONTRACT_VALIDATION_FAILED`) before execution or before publishing results.
- **Exhausted budget or deadline:** Halts the run cleanly with a `budget` failure; remember that absolute wall-clock deadlines continue across approval pauses.
- **Incompatible code change on resume:** If you rename a node or change contracts while an `L2` run is paused, resume refuses to run on the mismatched `definition_digest` instead of silently corrupting state.
- **Lost L1 state:** Stopping an `L1` process permanently discards its in-memory runs, events, and artifacts.
- **Mid-effect crash:** Handled according to the tool's declared safety rule (`Idempotency`, `Reconcile`, or `NeverAutoRetry` → `outcome_unknown`).

---

## 7. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-API-*`, `WF-SCHEDULE-*`, `WF-LIMIT-*`, `WF-ERROR-*`), [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md), and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md).
- **Requirement evidence:** [The Life of a Run requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-lifecycle) in the Requirement Evidence Catalog.
- **Continue reading:** [Application Layout](../build/application-layout.md) gives you a complete directory-by-directory map of a Wayfoundry repository, or see [Persistence, Checkpoints, and Recovery](../operate/recovery.md) for a deep dive into crash safety.
