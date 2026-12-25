---
title: Runtime API Guide
summary: How Go callers, CLI commands, and HTTP services start, control, approve, resume, and stream Wayfoundry runs through one transport-neutral interface.
status: validated
audience: application developers, transport implementers, and operators
normative: false
requirements: ["WF-API-001", "WF-API-002", "WF-API-003", "WF-API-004", "WF-API-005", "WF-API-006", "WF-API-007"]
---

# Runtime API Guide

<div class="wf-prologue" markdown="1">

This guide explains the **Wayfoundry Runtime API** — the small, transport-neutral set of eight operations shared by Go callers, CLI commands, and HTTP or gRPC servers.

After reading this guide, you will know:

- All eight lifecycle operations (`StartRun`, `GetRun`, `CancelRun`, `ListReadyApprovals`, `DecideApproval`, `ResumeRun`, `InspectRun`, `StreamEvents`).
- How authenticated principals and idempotency keys make retries safe over unreliable networks.
- What `StartRun` guarantees upon acceptance — and how `acceptance_unknown` handles dropped connections honestly.
- How `StreamEvents` distinguishes catching up (`current_end`) from trimmed history (`retention_lost`).
- How safe public failures carry stable machine codes, correlation IDs, and retry hints without leaking secrets.

</div>

!!! info "Explanatory, non-normative"
    This guide explains the Runtime API in plain English. Official normative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-API-001`–`007`), [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md), and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md).

---

## 1. Eight Transport-Neutral Operations

Whether you invoke Wayfoundry in-process from Go, via the `wayfoundry` CLI, or through an HTTP service wrapper, the runtime exposes the exact same eight operations:

| Operation | Mutates State? | Purpose |
| --- | --- | --- |
| **`StartRun`** | Yes | Validates input, permissions, limits, and build compatibility, then accepts a new run and returns `WorkflowID`, `RunID`, and `Status` (fetch full `OutputJSON` and `Failure` via `GetRun(resp.RunID)`). |
| **`GetRun`** | No | Returns a lightweight current run summary (`status`, digests, counts, terminal outcome). |
| **`CancelRun`** | Yes | Requests clean cancellation of an active or waiting run (never claiming committed external effects were rolled back). |
| **`ListReadyApprovals`** | No | Lists pending human approval records visible to the authenticated principal. |
| **`DecideApproval`** | Yes | Records an authenticated `approved` or `rejected` decision bound to a specific `approval_id` and `proposal_digest` (`binding_digest`). |
| **`ResumeRun`** | Yes | Continues a suspended or approved `L2` run from its last durable checkpoint after verifying definition compatibility. |
| **`InspectRun`** | No | Returns the full authorized run projection (node visits, edge traversals, tool outcomes, approvals, and artifact metadata). |
| **`StreamEvents`** | No | Streams gap-free canonical events for a run after a caller-supplied `(run_id, after_sequence)` cursor. |

Every operation exchanges plain, validated data records — never raw SQLite handles, internal scheduler queues, private checkpoints, or adapter credentials.

---

## 2. Authenticated Principals and Idempotency Keys

Over any real network, a client can send `StartRun` or `DecideApproval`, lose its connection before receiving the reply, and wonder: *"Did my request go through? If I retry, will I start two runs?"*

Wayfoundry solves this by requiring every mutating operation to supply:

1. **An authenticated `principal`** — the verified person or service making the call (for example, `user:ada` with principal class `operator` or `approver`).
2. **An `idempotency_key`** — a caller-chosen identifier for one logical request (for example, `start-ISSUE-1042`).

Here is how idempotency behaves:

- **Exact repeat (same key + same canonical arguments):** Wayfoundry returns the **original** `workflow_id`, `run_id`, and `accepted_sequence` without creating a duplicate run.
- **Mismatched repeat (same key + different arguments):** Wayfoundry rejects the call with a `conflict` failure (`retry_hint: "do_not_retry"`) instead of guessing which payload you meant.

---

## 3. Acceptance Guarantees and `acceptance_unknown`

`StartRun` is a real durability acceptance boundary, not an unchecked fire-and-forget queue write:

1. Before accepting, Wayfoundry validates the target `graph_id`, `Input` schema, caller authorization, effective resource limits, build compatibility, and storage health.
2. Only after the start intent and `run.created` event commit to the configured durability boundary (memory for `L1`, SQLite WAL for `L2`) does `StartRun` return `accepted_sequence: 1`.
3. If a pre-commit check fails, the client gets a clear rejection (`INPUT_CONTRACT_VIOLATION`, `authorization_denied`, etc.).
4. If the transport or storage connection drops in the narrow window where commit cannot be proved, the runtime surfaces an explicit **`acceptance_unknown`** error with a `correlation_id`. The caller can safely inspect or retry with the **exact same `idempotency_key`**.

---

## 4. Resumable Event Streaming (`StreamEvents`)

Event consumers only persist two small values: `run_id` and the last `sequence` number processed. To resume listening after a disconnect or restart, call:

```text
StreamEvents(run_id, after_sequence)
```

Wayfoundry returns ordered events together with an explicit boundary marker so consumers never confuse two very different conditions:

- **`boundary: "current_end"`, `history_complete: true`:** You have caught up to the latest event recorded so far — keep polling or waiting.
- **`retention_lost`:** Your requested cursor points older than retained history that was trimmed by retention policy — recover from a projection or external archive rather than assuming "nothing happened."

---

## 5. Typical Call Sequence and Conformance Vectors

A standard client lifecycle holds only `run_id` and its last event `sequence`:

```go
reg, err := wayfoundrygen.Registry(wayfoundrygen.Adapters{}, wayfoundrygen.Providers{})
if err != nil {
	return err
}
rt, err := runtime.Open(runtime.OpenOptions{
	RepoRoot:        ".",
	Environment:     "production",
	Registry:        reg,
	ContractSchemas: wayfoundrygen.ContractSchemas,
	PromptTemplates: wayfoundrygen.PromptTemplates,
})
if err != nil {
	return err
}
defer rt.Shutdown(ctx)

