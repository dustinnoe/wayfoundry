---
title: Recovery and replay safety
summary: How checkpoints, stable identities, operation records, and version checks let a run continue without pretending external effects are exactly once.
status: validated
audience: operators, runtime implementers, and authors of effectful workflows
normative: false
requirements: ["WF-PERSIST-001", "WF-PERSIST-005", "WF-PERSIST-006", "WF-PERSIST-008", "WF-PERSIST-031", "WF-PERSIST-039", "WF-PERSIST-040", "WF-PERSIST-052", "WF-PERSIST-053", "WF-PERSIST-054", "WF-PERSIST-055", "WF-PERSIST-056", "WF-PERSIST-057", "WF-PROFILE-001", "WF-EFFECT-010", "WF-EFFECT-014", "WF-RECOVERY-001", "WF-RECOVERY-008", "WF-MIGRATION-001", "WF-FAULT-001", "WF-AUTHOR-063"]
---

# Recovery and replay safety

> **Explanatory, non-normative.** Wayfoundry is a proposed, unimplemented design. If this page and the specification differ, the specification wins.

## What is it?

Recovery is continuation of the intended persisted run after process loss, worker loss, or a durable wait. A **checkpoint** stores bounded continuation data at a defined boundary. It keeps a separate state entry for each graph instance and binds that value to the graph's compiled state contract, so a child graph can never be reconstructed from its parent's private state. Its closed scheduler snapshot also records the exact ready work, run deadline, and the running, waiting, ready, or not-yet-consumed node results needed to continue. A completed parallel branch therefore survives a restart while its sibling is still running; Wayfoundry does not rerun that completed branch. Recovery combines those values with stable run identity, the compatible compiled definition, event history, approval records, and logical external-operation records.

Each scheduler item has a structural ordering key made from its graph call path, topology position, nested parallel/loop position, and node-attempt number. A child call frame includes the exact loop or parallel position at which it was invoked. Runtime universally unique identifiers (UUIDs) and timestamps do not decide execution order. Every ready item must match one ready node attempt and point to an input digest that the checkpoint can resolve; otherwise recovery rejects the checkpoint instead of guessing.

Recovery is not deterministic time travel and a checkpoint is not proof of exactly-once external effects.

Artifact commits use their own durable boundary. `CommitJSON` or `CommitBytes` publishes verified immutable bytes, metadata, and one artifact event before returning the reference to a node. The later node commit only verifies and links that reference. If the node then fails, the artifact remains a real but unlinked run-owned fact until retention safely collects it; recovery never pretends it was rolled back or reuses its identity.

## Why does it exist?

Long-running workflows outlive processes. More importantly, a remote write can commit just before a worker dies and before local completion is recorded. Blindly replaying the node can duplicate the action; blindly marking it failed can hide a real change. Wayfoundry keeps effect certainty explicit and requires a safe strategy at that boundary.

## What do I write or configure?

Graph authors keep state serializable and bounded, isolate effectful operations at clear boundaries, use stable fan-out keys, and declare finite retry/iteration limits. Tool authors declare idempotency, reconciliation, or no-auto-retry behavior. Deployers select the durability profile and retention. L1 omits storage configuration and uses only process-lifetime in-memory metadata and artifacts. L2 may use the integrated local pair or configure the complete production pair.

Changes to state, contracts, node identity, topology, effects, pending approvals, serialization, or interpretation receive a resume-compatibility assessment and, when supported, an explicit migration.

## What does Wayfoundry guarantee?

```mermaid
stateDiagram-v2
    [*] --> Running
    Running --> WaitingApproval: durable approval wait
    Running --> Suspended: recoverable interruption
    WaitingApproval --> Running: accepted decision
    Suspended --> Queued: compatible recovery
    Queued --> Running: scheduler accepts work
    Running --> Succeeded: validated output
    Running --> Empty: valid no-result completion
    Running --> Failed: known failure
    Running --> PartiallyCompleted: usable work plus unmet result
    Running --> OutcomeUnknown: unresolved effect
    Running --> Cancelled: no unresolved effect
    Succeeded --> [*]
    Empty --> [*]
    Failed --> [*]
    PartiallyCompleted --> [*]
    OutcomeUnknown --> [*]
    Cancelled --> [*]
```

*Figure: Recovery keeps the same run identity. A suspended run returns through the queue, while a durable approval wait resumes only after an accepted decision. Terminal states do not resume.*

The deployment claims only the recovery level its actual persistence and fault tests demonstrate. A resume addresses the existing run and lineage, preserves causal and attempt identity, and checks the compiled/configuration versions needed to interpret saved data. Recovery reuses committed completed work and resumes only work not proven complete; it does not rerun a completed node handler, model call, or known completed effect.

Wayfoundry preserves an **unknown outcome** when the remote result cannot be safely determined. It does not convert a timeout or missing local completion event into proof that nothing happened.

Before L2 recovery starts, Wayfoundry proves it opened the same configured storage. It compares private storage-identity digests, checks the local artifact-root marker or the remote object prefix, verifies Transport Layer Security (TLS) and encryption, assembles the pinned registry, and only then acquires ownership. Storage hosts, database names, filesystem paths, buckets, prefixes, credentials, and encryption keys remain private runtime data; they do not become graph state, events, checkpoints, or artifact references. L1 has no persistent storage identity or recovery step: process exit discards both in-memory backends and prior artifact references cannot be read after restart.

## What can fail?

- An L1 (process-local) deployment loses active runs, events, approvals, checkpoints, artifact metadata, and artifact bytes on process exit and cannot resume or read a prior artifact after restart.
- Checkpoint persistence can fail or a saved record can be corrupt.
- Current code can be incompatible with the saved manifest/state version.
- A worker can die after a remote commit but before local success is recorded.
- An approval response can be stale, duplicated, or addressed to the wrong wait.
- A late callback from an earlier runtime process can arrive after a recovered process owns the run. The **owner epoch**, a monotonically increasing ownership generation stored with the run, lets the store reject that stale process before it rewrites current history.
- Reconciliation can be unavailable or inconclusive, leaving the outcome unknown.
- Retained events can be insufficient for historical reconstruction even when continuation data exists.
- The configured database or artifact store can be the wrong one, unavailable, missing its identity marker, unable to prove encryption, or fail its bounded startup probe. Recovery then stops before scheduling any work.

## Where is it specified?

- [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): `WF-PERSIST-*`, `WF-RECOVERY-*`, `WF-EFFECT-*`, `WF-APPROVAL-*`, `WF-MIGRATION-*`, `WF-FAULT-*`.
- [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): runtime execution, errors, limits, and conformance families.
- [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): event identities used to reconstruct attempts and recovery.

### How does safe recovery work?

Consider the dangerous window:

```text
invoke remote write -> remote commits -> worker dies -> local completion missing
```

On resume, Wayfoundry identifies the same logical operation. It then uses the tool’s declared strategy:

- reuse a provider-supported idempotency key;
- reconcile remote state before deciding to retry;
- or stop automatic retry and report an unknown outcome.

Any permitted retry or reconciliation receives a new attempt identity without inventing a new intended operation. A newly accepted run is different: it receives a new run identity and new operation intent; an idempotent repeat of the same start request is not a new run.

### Terms used here

| Term | Meaning |
| --- | --- |
| Recovery | Continuing an existing persisted run after interruption. |
| Replay | Re-executing previously reached code or reconstructing prior behavior; not necessarily deterministic. |
| Attempt | One execution try for a node, graph, or operation. |
| Logical operation | The single intended domain action that can span multiple attempts. |
| Resume compatibility | Whether current code and configuration can safely interpret and continue saved execution data. |
| Durability profile | The advertised `L1` process-local or `L2` restart-recoverable guarantee backed by the corresponding conformance tests. |

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-FAULT-001 — L2 evidence explores both sides of every

<span id="explanation-wf-fault-001"></span>
**Plain-language explanation.** L2 evidence explores both sides of every durable boundary in acceptance, node, effect, artifact, approval, checkpoint, and recovery sequences rather than sampling convenient crashes. This explains [WF-FAULT-001](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-001).

<span id="example-wf-fault-001"></span>
**Worked example.** Enumerate every numbered issue-triage boundary and kill the process immediately before and after each one, producing one result row per injection point.

