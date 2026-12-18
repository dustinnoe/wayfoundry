---
title: Persistence and recovery
status: alpha
audience: runtime, store, and adapter implementer
normative: true
requirements:
  - WF-PERSIST-001
  - WF-EFFECT-001
  - WF-RECOVERY-001
---

# Persistence and recovery

## 1. Purpose and guarantees

This document defines Wayfoundry 0.1's single-node L1 and L2 durability profiles, transactional boundaries, external-effect protocol, approvals, and crash recovery.

Wayfoundry guarantees durable knowledge, not magical exactly-once behavior in external systems it does not control. It prevents repeating an effect when the prior outcome is known, uses idempotency or reconciliation where declared, and reports `outcome_unknown` when neither success nor absence can be proven.

- <a id="wf-persist-001"></a> **WF-PERSIST-001:** A runtime MUST implement L1 and MAY implement L2. It MUST advertise the active profile and MUST NOT claim a stronger guarantee than the configured store provides.
- <a id="wf-persist-002"></a> **WF-PERSIST-002:** Every accepted mutation has one atomic durable decision: accepted with an identity and event, or rejected without acceptance.
- <a id="wf-persist-003"></a> **WF-PERSIST-003:** Persisted state, event, operation, approval, and artifact records MUST be versioned, validated, and definition-pinned.
- <a id="wf-persist-004"></a> **WF-PERSIST-004:** No profile claims exactly-once external effects. Documentation and APIs MUST use `idempotent`, `reconciled`, `known completed`, or `unknown` precisely.

## 2. Durability profiles

### 2.1 L1: process-local

L1 uses built-in in-memory metadata and artifact backends with no `storage` configuration. All data ceases to exist on process exit.

- <a id="wf-persist-005"></a> **WF-PERSIST-005:** L1 MUST preserve the same state machines, validation, event ordering, authorization, approval, limits, effect protocol, and locator-free artifact references as L2 while the process is alive.
- <a id="wf-persist-006"></a> **WF-PERSIST-006:** Process exit loses active L1 runs, checkpoints, approvals, events, and artifacts. L1 MUST reject `resume` after restart.
- <a id="wf-persist-007"></a> **WF-PERSIST-007:** L1 is the default for deterministic unit tests. Its clock, UUID source, adapter outcomes, and scheduler MUST be injectable for reproducibility.
- <a id="wf-persist-008"></a> **WF-PERSIST-008:** Outside `test`, starting with L1 requires the explicit `--acknowledge-l1-data-loss` process flag so ephemeral execution cannot be enabled accidentally in production.

### 2.2 L2: single-node restart recovery (SQLite + local filesystem)

The integrated 0.1 L2 store uses SQLite metadata (`var/wayfoundry/runtime.db` by default) plus local filesystem artifacts (`var/wayfoundry/artifacts` by default) for one active runtime process.

- <a id="wf-persist-009"></a> **WF-PERSIST-009:** The integrated SQLite store MUST use WAL mode, `foreign_keys=ON`, `synchronous=FULL`, and a busy timeout of at most five seconds. Failure to apply or verify these settings is a startup error.
- <a id="wf-persist-010"></a> **WF-PERSIST-010:** The runtime MUST acquire an exclusive store-owner lock before scheduling or recovery. A second process MAY open a read-only inspection connection but MUST NOT schedule, decide approvals, or mutate the store.
- <a id="wf-persist-011"></a> **WF-PERSIST-011:** An owner epoch is incremented transactionally at each ownership acquisition. Worker commits include the epoch and MUST fail if stale.
- <a id="wf-persist-012"></a> **WF-PERSIST-012:** Artifact staging and final storage SHOULD share the same filesystem volume to permit atomic no-clobber rename.
- <a id="wf-persist-013"></a> **WF-PERSIST-013:** SQLite snapshots alone are not a complete backup; a valid L2 backup includes the SQLite database, WAL-consistent state, and artifact bytes.
- <a id="wf-persist-014"></a> **WF-PERSIST-014:** L2 is single-active-process durability. Distributed scheduling, multi-worker leases, consensus, and cross-region failover are outside Wayfoundry 0.1.

