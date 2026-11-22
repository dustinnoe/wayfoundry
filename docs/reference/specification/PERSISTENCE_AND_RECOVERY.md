---
title: Persistence and recovery
status: draft
audience: runtime, store, and adapter implementer
normative: true
requirements:
  - WF-PERSIST-001
  - WF-EFFECT-001
  - WF-RECOVERY-001
---

# Persistence and recovery

## 1. Purpose and guarantees

This document defines the Wayfoundry L1 and L2 durability profiles, transactional boundaries, external-effect protocol, approvals, crash recovery, migrations, and fault tests. It is normative for Wayfoundry `0.1.0-draft`.

Wayfoundry guarantees durable knowledge, not magical exactly-once behavior in systems it does not control. It prevents repeating an effect when the prior outcome is known, uses idempotency or reconciliation where declared, and reports `outcome_unknown` when neither success nor absence can be proven.

- <a id="wf-persist-001"></a> **WF-PERSIST-001:** A runtime MUST implement L1 and MAY implement L2. It MUST advertise the active profile and MUST NOT claim a stronger guarantee than the configured store provides.
- <a id="wf-persist-002"></a> **WF-PERSIST-002:** Every accepted mutation has one atomic durable decision: accepted with an identity and event, or rejected without acceptance. A transport timeout does not authorize the runtime to invent certainty.
- <a id="wf-persist-003"></a> **WF-PERSIST-003:** Persisted state, event, operation, approval, and artifact records MUST be versioned, validated, and definition-pinned.
- <a id="wf-persist-004"></a> **WF-PERSIST-004:** No profile claims exactly-once external effects. Documentation and APIs MUST use `idempotent`, `reconciled`, `known completed`, or `unknown` precisely.

## 2. Durability profiles

### 2.1 L1: process-local

L1 uses one built-in in-memory metadata backend and one built-in in-memory artifact backend. It accepts no `storage` configuration, persistent locator, storage secret, or external storage adapter. Both backends and all of their bytes cease to exist with the process.

- <a id="wf-persist-005"></a> **WF-PERSIST-005:** L1 MUST preserve the same state machines, validation, event ordering, authorization, approval, limits, effect protocol, artifact commit/read contract, and locator-free artifact references as L2 while the process is alive. Its in-memory metadata and artifact backends are runtime-owned, have no configurable path or secret, and are never substituted by SQLite, filesystem, PostgreSQL, or object storage.
- <a id="wf-persist-006"></a> **WF-PERSIST-006:** Process exit loses active L1 runs, checkpoints, approvals, events, artifact metadata, and artifact bytes. L1 MUST reject `resume` and any prior artifact read after restart rather than imply recovery.
- <a id="wf-persist-007"></a> **WF-PERSIST-007:** L1 is the default for deterministic unit tests. Its clock, UUID source, adapter outcomes, and scheduler MUST be injectable so tests are reproducible.
- <a id="wf-persist-008"></a> **WF-PERSIST-008:** An application MUST explicitly opt into L1 outside the `test` environment. The only acknowledgement is the presence of the trusted process flag `--acknowledge-l1-data-loss`; it has no value, configuration-file field, or environment-variable alias. Production and other non-test startup with L1 MUST fail without that flag. The acknowledgement is recorded in protected startup audit metadata, does not enter the configuration digest, and cannot widen any application capability.

### 2.2 L2: restart recovery

The integrated L2 store uses SQLite metadata plus filesystem artifacts for one active runtime process.

- <a id="wf-persist-009"></a> **WF-PERSIST-009:** The integrated adapter MUST use SQLite WAL mode, `foreign_keys=ON`, `synchronous=FULL`, and an explicit busy timeout no greater than five seconds. Failure to apply or verify these settings is a startup error.
- <a id="wf-persist-010"></a> **WF-PERSIST-010:** The runtime MUST acquire an exclusive store-owner lock before scheduling or recovery. A second process MAY open a read-only inspection connection but MUST NOT schedule, decide approvals, or mutate the store.
- <a id="wf-persist-011"></a> **WF-PERSIST-011:** An owner epoch is incremented transactionally at each successful ownership acquisition. Worker commits include the epoch and MUST fail if it is stale.
- <a id="wf-persist-012"></a> **WF-PERSIST-012:** Artifact staging and final storage SHOULD be on the same filesystem volume to permit atomic rename. When that cannot be guaranteed, the adapter MUST implement and conformance-test an equivalent staged commit protocol.
- <a id="wf-persist-013"></a> **WF-PERSIST-013:** SQLite/database snapshots alone are not a complete backup. A valid L2 backup includes the database, WAL-consistent state, artifact bytes, store metadata, and a verification manifest.
- <a id="wf-persist-014"></a> **WF-PERSIST-014:** L2 is single-active-process durability. Database clustering, multiple schedulers, consensus, distributed leases, and cross-region failover are L3 concerns and out of scope.

### 2.3 Production adapter contracts

SQLite and filesystem storage are the integrated local L2 defaults. The production L2 path is a PostgreSQL metadata adapter paired with an object-storage artifact adapter. These are adapter contracts, not an L3 claim: a 0.1 L2 deployment still has one active scheduler owner.