<span id="evidence-vector-wf-fault-001-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance fault --all-durable-boundaries -> matrix with before/after rows for every numbered step
```

**Concrete evidence.** [artifact](../reference/conformance/SCENARIO_CATALOG.json), [proposed input output](recovery.md#evidence-vector-wf-fault-001-2).

#### WF-FAULT-002 — Each crash test begins again from actual

<span id="explanation-wf-fault-002"></span>
**Plain-language explanation.** Each crash test begins again from actual durable files, runs recovery twice, and checks history, state, work, counters, calls, and stable operation and approval identities. This explains [WF-FAULT-002](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-002).

<span id="example-wf-fault-002"></span>
**Worked example.** After killing at approval commit, copy only the database, write-ahead log, and artifacts into a new process, recover twice, and compare all required observations.

<span id="evidence-vector-wf-fault-002-4"></span>
**Proposed evidence vector.**

```text
fault case approval-after-commit -> double-recovery assertion bundle
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/approval-record.json), [proposed input output](recovery.md#evidence-vector-wf-fault-002-4).

#### WF-FAULT-003 — The fault suite covers storage contention and

<span id="explanation-wf-fault-003"></span>
**Plain-language explanation.** The fault suite covers storage contention and damage, artifact corruption and loss, time and approval expiry, stale ownership, and dependency outage as distinct failure modes. This explains [WF-FAULT-003](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-003).

<span id="example-wf-fault-003"></span>
**Worked example.** Run the named matrix for SQLite busy, rollback, full disk, corruption, WAL replay, short artifact write, digest mismatch, missing object, advanced clock, expiry, stale epoch, and unavailable adapter.

<span id="evidence-vector-wf-fault-003-1"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance fault --cases sqlite-busy,sqlite-rollback,full-disk,sqlite-corrupt,wal-recovery,artifact-short-write,artifact-hash-mismatch,artifact-missing,clock-advance,approval-expired,owner-stale,adapter-unavailable -> twelve result rows
```

**Concrete evidence.** [proposed input output](recovery.md#evidence-vector-wf-fault-003-1), [artifact](../reference/conformance/SCENARIO_CATALOG.json).

#### WF-FAULT-004 — Effect crash tests separately prove each replay

<span id="explanation-wf-fault-004"></span>
**Plain-language explanation.** Effect crash tests separately prove each replay policy, including the hardest window where the external system committed but the local outcome did not. This explains [WF-FAULT-004](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-004).

<span id="example-wf-fault-004"></span>
**Worked example.** Inject lost acknowledgement after remote success for safe_retry, idempotency_key, reconcile, and never_auto_retry fixtures and compare their distinct next actions. The recorded result makes the WF-FAULT-004 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-fault-004-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance effect --crash after-remote-success-before-local-commit --policies all -> four policy traces
```

**Concrete evidence.** [artifact](../reference/conformance/SCENARIO_CATALOG.json), [proposed input output](recovery.md#evidence-vector-wf-fault-004-2).

#### WF-FAULT-005 — A fault test is invalid if it

<span id="explanation-wf-fault-005"></span>
**Plain-language explanation.** A fault test is invalid if it hides damage by deleting the run, resetting usage, rewriting sequences, repeating known work, or relabeling uncertainty as failure. This explains [WF-FAULT-005](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-005).

<span id="example-wf-fault-005"></span>
**Worked example.** Modify a harness to reset tool_calls_used after restart and show the meta-conformance check rejects the apparent passing result. The recorded result makes the WF-FAULT-005 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-fault-005-3"></span>
**Proposed evidence vector.**

```text
corrupt fault result by resetting counter -> evidence_validator rejects forbidden_recovery_shortcut
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](recovery.md#evidence-vector-wf-fault-005-3).

#### WF-FAULT-006 — Recovery is deterministic when the same durable

<span id="explanation-wf-fault-006"></span>
**Plain-language explanation.** Recovery is deterministic when the same durable bytes yield the same projection and adapter plan, aside from clock and event identities explicitly supplied by the deterministic harness. This explains [WF-FAULT-006](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-006).

<span id="example-wf-fault-006"></span>
**Worked example.** Clone one crashed store twice, inject identical clock and UUID streams, recover both, and byte-compare projections and planned adapter actions.

<span id="evidence-vector-wf-fault-006-3"></span>
**Proposed evidence vector.**

```text
recover cloned byte-identical stores with fixed sources -> equal projection digest and adapter action list
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/run-projection.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](recovery.md#evidence-vector-wf-fault-006-3).

#### WF-FAULT-007 — A restored store is not allowed to

<span id="explanation-wf-fault-007"></span>
**Plain-language explanation.** A restored store is not allowed to schedule until both database integrity and every referenced artifact's bytes match their recorded digests. This explains [WF-FAULT-007](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-007).

<span id="example-wf-fault-007"></span>
**Worked example.** Restore a valid database with one truncated referenced artifact and verify the integrity gate blocks scheduling and reports that artifact.

<span id="evidence-vector-wf-fault-007-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store verify --before-schedule with truncated artifact -> dependency alert and scheduler disabled
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [proposed input output](recovery.md#evidence-vector-wf-fault-007-2).

#### WF-FAULT-008 — An L2 release publishes its passing fault

<span id="explanation-wf-fault-008"></span>
**Plain-language explanation.** An L2 release publishes its passing fault matrix for the integrated adapter on every operating system and filesystem class it says it supports. This explains [WF-FAULT-008](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-008).

<span id="example-wf-fault-008"></span>
**Worked example.** Claim Windows New Technology File System (NTFS) and Linux fourth extended filesystem (ext4) support, attach separate complete matrix results for both, and reject a release that supplies only the ext4 run.

<span id="evidence-vector-wf-fault-008-1"></span>
**Proposed evidence vector.**

```text
wayfoundry check --release --claim L2 --platform windows-ntfs,linux-ext4 -> requires two complete passing fault matrices tied to their tested platform identities
```

**Concrete evidence.** [proposed input output](recovery.md#evidence-vector-wf-fault-008-1), [artifact](../reference/conformance/CONFORMANCE_MATRIX.md).

#### WF-MIGRATION-001 — Store schemas move forward through numbered versions

<span id="explanation-wf-migration-001"></span>
**Plain-language explanation.** Store schemas move forward through numbered versions tied to runtime releases; an older runtime neither opens a newer store for work nor silently moves it backward. This explains [WF-MIGRATION-001](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-001).

<span id="example-wf-migration-001"></span>
**Worked example.** Open schema version 7 with a runtime supporting through 6 and verify startup stops before ownership, recovery, or scheduling. The recorded result makes the WF-MIGRATION-001 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-migration-001-1"></span>
**Proposed evidence vector.**

```text
wayfoundry start with store_schema=7 and max_supported=6 -> unsupported_store_schema, no writes
```

**Concrete evidence.** [proposed input output](recovery.md#evidence-vector-wf-migration-001-1), [artifact](../reference/schemas/checkpoint.schema.json).

#### WF-MIGRATION-002 — A store migration runs alone with scheduling

<span id="explanation-wf-migration-002"></span>
**Plain-language explanation.** A store migration runs alone with scheduling stopped, leaves start/result evidence, uses a transaction where possible, and has a verified backup before any step that cannot roll back. This explains [WF-MIGRATION-002](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-002).

<span id="example-wf-migration-002"></span>
**Worked example.** Run a migration containing one SQLite table rebuild after verifying a backup, then inspect exclusive ownership and the migration metadata's recorded start and result without inventing journal event types.

<span id="evidence-vector-wf-migration-002-1"></span>
**Proposed evidence vector.**

```text
wayfoundry store migrate --to 6 -> verified backup ID, exclusive owner epoch, and persisted migration metadata with start time plus terminal result
```

<span id="evidence-vector-wf-migration-002-2"></span>
**Proposed evidence vector.**

```text
inject scheduler claim during migration -> claim denied
```

**Concrete evidence.** [proposed input output](recovery.md#evidence-vector-wf-migration-002-1), [proposed input output](recovery.md#evidence-vector-wf-migration-002-2).

#### WF-MIGRATION-003 — Released migration content is identified by digest

<span id="explanation-wf-migration-003"></span>
**Plain-language explanation.** Released migration content is identified by digest, so changing a script already recorded as applied is detected as tampering or drift at startup. This explains [WF-MIGRATION-003](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-003).

<span id="example-wf-migration-003"></span>
**Worked example.** Apply migration 0005, change one byte in its installed script, and restart against the store's recorded original digest. The recorded result makes the WF-MIGRATION-003 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-migration-003-1"></span>
**Proposed evidence vector.**

```text
store applied migration 0005 digest A, installed digest B -> migration_digest_mismatch
```

**Concrete evidence.** [proposed input output](recovery.md#evidence-vector-wf-migration-003-1), [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md).

#### WF-MIGRATION-004 — Store upgrades preserve original event bytes and

<span id="explanation-wf-migration-004"></span>
**Plain-language explanation.** Store upgrades preserve original event bytes and identities even when a new reader projects them differently, keeping old hashes and audits reproducible. This explains [WF-MIGRATION-004](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-004).

<span id="example-wf-migration-004"></span>
**Worked example.** Migrate a store to add a reader index, then byte-compare every pre-migration event and verify its event-head digest again. The recorded result makes the WF-MIGRATION-004 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-migration-004-3"></span>
**Proposed evidence vector.**

```text
migration audit before/after -> canonical event byte equality and equal event_head_digest
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](recovery.md#evidence-vector-wf-migration-004-3).

#### WF-MIGRATION-005 — Changing a run's definition or state is

<span id="explanation-wf-migration-005"></span>
**Plain-language explanation.** Changing a run's definition or state is a separate, explicit transformation that names both old and new digests, behaves deterministically, validates the result, and records evidence. This explains [WF-MIGRATION-005](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-005).

<span id="example-wf-migration-005"></span>
**Worked example.** Transform resolve-issue state from contract digest A to B twice under the same migration and compare identical canonical output before accepting it.

<span id="evidence-vector-wf-migration-005-3"></span>
**Proposed evidence vector.**

```text
wayfoundry runs migrate RUN --migration add-field-v1 --pretend -> source/destination digests and canonical output digest
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json), [proposed input output](recovery.md#evidence-vector-wf-migration-005-3).

#### WF-MIGRATION-006 — A definition migration leaves any started external

<span id="explanation-wf-migration-006"></span>
**Plain-language explanation.** A definition migration leaves any started external action's certainty untouched, and changes to an approval binding retire the old approval. This explains [WF-MIGRATION-006](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-006).

<span id="example-wf-migration-006"></span>
**Worked example.** Migrate a run containing effect.started with no completion and a pending approval whose tool digest changes; verify the operation stays in doubt and the approval becomes superseded.

<span id="evidence-vector-wf-migration-006-3"></span>
**Proposed evidence vector.**

```text
migrate run with started nonterminal operation plus changed approval binding -> operation status and outcome evidence byte-unchanged; old approval superseded; replacement approval required
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../reference/schemas/approval-record.schema.json), [proposed input output](recovery.md#evidence-vector-wf-migration-006-3).

#### WF-MIGRATION-007 — Version 0 1 never sweeps active runs

<span id="explanation-wf-migration-007"></span>
**Plain-language explanation.** Version 0.1 never sweeps active runs across a major definition boundary automatically; an operator reviews a dry report and chooses a run or bounded set. This explains [WF-MIGRATION-007](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-007).

<span id="example-wf-migration-007"></span>
**Worked example.** Request a v1-to-v2 migration with --pretend for three suspended run IDs, inspect the impact report, then explicitly target two of them.

<span id="evidence-vector-wf-migration-007-1"></span>
**Proposed evidence vector.**

```text
wayfoundry runs migrate --from v1 --to v2 --pretend --run-set ids.txt -> no writes plus per-run compatibility report
```

<span id="evidence-vector-wf-migration-007-2"></span>
**Proposed evidence vector.**

```text
wayfoundry runs migrate --report REPORT --runs RUN1,RUN2 -> only two selected runs change
```

**Concrete evidence.** [proposed input output](recovery.md#evidence-vector-wf-migration-007-1), [proposed input output](recovery.md#evidence-vector-wf-migration-007-2).

#### WF-MIGRATION-008 — Recovery from a bad migration uses a

<span id="explanation-wf-migration-008"></span>
**Plain-language explanation.** Recovery from a bad migration uses a verified backup or another forward migration; it never deletes or reverses already committed run facts. This explains [WF-MIGRATION-008](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-008).

<span id="example-wf-migration-008"></span>
**Worked example.** Detect a faulty reader index after migration and restore the pre-migration verified store rather than removing migration or event rows from the live history.

<span id="evidence-vector-wf-migration-008-1"></span>
**Proposed evidence vector.**

```text
wayfoundry store restore --backup VERIFIED_BACKUP -> full integrity report before scheduling
```

**Concrete evidence.** [proposed input output](recovery.md#evidence-vector-wf-migration-008-1), [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-PERSIST-001 — Every runtime says which durability level is

<span id="explanation-wf-persist-001"></span>
**Plain-language explanation.** Every runtime says which durability level is active and limits its claim to behavior that level actually provides. This keeps the WF-PERSIST-001 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-001](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-001).

<span id="example-wf-persist-001"></span>
**Worked example.** Start one process with L1 and another with L2, inspect each run record, and see the selected level; an implementation without L2 never labels a run L2.

<span id="evidence-vector-wf-persist-001-2"></span>
**Proposed evidence vector.**

```text
wayfoundry run start --durability L1 issue-triage -> accepted run metadata contains durability=L1
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-001-2).

#### WF-PERSIST-002 — Accepting a durable change is all-or-nothing callers

<span id="explanation-wf-persist-002"></span>
**Plain-language explanation.** Accepting a durable change is all-or-nothing: callers either receive its stable identity and event, or receive a rejection without fabricated certainty after a timeout. This explains [WF-PERSIST-002](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-002).

<span id="example-wf-persist-002"></span>
**Worked example.** Interrupt the response after a StartRun transaction commits, retry with the same key, and recover the original run ID instead of creating a second run or reporting an invented failure.

<span id="evidence-vector-wf-persist-002-2"></span>
**Proposed evidence vector.**

```text
conformance persist/atomic-accept-lost-response with StartRun key triage-42 -> retry returns original run_id and accepted event
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-002-2).

#### WF-PERSIST-003 — Persisted state events operations approvals and artifact

<span id="explanation-wf-persist-003"></span>
**Plain-language explanation.** Persisted state, events, operations, approvals, and artifact records each carry a supported version, satisfy their closed schema, and remain bound to the exact definition identities that give their fields meaning. This explains [WF-PERSIST-003](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-003).

<span id="example-wf-persist-003"></span>
**Worked example.** Mutate one record from each of the five persisted classes with an unsupported version, invalid field, or mismatched definition pin; validation rejects every mutation before any record affects recovery or inspection.

<span id="evidence-vector-wf-persist-003-5"></span>
**Proposed evidence vector.**

```text
persisted-record validation matrix state|event|operation|approval|artifact with unsupported-version, schema-invalid, and definition-pin mutations -> every case rejected before use
```

**Concrete evidence.** [artifact](../reference/schemas/checkpoint.schema.json), [artifact](../reference/schemas/event-envelope.schema.json), [artifact](../reference/schemas/approval-record.schema.json), [artifact](../reference/schemas/artifact-reference.schema.json), [proposed input output](recovery.md#evidence-vector-wf-persist-003-5).

#### WF-PERSIST-004 — Wayfoundry describes effect recovery by what is

<span id="explanation-wf-persist-004"></span>
**Plain-language explanation.** Wayfoundry describes effect recovery by what is provable—idempotent, reconciled, known, or unknown—and never markets storage as exactly-once execution. This explains [WF-PERSIST-004](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-004).

<span id="example-wf-persist-004"></span>
**Worked example.** Lose the response to an issue-creation request, reconcile by operation ID, and report the recovered issue as reconciled rather than claiming the remote call ran exactly once.

<span id="evidence-vector-wf-persist-004-3"></span>
**Proposed evidence vector.**

```text
conformance persist/no-exactly-once-label -> release metadata rejects exactly_once=true
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](recovery.md#evidence-vector-wf-persist-004-3).

#### WF-PERSIST-005 — L1 preserves L2's live-process state machines and

<span id="explanation-wf-persist-005"></span>
**Plain-language explanation.** L1 preserves L2's live-process state machines and safety rules but always uses the runtime-owned memory metadata and memory artifact backends; paths, secrets, and alternate storage adapters cannot replace them. This explains [WF-PERSIST-005](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-005).

<span id="example-wf-persist-005"></span>
**Worked example.** First compare deterministic issue-triage decisions under L1 and L2, then add a storage path, storage secret, or SQLite/filesystem adapter to L1 configuration; every substitution is rejected before work starts.

<span id="evidence-vector-wf-persist-005-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance parity --fixture issue-triage --profiles L1,L2 -> equivalent live-process decisions and projection
```

<span id="evidence-vector-wf-persist-005-3"></span>
**Proposed evidence vector.**

```text
L1 configuration matrix with storage path|secret|adapter -> each rejected before backend construction
```

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), [proposed input output](recovery.md#evidence-vector-wf-persist-005-2), [proposed input output](recovery.md#evidence-vector-wf-persist-005-3).

#### WF-PERSIST-006 — L1 data ends with its process so

<span id="explanation-wf-persist-006"></span>
**Plain-language explanation.** L1 data ends with its process, so a new process cannot resume an old L1 run or retrieve its prior artifacts. This explains [WF-PERSIST-006](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-006).

<span id="example-wf-persist-006"></span>
**Worked example.** Create an L1 artifact, stop the process, start a fresh process, and receive an explicit non-resumable result for both the run and artifact identity.

<span id="evidence-vector-wf-persist-006-2"></span>
**Proposed evidence vector.**

```text
conformance persist/l1-process-loss -> resume and artifact get both reject prior-process IDs
```

**Concrete evidence.** [artifact](recovery.md), [proposed input output](recovery.md#evidence-vector-wf-persist-006-2).

#### WF-PERSIST-007 — L1 is the deterministic test default and

<span id="explanation-wf-persist-007"></span>
**Plain-language explanation.** L1 is the deterministic test default and lets tests supply every source of changing identity, time, external outcome, and scheduling order. This explains [WF-PERSIST-007](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-007).

<span id="example-wf-persist-007"></span>
**Worked example.** Inject a fixed clock, UUID sequence, adapter transcript, and scheduler choice list, execute twice, and compare event and projection bytes.

<span id="evidence-vector-wf-persist-007-2"></span>
**Proposed evidence vector.**

```text
wayfoundry test --durability L1 --clock recorded.json --uuids recorded.json --adapters recorded.json --schedule recorded.json -> byte-stable transcript
```

**Concrete evidence.** [artifact](../reference/conformance/CONFORMANCE_MATRIX.md), [proposed input output](recovery.md#evidence-vector-wf-persist-007-2).

#### WF-PERSIST-008 — Using L1 outside test mode requires a

<span id="explanation-wf-persist-008"></span>
**Plain-language explanation.** Using L1 outside test mode requires a deliberate data-loss acknowledgment recorded for audit, while that acknowledgment does not alter the compiled definition or configuration capability set. This explains [WF-PERSIST-008](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-008).

<span id="example-wf-persist-008"></span>
**Worked example.** Start a non-test L1 server without the flag, with an environment/config alias, and with `--acknowledge-l1-data-loss=true`; all three fail. The bare flag starts and records protected audit evidence without changing the configuration digest.

<span id="evidence-vector-wf-persist-008-2"></span>
**Proposed evidence vector.**

```text
non-test L1 acknowledgement matrix absent|config-key|environment-alias|--acknowledge-l1-data-loss=true -> reject; bare --acknowledge-l1-data-loss -> start, protected audit=true, configuration digest unchanged
```

**Concrete evidence.** [artifact](../build/configuration.md), [proposed input output](recovery.md#evidence-vector-wf-persist-008-2).

#### WF-PERSIST-009 — The integrated SQLite store verifies its durability

<span id="explanation-wf-persist-009"></span>
**Plain-language explanation.** The integrated SQLite store verifies its durability pragmas at startup: write-ahead logging, foreign keys, full synchronization, and a bounded busy timeout. This explains [WF-PERSIST-009](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-009).

<span id="example-wf-persist-009"></span>
**Worked example.** Open the local store with `synchronous=NORMAL`; the startup probe reads the effective pragma values and refuses to schedule until `FULL` is active.

<span id="evidence-vector-wf-persist-009-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store verify --adapter sqlite --expect journal_mode=WAL,foreign_keys=ON,synchronous=FULL,busy_timeout<=5000ms
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [command](recovery.md#evidence-vector-wf-persist-009-2).

#### WF-PERSIST-010 — A local L2 store has one scheduling

<span id="explanation-wf-persist-010"></span>
**Plain-language explanation.** A local L2 store has one scheduling and recovery owner; another process can inspect it only through a read-only path. This explains [WF-PERSIST-010](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-010).

<span id="example-wf-persist-010"></span>
**Worked example.** Start a second server against an owned database and verify it cannot claim work, then use read-only inspection to read the run while attempted approval and mutation commands are rejected without changing owner state.

<span id="evidence-vector-wf-persist-010-2"></span>
**Proposed evidence vector.**

```text
active-owner matrix second normal startup -> ownership conflict; read-only inspect -> succeeds; read-only approve|cancel|claim -> each rejected with store bytes unchanged
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-010-2).

#### WF-PERSIST-011 — Each successful local-owner acquisition advances an epoch

<span id="explanation-wf-persist-011"></span>
**Plain-language explanation.** Each successful local-owner acquisition advances an epoch in the same transaction, and commits from an earlier owner are refused. This keeps the WF-PERSIST-011 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-011](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-011).

<span id="example-wf-persist-011"></span>
**Worked example.** Pause owner A after it computes a commit, let owner B acquire epoch 12, then release A and see its epoch-11 commit lose the compare-and-swap.

<span id="evidence-vector-wf-persist-011-2"></span>
**Proposed evidence vector.**

```text
conformance persist/stale-owner-epoch with owners A@11 and B@12 -> A commit conflict, B remains authoritative
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-011-2).

#### WF-PERSIST-012 — Local artifact staging and final storage share

<span id="explanation-wf-persist-012"></span>
**Plain-language explanation.** Local artifact staging and final storage share an atomic-publication boundary, normally the same filesystem volume, unless an adapter proves an equivalent tested primitive. This explains [WF-PERSIST-012](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-012).

<span id="example-wf-persist-012"></span>
**Worked example.** Configure staging on one drive and final artifacts on another; startup rejects the pair instead of relying on a cross-volume rename.

<span id="evidence-vector-wf-persist-012-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store verify --artifact-root D:/wf --staging-root C:/tmp -> atomic-publication boundary error
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-012-2).

#### WF-PERSIST-013 — A usable local backup captures a database-consistent

<span id="explanation-wf-persist-013"></span>
**Plain-language explanation.** A usable local backup captures a database-consistent SQLite state, artifacts, store identity metadata, and a manifest that can verify the set before restore. This explains [WF-PERSIST-013](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-013).

<span id="example-wf-persist-013"></span>
**Worked example.** Create a backup while WAL records exist, restore it elsewhere, and verify the manifest accounts for the database snapshot, every artifact, and the expected store marker.

<span id="evidence-vector-wf-persist-013-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store backup --store ./data --output backup.wfbundle then wayfoundry store verify-backup backup.wfbundle -> all manifest entries verified
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-013-2).

#### WF-PERSIST-014 — L2 is a single-active-runtime profile multi-scheduler coordination

<span id="explanation-wf-persist-014"></span>
**Plain-language explanation.** L2 is a single-active-runtime profile; multi-scheduler coordination, clusters, and similar distributed behavior belong to a future L3 claim. This keeps the WF-PERSIST-014 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-014](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-014).

<span id="example-wf-persist-014"></span>
**Worked example.** Configure two active schedulers for one L2 store and see configuration validation reject the topology before either accepts a run.

<span id="evidence-vector-wf-persist-014-2"></span>
**Proposed evidence vector.**

```text
wayfoundry check --durability L2 --active-schedulers 2 -> unsupported distributed topology
```

**Concrete evidence.** [artifact](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [proposed input output](recovery.md#evidence-vector-wf-persist-014-2).

#### WF-PERSIST-015 — Every runtime entity identity is UUID version

<span id="explanation-wf-persist-015"></span>
**Plain-language explanation.** Every runtime entity identity is UUID version 7, is allocated before the transaction that accepts that entity, and is never reassigned to a different logical entity even when its first transaction rolls back. This explains [WF-PERSIST-015](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-015).

<span id="example-wf-persist-015"></span>
**Worked example.** Validate workflow, run, run-attempt, graph-instance, node-attempt, model-call, event, operation, approval, checkpoint, artifact, and recovery IDs as UUIDv7; force each accepting transaction to roll back and confirm a later logical entity receives the next injected ID.

<span id="evidence-vector-wf-persist-015-2"></span>
**Proposed evidence vector.**

```text
UUIDv7 allocation matrix workflow|run|run_attempt|graph_instance|node_attempt|model_call|event|operation|approval|checkpoint|artifact|recovery with forced accepting-transaction rollback -> every accepted identity is UUIDv7 and no abandoned value is reused
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-015-2).

#### WF-PERSIST-016 — The store enforces unique run-sequence positions event

<span id="explanation-wf-persist-016"></span>
**Plain-language explanation.** The store enforces unique run-sequence positions, event IDs, operation IDs, approval IDs, checkpoint IDs, and caller idempotency keys within each key's declared scope. This explains [WF-PERSIST-016](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-016).

<span id="example-wf-persist-016"></span>
**Worked example.** Attempt one duplicate for every named identity and scoped key; each same-scope insert fails atomically, while the same caller key in a different declared scope remains valid.

<span id="evidence-vector-wf-persist-016-2"></span>
**Proposed evidence vector.**

```text
uniqueness matrix (run_id,sequence)|event_id|operation_id|approval_id|checkpoint_id|caller_key_in_scope -> same-scope duplicate rejected; caller key in distinct declared scope accepted
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-016-2).

#### WF-PERSIST-017 — Ownership links are immutable attempts stay with

<span id="explanation-wf-persist-017"></span>
**Plain-language explanation.** Ownership links are immutable: attempts stay with their node, recorded values retain attempt/key/kind and random bound, model calls and attempts retain their node/profile/call, operations retain run/tool, and approvals retain operation. This explains [WF-PERSIST-017](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-017).

<span id="example-wf-persist-017"></span>
**Worked example.** Try one ownership mutation for every protected relation—node attempt, node value, model call, model attempt, operation, and approval—and verify each conditional update or database constraint rejects the move.

<span id="evidence-vector-wf-persist-017-3"></span>
**Proposed evidence vector.**

```text
immutable ownership matrix attempt->node|node_value->attempt/key/kind/random_bound|model_call->node/profile|model_attempt->call|operation->run/tool|approval->operation -> every reassignment rejected
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [artifact](../examples/issue-triage/fixtures/approval-record.json), [proposed input output](recovery.md#evidence-vector-wf-persist-017-3).

#### WF-PERSIST-018 — Materialized status and counters are event-constrained caches

<span id="explanation-wf-persist-018"></span>
**Plain-language explanation.** Materialized status and counters are event-constrained caches: every node attempt has one matching started/completed pair, call nodes span their child, usage follows the defined started-attempt counts, and elapsed time includes approval waits, suspension, and downtime. This explains [WF-PERSIST-018](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-018).

<span id="example-wf-persist-018"></span>
**Worked example.** Delete the issue-triage projection and rebuild it from canonical events, checking one node.started and one node.completed per attempt across a restart, child-spanning call completion, transition/model/tool/retry counts, and elapsed time including approval wait.

<span id="evidence-vector-wf-persist-018-3"></span>
**Proposed evidence vector.**

```text
projection rebuild vector -> exactly one node.started/completed pair per node_attempt_id across run attempts; call completion follows child; transitions=node.started count; model/tool usage=started attempts; retries=attempts after first; elapsed time includes ordinary waits
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/run-projection.json), [proposed input output](recovery.md#evidence-vector-wf-persist-018-3).

#### WF-PERSIST-019 — Sensitive durable payloads are encrypted in place

<span id="explanation-wf-persist-019"></span>
**Plain-language explanation.** Sensitive durable payloads are encrypted in place or replaced by protected references, and the keys or credentials needed to decrypt them are stored separately from the database ciphertext. This explains [WF-PERSIST-019](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-019).

<span id="example-wf-persist-019"></span>
**Worked example.** Persist a tool result containing a customer token, inspect the SQLite file and backup, and find ciphertext plus a key reference but neither the token nor the encryption key.

<span id="evidence-vector-wf-persist-019-2"></span>
**Proposed evidence vector.**

```text
conformance persist/sensitive-state-encryption with marker secret-value-42 -> marker absent from database, WAL, backup, and logs
```

**Concrete evidence.** [artifact](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [proposed input output](recovery.md#evidence-vector-wf-persist-019-2).

#### WF-PERSIST-020 — Backend locations stay inside storage adapters durable

<span id="explanation-wf-persist-020"></span>
**Plain-language explanation.** Backend locations stay inside storage adapters; durable state and events refer to artifacts by public identity and digest rather than filesystem or object-store paths. This explains [WF-PERSIST-020](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-020).

<span id="example-wf-persist-020"></span>
**Worked example.** Store an artifact at a nested local path, inspect its event and state reference, and see only artifact ID, version, digest, media type, and size.

<span id="evidence-vector-wf-persist-020-3"></span>
**Proposed evidence vector.**

```text
conformance persist/no-locator-in-public-records -> scan durable state and event JSON for adapter locator fields returns none
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [artifact](../reference/schemas/artifact-reference.schema.json), [proposed input output](recovery.md#evidence-vector-wf-persist-020-3).

#### WF-PERSIST-021 — Each logical metadata commit in the integrated

<span id="explanation-wf-persist-021"></span>
**Plain-language explanation.** Each logical metadata commit in the integrated local store is one SQLite transaction that includes all of its related journal, projection, frontier, attempt, and ready-work changes. This explains [WF-PERSIST-021](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-021).

<span id="example-wf-persist-021"></span>
**Worked example.** Inject a failure after an event insert but before ready-work insertion, roll back, and verify neither record nor any projection change becomes visible.

<span id="evidence-vector-wf-persist-021-2"></span>
**Proposed evidence vector.**

```text
conformance persist/single-sqlite-transaction --fault after_event_insert -> zero logical-commit rows visible
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-021-2).

#### WF-PERSIST-022 — A run's journal head advances together with

<span id="explanation-wf-persist-022"></span>
**Plain-language explanation.** A run's journal head advances together with its event insertion, so failed transactions leave no visible sequence gap. This keeps the WF-PERSIST-022 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-022](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-022).

<span id="example-wf-persist-022"></span>
**Worked example.** Allocate the next sequence after 40, force rollback, then commit another event and verify it receives 41 rather than 42.

<span id="evidence-vector-wf-persist-022-2"></span>
**Proposed evidence vector.**

```text
conformance persist/sequence-rollback --head 40 --rollback-next -> next committed event sequence=41
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-022-2).

#### WF-PERSIST-023 — Before committing work the store compares the

<span id="explanation-wf-persist-023"></span>
**Plain-language explanation.** Before committing work, the store compares the current run status, owner epoch, definition pins, budget position, and record version to the values under which the work was computed. This explains [WF-PERSIST-023](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-023).

<span id="example-wf-persist-023"></span>
**Worked example.** Compute a node result at configuration digest A, migrate the run to digest B before commit, and observe an incompatible-definition result rather than a stale write.

<span id="evidence-vector-wf-persist-023-2"></span>
**Proposed evidence vector.**

```text
conformance persist/commit-preconditions --mutate configuration_digest before commit -> incompatible pin conflict and no event
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-023-2).

#### WF-PERSIST-024 — Canonical serialization and digest work happens before

<span id="explanation-wf-persist-024"></span>
**Plain-language explanation.** Canonical serialization and digest work happens before the short database transaction, which contains no network request or user handler execution. This explains [WF-PERSIST-024](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-024).

<span id="example-wf-persist-024"></span>
**Worked example.** Delay canonicalization for five seconds and verify no SQLite write lock is held during that delay; after bytes are ready, the commit completes in the bounded transaction.

<span id="evidence-vector-wf-persist-024-2"></span>
**Proposed evidence vector.**

```text
conformance persist/no-external-work-in-transaction with blocking serializer and network trap -> zero open write transaction during block
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-024-2).

#### WF-PERSIST-025 — When one logical commit emits several events

<span id="explanation-wf-persist-025"></span>
**Plain-language explanation.** When one logical commit emits several events, their specified order occupies consecutive sequence numbers within that same transaction. This keeps the WF-PERSIST-025 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-025](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-025).

<span id="example-wf-persist-025"></span>
**Worked example.** Commit a terminal tool-node result that emits `effect.completed`, `node.completed`, and `checkpoint.committed`; verify the closed event names appear in their prescribed order at consecutive sequences or none appear.

<span id="evidence-vector-wf-persist-025-2"></span>
**Proposed evidence vector.**

```text
conformance persist/multi-event-order --head 72 -> effect.completed, node.completed, checkpoint.committed at consecutive sequences 73,74,75 in one transaction
```

**Concrete evidence.** [artifact](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md), [proposed input output](recovery.md#evidence-vector-wf-persist-025-2).

#### WF-PERSIST-026 — Repeating StartRun with the same principal idempotency

<span id="explanation-wf-persist-026"></span>
**Plain-language explanation.** Repeating StartRun with the same principal, idempotency key, and canonical arguments returns the original run; changing those arguments under the same identity produces a conflict. This explains [WF-PERSIST-026](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-026).

<span id="example-wf-persist-026"></span>
**Worked example.** Submit issue 42 twice with key `triage-42` and receive one run ID, then submit issue 43 with that key and receive an argument-mismatch conflict.

<span id="evidence-vector-wf-persist-026-2"></span>
**Proposed evidence vector.**

```text
conformance persist/start-run-idempotency --principal alice --key triage-42 --input issue-42 repeated then issue-43 -> same ID then conflict
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-026-2).

#### WF-PERSIST-027 — A failed run-acceptance transaction publishes no accepted

<span id="explanation-wf-persist-027"></span>
**Plain-language explanation.** A failed run-acceptance transaction publishes no accepted identity, while retrying after a lost successful response discovers the one committed acceptance. This explains [WF-PERSIST-027](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-027).

<span id="example-wf-persist-027"></span>
**Worked example.** Compare a constraint failure before commit with a network loss after commit: the first returns no run ID, while retrying the second returns the already committed ID.

<span id="evidence-vector-wf-persist-027-2"></span>
**Proposed evidence vector.**

```text
conformance persist/acceptance-boundary --faults before_commit,after_commit_before_response -> no ID then recover original ID
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-027-2).

#### WF-PERSIST-028 — A successor becomes claimable only after its

<span id="explanation-wf-persist-028"></span>
**Plain-language explanation.** A successor becomes claimable only after its predecessor outcome, chosen edge, counters, checkpoint, and ready-work entry commit together. This keeps the WF-PERSIST-028 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-028](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-028).

<span id="example-wf-persist-028"></span>
**Worked example.** Pause a branch commit after deciding `create` but before committing; another worker sees no CreateIssue work until the full transaction becomes visible.

<span id="evidence-vector-wf-persist-028-3"></span>
**Proposed evidence vector.**

```text
conformance persist/successor-readiness-atomicity --pause before commit -> successor unclaimable
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](recovery.md#evidence-vector-wf-persist-028-3).

#### WF-PERSIST-029 — A metadata transaction conflict can reuse an

<span id="explanation-wf-persist-029"></span>
**Plain-language explanation.** A metadata transaction conflict can reuse an already computed logical result only while its attempt remains current; resolving the conflict never reruns the handler as an implicit database retry. This explains [WF-PERSIST-029](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-029).

<span id="example-wf-persist-029"></span>
**Worked example.** Count handler invocations while forcing a busy conflict, then let the same current attempt retry its prepared commit and verify the handler count stays one.

<span id="evidence-vector-wf-persist-029-2"></span>
**Proposed evidence vector.**

```text
conformance persist/no-handler-database-retry --inject commit conflict -> handler_invocations=1 and prepared commit retried only if attempt current
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-029-2).