## 3. Logical record model

| Record | Required identity and purpose |
|---|---|
| `workflow` | `workflow_id`; harness request identity, request digest, principal, created time |
| `run` | `run_id`; pins, status, limits/counters, principal, timestamps, event head |
| `run_attempt` | `attempt_id`; run, contiguous attempt number, owner epoch, start/end |
| `graph_instance` | `graph_instance_id`; run, graph ID, parent/call node, status, input/output digests |
| `node_attempt` | `node_attempt_id`; graph instance, node ID, attempt number, status, state/failure digests |
| `node_value` | node attempt plus key and kind; protected replay value and digest |
| `model_call` | `model_call_id`; node attempt, profile/provider/model, digests, status |
| `model_attempt` | model call and provider-attempt number; usage, latency, response digest or failure |
| `ready_work` | run and structural schedule key; node attempt, eligibility/deadline |
| `event` | `(run_id, sequence)` and unique `event_id`; canonical envelope |
| `checkpoint` | `checkpoint_id`; run, `after_sequence`, `last_event_id`, contract-bound graph states and scheduler frontier |
| `operation` | `operation_id`; tool intent, arguments digest, scopes, retry policy, status |
| `operation_attempt` | operation and attempt number; start, completion, outcome |
| `approval` | `approval_id`; operation, binding digest, status, decision evidence, expiry |
| `artifact` | `(artifact_id, version)`; content digest, size, media type, classification, private locator |
| `idempotency` | caller key digest and request digest; accepted result identity |
| `recovery` | `recovery_id`; checkpoint, owner epoch, outcome |

- <a id="wf-persist-015"></a> **WF-PERSIST-015:** Runtime entity IDs are UUIDv7, generated before the accepting transaction and never reused for a different entity.
- <a id="wf-persist-016"></a> **WF-PERSIST-016:** `(run_id, sequence)`, `event_id`, `operation_id`, `approval_id`, `checkpoint_id`, and caller idempotency keys in their declared scope are unique.
- <a id="wf-persist-017"></a> **WF-PERSIST-017:** Foreign-key ownership is immutable: attempts, recorded values, model calls, operations, and approvals cannot be reassigned to another owner.
- <a id="wf-persist-018"></a> **WF-PERSIST-018:** Materialized status and counters are caches constrained by canonical event transactions. Each work-node attempt has paired `node.started`/`node.completed` events; transition usage counts admitted work-node starts.
- <a id="wf-persist-019"></a> **WF-PERSIST-019:** Sensitive inline values MUST be protected at rest or replaced by authorized artifact/secret references.
- <a id="wf-persist-020"></a> **WF-PERSIST-020:** Store locators are adapter-private. Application state and events use artifact IDs and content digests, never host filesystem paths.

## 4. Transactions and sequence allocation

### 4.1 General rules

- <a id="wf-persist-021"></a> **WF-PERSIST-021:** One SQLite transaction holds all metadata changes for one logical commit, including status/counters, event sequence allocation, event rows, checkpoint metadata, and ready-work changes.
- <a id="wf-persist-022"></a> **WF-PERSIST-022:** Event sequence is allocated atomically inside that transaction; rollback consumes no visible sequence.
- <a id="wf-persist-023"></a> **WF-PERSIST-023:** A transaction MUST verify expected status, owner epoch, definition pins, remaining budget, and record version before writing. Mismatch is `conflict` or `incompatible_definition`.
- <a id="wf-persist-024"></a> **WF-PERSIST-024:** Canonical bytes and digests are computed before opening the short write transaction. No network call or user handler runs inside a store transaction.
- <a id="wf-persist-025"></a> **WF-PERSIST-025:** Multiple events from one logical action receive consecutive sequences in prescribed order within the same transaction.

### 4.2 Run acceptance