- <a id="wf-persist-047"></a> **WF-PERSIST-047:** A PostgreSQL adapter claiming L2 MUST preserve the logical records, uniqueness constraints, event allocation, atomic ready-work changes, compare-and-swap checks, owner epoch, and transaction boundaries defined in this document. It MUST use database-enforced constraints and transaction isolation sufficient to prevent two commits from accepting the same expected record version.
- <a id="wf-persist-048"></a> **WF-PERSIST-048:** PostgreSQL ready-work claims MUST use one atomic transaction that selects eligible work in deterministic scheduling order, records the node attempt and current owner epoch, and makes the claimed item unavailable to another worker. A lost connection with an ambiguous commit MUST be reconciled by stable identity before work is run.
- <a id="wf-persist-049"></a> **WF-PERSIST-049:** An object-storage adapter MUST stage immutable bytes under a non-public adapter key, verify byte count and SHA-256 digest, finalize with conditional create or an equivalent no-overwrite guarantee, and only then allow the metadata transaction to expose the artifact reference. Bucket listing order or eventual listing visibility MUST NOT drive correctness.
- <a id="wf-persist-050"></a> **WF-PERSIST-050:** PostgreSQL and object-storage adapters MUST pass the same L2 conformance and fault matrix as the integrated adapters, plus lost-connection, transaction-retry, conditional-write, stale-read, and unavailable-object tests. Passing these contracts does not permit a runtime to claim L3 without leases, fencing, a durable queue, and multi-worker fault-injection evidence.

### 2.4 L2 storage configuration, identity, and opening

- <a id="wf-persist-052"></a> **WF-PERSIST-052:** For L2, the metadata storage identity is SHA-256 over RFC 8785 JSON containing exactly the selected non-secret locator: `{"kind":"sqlite","path":...}` or `{"kind":"postgres","host":...,"port":...,"database":...,"username":...}`. The artifact identity uses exactly `{"kind":"filesystem","root":...}` or `{"kind":"object","host":...,"port":...,"bucket":...,"prefix":...,"region":...,"addressing_style":...}`. Local paths are normalized repository-relative slash paths; remote strings and integers are the schema-validated values. The resulting identities are private store metadata, never public artifact locators. L2 startup records both identities and the application ID on first initialization and rejects a later mismatch before recovery or scheduling. L1 has no persistent storage identity or marker.
- <a id="wf-persist-053"></a> **WF-PERSIST-053:** The integrated local pair resolves both paths beneath the repository root after symlink resolution. It creates missing private directories, initializes SQLite only at the resolved file, and owns an artifact-root identity marker named `.wayfoundry-storage.json`. Marker bytes are RFC 8785 JSON with exactly `schema_version`, `application_id`, and `artifact_identity`; values are the runtime schema version, validated application ID, and WF-PERSIST-052 digest. If absent the marker is written with create-new semantics; if present its canonical bytes must match exactly. A different or malformed marker is a startup error. Neither adapter follows a symlink after validation. SQLite still applies every setting in WF-PERSIST-009; the filesystem adapter still applies the staged commit protocol in section 8.
- <a id="wf-persist-054"></a> **WF-PERSIST-054:** Remote storage uses TLS 1.2 or later, normal certificate-chain validation, and host-name validation; disabling any check is not configurable. PostgreSQL and path-style object access use configured `host` for Server Name Indication and verification; virtual-hosted object access uses `<bucket>.<host>`. With no `ca_certificate_ref`, the system root pool is used. When present, the reference MUST resolve to one or more PEM certificates that are appended to a successfully loaded system pool; empty or malformed PEM and an unavailable system pool fail startup. PostgreSQL passwords and object credentials are inserted only into in-memory client options, never a DSN, URL, digest, event, log, or diagnostic.
- <a id="wf-persist-055"></a> **WF-PERSIST-055:** `object` means the S3-compatible HTTPS API with Signature Version 4 in the configured region. `virtual_hosted` addresses `https://<bucket>.<host>:<port>/<prefix>/...`; `path` addresses `https://<host>:<port>/<bucket>/<prefix>/...`. A virtual-hosted bucket therefore cannot contain a dot under the schema. The bucket must already exist; startup conditionally creates or exactly validates `<prefix>/.wayfoundry-storage.json` using the marker bytes from WF-PERSIST-053, then performs a bounded authenticated write/read/delete probe under `<prefix>/.wayfoundry-probe/`. It never creates, changes policy on, writes at the root of, or makes public a bucket. `provider_managed` sends an explicit AES-256 server-side-encryption request and requires matching response evidence. `customer_provided` requires `key_ref` to resolve to exactly 32 raw bytes and uses the S3 customer-provided-key headers over TLS; the key and its derived MD5 value never enter persistent records or ordinary telemetry.
- <a id="wf-persist-056"></a> **WF-PERSIST-056:** PostgreSQL uses the configured host, port, database, and username, a password resolving to 1 through 4096 UTF-8 bytes without NUL, and verify-full TLS. It sets a ten-second connect deadline, fixed application name `wayfoundry`, and fixed schema `wayfoundry`; database and role creation remain operator responsibilities, while the runtime creates or migrates only its owned schema objects under the migration rules. Object access-key ID, secret-access key, and optional session token resolve respectively to nonempty UTF-8 values of at most 256, 256, and 4096 bytes without NUL or surrounding whitespace.
- <a id="wf-persist-057"></a> **WF-PERSIST-057:** L2 opening order is metadata connection, artifact client/probe, generated registry assembly, metadata schema and integrity verification, ownership acquisition, and recovery. Failure closes artifact then metadata resources and releases ownership when acquired. Startup makes no application tool/model call and accepts no run until the full sequence succeeds. Secret resolution occurs before the first connection in the canonical field order defined by WF-AUTHOR-074; health probes use fixed adapter-owned names and are never graph-visible effects. L1 instead constructs both in-memory backends, assembles the generated registry, performs in-memory initialization checks, and accepts work only after that sequence succeeds; it resolves no storage secret, probes no locator, acquires no persistent owner, and performs no restart recovery.

## 3. Logical record model

An adapter may choose physical table names, but it MUST preserve these logical records and constraints.