#### WF-PERSIST-030 — A completed attempt is immutable and any

<span id="explanation-wf-persist-030"></span>
**Plain-language explanation.** A completed attempt is immutable, and any later handler execution for that node invocation receives the next contiguous attempt number. This explains [WF-PERSIST-030](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-030).

<span id="example-wf-persist-030"></span>
**Worked example.** Complete attempt 1, request a legitimate retry, and verify attempt 2 is inserted without editing attempt 1 or skipping to attempt 3.

<span id="evidence-vector-wf-persist-030-2"></span>
**Proposed evidence vector.**

```text
conformance persist/attempt-immutability --complete attempt 1 then retry -> immutable row 1 plus new row 2
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-030-2).

#### WF-PERSIST-031 — L2 checkpoints every terminal external-effect result and

<span id="explanation-wf-persist-031"></span>
**Plain-language explanation.** L2 checkpoints every terminal external-effect result and every successor-making node transition; non-replay-safe mutations also checkpoint intent and approval waits before invocation, while retry-safe reads may omit only an extra pre-invocation checkpoint. This explains [WF-PERSIST-031](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-031).

<span id="example-wf-persist-031"></span>
**Worked example.** Execute a retry-safe read in one parallel branch and an approved write in another; verify the read still gets a post-effect terminal checkpoint, while the write additionally checkpoints durable intent, approval wait, terminal outcome, and successor frontier.

<span id="evidence-vector-wf-persist-031-3"></span>
**Proposed evidence vector.**

```text
checkpoint boundary matrix retry-safe-read-terminal|mutation-intent|approval-wait|mutation-terminal|successor-ready -> post-read checkpoint plus every named mutation and frontier checkpoint present
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-031-3).

