---
title: Runtime API
summary: How callers start, inspect, control, and follow runs through a small transport-neutral interface.
status: validated
audience: application developers, transport implementers, and operators
normative: false
requirements: ["WF-API-001", "WF-API-002", "WF-API-003", "WF-API-004", "WF-API-005", "WF-API-006", "WF-API-007"]
---

# Runtime API

> **Explanatory, non-normative.** Wayfoundry and this application programming interface (API) are proposed and unimplemented. If this page and the specification differ, the specification wins.

## What is it?

The runtime API is the small boundary through which another program starts a run, reads its current view, requests cancellation, handles approvals, resumes suspended work, inspects history, or follows new events. It describes operations and data, not a particular network protocol. A command-line interface, an in-process Go adapter, and a remote service can expose the same behavior without changing workflow meaning.

The proposed operations are `StartRun`, `GetRun`, `CancelRun`, `ListReadyApprovals`, `DecideApproval`, `ResumeRun`, `InspectRun`, and `StreamEvents`. Each accepts or returns versioned data transfer objects (DTOs): validated records intended to cross a process or language boundary. Internal scheduler work, database handles, checkpoints, and provider clients never become public API values.

## Why does it exist?

A durable workflow needs a precise acceptance boundary. A caller must know whether a request was rejected, durably accepted, repeated safely, or left ambiguous by an infrastructure failure. The same boundary also keeps transport choices from leaking into graph contracts and gives automation one stable way to inspect progress.

Without this interface, every server or command could invent different meanings for “started,” “cancelled,” “resume,” or “current state.” That would make clients, recovery, and visualizations disagree.

## What do I write or configure?

Callers provide the exact graph identifier, contract-valid input, an authenticated principal, and a caller-chosen idempotency key for each mutation. A **principal** is the verified person or service on whose authority the request acts. An **idempotency key** names one logical request: repeating it with the same canonical arguments returns the original acceptance result, while reusing it for different arguments is a conflict.

A typical proposed interaction is:

```text
StartRun(graph_id, input, principal, idempotency_key)
  -> workflow_id, run_id, accepted_sequence

StreamEvents(run_id, after_sequence)
  -> ordered event envelopes, current-stream boundary, or retention-loss notice

ListReadyApprovals(principal)
DecideApproval(approval_id, proposal_digest, decision, principal, idempotency_key)
GetRun(run_id)
  -> materialized run projection
```

The caller keeps returned stable identifiers and the last consumed event sequence. It does not submit a checkpoint, choose internal work items, or pass runtime objects back into the system. Deployment configuration selects authentication, authorization, persistence, and transport adapters outside graph code.

## What does Wayfoundry guarantee?

Before accepting a start, the runtime checks graph identity, input, authority, limits, build compatibility, and the selected durability profile. An accepted mutation is tied to a durable intent and event at the level claimed by that profile. If the runtime cannot prove acceptance or rejection, it reports ambiguity explicitly instead of inventing success.

Event streaming resumes after an exact `(run_id, sequence)` cursor. The consumer can distinguish “no newer event yet” from “the requested history is no longer retained.” Public failures carry a stable code, safe message, correlation identifier, retry hint, and relevant entity identifier. Public values remain contract records, stable identifiers, statuses, safe failures, and credential-free artifact references.

The guarantees differ by durability profile. L1 keeps its journal only for the current process, so process loss ends that history. L2 commits accepted mutations to restart-recoverable storage and supports compatible resume. Neither profile turns an external effect into an exactly-once operation.

## What can fail?

- The graph identifier, input contract, principal, or requested action can be invalid or unauthorized.
- The same idempotency key can be reused with different arguments.
- Required persistence can be unavailable before a mutation is accepted.
- A connection can fail at the acceptance boundary, producing an explicit ambiguous result that requires inspection or safe retry.
- A stream cursor can point beyond the current end, at a different run, or into permanently removed history.
- An approval can be stale, already decided, addressed to another principal, or bound to a different proposal digest.
- A resume can be stale or incompatible with the pinned definition, contract, prompt, configuration, or build.
- Cancellation can arrive while an external effect is in flight; the runtime preserves uncertainty rather than claiming the effect stopped.

## Where is it specified?