| Record | Required identity and purpose |
|---|---|
| `workflow` | `workflow_id`; harness request identity, canonical request digest, principal, created time |
| `run` | `run_id`; pins, status, limits/counters, principal, timestamps, event head |
| `run_attempt` | `attempt_id`; run, contiguous attempt number, owner epoch, start/end and result |
| `graph_instance` | `graph_instance_id`; run, graph ID, parent/call node, status, input/output digests |
| `node_attempt` | `node_attempt_id`; graph instance, node ID, attempt number, status, state/failure digests |
| `node_value` | node attempt plus literal key and kind; protected replay value, random bound when applicable, and value digest |
| `model_call` | `model_call_id`; node attempt, profile/provider/model, prompt/view/response/parameter digests, status, budget totals |
| `model_attempt` | model call and positive provider-attempt number; start/completion, provider request reference, usage, latency, response digest or failure |
| `ready_work` | run and deterministic scheduling key; node attempt, eligibility/deadline |
| `event` | `(run_id, sequence)` and unique `event_id`; canonical envelope bytes |
| `checkpoint` | `checkpoint_id`; run, after-sequence, per-graph-instance contract-bound state and scheduler snapshot |
| `operation` | `operation_id`; tool intent, arguments digest, scopes, policy, status, retry evidence |
| `operation_attempt` | operation and attempt number; start, completion, adapter evidence |
| `approval` | `approval_id`; operation, binding digest, status, decision evidence, expiry |
| `artifact` | `(artifact_id, version)`; content digest, size, media type, classification, adapter-private store locator |
| `idempotency` | caller key digest and canonical request digest; accepted result identity |
| `recovery` | `recovery_id`; checkpoint, owner epoch, actions, outcome |

- <a id="wf-persist-015"></a> **WF-PERSIST-015:** Runtime entity IDs are UUIDv7. IDs are generated before the accepting transaction and MUST NOT be reused for a different logical entity.
- <a id="wf-persist-016"></a> **WF-PERSIST-016:** `(run_id, sequence)`, `event_id`, `operation_id`, `approval_id`, `checkpoint_id`, and caller idempotency keys in their declared scope are unique.
- <a id="wf-persist-017"></a> **WF-PERSIST-017:** Foreign-key ownership is immutable: an attempt cannot move to another node, a recorded node value cannot move to another attempt/key/kind or change its random bound, a model call cannot move to another node attempt/profile and a model attempt cannot move to another logical call, an operation cannot move to another run/tool, and an approval cannot move to another operation.
- <a id="wf-persist-018"></a> **WF-PERSIST-018:** Materialized status and counters are caches constrained by the event transaction. A conformance check MUST be able to rebuild them from retained canonical records. Every node attempt emits exactly one `node.started` when that attempt is durably accepted into `running` and exactly one `node.completed` when it reaches a terminal node status; the two events carry the same `node_attempt_id`, even when a process restart places completion in a later run attempt. Call-node attempts span their child graph execution, and tool, model, artifact, router, join, deterministic, and finish handlers follow the same rule. Transition usage is the count of retained `node.started` events; model and tool usage count their corresponding started attempts; retry usage counts attempts after each initial attempt; and wall-clock usage is elapsed time from the persisted run start through the checkpoint, including approval waits, suspension, and process downtime.
- <a id="wf-persist-019"></a> **WF-PERSIST-019:** Sensitive inline values MUST be encrypted at rest or replaced by authorized artifact/secret references. Encryption keys and secret values MUST NOT be stored in the same database as ciphertext.
- <a id="wf-persist-020"></a> **WF-PERSIST-020:** Store locators are adapter-private. Application state and event data use artifact IDs and content digests, never host filesystem paths.

## 4. Transactions and sequence allocation

### 4.1 General rules

- <a id="wf-persist-021"></a> **WF-PERSIST-021:** One SQLite transaction holds all metadata changes for one logical commit, including status/counters, event sequence allocation, event rows, checkpoint metadata, and ready-work changes.
- <a id="wf-persist-022"></a> **WF-PERSIST-022:** Event sequence is allocated by atomically incrementing the run's event head inside that transaction. Rollback consumes no visible sequence.
- <a id="wf-persist-023"></a> **WF-PERSIST-023:** A transaction MUST verify expected status, owner epoch, definition/build pins, remaining budget, and record version before writing. A mismatch is `conflict` or `incompatible_definition`, not last-writer-wins.
- <a id="wf-persist-024"></a> **WF-PERSIST-024:** Canonical bytes and digests are computed and validated before opening the short write transaction when possible. No network call or user handler runs inside a store transaction.
- <a id="wf-persist-025"></a> **WF-PERSIST-025:** When a logical action emits multiple events, their order is prescribed by [Manifest, events, and inspection](MANIFEST_EVENTS_AND_INSPECTION.md), and they receive consecutive sequences in the same transaction.

### 4.2 Run acceptance

`StartRun` performs the following atomic metadata commit after all static validation:

1. claim the caller idempotency key;
2. create or bind the harness workflow, pinned run, and root graph instance;
3. store or reference the validated input;
4. create the initial checkpoint/ready item as required by the profile;
5. append `run.created`;
6. return the stable `run_id`.

- <a id="wf-persist-026"></a> **WF-PERSIST-026:** Repeating `StartRun` with the same principal/key and identical canonical request returns the original `workflow_id` and `run_id`. Reusing it with different arguments returns `conflict`.
- <a id="wf-persist-027"></a> **WF-PERSIST-027:** If the accepting transaction fails, the call MUST NOT return an accepted run identity. If the response is lost after commit, idempotent retry recovers it.

### 4.3 Node commit

After a handler returns, the runtime:

1. validates and canonicalizes its state/outcome;
2. verifies that every returned artifact reference already names an immutable committed run-owned artifact with matching digest, size, ownership, and authorization;
3. begins a metadata transaction and verifies the attempt and owner epoch;
4. links the already committed artifact references to the node result without republishing bytes or emitting a second `artifact.committed` event;
5. records the attempt outcome and updated counters;
6. writes the checkpoint snapshot when policy requires it;
7. appends `node.completed`, checkpoint, edge, and successor-ready events in canonical order;
8. replaces consumed ready work with deterministic successor work;
9. commits.

`artifact.CommitJSON` and `artifact.CommitBytes` run the artifact protocol in section 8 while the handler is active. They return only after final bytes, metadata, and the single `artifact.committed` event are durable. A later handler or node-commit failure can therefore leave a committed but unlinked run-owned artifact; it does not erase that fact or reuse its version.

- <a id="wf-persist-028"></a> **WF-PERSIST-028:** A successor MUST NOT become claimable until its predecessor outcome, traversed edge, counters, and required checkpoint commit atomically succeed.
- <a id="wf-persist-029"></a> **WF-PERSIST-029:** Retrying a transaction after a storage conflict MUST reuse the logical result only if the expected attempt remains current. It MUST NOT run the handler again as a database retry.
- <a id="wf-persist-030"></a> **WF-PERSIST-030:** A completed node attempt is immutable. A handler retry creates a new attempt with the next contiguous attempt number.

## 5. Checkpoints

A checkpoint is a validated recovery snapshot, not an opaque memory dump. It contains:

- schema version and checkpoint ID;
- run, build, definition, contract, and configuration pins;
- `after_sequence` and event-head digest;
- graph-instance tree and position for every retained instance;
- one `graph_states` entry for every retained graph instance, keyed by `graph_instance_id` and bound to the same `graph_id`, the manifest's state-contract ID and digest, a canonical inline value or immutable artifact reference, and the decoded state's digest;
- a closed scheduler snapshot containing the run deadline, the retained node-attempt frontier, and exact ready work;
- for each retained node attempt, its graph and node identities, positive attempt number, structural schedule key, acceptance/start/completion/deadline timestamps, input-state digest, and status; every successful state-producing result is a contract-bound canonical inline value or immutable artifact reference with a verified state digest, while a non-success carries only the status-appropriate structured failure;
- for each ready-work item, its graph, node, and attempt identities, the same structural schedule key as its `ready` node-attempt record, eligibility/deadline timestamps, and an input-state digest resolvable from the checkpoint's graph or retained result states;
- budget counters and persisted deadlines;
- pending operation and approval references;
- event-head digest and canonical whole-snapshot digest.

- <a id="wf-persist-031"></a> **WF-PERSIST-031:** L2 MUST checkpoint after accepting every external effect's terminal result and after every node transition that makes successor work ready. Before invoking a non-replay-safe mutating effect, it MUST also checkpoint the durable intent and any approval wait; an approval decision does not make the effect safe to replay. A retry-safe read MAY rely on its durable intent and operation record before invocation, but its terminal node result still requires the post-effect checkpoint even when another parallel branch prevents the join from becoming ready. Model results follow their ordinary successor-making node boundary. The fixed L2 `node_boundaries` policy includes all of these effect, wait, and successor boundaries.
- <a id="wf-persist-032"></a> **WF-PERSIST-032:** Every checkpoint position MUST have exactly one `graph_states` entry with the same graph-instance and graph identities. Each decoded state MUST pass the state contract pinned by ID and digest in the compiled manifest. Its `state_digest` is SHA-256 over the RFC 8785 canonical decoded state. The scheduler snapshot is continuation data, not a second history: it MUST retain every running, waiting, or ready attempt and every terminal result not yet consumed by its successor. A settled `Par` or `ForEach` branch result MUST remain as a contract-bound `result_state` until its deterministic join commits; recovery MUST reuse it and MUST NOT rerun that branch. Consumed terminal attempts MAY leave the scheduler frontier only after their successor transaction commits because node events and graph positions retain their history. A succeeded `Finish` attempt is consumed by the same transaction that completes its graph, so a checkpoint taken after that graph completion MUST NOT retain the succeeded `Finish` attempt or its result state in the scheduler frontier. Within one checkpoint, node-attempt IDs and structural schedule keys are unique. Every ready-work item MUST resolve to exactly one `ready` node-attempt with identical graph, node, schedule key, deadline, and input-state digest. The root call-path frame has a null call node and an empty invocation path; every child frame names its parent call node and exact invocation coordinate. Missing, duplicate, mismatched, input-unresolvable, cross-bound, schema-invalid, or digest-invalid state or scheduler data invalidates the checkpoint. Every `state_digest` is SHA-256 over the RFC 8785 canonical decoded state. The whole `snapshot_digest` is SHA-256 over the RFC 8785 canonical checkpoint object with only `snapshot_digest` omitted. Both MUST verify before commit and again before recovery use.
- <a id="wf-persist-033"></a> **WF-PERSIST-033:** A checkpoint's `after_sequence` is the highest event whose effects the snapshot includes. It MUST NOT refer beyond the committed event head. Its `event_head_digest` is SHA-256 over the RFC 8785 canonical JSON array of that run's complete event prefix from sequence 1 through `after_sequence`, inclusive, and MUST verify before recovery.
- <a id="wf-persist-034"></a> **WF-PERSIST-034:** A checkpoint is committed in the same metadata transaction as its `checkpoint.committed` event and newly ready work.
- <a id="wf-persist-035"></a> **WF-PERSIST-035:** Older checkpoints MAY be compacted only after a newer checkpoint is verified and no active recovery, export, or retention hold references them. Events needed by the active run MUST remain available.
- <a id="wf-persist-036"></a> **WF-PERSIST-036:** A checkpoint never serializes goroutines, stacks, open connections, provider clients, closures, or uncommitted handler memory.