#### WF-PERSIST-032 — A checkpoint is one validated continuation snapshot

<span id="explanation-wf-persist-032"></span>
**Plain-language explanation.** A checkpoint is one validated continuation snapshot: exact graph-state entries and digests, complete live frontier and retained branch results, unique schedule identities, exact ready-work correspondence, valid call paths, and the whole snapshot digest agree with pinned contracts. This explains [WF-PERSIST-032](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-032).

<span id="example-wf-persist-032"></span>
**Worked example.** Apply one mutation for each invariant—missing graph state, bad state or snapshot digest, dropped settled branch result, retained completed Finish, duplicate schedule key, mismatched ready work, and broken child call path—and reject every checkpoint.

<span id="evidence-vector-wf-persist-032-3"></span>
**Proposed evidence vector.**

```text
checkpoint mutation matrix missing-graph-state|schema-invalid-state|bad-state-digest|bad-snapshot-digest|dropped-branch-result|retained-completed-finish|duplicate-attempt-or-key|ready-work-mismatch|broken-call-path -> every checkpoint invalid
```

**Concrete evidence.** [artifact](../reference/schemas/checkpoint.schema.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](recovery.md#evidence-vector-wf-persist-032-3).

#### WF-PERSIST-033 — Each checkpoint names the last included event

<span id="explanation-wf-persist-033"></span>
**Plain-language explanation.** Each checkpoint names the last included event sequence and authenticates the exact journal prefix ending there. This keeps the WF-PERSIST-033 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-033](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-033).