- <a id="wf-persist-026"></a> **WF-PERSIST-026:** Repeating `StartRun` with the same principal/key and identical canonical request returns the original `workflow_id` and `run_id`. Reusing it with different arguments returns `conflict`.
- <a id="wf-persist-027"></a> **WF-PERSIST-027:** If the accepting transaction fails, `StartRun` MUST NOT return an accepted run identity.

### 4.3 Node commit

- <a id="wf-persist-028"></a> **WF-PERSIST-028:** A successor MUST NOT become claimable until its predecessor outcome, traversed edge, counters, and required checkpoint commit atomically succeed.
- <a id="wf-persist-029"></a> **WF-PERSIST-029:** Retrying a transaction after a storage conflict MUST reuse the logical result if the attempt remains current and MUST NOT rerun the handler.
- <a id="wf-persist-030"></a> **WF-PERSIST-030:** A completed node attempt is immutable. A handler retry creates a new attempt with the next contiguous attempt number.

## 5. Checkpoints

A checkpoint is a validated recovery snapshot containing schema version, checkpoint ID, run/definition/configuration pins, `after_sequence`, `last_event_id`, graph-instance positions, contract-bound `graph_states`, the scheduler frontier (`node_attempts` and `ready_work`), budget counters, pending operations/approvals, and `snapshot_digest`.

- <a id="wf-persist-031"></a> **WF-PERSIST-031:** L2 MUST checkpoint after accepting every external effect's terminal result, before invoking a non-replay-safe mutating effect or waiting on approval, and after every node transition that makes successor work ready.
- <a id="wf-persist-032"></a> **WF-PERSIST-032:** Every checkpoint position MUST have one `graph_states` entry validated against its pinned state contract and `state_digest`. The scheduler frontier retains every running, waiting, or ready attempt plus any unsettled `Parallel`/`Collection` branch result until its join commits so recovery reuses settled branches without rerunning them. `snapshot_digest` is SHA-256 over the canonical checkpoint object (with `snapshot_digest` omitted) and MUST verify before commit and recovery.
- <a id="wf-persist-033"></a> **WF-PERSIST-033:** A checkpoint's `after_sequence` is the highest event included in the snapshot and MUST match the committed event's `last_event_id` at that sequence (an $O(1)$ integrity check rather than re-hashing the full event prefix on every checkpoint).
- <a id="wf-persist-034"></a> **WF-PERSIST-034:** A checkpoint is committed in the same metadata transaction as its `checkpoint.committed` event and newly ready work.
- <a id="wf-persist-035"></a> **WF-PERSIST-035:** Older checkpoints MAY be compacted only after a newer checkpoint is verified and no active recovery references them.
- <a id="wf-persist-036"></a> **WF-PERSIST-036:** A checkpoint never serializes goroutines, stacks, open connections, provider clients, closures, or uncommitted memory.

## 6. External-effect protocol

Operation status is one of:

`intent_recorded | waiting_approval | ready | started | reconciling | completed | unknown | cancelled`