## 6. External-effect protocol

### 6.1 Operation state

An operation status is one of:

`intent_recorded | waiting_approval | ready | started | reconciling | completed | unknown | cancelled`

`completed`, `unknown`, and `cancelled` are terminal. `cancelled` is legal only before `started`.

- <a id="wf-effect-001"></a> **WF-EFFECT-001:** Every non-`pure` tool invocation has one durable `operation_id`. Retries and reconciliation are attempts of that operation, not new logical operations.
- <a id="wf-effect-002"></a> **WF-EFFECT-002:** Operation identity binds run, node attempt, exact tool ID/digest, canonical input digest, effects, normalized resource scopes, and retry policy. Any binding change requires a new operation and authorization.
- <a id="wf-effect-003"></a> **WF-EFFECT-003:** The runtime MUST NOT invoke an adapter before durable intent, required approval, fresh authorization, and remaining-budget checks succeed.

### 6.2 Required sequence

For a tool invocation the runtime performs:

1. validate and canonicalize tool input;
2. expand and normalize resource scopes;
3. evaluate authorization and append `tool.authorization_decided`;
4. atomically create the operation and append `effect.intent_recorded`;
5. determine whether approval is required; when it is, create the preview by running declared `Preview` through `tool.PreviewContext` or, for a `Write` without one, using the fixed safe metadata preview from WF-AUTHOR-037, then validate/canonicalize it and durably bind its digest to the operation;
6. when approval is required, create an approval bound to that preview and append `approval.requested`, then suspend the node;
7. after approval, re-evaluate authorization, approval binding, and tool/build/policy bindings;
8. atomically mark the operation `started` and append `effect.started` with its positive operation-attempt number;
9. create the full `tool.Context` and call the adapter outside the transaction with stable operation/idempotency context;
10. validate and canonicalize the outcome;
11. atomically record the outcome, verify any already committed artifact references, append `effect.completed` with the same operation-attempt number, update the node/checkpoint, and schedule successors.

- <a id="wf-effect-004"></a> **WF-EFFECT-004:** Steps 3 and 4 MAY share one transaction but the authorization event precedes the intent event. Preview execution in step 5 and the adapter call in step 9 run outside metadata transactions. Preview has no adapter or external-effect capability, and its persisted digest MUST exist before an approval request that binds it.
- <a id="wf-effect-005"></a> **WF-EFFECT-005:** The adapter receives `operation_id`, positive operation-attempt number, deadline, effect classes, scopes, and an idempotency value only when the tool declared that support. The same `operation_attempt` is required in the paired `effect.started` and `effect.completed` data; it is distinct from the event envelope's enclosing run-attempt ordinal.
- <a id="wf-effect-006"></a> **WF-EFFECT-006:** An idempotency key is deterministically derived from validated input, stored in protected form for reuse, and exposed in events only as a digest.
- <a id="wf-effect-007"></a> **WF-EFFECT-007:** Tool outcome is exactly `ok`, `empty`, `partial`, `failed`, or `unknown`. The operation retains its full outcome even if later node or run cancellation occurs.
- <a id="wf-effect-008"></a> **WF-EFFECT-008:** A `partial` or `unknown` outcome MUST carry safe evidence and MUST propagate as `partially_completed` or `outcome_unknown` unless explicit graph logic safely resolves it.
- <a id="wf-effect-009"></a> **WF-EFFECT-009:** The runtime MUST NOT infer effect success from an HTTP status, log line, connection close, or absence of an error unless the adapter contract defines and tests that evidence.

### 6.3 Crash windows

| Crash point | Durable knowledge | Recovery action |
|---|---|---|
| Before intent commit | No accepted operation | Recreate only if node is still ready |
| After intent, before `started` | Adapter was not authorized to be called | Resume approval/start checks |
| After `started`, before adapter call | Invocation may not have begun, but absence is unprovable from local state | Apply declared idempotency/reconciliation policy |
| During/after adapter call, before outcome commit | External result is uncertain | Reconcile, idempotently repeat, or mark unknown |
| After outcome commit | Result is known | Never call adapter again; resume downstream commit/projection |

- <a id="wf-effect-010"></a> **WF-EFFECT-010:** A `started` operation without a committed terminal outcome is in doubt. It MUST NOT be treated as failed or safe to repeat merely because the process restarted.
- <a id="wf-effect-011"></a> **WF-EFFECT-011:** `safe_retry` is allowed only for `pure` or proven read-only behavior; `idempotency_key` reuses the exact stable key; `reconcile` queries external evidence; `never_auto_retry` becomes `unknown` after an in-doubt start.
- <a id="wf-effect-012"></a> **WF-EFFECT-012:** Automatic retry stops at the first `unknown`, expired deadline, exhausted retry/tool-call budget, authorization denial, or incompatible binding.
- <a id="wf-effect-013"></a> **WF-EFFECT-013:** A late adapter response is accepted only for the current owner epoch and still-started attempt. If the operation has already been reconciled terminally, conflicting evidence is retained as a security/operations incident and MUST NOT overwrite history.

### 6.4 Reconciliation