<span id="example-wf-persist-033"></span>
**Worked example.** Swap event 12 in a journal while keeping a checkpoint's `after_sequence` at 20; prefix verification produces a different event-head digest and rejects the checkpoint.

<span id="evidence-vector-wf-persist-033-3"></span>
**Proposed evidence vector.**

```text
conformance persist/checkpoint-prefix-digest --tamper event before after_sequence -> digest mismatch
```

**Concrete evidence.** [artifact](../reference/schemas/checkpoint.schema.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](recovery.md#evidence-vector-wf-persist-033-3).

#### WF-PERSIST-034 — A checkpoint its checkpoint committed event and

<span id="explanation-wf-persist-034"></span>
**Plain-language explanation.** A checkpoint, its `checkpoint.committed` event, and any newly ready work become visible in the same metadata transaction. This keeps the WF-PERSIST-034 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-034](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-034).

<span id="example-wf-persist-034"></span>
**Worked example.** Inject a database failure after inserting checkpoint metadata and `checkpoint.committed` but before inserting its successor row; rollback removes all three.

<span id="evidence-vector-wf-persist-034-2"></span>
**Proposed evidence vector.**

```text
conformance persist/checkpoint-event-ready-atomicity --fault before ready insertion -> none of three records visible
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-034-2).

#### WF-PERSIST-035 — An older checkpoint can be compacted only

<span id="explanation-wf-persist-035"></span>
**Plain-language explanation.** An older checkpoint can be compacted only after a newer one verifies and no active recovery, export, or retention hold references it; every event still needed by the active run remains available. This explains [WF-PERSIST-035](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-035).

<span id="example-wf-persist-035"></span>
**Worked example.** Create checkpoints at sequences 20 and 40, retain an export hold on the first, and verify compaction keeps it until release; afterward only the old checkpoint may be removed, while the active run's required replay events remain.

<span id="evidence-vector-wf-persist-035-2"></span>
**Proposed evidence vector.**

```text
wayfoundry compact --run <id> with verified checkpoint@40 and active recovery|export|retention hold on checkpoint@20 -> older retained; after all holds release -> older eligible, active-run required events retained
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-035-2).

#### WF-PERSIST-036 — Checkpoints contain portable declared data not live

<span id="explanation-wf-persist-036"></span>
**Plain-language explanation.** Checkpoints contain portable declared data, not live process machinery such as goroutines, call stacks, connections, clients, closures, or uncommitted objects. This explains [WF-PERSIST-036](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-036).

<span id="example-wf-persist-036"></span>
**Worked example.** Return state containing a database client from a handler and verify checkpoint preparation fails contract validation before any serializer can encode internal connection fields.

<span id="evidence-vector-wf-persist-036-2"></span>
**Proposed evidence vector.**

```text
conformance persist/checkpoint-portable-data --state includes connection handle -> contract/serialization rejection before commit
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-036-2).

#### WF-PERSIST-037 — Artifact publication begins in a new staging

<span id="explanation-wf-persist-037"></span>
**Plain-language explanation.** Artifact publication begins in a new staging object; the runtime flushes and closes it, then computes its digest and size before it can become public. This explains [WF-PERSIST-037](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-037).

<span id="example-wf-persist-037"></span>
**Worked example.** Write an artifact, crash before closing the staging file, and verify no artifact reference exists; retry creates a new staging object and publishes only the fully hashed bytes.

<span id="evidence-vector-wf-persist-037-2"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-stage-flush-close-hash --crash before close -> no public artifact or metadata
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-037-2).

#### WF-PERSIST-038 — A finalized artifact's name is based on

<span id="explanation-wf-persist-038"></span>
**Plain-language explanation.** A finalized artifact's name is based on its content digest and publication refuses to replace existing final bytes, using atomic rename or an equivalent conditional object operation. This explains [WF-PERSIST-038](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-038).

<span id="example-wf-persist-038"></span>
**Worked example.** Publish two different byte strings while forcing the second operation toward the first digest location; the no-clobber condition preserves the original and rejects the collision.

<span id="evidence-vector-wf-persist-038-2"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-no-clobber --force conflicting final target -> conditional publish fails and original digest bytes unchanged
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-038-2).

#### WF-PERSIST-039 — After final bytes are verified one short

<span id="explanation-wf-persist-039"></span>
**Plain-language explanation.** After final bytes are verified, one short metadata transaction records the artifact and its single commit event before returning a reference; a later node commit links it, so rollback can leave only unreachable bytes, never a dangling durable reference. This explains [WF-PERSIST-039](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-039).

<span id="example-wf-persist-039"></span>
**Worked example.** Crash after final rename but before metadata commit and find orphan bytes only; crash after artifact metadata commit and recover one durable artifact event and reference that the node may later link.

<span id="evidence-vector-wf-persist-039-3"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-commit-order --fault after_publish and after_metadata_commit -> orphan-only then one committed artifact record/event
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](recovery.md#evidence-vector-wf-persist-039-3).

#### WF-PERSIST-040 — If a handler fails after committing an

<span id="explanation-wf-persist-040"></span>
**Plain-language explanation.** If a handler fails after committing an artifact but before linking it, the artifact remains durable and unlinked until reachability-based garbage collection observes grace periods and legal or operational holds; history and identities stay unchanged. This explains [WF-PERSIST-040](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-040).

<span id="example-wf-persist-040"></span>
**Worked example.** Commit an artifact, fail its node, place a hold on the run, and verify garbage collection retains the artifact until both the hold and grace period end, then tombstones it without reusing its ID.

<span id="evidence-vector-wf-persist-040-2"></span>
**Proposed evidence vector.**

```text
wayfoundry artifacts gc --now <recorded-time> with unlinked artifact, grace period, and run hold -> retain then tombstone after eligibility
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-040-2).