- [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-API-001` through `WF-API-007` define the transport-neutral operations and boundary.
- [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): event cursors, projections, safe failures, and inspection records.
- [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): acceptance commits, idempotency, ownership, approval, cancellation, and resume behavior.
- [The life of a run](../learn/lifecycle.md) explains run statuses; [Recovery and replay safety](../operate/recovery.md) explains what happens across process loss.

### API conformance vector

The following proposed calls make the examples below concrete. They are a
design vector for a future conformance client, not executable runtime code.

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

The conformance scenario mutates one property at a time and checks the exact
assertion tied to that requirement. It never treats the family name or the
presence of a requirement ID as proof.

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### Supported operations

<span id="explanation-wf-api-001"></span>
**Plain-language explanation.** A caller gets one small, transport-neutral set of operations for the entire run lifecycle: start, read, cancel, approve, resume, inspect, and follow events. An implementation may choose HTTP or an in-process adapter, but it cannot silently omit an operation or change its meaning. This explains [WF-API-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-001).

<span id="example-wf-api-001"></span>
**Worked example.** The proposed interface starts issue triage with StartRun, reads progress with StreamEvents, and returns stable records rather than a server object. A conformance client asks for all eight named operations; deleting CancelRun makes the interface check fail with PUBLIC_OPERATION_MISSING.

**Concrete evidence.** [proposed input output](runtime-api.md#api-conformance-vector).

#### Idempotent authenticated mutations

<span id="explanation-wf-api-002"></span>
**Plain-language explanation.** Every operation that changes state identifies both the authenticated actor and one logical request. A safe repeat with the same key and arguments refers to the original request. Reusing that key for a different request is a conflict, so the runtime never guesses which mutation the caller intended. This explains [WF-API-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-002).

<span id="example-wf-api-002"></span>
**Worked example.** Ada repeats StartRun with start-ISSUE-1042 and identical canonical input, so both calls return the same workflow and run identifiers. A second call keeps the key but changes issue_id; its exact output is a conflict failure instead of a second run.

**Concrete evidence.** [proposed input output](runtime-api.md#api-conformance-vector).

#### Start acceptance checks

<span id="explanation-wf-api-003"></span>
**Plain-language explanation.** Starting a run is an acceptance boundary, not just a queue write. Before accepting work, Wayfoundry checks the selected graph, input shape, caller authority, effective limits, build, and required storage. The accepted identity remains stable when the caller safely repeats the same request. This explains [WF-API-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-003).

<span id="example-wf-api-003"></span>
**Worked example.** The proposed input selects the compiled issue-triage graph and supplies its required issue_id. The successful output contains one UUIDv7 workflow identifier and one UUIDv7 run identifier. Removing issue_id causes CONTRACT_VALIDATION_FAILED before either identifier is accepted.

**Concrete evidence.** [proposed input output](runtime-api.md#api-conformance-vector).

#### Unambiguous acceptance

<span id="explanation-wf-api-004"></span>
**Plain-language explanation.** A successful mutation response means its intent and matching event reached the durability boundary promised by the selected profile. A definite pre-commit failure reports rejection. If a connection dies where neither fact can be proved, the response says acceptance is ambiguous so the caller can inspect or repeat safely. This explains [WF-API-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-004).

<span id="example-wf-api-004"></span>
**Worked example.** StartRun returns accepted_sequence 1 only after the matching start intent and event commit. If the reply is lost after that commit, the client receives acceptance_unknown with a correlation identifier, then reuses its idempotency key to recover the original run instead of creating another one.

**Concrete evidence.** [proposed input output](runtime-api.md#api-conformance-vector).

#### Resumable event streams

<span id="explanation-wf-api-005"></span>
**Plain-language explanation.** Event consumers save a run identifier and the last sequence they processed. A later stream request continues after that exact position. The response separately describes a temporary current end and a permanent retention gap, because waiting is correct for the first condition and recovery from another source is required for the second. This explains [WF-API-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-005).

<span id="example-wf-api-005"></span>
**Worked example.** The checked-in issue-triage event journal contains ordered sequence numbers. Asking for events after sequence 41 returns sequence 42 and a current_end boundary. Asking for a sequence older than retained history returns retention_lost; it does not return an empty list that could be mistaken for nothing new yet.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json).

#### Safe public failures

<span id="explanation-wf-api-006"></span>
**Plain-language explanation.** Every public failure has the same useful, transport-independent facts: a stable code, a message safe to show, a correlation identifier, retry guidance, and the relevant entity. An HTTP status or Go error can carry that record, but cannot replace it, so clients do not depend on one transport's conventions. This explains [WF-API-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-006).

<span id="example-wf-api-006"></span>
**Worked example.** The conflicting StartRun call returns all five fields: conflict, a safe explanation, corr-24, do_not_retry, and the run identifier. Removing retry_hint from that response makes contract validation fail even if an HTTP adapter would otherwise return status 409.

**Concrete evidence.** [proposed input output](runtime-api.md#api-conformance-vector).

#### Portable public records

<span id="explanation-wf-api-007"></span>
**Plain-language explanation.** Process and language boundaries carry only versioned contract records and stable public references. Scheduler work, checkpoint internals, storage handles, generated registry objects, provider clients, and other live runtime objects stay inside the implementation. This keeps clients portable and prevents privileged internals from becoming an accidental remote API. This explains [WF-API-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-007).

<span id="example-wf-api-007"></span>
**Worked example.** The successful start output contains strings and an integer that any contract client can validate. A mutated response that adds a NodeContext pointer, checkpoint-store handle, or provider client is rejected as PUBLIC_RUNTIME_OBJECT_FORBIDDEN; the caller receives no serializable version of those objects.

**Concrete evidence.** [proposed input output](runtime-api.md#api-conformance-vector).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