- <a id="wf-effect-014"></a> **WF-EFFECT-014:** A reconcile function is read-only and receives the stable operation identity, idempotency digest, normalized scopes, and tool-specific evidence contract.
- <a id="wf-effect-015"></a> **WF-EFFECT-015:** Reconciliation emits `effect.reconciliation_started` and `effect.reconciliation_completed` for every attempt and consumes read/tool/retry/time budgets.
- <a id="wf-effect-016"></a> **WF-EFFECT-016:** Reconciliation result is `completed` with the original logical outcome, `absent`, or `unknown`. `absent` permits a new effect attempt only when policy and remaining budget allow it.
- <a id="wf-effect-017"></a> **WF-EFFECT-017:** Reconciliation evidence is content-addressed and retained according to effect-evidence policy. A safe summary and digest appear in events.
- <a id="wf-effect-018"></a> **WF-EFFECT-018:** Compensating an already completed effect is a separate declared, authorized, and usually approved operation. It never rewrites the original outcome.

## 7. Approval protocol

### 7.1 Request binding

- <a id="wf-approval-001"></a> **WF-APPROVAL-001:** An approval request carries `binding_digest`, computed as SHA-256 over the RFC 8785 encoding of one object with exactly these keys: `operation_id`, `tool_id`, `tool_definition_digest`, `arguments_digest`, `effects`, `resource_scopes`, `preview_digest`, `requesting_principal`, `environment`, `policy_digest`, `matched_rule_id`, `definition_digest`, `build_id`, `configuration_digest`, and `expires_at`. Values are the exact validated record values; arrays retain canonical effect order and normalized scope order. `arguments_digest` hashes the complete validated canonical tool input. `preview_digest` hashes the canonical redacted preview value, including JSON `null` when the tool has no preview. The approval record stores the complete projection fields, the safe arguments and preview values permitted by redaction policy, and the resulting digest. A decision and its event repeat the same binding digest; any mismatch is stale/conflict and cannot resume the operation.
- <a id="wf-approval-002"></a> **WF-APPROVAL-002:** Approval is required by default for `write`, `communicate`, and `destroy`. A trusted policy waiver must match the same bounded principal, tool/action, normalized resource, environment, definition, and validity dimensions and is recorded as authorization evidence. Graph code, model or tool output, runtime state, and ordinary configuration cannot create or widen a waiver.
- <a id="wf-approval-003"></a> **WF-APPROVAL-003:** A `destroy` approval MUST include a bounded target preview. A `communicate` approval MUST identify destination class and message/content digest. A generic “allow all” preview is invalid.
- <a id="wf-approval-004"></a> **WF-APPROVAL-004:** Approval content MUST be understandable without exposing secrets. Omitted sensitive fields are represented by classification, digest where safe, and reason.

### 7.2 Decision

- <a id="wf-approval-005"></a> **WF-APPROVAL-005:** Approval status is `pending`, `approved`, `rejected`, `expired`, `cancelled`, or `superseded`. A pending record MUST NOT contain a decision. Every terminal record MUST contain a decision whose status and binding digest exactly equal the record. A compare-and-swap transition from `pending` is the only allowed decision. `approved` and `rejected` decisions have source `authenticated_principal` and require a non-null authenticated principal, resume ID, decision-time policy digest, and matched `approve` authorization rule. `expired`, `cancelled`, and `superseded` have source `runtime` and require those four fields to be JSON `null`; system transitions never fabricate a human principal or resume request.
- <a id="wf-approval-006"></a> **WF-APPROVAL-006:** The deciding principal MUST be authenticated, have a class allowed by the matched approval rule, and match a named authorization grant for action `approve` over the bound graph, tool, complete effects, scopes, and environment at decision time. The recorded decision-time policy digest and authorization rule ID are evidence of that separate check. Self-approval is denied by default and may be enabled only by the matched explicit approval rule.
- <a id="wf-approval-007"></a> **WF-APPROVAL-007:** `approve` and `reject` calls require a caller idempotency key. Repeating the identical decision returns the original record; a conflicting decision returns `conflict`.
- <a id="wf-approval-008"></a> **WF-APPROVAL-008:** An approval is single-use. It authorizes only its bound operation, not retries with changed input/scopes or future operations.
- <a id="wf-approval-009"></a> **WF-APPROVAL-009:** At effect start the runtime MUST verify approval status/expiry/binding and re-run authorization. Approval does not override a later denial.
- <a id="wf-approval-010"></a> **WF-APPROVAL-010:** Expiry is evaluated against the persisted UTC deadline using the runtime's trusted clock. Recovery MUST expire overdue pending approvals before scheduling effects.

### 7.3 Waiting, cancellation, and replacement

- <a id="wf-approval-011"></a> **WF-APPROVAL-011:** A waiting node and run expose `waiting_approval`; their durable checkpoint includes the approval and operation reference. Restart does not recreate the request.
- <a id="wf-approval-012"></a> **WF-APPROVAL-012:** Rejecting an approval terminally fails the waiting node with a structured `approval_required` failure, schedules no successor, and MUST NOT run the effect. Wayfoundry 0.1 exposes no authoring combinator for a rejected branch; a later, separately authorized run is a new operation rather than continuation of the rejected one.
- <a id="wf-approval-013"></a> **WF-APPROVAL-013:** Cancelling a run atomically cancels pending approvals and unstarted operations. It cannot cancel or erase an already started external effect.
- <a id="wf-approval-014"></a> **WF-APPROVAL-014:** If input, preview, scopes, tool digest, policy binding, or expiry must change, the runtime marks the prior request `superseded` and creates a new approval ID.
- <a id="wf-approval-015"></a> **WF-APPROVAL-015:** Approval records and decision evidence MUST be retained at least as long as their operation evidence, even when the run's ordinary event retention is shorter.

## 8. Artifact commit protocol