#### WF-PERSIST-041 — Artifact reads verify recorded size and digest

<span id="explanation-wf-persist-041"></span>
**Plain-language explanation.** Artifact reads verify recorded size and digest; mismatches quarantine the object and raise a dependency alert instead of returning corrupt bytes. This explains [WF-PERSIST-041](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-041).

<span id="example-wf-persist-041"></span>
**Worked example.** Truncate a committed evidence artifact by one byte, request it, and observe a size/digest alert plus quarantine while the caller receives no content.

<span id="evidence-vector-wf-persist-041-2"></span>
**Proposed evidence vector.**

```text
wayfoundry artifact get <id>@<version> after byte truncation -> dependency corruption error and quarantine record
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [proposed input output](recovery.md#evidence-vector-wf-persist-041-2).

#### WF-PERSIST-042 — Artifact versions are immutable changing bytes creates

<span id="explanation-wf-persist-042"></span>
**Plain-language explanation.** Artifact versions are immutable: changing bytes creates a new digest and version, and every old identity-version tuple continues to mean its original bytes or an explicit tombstone. This explains [WF-PERSIST-042](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-042).

<span id="example-wf-persist-042"></span>
**Worked example.** Revise a Markdown report, publish version 2, and verify version 1 still returns its old digest or a tombstone while version 2 returns the new digest.

<span id="evidence-vector-wf-persist-042-2"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-version-immutability --publish bytes A then B -> distinct digest/version tuples; old tuple unchanged
```

**Concrete evidence.** [artifact](../reference/schemas/artifact-reference.schema.json), [proposed input output](recovery.md#evidence-vector-wf-persist-042-2).

#### WF-PERSIST-043 — Graceful shutdown first stops new run acceptance

<span id="explanation-wf-persist-043"></span>
**Plain-language explanation.** Graceful shutdown first stops new run acceptance and work claims, lets bounded commits finish, then checkpoints or suspends remaining work before releasing ownership. This explains [WF-PERSIST-043](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-043).

<span id="example-wf-persist-043"></span>
**Worked example.** Send a shutdown signal while one commit is in progress and another node is merely ready; verify the commit finishes, the ready node is not claimed, the run is suspended, and ownership is released last.

<span id="evidence-vector-wf-persist-043-2"></span>
**Proposed evidence vector.**

```text
conformance persist/graceful-shutdown-order --signal during commit -> stop accepts/claims, finish commit, suspend, release owner
```

**Concrete evidence.** [artifact](recovery.md), [proposed input output](recovery.md#evidence-vector-wf-persist-043-2).

#### WF-PERSIST-044 — Shutdown has a finite deadline after it

<span id="explanation-wf-persist-044"></span>
**Plain-language explanation.** Shutdown has a finite deadline; after it expires the runtime cancels local work, while any external effect still in flight is recovered using the same ambiguous-crash rules as process death. This explains [WF-PERSIST-044](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-044).

<span id="example-wf-persist-044"></span>
**Worked example.** Block an HTTP write past the shutdown deadline, cancel the local request, restart, and see the stable operation enter reconciliation or `outcome_unknown` rather than ordinary failure.

<span id="evidence-vector-wf-persist-044-2"></span>
**Proposed evidence vector.**

```text
conformance persist/shutdown-deadline-inflight-effect --effect response blocked -> local cancellation then crash-recovery classification
```

**Concrete evidence.** [artifact](recovery.md), [proposed input output](recovery.md#evidence-vector-wf-persist-044-2).

#### WF-PERSIST-045 — Run cancellation is an idempotent durable action

<span id="explanation-wf-persist-045"></span>
**Plain-language explanation.** Run cancellation is an idempotent durable action that records its events and atomically cancels unstarted work and still-pending approvals. This keeps the WF-PERSIST-045 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-045](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-045).

<span id="example-wf-persist-045"></span>
**Worked example.** Cancel a run twice while it has two ready nodes and one pending approval; the first transaction cancels all three and journals cancellation, and the second returns the existing result without extra events.

<span id="evidence-vector-wf-persist-045-2"></span>
**Proposed evidence vector.**

```text
conformance persist/cancel-idempotent-atomic --cancel twice -> one cancellation transition, no ready work or pending approval
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-045-2).

#### WF-PERSIST-046 — A known external-effect result arriving after cancellation

<span id="explanation-wf-persist-046"></span>
**Plain-language explanation.** A known external-effect result arriving after cancellation remains durable history; final status is derived from the actual completed, incomplete, and uncertain consequences rather than treating cancellation as rollback. This explains [WF-PERSIST-046](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-046).

<span id="example-wf-persist-046"></span>
**Worked example.** Cancel while issue creation is in flight and later workflow promises remain unfulfilled, then receive authoritative created-issue evidence; record the late success and project partially_completed instead of plain cancelled.

<span id="evidence-vector-wf-persist-046-2"></span>
**Proposed evidence vector.**

```text
conformance persist/late-effect-after-cancel --remote confirms creation -> late outcome event and partially_completed projection
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-046-2).

#### WF-PERSIST-047 — A PostgreSQL L2 adapter preserves the same

<span id="explanation-wf-persist-047"></span>
**Plain-language explanation.** A PostgreSQL L2 adapter preserves the same journal, projection, identity, transaction, and compare-and-swap rules as local L2, with stale-write protection enforced by database predicates. This explains [WF-PERSIST-047](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-047).

<span id="example-wf-persist-047"></span>
**Worked example.** Run the stale-attempt conformance case against SQLite and PostgreSQL and verify both reject the outdated commit without adding an event or changing ready work.

<span id="evidence-vector-wf-persist-047-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance storage --adapter postgres --case stale-attempt-cas -> zero-row conditional update and unchanged journal head
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-047-2).

#### WF-PERSIST-048 — PostgreSQL claims ready work through one deterministic

<span id="explanation-wf-persist-048"></span>
**Plain-language explanation.** PostgreSQL claims ready work through one deterministic atomic selection-and-update that records attempt and owner epoch; if the result is lost, recovery checks the stable work identity before executing anything. This explains [WF-PERSIST-048](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-048).

<span id="example-wf-persist-048"></span>
**Worked example.** Drop the connection after a claim commits but before its response, reconnect, and verify the worker discovers the existing claim by ready-work ID rather than running a second claim.

<span id="evidence-vector-wf-persist-048-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance storage --adapter postgres --case lost-claim-response -> reconcile stable ready_work_id and single current attempt
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-048-2).

#### WF-PERSIST-049 — An object-storage adapter uploads to a nonpublic

<span id="explanation-wf-persist-049"></span>
**Plain-language explanation.** An object-storage adapter uploads to a nonpublic staging key, verifies byte count and digest, conditionally creates the final content-addressed key, and exposes metadata only afterward; it never depends on bucket listing for correctness. This explains [WF-PERSIST-049](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-049).

<span id="example-wf-persist-049"></span>
**Worked example.** Hide the new object from list results after conditional publication, then commit metadata and retrieve it by exact key; the flow succeeds without consulting a listing.

<span id="evidence-vector-wf-persist-049-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance storage --adapter object --case listing-delay -> exact-key publish/read succeeds and metadata follows verified conditional finalization
```

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-049-2).

#### WF-PERSIST-050 — Production storage adapters pass the same L2

<span id="explanation-wf-persist-050"></span>
**Plain-language explanation.** Production storage adapters pass the same L2 crash matrix plus their own lost-connection, retry, conditional-write, stale-owner, and unavailable-dependency cases; passing that evidence still does not create an L3 claim. This explains [WF-PERSIST-050](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-050).

<span id="example-wf-persist-050"></span>
**Worked example.** Run the PostgreSQL/object-store matrix with a connection loss after commit and an unavailable bucket, publish the results as L2 adapter evidence, and leave distributed lease and fencing capabilities unadvertised.

<span id="evidence-vector-wf-persist-050-3"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance storage --profile L2 --adapters postgres,object --matrix crash,lost-connection,retry,conditional,stale-owner,unavailable -> complete L2 evidence only
```