- <a id="wf-effect-001"></a> **WF-EFFECT-001:** Every non-`pure` tool invocation has one durable `operation_id`. Retries and reconciliation are attempts of that operation.
- <a id="wf-effect-002"></a> **WF-EFFECT-002:** Operation identity binds run, node attempt, exact tool ID, canonical input digest, effects, normalized resource scopes, and retry policy.
- <a id="wf-effect-003"></a> **WF-EFFECT-003:** The runtime MUST NOT invoke an adapter before durable intent, required approval, fresh authorization, and remaining-budget checks succeed.
- <a id="wf-effect-004"></a> **WF-EFFECT-004:** Authorization precedes intent recording; preview execution and adapter calls run outside metadata transactions.
- <a id="wf-effect-005"></a> **WF-EFFECT-005:** The adapter receives `operation_id`, positive `operation_attempt`, deadline, effects, scopes, and idempotency key when declared.
- <a id="wf-effect-006"></a> **WF-EFFECT-006:** An idempotency key is deterministically derived from validated input, stored in protected form for reuse, and exposed in events only as a digest.
- <a id="wf-effect-007"></a> **WF-EFFECT-007:** Tool outcome is `ok`, `empty`, `partial`, `failed`, or `unknown`. The operation retains its full outcome even if later cancellation occurs.
- <a id="wf-effect-008"></a> **WF-EFFECT-008:** A `partial` or `unknown` outcome MUST carry safe evidence and propagate as `partially_completed` or `outcome_unknown`.
- <a id="wf-effect-009"></a> **WF-EFFECT-009:** The runtime MUST NOT infer effect success from an HTTP status, log line, or connection close unless the adapter contract explicitly defines it.
- <a id="wf-effect-010"></a> **WF-EFFECT-010:** A `started` operation without a committed terminal outcome is in doubt and MUST NOT be blindly retried after restart.
- <a id="wf-effect-011"></a> **WF-EFFECT-011:** `safe_retry` is allowed only for `pure`/`read`; `idempotency_key` reuses the stable key; `reconcile` queries external evidence; `never_auto_retry` becomes `unknown` after an in-doubt start.
- <a id="wf-effect-012"></a> **WF-EFFECT-012:** Automatic retry stops at the first `unknown`, expired deadline, exhausted budget, authorization denial, or incompatible binding.
- <a id="wf-effect-013"></a> **WF-EFFECT-013:** A late adapter response is accepted only for the current owner epoch and still-started attempt; conflicting evidence after reconciliation never overwrites history.
- <a id="wf-effect-014"></a> **WF-EFFECT-014:** A reconcile function is read-only and receives `operation_id`, validated input, idempotency digest, and normalized scopes.
- <a id="wf-effect-015"></a> **WF-EFFECT-015:** Reconciliation emits `effect.reconciliation_started` and `effect.reconciliation_completed` and consumes tool/retry/time budgets.
- <a id="wf-effect-016"></a> **WF-EFFECT-016:** Reconciliation returns `completed` (known outcome), `absent` (retryable only on strongly consistent targets if permitted), `pending` (bounded read-only re-probe within settle window and probe limit), or `unknown`.
- <a id="wf-effect-017"></a> **WF-EFFECT-017:** Reconciliation evidence is content-addressed; a safe summary and digest appear in events.
- <a id="wf-effect-018"></a> **WF-EFFECT-018:** Compensating an already completed effect is a separate declared, authorized operation and never rewrites the original outcome.

## 7. Approval protocol

- <a id="wf-approval-001"></a> **WF-APPROVAL-001:** An approval request carries `binding_digest`, computed as SHA-256 over the canonical object `{operation_id, tool_id, arguments_digest, effects, resource_scopes, preview_digest, environment, expires_at}`. A decision repeats the same `binding_digest`; any mismatch is `conflict` and cannot resume the operation.
- <a id="wf-approval-002"></a> **WF-APPROVAL-002:** Approval is required by default for `write`, `communicate`, and `destroy`. A policy waiver must match bounded principal, tool, scope, environment, and validity interval.
- <a id="wf-approval-003"></a> **WF-APPROVAL-003:** A `destroy` approval MUST include a bounded target preview; a `communicate` approval MUST identify destination class and content digest.
- <a id="wf-approval-004"></a> **WF-APPROVAL-004:** Approval content MUST be understandable without exposing secrets.
- <a id="wf-approval-005"></a> **WF-APPROVAL-005:** Approval status is `pending`, `approved`, `rejected`, `expired`, or `cancelled`. A pending record has no decision; a terminal record carries a matching decision via compare-and-swap from `pending`. Human decisions have source `authenticated_principal`; expiry/cancellation have source `runtime` with null principal.
- <a id="wf-approval-006"></a> **WF-APPROVAL-006:** The deciding principal MUST be authenticated and authorized for action `approve`. Self-approval is denied by default unless explicitly permitted by policy.
- <a id="wf-approval-007"></a> **WF-APPROVAL-007:** `approve` and `reject` calls require a caller idempotency key; conflicting repeats return `conflict`.
- <a id="wf-approval-008"></a> **WF-APPROVAL-008:** An approval is single-use and authorizes only its bound operation.
- <a id="wf-approval-009"></a> **WF-APPROVAL-009:** At effect start the runtime MUST verify approval status/expiry/binding and re-run authorization.
- <a id="wf-approval-010"></a> **WF-APPROVAL-010:** Expiry is evaluated against the persisted UTC deadline; recovery expires overdue pending approvals before scheduling effects.
- <a id="wf-approval-011"></a> **WF-APPROVAL-011:** A waiting node and run expose `waiting_approval`; restart reuses the existing request.
- <a id="wf-approval-012"></a> **WF-APPROVAL-012:** Rejecting an approval terminally fails the waiting node with `approval_required`, schedules no successor, and MUST NOT run the effect.
- <a id="wf-approval-013"></a> **WF-APPROVAL-013:** Cancelling a run atomically cancels pending approvals and unstarted operations without pretending an already-started effect was rolled back.