- <a id="wf-persist-037"></a> **WF-PERSIST-037:** Artifact bytes are written to an unguessable staging file with create-new semantics, flushed, closed, hashed, and size-checked before publication.
- <a id="wf-persist-038"></a> **WF-PERSIST-038:** Final artifact names are derived from content digest, not user-controlled names. Publication uses atomic no-clobber rename or an adapter-equivalent conditional put.
- <a id="wf-persist-039"></a> **WF-PERSIST-039:** After final bytes are readable and verify correctly, one short metadata transaction creates the immutable artifact record and appends exactly one `artifact.committed` event; only that commit makes `artifact.Ref` returnable to the active handler. The later node transaction only verifies and links the reference. A metadata rollback may leave unreferenced bytes, never a visible reference to missing bytes.
- <a id="wf-persist-040"></a> **WF-PERSIST-040:** A handler failure after an artifact commit leaves a durable unlinked artifact and its event. A garbage collector MAY tombstone its metadata and remove unreferenced staged/final bytes only after the configured grace period and a transactional reachability scan. It MUST honor active writes, exports, legal holds, backups, and event-retention evidence; collection never rewrites the earlier event or permits `(artifact_id, version)` reuse.
- <a id="wf-persist-041"></a> **WF-PERSIST-041:** On read, digest and byte size are verified before data is returned. Corruption quarantines the object, emits an operational alert, and yields `dependency`.
- <a id="wf-persist-042"></a> **WF-PERSIST-042:** An artifact version is immutable and replacement is forbidden. New bytes create a new content digest and positive version; when logical identity differs they also create a new artifact ID. A prior `(artifact_id, version, digest)` always resolves to the same committed bytes or a recognizable retention tombstone.
- <a id="wf-persist-051"></a> **WF-PERSIST-051:** A store locator is adapter-private persistence data. It MUST NOT be copied into application state, contracts, events, prompts, normal tool results, approval previews, inspection output, or exported `ArtifactRef` values. Public resolution uses the credential-free `(artifact_id, version, digest)` tuple and performs authorization before the adapter looks up its locator.

## 9. Recovery

### 9.1 Startup recovery algorithm

After an unclean shutdown an L2 runtime MUST:

1. open the store without scheduling work and verify SQLite integrity/settings;
2. acquire the exclusive owner lock and increment owner epoch;
3. verify store schema, runtime/core/build capabilities, and artifact-store identity;
4. find nonterminal runs; atomically move an orphaned `running` run to `suspended` while ownership is restored, but preserve an existing `waiting_approval` business status and its pending approval while restoring only process ownership;
5. choose each run's newest valid compatible checkpoint and verify its digest/pins;
6. append `recovery.started`;
7. replay later events into an isolated projection and compare it with materialized records;
8. classify every nonterminal operation and approval;
9. expire approvals, reconcile or idempotently resolve in-doubt operations, and preserve unknowns;
10. verify the scheduler snapshot's structural keys, retained branch results, deadlines, input digests, and ready-work/attempt correspondence, then rebuild ready work without rerunning completed handlers;
11. append `recovery.completed`; then transition resumable runs `suspended -> queued`.

- <a id="wf-recovery-001"></a> **WF-RECOVERY-001:** Recovery MUST complete or explicitly suspend/fail every discovered nonterminal run before the ordinary scheduler claims its work.
- <a id="wf-recovery-002"></a> **WF-RECOVERY-002:** Recovery MUST NOT trust a materialized ready queue without comparing it to checkpoint/event projection and definition pins.
- <a id="wf-recovery-003"></a> **WF-RECOVERY-003:** A corrupt newest checkpoint MAY fall back to an older verified checkpoint only if all subsequent required events remain available and replay validates. The corrupt checkpoint is quarantined and reported.
- <a id="wf-recovery-004"></a> **WF-RECOVERY-004:** If no valid checkpoint/history combination exists, the run becomes `failed` with `dependency` unless an in-doubt external effect exists, in which case it becomes `outcome_unknown`.
- <a id="wf-recovery-005"></a> **WF-RECOVERY-005:** Recovery MUST NOT rerun a completed node handler, model call, or known completed effect. It resumes only work not proven complete.
- <a id="wf-recovery-006"></a> **WF-RECOVERY-006:** Each recovery attempt has a UUIDv7 `recovery_id`, owner epoch, start/completion events, action counts, and structured failure when incomplete.
- <a id="wf-recovery-007"></a> **WF-RECOVERY-007:** Repeated recovery is idempotent. It reuses terminal operation knowledge and does not duplicate approvals, ready work, or effect calls.

### 9.2 Compatibility gate

- <a id="wf-recovery-008"></a> **WF-RECOVERY-008:** A run resumes by default only with the exact runtime-spec version, core commit, application ID, build ID, definition digest, contract digests, prompt digest, and resolved configuration digest recorded at acceptance.
- <a id="wf-recovery-009"></a> **WF-RECOVERY-009:** The L1 `restart_only` recovery policy forbids resume. The L2 `pinned_definition` policy requires exact definition, build, contract, prompt, and configuration pins. A changed definition first requires an explicit accepted migration under section 10 that creates records bound to the migrated pins; recovery never guesses compatibility from structural similarity.
- <a id="wf-recovery-010"></a> **WF-RECOVERY-010:** An installed registry may contain newer definitions while an old run resumes only if the exact pinned generated definition remains installed and addressable. A matching ID with a different digest is not sufficient.
- <a id="wf-recovery-011"></a> **WF-RECOVERY-011:** If compatible code is unavailable, the run remains `suspended` with `incompatible_definition`; operators may install the pinned build, migrate explicitly, or terminate it. The runtime MUST NOT silently restart from input.
- <a id="wf-recovery-012"></a> **WF-RECOVERY-012:** Absolute deadlines continue across approval waits, suspension, and process downtime. Retry, tool-call, model-call, and transition counters never reset on recovery.