**Concrete evidence.** [artifact](../reference/conformance/CONFORMANCE_MATRIX.md), [artifact](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [proposed input output](recovery.md#evidence-vector-wf-persist-050-3).

#### WF-PERSIST-051 — Physical artifact locators are private on every

<span id="explanation-wf-persist-051"></span>
**Plain-language explanation.** Physical artifact locators are private on every backend; public interfaces use the artifact identity-version tuple and authorize the caller before the adapter resolves that tuple to a location. This explains [WF-PERSIST-051](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-051).

<span id="example-wf-persist-051"></span>
**Worked example.** Request an object artifact as an unauthorized principal and verify denial occurs before any bucket key lookup; an authorized request resolves internally from artifact ID and version.

<span id="evidence-vector-wf-persist-051-3"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-auth-before-locator --unauthorized principal -> denial and adapter_lookup_count=0
```

**Concrete evidence.** [artifact](../reference/schemas/artifact-reference.schema.json), [artifact](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [proposed input output](recovery.md#evidence-vector-wf-persist-051-3).

#### WF-PERSIST-052 — L2 derives separate metadata and artifact identities

<span id="explanation-wf-persist-052"></span>
**Plain-language explanation.** L2 derives separate metadata and artifact identities from exact canonical nonsecret locator objects, records both identities with application ID, and rejects a later mismatch before recovery; L1 has no persistent identity record. This explains [WF-PERSIST-052](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-052).

<span id="example-wf-persist-052"></span>
**Worked example.** Initialize a local L2 pair, recompute its Request for Comments (RFC) 8785 canonical metadata and artifact identity digests, then change the canonical artifact root while retaining the metadata database; startup stops before recovery, while L1 creates no identity record.

<span id="evidence-vector-wf-persist-052-3"></span>
**Proposed evidence vector.**

```text
wayfoundry store verify --durability L2 after artifact-root change -> store identity mismatch; --durability L1 -> no storage marker
```

**Concrete evidence.** [artifact](../build/configuration.md), [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-052-3).

#### WF-PERSIST-053 — The integrated local pair resolves database and

<span id="explanation-wf-persist-053"></span>
**Plain-language explanation.** The integrated local pair resolves database and artifact paths beneath the repository root, creates only missing private directories, verifies exact canonical marker bytes, and never follows a symlink after validation. This explains [WF-PERSIST-053](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-053).

<span id="example-wf-persist-053"></span>
**Worked example.** Place a symlink below the repository root whose target escapes the repository and configure the artifact path through it; startup rejects the resolved path before creating SQLite, directories, or marker files.

<span id="evidence-vector-wf-persist-053-2"></span>
**Proposed evidence vector.**

```text
local-store matrix escaped database symlink|escaped artifact symlink|malformed marker|different canonical marker -> startup error before data access; valid missing private directories and marker created with create-new semantics
```

**Concrete evidence.** [artifact](../build/configuration.md), [proposed input output](recovery.md#evidence-vector-wf-persist-053-2).

#### WF-PERSIST-054 — Remote storage connections use Transport Layer Security

<span id="explanation-wf-persist-054"></span>
**Plain-language explanation.** Remote storage connections use Transport Layer Security 1.2 or newer with certificate-chain and hostname checks, explicit Server Name Indication rules, and optional certificate-authority references appended to the system pool; credentials stay in memory and out of connection strings and logs. This explains [WF-PERSIST-054](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-054).

<span id="example-wf-persist-054"></span>
**Worked example.** Connect to PostgreSQL with a certificate for the wrong hostname and a password containing a unique marker; connection fails hostname validation and the marker appears in neither the data source name (DSN) nor logs.

<span id="evidence-vector-wf-persist-054-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store verify --adapter postgres --tls-min 1.2 --host db.internal with wrong-host certificate and secret marker -> TLS rejection, marker absent from diagnostics
```

**Concrete evidence.** [artifact](../build/configuration.md), [proposed input output](recovery.md#evidence-vector-wf-persist-054-2).

#### WF-PERSIST-055 — The S3-compatible object adapter signs exact requests

<span id="explanation-wf-persist-055"></span>
**Plain-language explanation.** The S3-compatible object adapter signs exact requests with Signature Version 4, applies safe bucket-addressing rules, uses an existing nonpublic bucket and bounded marker probes, and protects stored bytes with provider encryption or an in-memory 32-byte customer key whose value and checksum are not persisted. This explains [WF-PERSIST-055](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-055).

<span id="example-wf-persist-055"></span>
**Worked example.** Configure a dotted bucket for virtual-host addressing and a 31-byte customer key; validation rejects both before probing, while a valid existing bucket passes a bounded exact-marker and conditional-write test without changing policy.

<span id="evidence-vector-wf-persist-055-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store verify --adapter s3 --bucket dotted.name --addressing virtual -> validation error; --sse-c-key-ref key31 -> exact-length error
```

**Concrete evidence.** [artifact](../build/configuration.md), [proposed input output](recovery.md#evidence-vector-wf-persist-055-2).

#### WF-PERSIST-056 — PostgreSQL uses explicit host port database username

<span id="explanation-wf-persist-056"></span>
**Plain-language explanation.** PostgreSQL uses explicit host, port, database, username, bounded password, verify-full TLS, a fixed ten-second connection deadline, application name `wayfoundry`, and schema `wayfoundry`; database and role creation remain operator work. This explains [WF-PERSIST-056](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-056).

<span id="example-wf-persist-056"></span>
**Worked example.** Point to a missing database with `password_ref: secret://test/db-password`; startup uses the fixed ten-second deadline, never creates the database or role, fixes application name and schema, and omits the resolved password from every diagnostic.

<span id="evidence-vector-wf-persist-056-2"></span>
**Proposed evidence vector.**

```text
PostgreSQL open vector host=db.internal port=5432 database=absent username=wayfoundry password_ref=secret://test/db-password -> verify-full TLS, fixed 10s deadline, application_name=wayfoundry, schema=wayfoundry, no database/role creation, secret absent from diagnostics
```

**Concrete evidence.** [artifact](../build/configuration.md), [proposed input output](recovery.md#evidence-vector-wf-persist-056-2).

#### WF-PERSIST-057 — After canonical secret resolution L2 opens metadata

<span id="explanation-wf-persist-057"></span>
**Plain-language explanation.** After canonical secret resolution, L2 opens metadata, probes artifacts, assembles the generated registry, verifies metadata schema/integrity, acquires ownership, and recovers in that order; failure unwinds resources, while L1 performs only its memory and registry sequence. This explains [WF-PERSIST-057](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-057).

<span id="example-wf-persist-057"></span>
**Worked example.** Inject one failure at every L2 opening stage and verify artifact then metadata cleanup plus ownership release where acquired; no recovery or run acceptance precedes full success, and L1 makes no secret, locator, ownership, or recovery call.

<span id="evidence-vector-wf-persist-057-3"></span>
**Proposed evidence vector.**

```text
opening-order fault matrix metadata-connect|artifact-probe|registry-assembly|schema-integrity|owner-acquire|recovery -> exact order, artifact-then-metadata cleanup, owner release when acquired, accepted_runs=0; L1 -> memory pair, registry, in-memory checks only
```

**Concrete evidence.** [artifact](../build/configuration.md), [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](recovery.md#evidence-vector-wf-persist-057-3).

#### WF-PROFILE-001 — L1 keeps the full workflow safety model

<span id="explanation-wf-profile-001"></span>
**Plain-language explanation.** L1 keeps the full workflow safety model while the process is alive, but its metadata and artifact bytes disappear with that process. This explains [WF-PROFILE-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-001).

<span id="example-wf-profile-001"></span>
**Worked example.** Start an L1 run in the test environment, commit an event and artifact, stop the process, then show that neither the run nor artifact can be resumed or read by a new process.

<span id="evidence-vector-wf-profile-001-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance profile --level L1 --case process-loss -> exit 0 with resume=unsupported and prior_artifact_read=not_found
```

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), [proposed input output](recovery.md#evidence-vector-wf-profile-001-2).

#### WF-PROFILE-002 — L2 records every recovery-critical fact so one

<span id="explanation-wf-profile-002"></span>
**Plain-language explanation.** L2 records every recovery-critical fact so one replacement runtime can continue known work after a process restart. This keeps the WF-PROFILE-002 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PROFILE-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-002).

<span id="example-wf-profile-002"></span>
**Worked example.** Terminate the issue-triage process at its approval checkpoint, reopen the same L2 stores, and resume from the recorded run, approval, operation, state, and ready-work identities.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/approval-record.json).

#### WF-PROFILE-003 — The integrated restart-recoverable setup is a paired

<span id="explanation-wf-profile-003"></span>
**Plain-language explanation.** The integrated restart-recoverable setup is a paired SQLite write-ahead-log metadata store and filesystem artifact store; another adapter earns L2 only through equivalent evidence. This explains [WF-PROFILE-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-003).

<span id="example-wf-profile-003"></span>
**Worked example.** Open the development configuration, verify SQLite write-ahead logging and the filesystem artifact root, then run the L2 fault suite against that exact pair.

<span id="evidence-vector-wf-profile-003-3"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance fault --profile L2 --metadata sqlite --artifacts filesystem -> passing matrix tied to the tested adapter versions and topology
```

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../examples/issue-triage/source/config/environments/development.yaml), [proposed input output](recovery.md#evidence-vector-wf-profile-003-3).

#### WF-PROFILE-004 — Version 0 1 deliberately stops at one

<span id="explanation-wf-profile-004"></span>
**Plain-language explanation.** Version 0.1 deliberately stops at one active recoverable runtime and does not present distributed coordination or global effect certainty as solved. This explains [WF-PROFILE-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-004).

<span id="example-wf-profile-004"></span>
**Worked example.** Attempt to declare an L3 capability with multi-active schedulers and show release checking rejects the claim because no lease, fencing, queue, or distributed fault evidence exists.

<span id="evidence-vector-wf-profile-004-2"></span>
**Proposed evidence vector.**

```text
wayfoundry check --release --claim L3 -> exit nonzero with capability_not_supported
```

**Concrete evidence.** [artifact](../reference/conformance/SCENARIO_CATALOG.json), [proposed input output](recovery.md#evidence-vector-wf-profile-004-2).

#### WF-PROFILE-005 — Operators and readers can tell which durability

<span id="explanation-wf-profile-005"></span>
**Plain-language explanation.** Operators and readers can tell which durability promise applies because build information and each run identify L1 or L2, and unknown profiles stop startup. This explains [WF-PROFILE-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-005).

<span id="example-wf-profile-005"></span>
**Worked example.** Start with durability L2 and inspect build/run records for L2, then change the value to L3 and observe startup fail before accepting work.

<span id="evidence-vector-wf-profile-005-2"></span>
**Proposed evidence vector.**

```text
runtime build information plus an accepted run record under L1 or L2 -> both repeat the selected durability profile
```

<span id="evidence-vector-wf-profile-005-3"></span>
**Proposed evidence vector.**

```text
wayfoundry start --durability L3 -> exit nonzero with unsupported_profile before scheduler startup
```

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), [proposed input output](recovery.md#evidence-vector-wf-profile-005-2), [proposed input output](recovery.md#evidence-vector-wf-profile-005-3).

#### WF-PROFILE-006 — PostgreSQL plus object storage is the production-shaped

<span id="explanation-wf-profile-006"></span>
**Plain-language explanation.** PostgreSQL plus object storage is the production-shaped L2 pair, but changing storage technology neither changes recovery meaning nor creates distributed execution. This explains [WF-PROFILE-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-006).

<span id="example-wf-profile-006"></span>
**Worked example.** Run the same recovery vector once on SQLite/filesystem and once on PostgreSQL/object storage and compare terminal projection, operation identities, and event order.

<span id="evidence-vector-wf-profile-006-3"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance compare --baseline sqlite-filesystem --candidate postgres-object -> equivalent L2 semantic report
```

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json), [proposed input output](recovery.md#evidence-vector-wf-profile-006-3).

#### WF-RECOVERY-001 — Startup recovery accounts for every discovered nonterminal

<span id="explanation-wf-recovery-001"></span>
**Plain-language explanation.** Startup recovery accounts for every discovered nonterminal run before the normal scheduler can claim any of their work. This keeps the WF-RECOVERY-001 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-RECOVERY-001](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-001).

<span id="example-wf-recovery-001"></span>
**Worked example.** Open a store with one recoverable run, one incompatible run, and one corrupt run, then show each is resumed, suspended, or failed before the first ordinary claim.

<span id="evidence-vector-wf-recovery-001-2"></span>
**Proposed evidence vector.**

```text
startup recovery with three nonterminal runs -> decisions for all three precede scheduler.enabled
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-001-2).

#### WF-RECOVERY-002 — Recovered ready work is accepted only after

<span id="explanation-wf-recovery-002"></span>
**Plain-language explanation.** Recovered ready work is accepted only after it agrees with the verified checkpoint, replayed events, and pinned definition. This keeps the WF-RECOVERY-002 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-RECOVERY-002](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-002).

<span id="example-wf-recovery-002"></span>
**Worked example.** Add a forged ready row for a node absent from the checkpoint frontier and verify recovery quarantines the mismatch instead of executing it.

<span id="evidence-vector-wf-recovery-002-3"></span>
**Proposed evidence vector.**

```text
inject unmatched ready_work row -> recovery conflict and adapter_calls=0
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-002-3).

#### WF-RECOVERY-003 — A damaged newest checkpoint can be skipped

<span id="explanation-wf-recovery-003"></span>
**Plain-language explanation.** A damaged newest checkpoint can be skipped only when an older checkpoint verifies and the complete intervening event history can replay cleanly; the damaged record remains reported. This explains [WF-RECOVERY-003](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-003).

<span id="example-wf-recovery-003"></span>
**Worked example.** Corrupt the newest snapshot digest, retain an older checkpoint and all later events, and recover the same projection while marking the corrupt snapshot quarantined.

<span id="evidence-vector-wf-recovery-003-3"></span>
**Proposed evidence vector.**

```text
corrupt latest snapshot_digest with intact prior checkpoint+journal -> verified fallback plus quarantine alert
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-003-3).

#### WF-RECOVERY-004 — When no trustworthy checkpoint and history can

<span id="explanation-wf-recovery-004"></span>
**Plain-language explanation.** When no trustworthy checkpoint and history can reconstruct a run, ordinary corruption becomes dependency failure, while any unresolved external action preserves an unknown outcome. This explains [WF-RECOVERY-004](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-004).

<span id="example-wf-recovery-004"></span>
**Worked example.** Delete required event history for two runs, one with no in-doubt operation and one with effect.started only, then compare their terminal statuses.

<span id="evidence-vector-wf-recovery-004-3"></span>
**Proposed evidence vector.**

```text
unrecoverable history matrix no_effect|in_doubt_effect -> failed(dependency)|outcome_unknown
```

**Concrete evidence.** [artifact](../reference/schemas/failure.schema.json), [artifact](../reference/schemas/run-projection.schema.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-004-3).

#### WF-RECOVERY-005 — Recovery reuses durable completed results and schedules

<span id="explanation-wf-recovery-005"></span>
**Plain-language explanation.** Recovery reuses durable completed results and schedules only work that lacks proof of completion. This keeps the WF-RECOVERY-005 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-RECOVERY-005](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-005).

<span id="example-wf-recovery-005"></span>
**Worked example.** Restart after code search, docs search, and model ranking have completed but before their join commits; verify their handlers and provider calls are not repeated.

<span id="evidence-vector-wf-recovery-005-3"></span>
**Proposed evidence vector.**

```text
restart before merge join -> completed branch/model adapter call deltas=0
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-005-3).

#### WF-RECOVERY-006 — Each recovery pass is an identifiable audited

<span id="explanation-wf-recovery-006"></span>
**Plain-language explanation.** Each recovery pass is an identifiable audited action tied to one owner epoch, with lifecycle events, counts, and a structured problem when incomplete. This explains [WF-RECOVERY-006](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-006).

<span id="example-wf-recovery-006"></span>
**Worked example.** Force one operation reconciliation to fail during recovery and inspect the recovery ID, epoch, start/completion events, action totals, and failure payload.

<span id="evidence-vector-wf-recovery-006-2"></span>
**Proposed evidence vector.**

```text
wayfoundry recover --inject reconcile-unavailable -> UUIDv7 recovery_id, paired events, counts, structured failure
```

**Concrete evidence.** [artifact](../reference/schemas/event-data.schema.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-006-2).

#### WF-RECOVERY-007 — Running recovery again over the same durable

<span id="explanation-wf-recovery-007"></span>
**Plain-language explanation.** Running recovery again over the same durable facts reuses known terminal decisions and does not duplicate approvals, ready entries, or external calls. This explains [WF-RECOVERY-007](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-007).

<span id="example-wf-recovery-007"></span>
**Worked example.** Run recovery twice from the waiting-approval fixture and compare one approval ID, one ready frontier, and unchanged adapter call count.

<span id="evidence-vector-wf-recovery-007-3"></span>
**Proposed evidence vector.**

```text
recover twice from identical store -> duplicate approvals=0, duplicate ready=0, adapter delta=0
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/approval-record.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-007-3).

#### WF-RECOVERY-008 — Default resume requires the same runtime core

<span id="explanation-wf-recovery-008"></span>
**Plain-language explanation.** Default resume requires the same runtime, core, application, build, definition, contracts, prompts, and resolved configuration that gave saved data its meaning. This explains [WF-RECOVERY-008](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-008).

<span id="example-wf-recovery-008"></span>
**Worked example.** Change only the prompt digest in a persisted issue-triage run and verify automatic resume is rejected even though graph IDs still match.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json).