## 8. Artifact commit protocol

- <a id="wf-persist-037"></a> **WF-PERSIST-037:** Artifact bytes are written to an unguessable staging file with create-new semantics, flushed, hashed, and size-checked before publication.
- <a id="wf-persist-038"></a> **WF-PERSIST-038:** Final artifact names are derived from content digest, not user-controlled names, and published with atomic no-clobber rename.
- <a id="wf-persist-039"></a> **WF-PERSIST-039:** After final bytes verify, one short metadata transaction creates the immutable artifact record and appends `artifact.committed`; only then is `artifact.Ref` returned.
- <a id="wf-persist-041"></a> **WF-PERSIST-041:** On read, digest and byte size MUST verify before data is returned; corruption yields `dependency`.
- <a id="wf-persist-042"></a> **WF-PERSIST-042:** An artifact version is immutable and replacement is forbidden.
- <a id="wf-persist-051"></a> **WF-PERSIST-051:** A store locator is adapter-private persistence data and MUST NOT appear in state, contracts, events, prompts, approval previews, or `ArtifactRef`.

## 9. Recovery

- <a id="wf-recovery-001"></a> **WF-RECOVERY-001:** Startup recovery MUST complete or explicitly suspend/fail every discovered nonterminal run before the ordinary scheduler claims work.
- <a id="wf-recovery-002"></a> **WF-RECOVERY-002:** Recovery MUST verify the checkpoint and subsequent events rather than blindly trusting a materialized ready queue.
- <a id="wf-recovery-003"></a> **WF-RECOVERY-003:** A corrupt newest checkpoint MAY fall back to an older verified checkpoint when all subsequent events remain available and valid.
- <a id="wf-recovery-004"></a> **WF-RECOVERY-004:** If no valid checkpoint/history combination exists, the run becomes `failed` (`dependency`) unless an in-doubt external effect exists, in which case it becomes `outcome_unknown`.
- <a id="wf-recovery-005"></a> **WF-RECOVERY-005:** Recovery MUST NOT rerun a completed node handler, model call, or known completed effect.
- <a id="wf-recovery-006"></a> **WF-RECOVERY-006:** Each recovery attempt has a UUIDv7 `recovery_id`, owner epoch, start/completion events, and structured failure when incomplete.
- <a id="wf-recovery-007"></a> **WF-RECOVERY-007:** Repeated recovery is idempotent and does not duplicate approvals, ready work, or effect calls.
- <a id="wf-recovery-008"></a> **WF-RECOVERY-008:** A run resumes only when `runtime_spec_version`, `core_source_commit`, `application_id`, `definition_digest`, contract digests, and `configuration_digest` match the pinned values (comments, formatting, and `build_id` do not block resume).
- <a id="wf-recovery-009"></a> **WF-RECOVERY-009:** L1 (`restart_only`) forbids resume; L2 (`pinned_definition`) requires matching definition, contract, and configuration digests.
- <a id="wf-recovery-010"></a> **WF-RECOVERY-010:** A registry may host newer definitions while older runs resume if the exact pinned definition digest remains addressable.
- <a id="wf-recovery-011"></a> **WF-RECOVERY-011:** If compatible code is unavailable, the run remains `suspended` with `incompatible_definition` and MUST NOT silently restart from input.
- <a id="wf-recovery-012"></a> **WF-RECOVERY-012:** Absolute deadlines continue across approval waits, suspension, and downtime; transition, retry, model, and tool counters never reset on recovery.
- <a id="wf-recovery-013"></a> **WF-RECOVERY-013:** An in-doubt operation with `never_auto_retry` becomes `unknown` immediately after classification.
- <a id="wf-recovery-014"></a> **WF-RECOVERY-014:** An idempotent or reconcilable in-doubt operation MAY proceed within its deadline and budgets; exhaustion becomes `unknown`.
- <a id="wf-recovery-015"></a> **WF-RECOVERY-015:** A run with an unknown effect becomes `outcome_unknown` (or `partially_completed` with an explicit unknown list if other promised work completed).
- <a id="wf-recovery-016"></a> **WF-RECOVERY-016:** Wayfoundry 0.1 provides inspection of unknown effects and MUST NOT offer an unsafe "mark succeeded" shortcut.