### 9.3 Unknown operations

- <a id="wf-recovery-013"></a> **WF-RECOVERY-013:** An in-doubt operation with `never_auto_retry` becomes `unknown` immediately after classification.
- <a id="wf-recovery-014"></a> **WF-RECOVERY-014:** An idempotent or reconcilable operation may remain suspended while recovery attempts proceed within its deadline and budgets. Exhaustion becomes `unknown`, not ordinary failure.
- <a id="wf-recovery-015"></a> **WF-RECOVERY-015:** A run with an unknown effect becomes `outcome_unknown` unless it also has known completed work plus incomplete promised results, in which case the terminal projection may be `partially_completed` with an explicit unknown operation list.
- <a id="wf-recovery-016"></a> **WF-RECOVERY-016:** Operator resolution of an unknown effect requires evidence, authenticated authority, and a new immutable resolution event/capability defined by a future schema. Wayfoundry 0.1 provides inspection but MUST NOT offer an unsafe “mark succeeded” shortcut.

## 10. Store and definition migrations

- <a id="wf-migration-001"></a> **WF-MIGRATION-001:** Store schema versions are monotonically increasing integers paired with runtime versions. Startup MUST refuse a newer unsupported store schema and MUST NOT downgrade automatically.
- <a id="wf-migration-002"></a> **WF-MIGRATION-002:** A store migration runs under exclusive ownership with scheduling disabled, records start/result metadata, is transactional where SQLite permits, and has a verified backup before any non-transactional step.
- <a id="wf-migration-003"></a> **WF-MIGRATION-003:** Migration scripts are immutable after release and identified by digest. A changed digest for an already applied migration is a startup failure.
- <a id="wf-migration-004"></a> **WF-MIGRATION-004:** A migration MUST preserve canonical event bytes and identifiers. If a reader view changes, the original record remains accessible for audit and digest verification.
- <a id="wf-migration-005"></a> **WF-MIGRATION-005:** Definition/state migration is distinct from store migration. It names source and destination definition/contract digests, provides deterministic state transformation, validates output, and records evidence.
- <a id="wf-migration-006"></a> **WF-MIGRATION-006:** A definition migration MUST NOT change or assume the outcome of a started external operation. Pending approvals are superseded if any binding changes.
- <a id="wf-migration-007"></a> **WF-MIGRATION-007:** Automatic cross-major definition migration is forbidden in 0.1. An operator must target each suspended run or an explicitly bounded set after a `--pretend` report.
- <a id="wf-migration-008"></a> **WF-MIGRATION-008:** Rollback means restoring a verified backup or applying a separately tested forward migration. Reversing events or rewriting run history is forbidden.

## 11. Cancellation and shutdown

- <a id="wf-persist-043"></a> **WF-PERSIST-043:** Graceful shutdown stops accepting runs, stops claiming ready work, lets bounded in-process commits finish, checkpoints active state, and records why work is suspended before releasing ownership.
- <a id="wf-persist-044"></a> **WF-PERSIST-044:** Shutdown waits only to a configured finite deadline. After it, handlers receive cancellation; in-flight effects retain the crash-window semantics in section 6.
- <a id="wf-persist-045"></a> **WF-PERSIST-045:** A cancel request is an idempotent durable mutation. It atomically marks unstarted work and pending approvals cancelled and appends status events.
- <a id="wf-persist-046"></a> **WF-PERSIST-046:** A late known effect outcome after cancel is durably recorded. The final run status reflects actual partial/unknown effects and MUST NOT falsely imply rollback.

## 12. Fault-injection conformance

- <a id="wf-fault-001"></a> **WF-FAULT-001:** L2 conformance MUST inject process termination immediately before and after every numbered step in run acceptance, node commit, effect protocol, artifact commit, approval decision, checkpoint commit, and recovery.
- <a id="wf-fault-002"></a> **WF-FAULT-002:** Each test MUST restart from the durable files, run recovery twice, and assert event sequence, state projection, ready work, counters, adapter call count, and operation/approval identities.
- <a id="wf-fault-003"></a> **WF-FAULT-003:** Tests MUST cover SQLite busy/rollback/full-disk/corruption, WAL recovery, artifact short write/hash mismatch/missing object, clock advance, expired approval, stale owner epoch, and unavailable adapter.
- <a id="wf-fault-004"></a> **WF-FAULT-004:** Effect fixtures MUST separately exercise `safe_retry`, `idempotency_key`, `reconcile`, and `never_auto_retry`, including a crash after external success but before local outcome commit.
- <a id="wf-fault-005"></a> **WF-FAULT-005:** No fault test may pass by deleting the run, resetting counters, renumbering events, repeating a known effect, or treating unknown as failed.
- <a id="wf-fault-006"></a> **WF-FAULT-006:** Recovery determinism is proven when repeated recovery from byte-identical durable input yields byte-identical projection and the same planned adapter actions, excluding recorded wall-clock/event IDs that the deterministic test harness supplies.
- <a id="wf-fault-007"></a> **WF-FAULT-007:** Backup/restore tests MUST verify database and every referenced artifact digest before allowing restored scheduling.
- <a id="wf-fault-008"></a> **WF-FAULT-008:** A release claiming L2 MUST publish the fault matrix and pass it for the integrated adapter on every supported operating system and filesystem class.

## 13. Operational limitations

L2 protects against a single process restart and detects many local corruptions. It does not protect against simultaneous loss of database and artifact storage, malicious store administrators, external systems that provide neither idempotency nor reconciliation, or deployment of missing pinned code. Those risks require backups, infrastructure controls, application-specific tools, and eventually an L3 profile; they cannot be repaired by retrying blindly.