resp, err := rt.StartRun(ctx, runtime.StartRunRequest{
	GraphID:        "acme/orchestrator/issue-triage/v1",
	InputJSON:      inputBytes,
	Principal:      runtime.Principal{PrincipalID: "user:ada", PrincipalClass: "operator", AuthenticationMethod: "oidc", Assurance: "high"},
	IdempotencyKey: "start-ISSUE-1042",
	Wait:           true,
})
// StartRunResponse exposes: WorkflowID, RunID, Status.
rec, err := rt.GetRun(resp.RunID)        // returns runtime.RunRecord (RunID, Status, OutputJSON, Failure, LastSequence, BudgetUsed)
events, err := rt.StreamEvents(resp.RunID, 0) // returns ([]runtime.EventEnvelope, error)
pending, err := rt.ListReadyApprovals(resp.RunID) // pass "" to list across all runs
if len(pending) > 0 {
	_, err = rt.DecideApproval(ctx, runtime.DecideApprovalRequest{
		ApprovalID:     pending[0].ApprovalID,
		Approve:        true,
		BindingDigest:  pending[0].BindingDigest,
		IdempotencyKey: "approve-" + pending[0].ApprovalID,
		Reason:         "Verified",
		ResumeNow:      true,
		Principal:      runtime.Principal{PrincipalID: "user:reviewer", PrincipalClass: "approver", AuthenticationMethod: "oidc", Assurance: "high"},
	})
}
// To resume a suspended or approved run explicitly:
resumed, err := rt.ResumeRun(ctx, resp.RunID) // returns (runtime.RunRecord, error); returns RUN_ALREADY_TERMINAL on terminal runs
```

For wiring external tool adapters from `config/application.yaml` (and environment overlays) without duplicating YAML parsing, call `runtime.LoadConfig(repoRoot, env)` and read `appCfg.Adapter(key)` / `adCfg.ResolveCredential()`. For deterministic tests and custom retry ceilings, `runtime.OpenOptions` also exposes `Clock` (e.g., `&runtime.FixedClock{Current: t}`), `UUIDs` (e.g., `runtime.NewDeterministicUUIDs(t)`), `RandomSeed` + `HasRandomSeed`, `MaxToolRetries` (`*int`, default `2`), and `RetrySleepFn` (`func(context.Context, time.Duration) error` to fast-forward retry backoff in unit tests). `runtime.RunRecord` marshals `InputJSON` and `OutputJSON` as raw JSON values rather than base64 strings.

### 5.1 API Conformance Vector

<span id="api-conformance-vector"></span>

These canonical request/response pairs illustrate exact acceptance, idempotency conflict, and event-stream boundary behavior:

```text
StartRun(
  graph_id = "acme/orchestrator/issue-triage/v1",
  input = {"issue_id":"ISSUE-1042"},
  principal = "user:ada",
  idempotency_key = "start-ISSUE-1042"
)
-> {"workflow_id":"019a9f50-...", "run_id":"019a9f51-...", "accepted_sequence":1}

StartRun(... idempotency_key = "start-ISSUE-1042", input = {"issue_id":"DIFFERENT"})
-> {"code":"conflict", "safe_message":"Idempotency key already has different arguments.",
    "correlation_id":"corr-24", "retry_hint":"do_not_retry", "entity_id":"019a9f51-..."}

StreamEvents(run_id = "019a9f51-...", after_sequence = 41)
-> {"events":[{"sequence":42}], "boundary":"current_end", "history_complete":true}
```

---

## 6. Safe Public Failures and What Can Fail

Every public API error carries a closed machine `code`, a secret-free `safe_message`, a `correlation_id`, an optional `entity_id`, and a `retry_hint` (`retry_with_same_key`, `retry_later`, or `do_not_retry`). Raw stack traces, internal SQL errors, and credentials are never leaked. In Go, unwrap errors with `errors.As(err, &pubErr)` into `*runtime.PublicError` and inspect `pubErr.Failure.Code`, `pubErr.Failure.Kind`, `pubErr.Failure.Message`, `pubErr.CorrelationID`, and `pubErr.EntityID`.

Common failure conditions include:

- Invalid `graph_id`, invalid `Input`, unauthenticated caller, or denied authorization.
- Reusing an `idempotency_key` with different arguments (`conflict`).
- Unavailable `L2` storage during start, approval decision, or resume.
- Ambiguous commit on network drop (`acceptance_unknown` — safely retry with the same key).
- Stream cursor past the end of the log or into trimmed retention (`retention_lost`).
- Expired, already-decided, unauthorized, or digest-mismatched approval decisions.
- Incompatible `definition_digest` or `configuration_digest` when calling `ResumeRun`.
- Cancelling a run while a mutating external tool is mid-call, leaving the run honestly marked `outcome_unknown`.

---

## 7. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-API-001`–`007`), [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md), and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md).
- **Requirement evidence:** [Runtime API Guide requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-runtime-api) in the Requirement Evidence Catalog.
- **Continue reading:** Learn how builds prove their safety and durability claims in [Testing & Conformance](conformance.md).