## 10. Store schema versions

- <a id="wf-migration-001"></a> **WF-MIGRATION-001:** Store schema versions are monotonically increasing integers paired with runtime versions; startup refuses newer unsupported store schemas and never downgrades automatically.
- <a id="wf-migration-002"></a> **WF-MIGRATION-002:** A store schema upgrade runs under exclusive ownership with scheduling disabled and runs transactionally where SQLite permits.
- <a id="wf-migration-004"></a> **WF-MIGRATION-004:** A store upgrade MUST preserve canonical event bytes and identifiers.
- <a id="wf-migration-007"></a> **WF-MIGRATION-007:** Automatic cross-major definition migration is forbidden in 0.1.
- <a id="wf-migration-008"></a> **WF-MIGRATION-008:** Rollback means restoring a verified backup; reversing events or rewriting run history is forbidden.

## 11. Cancellation and shutdown

- <a id="wf-persist-043"></a> **WF-PERSIST-043:** Graceful shutdown stops accepting runs, stops claiming ready work, lets bounded in-process commits finish, and checkpoints active state before releasing ownership.
- <a id="wf-persist-044"></a> **WF-PERSIST-044:** Shutdown waits only to a configured finite deadline; after it, handlers receive cancellation while in-flight effects retain crash-window semantics.
- <a id="wf-persist-045"></a> **WF-PERSIST-045:** A cancel request is an idempotent durable mutation marking unstarted work and pending approvals `cancelled`.
- <a id="wf-persist-046"></a> **WF-PERSIST-046:** A late known effect outcome after cancel is durably recorded and never falsely implies rollback.

## 12. Crash-recovery testing

- <a id="wf-fault-001"></a> **WF-FAULT-001:** L2 conformance MUST test process termination across core durable boundaries: run acceptance, node commit, effect intent/start/completion, artifact commit, approval decision, and checkpoint commit.
- <a id="wf-fault-002"></a> **WF-FAULT-002:** Each crash-recovery test MUST restart from durable files, run recovery twice, and assert event sequence, projection, ready work, counters, and adapter call count.
- <a id="wf-fault-003"></a> **WF-FAULT-003:** Tests MUST cover SQLite WAL recovery, artifact hash mismatch, expired approval, stale owner epoch, and unavailable adapter.
- <a id="wf-fault-004"></a> **WF-FAULT-004:** Effect fixtures MUST exercise `safe_retry`, `idempotency_key`, `reconcile`, and `never_auto_retry`, including a crash after external success before local commit.
- <a id="wf-fault-005"></a> **WF-FAULT-005:** No recovery test may pass by deleting the run, resetting counters, renumbering events, repeating a known effect, or treating `unknown` as `failed`.