#### WF-RECOVERY-009 — L1 uses restart only and cannot resume

<span id="explanation-wf-recovery-009"></span>
**Plain-language explanation.** L1 uses restart_only and cannot resume, while L2 uses pinned_definition and requires exact pins. Changed definitions require a separate accepted migration that creates records under the migrated pins; recovery never guesses compatibility. This explains [WF-RECOVERY-009](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-009).

<span id="example-wf-recovery-009"></span>
**Worked example.** Attempt to resume one L1 run and one changed L2 run; the first is restart-only, the second rejects mismatched pins, and only an explicit accepted migration can create a newly pinned continuation.

<span id="evidence-vector-wf-recovery-009-2"></span>
**Proposed evidence vector.**

```text
L1 restart_only | L2 exact pins | changed L2 definition with accepted migration -> resume denied | resume allowed | migrated records created under new pins
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-009-2).

#### WF-RECOVERY-010 — A newer registry can coexist with old

<span id="explanation-wf-recovery-010"></span>
**Plain-language explanation.** A newer registry can coexist with old runs only when it still carries the exact pinned generated definition; sharing a readable ID is not enough. This explains [WF-RECOVERY-010](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-010).

<span id="example-wf-recovery-010"></span>
**Worked example.** Install v2 beside the pinned v1 digest and resume successfully, then remove v1 while leaving the same v1 ID mapped to changed bytes and verify suspension.

<span id="evidence-vector-wf-recovery-010-3"></span>
**Proposed evidence vector.**

```text
registry vector old digest present|replaced -> resume|suspend incompatible_definition
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [proposed input output](recovery.md#evidence-vector-wf-recovery-010-3).

#### WF-RECOVERY-011 — When compatible code is missing the run

<span id="explanation-wf-recovery-011"></span>
**Plain-language explanation.** When compatible code is missing, the run stays suspended for an operator choice instead of silently starting again from original input. This explains [WF-RECOVERY-011](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-011).

<span id="example-wf-recovery-011"></span>
**Worked example.** Remove the pinned issue-triage build, restart, and verify the existing run remains suspended with its history and incompatible-definition failure. The recorded result makes the WF-RECOVERY-011 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-recovery-011-3"></span>
**Proposed evidence vector.**

```text
recover without pinned build -> suspended(incompatible_definition), original run_id retained
```

**Concrete evidence.** [artifact](../reference/schemas/run-projection.schema.json), [artifact](../reference/schemas/failure.schema.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-011-3).

#### WF-RECOVERY-012 — Absolute deadlines continue across approval waits suspension

<span id="explanation-wf-recovery-012"></span>
**Plain-language explanation.** Absolute deadlines continue across approval waits, suspension, and process downtime, while recovery never replenishes retry, model, tool, or transition budgets. This explains [WF-RECOVERY-012](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-012).

<span id="example-wf-recovery-012"></span>
**Worked example.** Checkpoint with ten seconds and one tool call remaining, spend five seconds awaiting approval, suspend for five seconds, stay down for ten seconds, then restart and observe timeout with the same consumed counters.

<span id="evidence-vector-wf-recovery-012-2"></span>
**Proposed evidence vector.**

```text
restart after absolute deadline with persisted counters -> timeout and counters unchanged
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-012-2).

#### WF-RECOVERY-013 — An in-doubt operation that forbids automatic replay

<span id="explanation-wf-recovery-013"></span>
**Plain-language explanation.** An in-doubt operation that forbids automatic replay becomes unknown as soon as recovery identifies the crash window. This keeps the WF-RECOVERY-013 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-RECOVERY-013](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-013).

<span id="example-wf-recovery-013"></span>
**Worked example.** Persist effect.started for a never_auto_retry communication with no outcome, restart, and verify no adapter call occurs before unknown is committed.

<span id="evidence-vector-wf-recovery-013-2"></span>
**Proposed evidence vector.**

```text
never_auto_retry operation with started/no outcome -> unknown and adapter_calls=0
```

**Concrete evidence.** [artifact](../reference/schemas/tool-outcome.schema.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-013-2).

#### WF-RECOVERY-014 — Idempotent and reconcilable work can remain suspended

<span id="explanation-wf-recovery-014"></span>
**Plain-language explanation.** Idempotent and reconcilable work can remain suspended while bounded recovery tries to establish certainty; deadline or budget exhaustion ends as unknown. This explains [WF-RECOVERY-014](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-014).

<span id="example-wf-recovery-014"></span>
**Worked example.** Let reconciliation return unavailable until its retry budget reaches zero and verify the operation changes from suspended/reconciling to unknown, not failed.

<span id="evidence-vector-wf-recovery-014-2"></span>
**Proposed evidence vector.**

```text
reconcile unavailable until remaining_retries=0 -> operation unknown
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-014-2).

#### WF-RECOVERY-015 — A run with unresolved external work ends

<span id="explanation-wf-recovery-015"></span>
**Plain-language explanation.** A run with unresolved external work ends outcome_unknown unless it also preserves known completed value alongside unmet promises, which is represented as partially_completed with the unknown operations named. This explains [WF-RECOVERY-015](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-015).

<span id="example-wf-recovery-015"></span>
**Worked example.** Compare a run containing only one unknown write with a run that already produced a durable report before another write became unknown.

<span id="evidence-vector-wf-recovery-015-3"></span>
**Proposed evidence vector.**

```text
terminal matrix unknown-only|known-output-plus-unknown -> outcome_unknown|partially_completed
```

**Concrete evidence.** [artifact](../reference/schemas/run-projection.schema.json), [artifact](../reference/schemas/tool-outcome.schema.json), [proposed input output](recovery.md#evidence-vector-wf-recovery-015-3).

#### WF-RECOVERY-016 — Version 0 1 lets operators inspect unknown

<span id="explanation-wf-recovery-016"></span>
**Plain-language explanation.** Version 0.1 lets operators inspect unknown effects but provides no button that asserts success; a later resolution capability needs authenticated evidence and a new immutable event schema. This explains [WF-RECOVERY-016](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-016).

<span id="example-wf-recovery-016"></span>
**Worked example.** Attempt an operator command to mark an unknown issue creation succeeded and verify the command is unavailable or rejected without changing history.

<span id="evidence-vector-wf-recovery-016-3"></span>
**Proposed evidence vector.**

```text
wayfoundry runs mark-succeeded RUN OPERATION -> exit nonzero with unsupported_capability
```

**Concrete evidence.** [artifact](../build/runtime-api.md), [artifact](recovery.md), [proposed input output](recovery.md#evidence-vector-wf-recovery-016-3).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
