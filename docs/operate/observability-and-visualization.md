---
title: Observability and visualization
summary: How a canonical manifest and correlated event journal support diagrams, live status, history, audit, and diagnosis.
status: validated
audience: operators, visualization builders, workflow authors, and reviewers
normative: false
requirements: ["WF-MANIFEST-001", "WF-EVENT-001", "WF-INSPECT-001", "WF-VISUAL-003", "WF-SECURITY-005"]
---

# Observability and visualization

> **Explanatory, non-normative.** Wayfoundry is a proposed, unimplemented design. If this page and the specification differ, the specification wins.

## What is it?

**Observability** is the correlated evidence that explains execution. **Visualization** is a human-facing view derived from that evidence and the compiled application manifest.

Wayfoundry separates three representations:

1. The **manifest** describes what can happen: graphs, nodes, edges, contracts, tools, effects, and source links.
2. The **event journal** records what did happen: starts, transitions, attempts, waits, decisions, effects, failures, and terminals.
3. A **projection** derives what appears to be happening now for a selected run.

## Why does it exist?

A source-only diagram cannot show the route a run took. A log-only diagram cannot show untaken routes or explain inferred topology. A mutable status row loses history. Combining an immutable definition with immutable events gives a viewer both possibility and history without making the viewer a second workflow engine.

## What do I write or configure?

Authors provide stable graph/node/tool names through conventional code and can add safe display metadata where the specification allows it. Operators configure authorized access and explicit evidence/artifact retention. The runtime applies redaction before persistence or transport and records required model usage and effect evidence.

Application code does not emit arbitrary “node succeeded” records as a substitute for runtime events. The runtime owns lifecycle envelopes; graph/tool code can attach bounded, typed domain evidence or artifact references through supported fields.

## What does Wayfoundry guarantee?

Manifest and event schemas provide stable identities that let a consumer overlay a run on its exact compiled topology. Events retain run, parent/child, graph, node, attempt, tool, operation, approval, and artifact correlations where applicable. Causal order remains distinguishable from timestamps, which matters for parallel work.

Ordinary inspection does not expose secrets, unrestricted prompts, private graph state, or protected evidence. Effect and approval evidence follows its required retention even when other content expires. Known observation gaps are visible.

## What can fail?

- Event delivery can be delayed, duplicated, or unavailable; consumers use event identity and ordering rules.
- Redaction or retention can hide details needed for a complete explanation.
- A live projection can lag behind execution.
- A viewer can load a different manifest version and must not silently merge incompatible identities.
- Wall-clock order can misrepresent concurrent causality.
- Provider cost or token usage can be absent or approximate.
- An effect can remain unknown even when the node attempt has stopped.
- Access control can correctly prevent a viewer from resolving an evidence artifact.

## Where is it specified?

- [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): `WF-MANIFEST-*`, `WF-EVENT-*`, `WF-INSPECT-*`, `WF-VISUAL-*`.
- [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): security, graph identity, tools, artifacts, and error semantics.
- [Graph manifest schema](../reference/schemas/graph-manifest.schema.json) and [event envelope schema](../reference/schemas/event-envelope.schema.json).

### How can a viewer present a run?

Render every manifest node and edge in a stable layout. Overlay event-derived styling for visited, active, waiting, retried, completed, failed, cancelled, or uncertain work without erasing untaken routes. Let the user move from graph to node attempt to model/tool call to retained evidence. A timeline should show parallel spans and causal parents; an effect panel should distinguish proposal, authorization, attempt, and known outcome.

Source links take reviewers back to the conventional Go declaration. Historical views use the exact definition and resolved-configuration digests recorded for that run.

### Terms used here

| Term | Meaning |
| --- | --- |
| Event journal | The ordered, append-oriented collection of immutable runtime events. |
| Evidence | Retained data or an artifact reference supporting an observed decision or outcome. |
| Correlation | Shared identities that connect related graph, node, tool, approval, and artifact records. |
| Redaction | Removing or replacing sensitive content while keeping the existence and shape of a record visible. |
| Observation gap | An explicit indication that retention, access, or loss prevents a complete reconstruction. |

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-ARTIFACT-001 — Large binary and durable evidence lives outside

<span id="explanation-wf-artifact-001"></span>
**Plain-language explanation.** Large, binary, and durable evidence lives outside serialized workflow state. State and events carry a small artifact reference that can be authorized and verified independently. This explains [WF-ARTIFACT-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-001).

<span id="example-wf-artifact-001"></span>
**Worked example.** The issue-triage summary evidence is stored as artifact bytes, while the run projection carries only its ArtifactRef instead of embedding the full binary content.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/run-projection.json).

#### WF-ARTIFACT-002 — A public artifact reference contains stable identity

<span id="explanation-wf-artifact-002"></span>
**Plain-language explanation.** A public artifact reference contains stable identity, version, integrity, media, size, role, and sensitivity metadata—never a credential or storage locator. Application code remains independent of the backing store. This explains [WF-ARTIFACT-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-002).

<span id="example-wf-artifact-002"></span>
**Worked example.** The golden ArtifactRef includes its digest, byte size, role, and classification but no bucket, key, filesystem path, signed URL, credential, or provider URI.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [artifact](../reference/schemas/artifact-reference.schema.json).

#### WF-ARTIFACT-003 — Artifact content is completely written and hashed

<span id="explanation-wf-artifact-003"></span>
**Plain-language explanation.** Artifact content is completely written and hashed before any state or event can publish its reference. A visible reference therefore never points at partial or uncommitted bytes. This explains [WF-ARTIFACT-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-003).

<span id="example-wf-artifact-003"></span>
**Worked example.** The golden event publishes the artifact reference only after the adapter's full byte commit and digest verification boundary has completed successfully and durably.

<span id="evidence-vector-wf-artifact-003-3"></span>
**Proposed evidence vector.**

```text
artifact commit-order fault vector -> bytes flushed, closed, hashed, and committed before artifact.committed or any state reference
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-artifact-003-3).

#### WF-ARTIFACT-004 — Every artifact read rechecks both expected digest

<span id="explanation-wf-artifact-004"></span>
**Plain-language explanation.** Every artifact read rechecks both expected digest and byte count. A mismatch is treated as a broken dependency and a security signal, not as ordinary missing data. This explains [WF-ARTIFACT-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-004).

<span id="example-wf-artifact-004"></span>
**Worked example.** Changing one byte under the golden artifact identity causes the recomputed SHA-256 digest to differ even though the ArtifactRef remains unchanged.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), planned fixture `docs/reference/conformance/cases/artifacts/tampered-bytes.bin` (implementation gate).

#### WF-ARTIFACT-005 — Permission to inspect a run does not

<span id="explanation-wf-artifact-005"></span>
**Plain-language explanation.** Permission to inspect a run does not automatically grant artifact bytes, and artifact retention can expire independently. Inspection returns safe metadata or a clear redacted placeholder in either case. This explains [WF-ARTIFACT-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-005).

<span id="example-wf-artifact-005"></span>
**Worked example.** An operator sees the golden artifact's role, size, and sensitivity while restricted bytes remain unavailable; after expiry the same slot reports an expired placeholder.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), planned fixture `docs/reference/conformance/cases/artifacts/unauthorized-or-expired.json` (implementation gate).

#### WF-ARTIFACT-006 — Only private adapter records connect stable artifact

<span id="explanation-wf-artifact-006"></span>
**Plain-language explanation.** Only private adapter records connect stable artifact identity and digest to physical storage. Resolution happens after authorization and before verified reading; public state never learns that location. This explains [WF-ARTIFACT-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-006).

<span id="example-wf-artifact-006"></span>
**Worked example.** The golden ArtifactRef remains the same whether bytes live on the local filesystem or in object storage because only the adapter's private mapping changes.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), planned fixture `docs/reference/conformance/cases/artifacts/private-locator-record.json` (implementation gate).

#### WF-EVENT-001 — Committed history is append-only When earlier information

<span id="explanation-wf-event-001"></span>
**Plain-language explanation.** Committed history is append-only. When earlier information proves wrong, a later fact explains or supersedes it while the original sequence remains available for audit and replay. This explains [WF-EVENT-001](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-001).

<span id="example-wf-event-001"></span>
**Worked example.** Start with the immutable golden journal, attempt to replace one committed node event, and then append a correction fact at the next sequence; the replacement is rejected and the original bytes remain in history.

<span id="evidence-vector-wf-event-001-2"></span>
**Proposed evidence vector.**

```text
append-only correction vector -> update committed sequence rejected; later correction event appended at next gap-free sequence
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-event-001-2).

#### WF-EVENT-002 — Every event envelope has the same complete

<span id="explanation-wf-event-002"></span>
**Plain-language explanation.** Every event envelope has the same complete outer shape. Even optional relationships remain present as null, so consumers never confuse an omitted field with an older or malformed record. This explains [WF-EVENT-002](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-002).

<span id="example-wf-event-002"></span>
**Worked example.** A root run event in the golden journal includes null causation and correlation fields alongside subject, execution, data, and redaction.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../reference/schemas/event-envelope.schema.json).

#### WF-EVENT-003 — Run and event identities use time-sortable UUIDv7

<span id="explanation-wf-event-003"></span>
**Plain-language explanation.** Run and event identities use time-sortable UUIDv7 values, while each run owns a positive bounded sequence beginning at one. Sequence remains a safe interoperable JSON integer. This explains [WF-EVENT-003](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-003).

<span id="example-wf-event-003"></span>
**Worked example.** The first golden event has sequence 1 and UUIDv7 identities. A sequence of zero or 9007199254740992 is rejected before journal insertion.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/events/invalid-identities-and-sequence.json` (implementation gate).

#### WF-EVENT-004 — A run's committed sequence is its causal

<span id="explanation-wf-event-004"></span>
**Plain-language explanation.** A run's committed sequence is its causal playback order: unique, increasing, and without holes. Timestamps and UUID sorting never override that journal order. This explains [WF-EVENT-004](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-004).

<span id="example-wf-event-004"></span>
**Worked example.** Folding the golden events by sequence reconstructs the run. Swapping timestamps on sequences 20 and 21 does not change their application order.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-EVENT-005 — An event subject names exactly one supported

<span id="explanation-wf-event-005"></span>
**Plain-language explanation.** An event subject names exactly one supported entity kind and its stable identity. Consumers can route facts without inspecting arbitrary payload fields. This explains [WF-EVENT-005](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-005).

<span id="example-wf-event-005"></span>
**Worked example.** An approval event names kind approval and its approval ID; a node event names kind node and the canonical node ID.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-EVENT-006 — Execution context carries only identifiers applicable to

<span id="explanation-wf-event-006"></span>
**Plain-language explanation.** Execution context carries only identifiers applicable to the event, and its attempt number means the enclosing run attempt. Separate identities distinguish node retries, model provider attempts, and effect attempts. This explains [WF-EVENT-006](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-006).

<span id="example-wf-event-006"></span>
**Worked example.** In a retry vector, a search-node retry receives a new node_attempt_id while the run attempt stays one; an effect retry retains operation_id and advances data.operation_attempt instead.

<span id="evidence-vector-wf-event-006-2"></span>
**Proposed evidence vector.**

```text
execution-identity retry vector -> stable run attempt, new node_attempt_id, stable operation_id, contiguous operation_attempt
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-event-006-2).

#### WF-EVENT-007 — Causation points to the direct prior fact

<span id="explanation-wf-event-007"></span>
**Plain-language explanation.** Causation points to the direct prior fact inside the same run, while correlation optionally carries the caller's trace identity. Only a root event lacks a cause. This explains [WF-EVENT-007](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-007).

<span id="example-wf-event-007"></span>
**Worked example.** The golden run-created event has null causation; its successor points back to the creating event. A cross-run causation ID is invalid.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-EVENT-008 — Event type chooses a closed payload schema

<span id="explanation-wf-event-008"></span>
**Plain-language explanation.** Event type chooses a closed payload schema. Producers supply every required versioned fact and only explicitly permitted safe evidence; workflow control never depends on ad hoc fields. This explains [WF-EVENT-008](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-008).

<span id="example-wf-event-008"></span>
**Worked example.** run.created includes its required definition pin in the golden journal. Adding a hidden next_node field to drive scheduling fails closed payload validation.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../reference/schemas/event-data.schema.json).

#### WF-EVENT-009 — Every event states a sensitivity class and

<span id="explanation-wf-event-009"></span>
**Plain-language explanation.** Every event states a sensitivity class and a sorted, duplicate-free list of removed JSON locations. An empty list still leaves access controlled by the class. This explains [WF-EVENT-009](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-009).

<span id="example-wf-event-009"></span>
**Worked example.** The approval request records its classification and redacted fields in canonical order. Repeating the same pointer twice makes the redaction metadata noncanonical before commitment.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-EVENT-010 — Sensitive content is removed according to the

<span id="explanation-wf-event-010"></span>
**Plain-language explanation.** Sensitive content is removed according to the event schema before canonical bytes are committed. Redaction never substitutes reversible encodings that merely disguise a secret. This explains [WF-EVENT-010](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-010).

<span id="example-wf-event-010"></span>
**Worked example.** An approval event commits a safe digest and omission metadata, not a base64 approval token. The committed digest therefore covers the public redacted form.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/events/reversible-redaction.json` (implementation gate).

#### WF-EVENT-011 — Event names describe facts that already happened

<span id="explanation-wf-event-011"></span>
**Plain-language explanation.** Event names describe facts that already happened using lowercase dotted words. Command phrasing is reserved for requests and cannot masquerade as committed history. This explains [WF-EVENT-011](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-011).

<span id="example-wf-event-011"></span>
**Worked example.** effect.started and approval.decided are committed past-tense facts. Command spellings such as start_effect and ApprovalRequested are invalid event type names for history.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/events/invalid-type-name.json` (implementation gate).

#### WF-EVENT-012 — Adding a fact type extends the schema

<span id="explanation-wf-event-012"></span>
**Plain-language explanation.** Adding a fact type extends the schema minor version, while changing the meaning of an existing fact requires a major version. Readers never reinterpret old bytes under a new meaning. This explains [WF-EVENT-012](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-012).

<span id="example-wf-event-012"></span>
**Worked example.** Adding artifact.verified can advance a minor schema version. Changing effect.completed to mean merely requested requires a major break.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/schema-evolution.json` (implementation gate).

#### WF-EVENT-013 — Minimum event facts remain explicit recorded nondeterministic

<span id="explanation-wf-event-013"></span>
**Plain-language explanation.** Minimum event facts remain explicit, recorded nondeterministic values stay in separately authorized replay storage, and edge traversal reproduces the exact manifest condition. Public history is complete without leaking sensitive raw values. This explains [WF-EVENT-013](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-013).

<span id="example-wf-event-013"></span>
**Worked example.** A value-recording vector exposes only literal key, clock kind, and digest while storing replay bytes in the separately authorized bound record; the golden route traversal reproduces the manifest's edge ID, endpoints, `on`, and literal route key.

<span id="evidence-vector-wf-event-013-3"></span>
**Proposed evidence vector.**

```text
node.value_recorded plus private replay-record vector -> public key/kind/digest only and private binding to run, graph instance, node attempt, key, and digest
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-event-013-3).

#### WF-EVENT-014 — Outcome digests cover the complete validated result

<span id="explanation-wf-event-014"></span>
**Plain-language explanation.** Outcome digests cover the complete validated result before any display redaction. Policy controls whether even the digest is visible because a small possible value set can be guessed. This explains [WF-EVENT-014](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-014).

<span id="example-wf-event-014"></span>
**Worked example.** A model result is validated and hashed, then private fields are removed from the public event. An unauthorized viewer receives neither the result nor its guessable digest.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/outcome-digest-policy.json` (implementation gate).

#### WF-EVENT-015 — An observation gap documents missing external evidence

<span id="explanation-wf-event-015"></span>
**Plain-language explanation.** An observation gap documents missing external evidence, not a hole in Wayfoundry's own journal. The gap fact itself receives the next normal sequence. This explains [WF-EVENT-015](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-015).

<span id="example-wf-event-015"></span>
**Worked example.** If an adapter cannot retrieve provider logs from 10:00 to 10:05, observation.gap is appended at one committed sequence while adjacent Wayfoundry sequences remain contiguous.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/observation-gap.json` (implementation gate).

#### WF-EVENT-016 — Effect history proves authorization durable intent approval

<span id="explanation-wf-event-016"></span>
**Plain-language explanation.** Effect history proves authorization, durable intent, approval, fresh reauthorization, start, and completion in the required order. Operation identity and contiguous attempt numbers tie retries to one logical effect. This explains [WF-EVENT-016](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-016).

<span id="example-wf-event-016"></span>
**Worked example.** The issue-creation journal records authorization and intent before approval, reauthorizes after approval, then starts and completes the same operation attempt.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/approval-record.json).

#### WF-EVENT-017 — Every business-status change and materialized view update

<span id="explanation-wf-event-017"></span>
**Plain-language explanation.** Every business-status change and materialized view update commit together. A terminal transition has one, and only one, final completion fact. This explains [WF-EVENT-017](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-017).

<span id="example-wf-event-017"></span>
**Worked example.** The golden run reaches succeeded through run.status_changed and then records one run.completed. Replaying it leaves the projected status and history aligned.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/run-projection.json).

#### WF-EVENT-018 — Business resume visibly moves suspended work through

<span id="explanation-wf-event-018"></span>
**Plain-language explanation.** Business resume visibly moves suspended work through queued and running. Restoring process ownership around a pending approval records recovery facts but does not falsely advance the run's business status. This explains [WF-EVENT-018](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-018).

<span id="example-wf-event-018"></span>
**Worked example.** A suspended run appends queued then running transitions after accepted resume. A waiting-approval run remains waiting while recovery.started and recovery.completed describe ownership restoration.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/recovery-status-transitions.json` (implementation gate).

#### WF-EVENT-019 — Cancellation means the runtime stopped future pursuit

<span id="explanation-wf-event-019"></span>
**Plain-language explanation.** Cancellation means the runtime stopped future pursuit, not that an already-started external action definitely stopped. Remaining uncertainty produces an unknown or partial terminal result. This explains [WF-EVENT-019](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-019).

<span id="example-wf-event-019"></span>
**Worked example.** If cancellation arrives after create-issue starts and its reply is lost, the run ends outcome_unknown rather than cancelled even though no more nodes are scheduled.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/cancel-during-effect.json` (implementation gate).

#### WF-EVENT-020 — A node retry is a new attempt

<span id="explanation-wf-event-020"></span>
**Plain-language explanation.** A node retry is a new attempt with its own identity. Projection can mark the node ready again while preserving completed and failed attempts as history. This explains [WF-EVENT-020](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-020).

<span id="example-wf-event-020"></span>
**Worked example.** Fail one search-node attempt, schedule a retry as ready, and start it with a new node_attempt_id; the projection retains the completed failed attempt rather than moving it back to ready.

<span id="evidence-vector-wf-event-020-1"></span>
**Proposed evidence vector.**

```text
node-retry journal/projection vector -> immutable failed attempt, ready node projection, and new node_attempt_id for the next attempt
```

**Concrete evidence.** [proposed input output](observability-and-visualization.md#evidence-vector-wf-event-020-1).

#### WF-EVENT-021 — Skipped describes a node that legitimately did

<span id="explanation-wf-event-021"></span>
**Plain-language explanation.** Skipped describes a node that legitimately did not run because its Switch branch was not chosen. Cancelled, failed, and budget-exhausted nodes keep their actual terminal statuses, and skipped never becomes a graph result. This explains [WF-EVENT-021](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-021).

<span id="example-wf-event-021"></span>
**Worked example.** Project the unselected Noop branch as skipped while the selected Create branch succeeds; then reject separate events that label a cancelled node or graph completion as skipped.

<span id="evidence-vector-wf-event-021-2"></span>
**Proposed evidence vector.**

```text
unselected Switch branch -> node skipped; cancelled node -> cancelled; graph outcome skipped -> rejected
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-event-021-2).

#### WF-EVENT-022 — Only one decision can move an approval

<span id="explanation-wf-event-022"></span>
**Plain-language explanation.** Only one decision can move an approval out of pending. A competing decision sees a conflict and contributes no false approval fact. This explains [WF-EVENT-022](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-022).

<span id="example-wf-event-022"></span>
**Worked example.** Two operators decide the same pending approval concurrently. The winning transaction appends approval.decided; the loser returns conflict without a second event.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), planned fixture `docs/reference/conformance/cases/events/approval-decision-race.json` (implementation gate).

#### WF-EVENT-023 — Replacing an approval closes the old request

<span id="explanation-wf-event-023"></span>
**Plain-language explanation.** Replacing an approval closes the old request as superseded and creates a new identity. Historical decisions and tokens can never reopen the prior record. This explains [WF-EVENT-023](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-023).

<span id="example-wf-event-023"></span>
**Worked example.** When changed effect arguments require new approval, the old approval remains superseded and the new proposal receives a new approval_id and digest.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/approval-superseded.json` (implementation gate).

#### WF-MANIFEST-001 — The compiled manifest is the single machine-readable

<span id="explanation-wf-manifest-001"></span>
**Plain-language explanation.** The compiled manifest is the single machine-readable account of what an application can run. Runtime components read identities, graph shape, contracts, bindings, effects, limits, and source locations from that record instead of rebuilding meaning from Go files. This explains [WF-MANIFEST-001](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-001).

<span id="example-wf-manifest-001"></span>
**Worked example.** The issue-triage manifest lets the viewer and scheduler resolve the orchestrator, its child graphs, declared tools, limits, and source links from one JSON document. Neither consumer opens graph.go to discover those facts.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-002 — Every public JSON record uses one documented

<span id="explanation-wf-manifest-002"></span>
**Plain-language explanation.** Every public JSON record uses one documented character encoding and one published schema generation. That gives implementations in different languages the same structural contract for manifests, events, contracts, and inspection output. This explains [WF-MANIFEST-002](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-002).

<span id="example-wf-manifest-002"></span>
**Worked example.** Validate the golden manifest, event journal, graph contract, and inspection projection as UTF-8 against their published draft 2020-12 schemas; a malformed UTF-8 variant of each fails before semantic processing.

<span id="evidence-vector-wf-manifest-002-8"></span>
**Proposed evidence vector.**

```text
validate malformed UTF-8 variants of manifest, event, contract, and inspection JSON -> each decode fails before schema semantics
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/contracts/issue-triage.input.schema.json), [artifact](../examples/issue-triage/fixtures/run-projection.json), [artifact](../reference/schemas/graph-manifest.schema.json), [artifact](../reference/schemas/event-envelope.schema.json), [artifact](../reference/schemas/run-projection.schema.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-manifest-002-8).

#### WF-MANIFEST-003 — Strict decoding rejects JSON forms that different

<span id="explanation-wf-manifest-003"></span>
**Plain-language explanation.** Strict decoding rejects JSON forms that different parsers could interpret differently. Duplicate keys, unsafe numbers, invalid Unicode, and undeclared properties cannot cross a closed schema boundary. This explains [WF-MANIFEST-003](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-003).

<span id="example-wf-manifest-003"></span>
**Worked example.** Mutate the golden manifest with a duplicate graphs key, malformed UTF-8, NaN, an out-of-range integer, a lone surrogate, and an undeclared deployment_host field; each variant is rejected before any partial manifest is accepted.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/ambiguous-json.json` (implementation gate).

#### WF-MANIFEST-004 — Digests use one canonical JSON representation and

<span id="explanation-wf-manifest-004"></span>
**Plain-language explanation.** Digests use one canonical JSON representation and only integers that remain exact across interoperable JSON implementations. Unsafe integers are rejected, never rounded, and SHA-256 values use one lowercase textual form. This explains [WF-MANIFEST-004](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-004).

<span id="example-wf-manifest-004"></span>
**Worked example.** The golden manifest's counters remain below 9007199254740991 and its digests use sha256 followed by 64 lowercase hexadecimal characters. A transition limit of 9007199254740992 is rejected before hashing.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/manifest/unsafe-integer.json` (implementation gate).

#### WF-MANIFEST-005 — Lists that express execution order preserve author

<span id="explanation-wf-manifest-005"></span>
**Plain-language explanation.** Lists that express execution order preserve author order, while lists that represent sets use a stable sort and prohibit duplicates. Readers can therefore tell whether position carries meaning without guessing. This explains [WF-MANIFEST-005](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-005).

<span id="example-wf-manifest-005"></span>
**Worked example.** Parallel branch entries in issue triage stay in declaration order, while graph, tool, and contract indexes are sorted by identity. Duplicating one declared tool is invalid rather than harmless redundancy.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-006 — Timestamps have one UTC spelling for stable

<span id="explanation-wf-manifest-006"></span>
**Plain-language explanation.** Timestamps have one UTC spelling for stable interchange, but time values never decide causality. Event sequence and explicit causal references carry ordering even when clocks tie or move backward. This explains [WF-MANIFEST-006](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-006).

<span id="example-wf-manifest-006"></span>
**Worked example.** Golden events use Z timestamps, and their sequence remains authoritative even if a later sequence is given an earlier occurred_at value in a mutation case.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/manifest/noncanonical-timestamp.json` (implementation gate).

#### WF-MANIFEST-007 — Every schema-governed record names its schema version

<span id="explanation-wf-manifest-007"></span>
**Plain-language explanation.** Every schema-governed record names its schema version. Readers fail closed on a major version they do not understand and on undeclared fields outside an explicit extension point. This explains [WF-MANIFEST-007](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-007).

<span id="example-wf-manifest-007"></span>
**Worked example.** Changing the golden manifest schema_version to 1.0.0 causes an unsupported-major error, while adding an undeclared field to 0.1.0-draft fails unless that schema names its location as an extension point.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/unsupported-major.json` (implementation gate).

#### WF-MANIFEST-008 — The draft manifest root is closed and

<span id="explanation-wf-manifest-008"></span>
**Plain-language explanation.** The draft manifest root is closed and complete: each named root member appears once, and no deployment-specific extras are accepted. That keeps a manifest portable and unambiguous. This explains [WF-MANIFEST-008](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-008).

<span id="example-wf-manifest-008"></span>
**Worked example.** Removing contracts from the golden manifest or adding region at the root both fail validation, even when the remaining graph records are otherwise usable.

**Concrete evidence.** [artifact](../reference/schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/manifest/root-shape-invalid.json` (implementation gate).

#### WF-MANIFEST-009 — The three definition indexes use identity order

<span id="explanation-wf-manifest-009"></span>
**Plain-language explanation.** The three definition indexes use identity order, not discovery or filesystem order. Recompiling the same application therefore emits byte-stable graph, tool, and contract arrays. This explains [WF-MANIFEST-009](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-009).

<span id="example-wf-manifest-009"></span>
**Worked example.** The issue-triage graphs, tools, and contracts appear in ascending Unicode identity order. Reversing the tools array produces a structurally valid-looking but noncanonical manifest.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-010 — A build identifier names immutable release metadata

<span id="explanation-wf-manifest-010"></span>
**Plain-language explanation.** A build identifier names immutable release metadata without pretending to be a content digest. Its constrained syntax remains portable while the release record pins the compiler, Go toolchain, modules, registry, schemas, and capabilities. This explains [WF-MANIFEST-010](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-010).

<span id="example-wf-manifest-010"></span>
**Worked example.** The golden manifest carries a stable build ID that resolves to one release record. Reusing that ID after changing the generated registry digest creates a release-integrity conflict.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/manifest/build-metadata-mismatch.json` (implementation gate).

#### WF-MANIFEST-011 — A manifest describes a portable build so

<span id="explanation-wf-manifest-011"></span>
**Plain-language explanation.** A manifest describes a portable build, so it excludes secrets, machine identities, absolute paths, timestamps, and other environment-specific values. Deployment data stays in resolved configuration and private adapter state. This explains [WF-MANIFEST-011](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-011).

<span id="example-wf-manifest-011"></span>
**Worked example.** The golden manifest uses repository-relative source paths and contains no endpoint credential or workstation path. Adding C:\Users\Ada\app as a source path is rejected.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/manifest/volatile-value.json` (implementation gate).

#### WF-MANIFEST-012 — Source locations use normalized repository-relative paths with

<span id="explanation-wf-manifest-012"></span>
**Plain-language explanation.** Source locations use normalized repository-relative paths with forward slashes and no traversal segments. A source link can be resolved inside the checkout without exposing a host filesystem. This explains [WF-MANIFEST-012](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-012).

<span id="example-wf-manifest-012"></span>
**Worked example.** The issue-triage graph source is recorded beneath app/orchestrators with slash separators. Replacing it with ../outside/graph.go fails path validation.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-013 — Source spans use one-based line and Unicode-scalar

<span id="explanation-wf-manifest-013"></span>
**Plain-language explanation.** Source spans use one-based line and Unicode-scalar columns, with the end just after the selected text. Line-feed (LF) normalization makes the same span point to the same declaration across platforms. This explains [WF-MANIFEST-013](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-013).

<span id="example-wf-manifest-013"></span>
**Worked example.** The graph declaration span in the golden manifest selects the complete topology declaration. A mutation that changes start_line to zero is rejected before a viewer opens it.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-014 — Graph and tool source locations must match

<span id="explanation-wf-manifest-014"></span>
**Plain-language explanation.** Graph and tool source locations must match their conventional definition directories. The path itself confirms category, name, version, and whether the file is graph.go or tool.go. This explains [WF-MANIFEST-014](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-014).

<span id="example-wf-manifest-014"></span>
**Worked example.** Issue triage points to app/orchestrators/issue_triage/v1/graph.go and search code points to app/tools/search/code/v1/tool.go. Swapping those locations fails validation.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-015 — A source-location digest protects the entire normalized

<span id="explanation-wf-manifest-015"></span>
**Plain-language explanation.** A source-location digest protects the entire normalized file, not only the highlighted declaration. Changes elsewhere in that file remain visible even when its selected range does not move. This explains [WF-MANIFEST-015](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-015).

<span id="example-wf-manifest-015"></span>
**Worked example.** Editing an adjacent graph comment while preserving the Graph declaration span changes the graph.go file digest in the manifest source map.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go).

#### WF-MANIFEST-016 — Recursive topology is the executable graph model

<span id="explanation-wf-manifest-016"></span>
**Plain-language explanation.** Recursive topology is the executable graph model, including combinator nesting and declaration order. Flat edges help display the graph but cannot replace the structure that says where a branch, join, loop, or handler belongs. This explains [WF-MANIFEST-016](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-016).

<span id="example-wf-manifest-016"></span>
**Worked example.** The issue-triage manifest retains its sequence, calls, parallel region, switch, and finish structure. A compiler that emits only edges loses the parallel join boundary and is rejected.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-017 — Node and edge tables are deterministic views

<span id="explanation-wf-manifest-017"></span>
**Plain-language explanation.** Node and edge tables are deterministic views of topology, with closed kinds and fields for model, subgraph, tool, routing, and join behavior. Route keys remain branch labels rather than being confused with execution outcomes. This explains [WF-MANIFEST-017](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-017).

<span id="example-wf-manifest-017"></span>
**Worked example.** The golden decision router's selected branch carries `on: route` plus its literal route_key and its fallback carries `on: default`; a separate empty-outcome vector carries `on: empty` with no route key. Every record is regenerated from recursive topology.

<span id="evidence-vector-wf-manifest-017-2"></span>
**Proposed evidence vector.**

```text
manifest edge-projection vector with empty outcome -> on=empty, no route_key, and exact agreement with recursive topology
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-manifest-017-2).

#### WF-MANIFEST-018 — Each graph record contains enough information to

<span id="explanation-wf-manifest-018"></span>
**Plain-language explanation.** Each graph record contains enough information to execute, validate category rules, and visualize every combinator without opening Go source. Any disagreement between topology and its derived indexes is a corrupt definition. This explains [WF-MANIFEST-018](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-018).

<span id="example-wf-manifest-018"></span>
**Worked example.** The viewer loads the golden graph entirely from manifest.json. If a derived edge targets a node different from the matching topology branch, semantic validation stops before display or execution.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../assets/viewer/viewer.js).

#### WF-MANIFEST-019 — Every graph carries finite numeric limits for

<span id="explanation-wf-manifest-019"></span>
**Plain-language explanation.** Every graph carries finite numeric limits for duration, transitions, model calls, tool calls, retries, and concurrency. Other size ceilings stay pinned in resolved configuration and the run, so no limit silently means unlimited. This explains [WF-MANIFEST-019](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-019).

<span id="example-wf-manifest-019"></span>
**Worked example.** Issue triage declares all six graph limits in its manifest. Removing concurrency does not inherit infinity; it makes the graph record invalid.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-020 — Recovery policy is compiler output fixed by

<span id="explanation-wf-manifest-020"></span>
**Plain-language explanation.** Recovery policy is compiler output fixed by durability profile, not another author choice. L1 uses none with restart_only; L2 uses node_boundaries with pinned_definition, including effect, durable-wait, and successor boundaries. This explains [WF-MANIFEST-020](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-020).

<span id="example-wf-manifest-020"></span>
**Worked example.** The L2 issue-triage graph records node_boundaries and pinned_definition. Changing either value or pairing none with pinned_definition makes the manifest invalid before startup.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json).

#### WF-MANIFEST-021 — Tool effects come from a five-value vocabulary

<span id="explanation-wf-manifest-021"></span>
**Plain-language explanation.** Tool effects come from a five-value vocabulary. Destruction always also records a write because deleting or irreversibly changing external data is a specialized mutation, not a separate harmless category. This explains [WF-MANIFEST-021](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-021).

<span id="example-wf-manifest-021"></span>
**Worked example.** The issue creation tool declares write. A hypothetical deletion tool emitted with destroy alone fails effect validation; its canonical list must contain write followed by destroy.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/manifest/destroy-effect-order.json` (implementation gate).

#### WF-MANIFEST-022 — The manifest records a conservative approval default

<span id="explanation-wf-manifest-022"></span>
**Plain-language explanation.** The manifest records a conservative approval default, not permission to act. Runtime policy can add approval and can waive it only through the bounded trusted-policy rule. This explains [WF-MANIFEST-022](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-022).

<span id="example-wf-manifest-022"></span>
**Worked example.** The issue creation tool is compiled with approval_required true. Even if a record were false, an operator policy could still require approval for the current principal and resource.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/approval-record.json).

#### WF-MANIFEST-023 — Resource scopes describe templates such as issue

<span id="explanation-wf-manifest-023"></span>
**Plain-language explanation.** Resource scopes describe templates such as issue/{issue_id}, preserving placeholders without embedding a run's actual resource values. Concrete authorization data belongs to an operation record, not the reusable definition. This explains [WF-MANIFEST-023](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-023).

<span id="example-wf-manifest-023"></span>
**Worked example.** The create-issue tool manifest preserves `issues:{repository}` exactly. A run using repository `acme/widgets` keeps that concrete value in private operation authorization evidence, never in the reusable manifest scope template.

<span id="evidence-vector-wf-manifest-023-3"></span>
**Proposed evidence vector.**

```text
operation authorization vector with repository=acme/widgets -> manifest remains issues:{repository} and private operation record holds normalized runtime scope
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), [proposed input output](observability-and-visualization.md#evidence-vector-wf-manifest-023-3).

#### WF-MANIFEST-024 — Retry behavior is one closed strategy backed

<span id="explanation-wf-manifest-024"></span>
**Plain-language explanation.** Retry behavior is one closed strategy, backed by the matching source declaration. The tool digest covers the contract and effect semantics that matter to an operation while excluding display and source-location noise. This explains [WF-MANIFEST-024](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-024).

<span id="example-wf-manifest-024"></span>
**Worked example.** The create-issue tool uses its declared idempotency strategy and has a digest derived from identity, contracts, effects, scopes, approval, and retry policy. Editing only its description leaves that tool digest unchanged.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go).

#### WF-MANIFEST-025 — Contract identities preserve the complete owner path

<span id="explanation-wf-manifest-025"></span>
**Plain-language explanation.** Contract identities preserve the complete owner path, category, role, and major version. Two legal owners cannot collide merely because adjacent path words look similar. This explains [WF-MANIFEST-025](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-025).

<span id="example-wf-manifest-025"></span>
**Worked example.** Evidence search input is acme/contract/context/evidence-search/input/v1, while search-code tool input retains tool/search/code as separate owner segments.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-026 — Each contract identity converts to one collision-free

<span id="explanation-wf-manifest-026"></span>
**Plain-language explanation.** Each contract identity converts to one collision-free local Uniform Resource Name (URN) whose schema is bundled with the generated application. Contract resolution never fetches the network, and shared runtime shapes are copied into local definitions before digesting. This explains [WF-MANIFEST-026](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-026).

<span id="example-wf-manifest-026"></span>
**Worked example.** The search-code input contract resolves from its urn:wayfoundry:contract identifier to a checked-in closed schema. All references remain same-document fragments.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/contracts/search-code.input.schema.json).

#### WF-MANIFEST-027 — A contract record pins both a semantic

<span id="explanation-wf-manifest-027"></span>
**Plain-language explanation.** A contract record pins both a semantic version and the digest of its fully resolved canonical schema. Execution verifies that identity before accepting values. This explains [WF-MANIFEST-027](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-027).

<span id="example-wf-manifest-027"></span>
**Worked example.** The golden manifest's contract digest matches the corresponding resolved input schema. Changing a required field without updating the digest is detected at startup.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/contracts/issue-triage.input.schema.json).

#### WF-MANIFEST-028 — The definition digest represents compiled workflow meaning

<span id="explanation-wf-manifest-028"></span>
**Plain-language explanation.** The definition digest represents compiled workflow meaning: runtime and core pins, identities, graph semantics, contracts, prompts, tools, defaults, and binding policies. It is the semantic compatibility fingerprint. This explains [WF-MANIFEST-028](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-028).

<span id="example-wf-manifest-028"></span>
**Worked example.** Changing issue triage's switch route or model profile binding changes the definition digest even if source filenames and display descriptions stay the same.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/manifest/definition-digest-change.json` (implementation gate).

#### WF-MANIFEST-029 — Definition compatibility excludes display and source-location noise

<span id="explanation-wf-manifest-029"></span>
**Plain-language explanation.** Definition compatibility excludes display and source-location noise, while executable-source and build pins independently catch code changes. Matching semantic digests never prove that executable bytes match. This explains [WF-MANIFEST-029](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-029).

<span id="example-wf-manifest-029"></span>
**Worked example.** Changing a handler body without changing compiled topology can preserve definition_digest, but it changes source_digest and the immutable build ID used by resume checks.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/source-only-change.json` (implementation gate).

#### WF-MANIFEST-030 — The source digest hashes normalized semantic Go

<span id="explanation-wf-manifest-030"></span>
**Plain-language explanation.** The source digest hashes normalized semantic Go source together with canonical paths in stable order. Prompts and generated files have separate pins and do not contaminate this source fingerprint. This explains [WF-MANIFEST-030](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-030).

<span id="example-wf-manifest-030"></span>
**Worked example.** Editing a graph handler changes source_digest, while regenerating an equivalent registry or editing a prompt changes another digest instead for that application build.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_receive_issue.go), [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-031 — Digest fields never include themselves avoiding an

<span id="explanation-wf-manifest-031"></span>
**Plain-language explanation.** Digest fields never include themselves, avoiding an impossible recursive hash. The build pipeline assigns build identity outside both semantic and source hash projections. This explains [WF-MANIFEST-031](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-031).

<span id="example-wf-manifest-031"></span>
**Worked example.** Recomputing the golden manifest omits definition_digest from the definition projection and source_digest from the source projection, then restores their computed values.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/nonrecursive-digests.json` (implementation gate).

#### WF-MANIFEST-032 — A deterministic explanation command identifies which canonical

<span id="explanation-wf-manifest-032"></span>
**Plain-language explanation.** A deterministic explanation command identifies which canonical semantic fields changed between two manifests. Teams can review compatibility changes without comparing unstable presentation data. This explains [WF-MANIFEST-032](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-032).

<span id="example-wf-manifest-032"></span>
**Worked example.** Comparing a manifest before and after lowering concurrency reports the limits.concurrency projection path and does not report unchanged source ranges.

<span id="evidence-vector-wf-manifest-032-1"></span>
**Proposed evidence vector.**

```text
wayfoundry manifest diff before.json after.json --format json -> {"changed_fields":["graphs[acme/orchestrator/issue-triage/v1].limits.concurrency"]}
```

**Concrete evidence.** [proposed input output](observability-and-visualization.md#evidence-vector-wf-manifest-032-1).

#### WF-MANIFEST-033 — The parallel-groups table is a derived layout

<span id="explanation-wf-manifest-033"></span>
**Plain-language explanation.** The parallel-groups table is a derived layout aid with stable generated identities, declaration-ordered branch entries, the exact join, and an explicit effect mode. Empty graphs still carry an empty array. This explains [WF-MANIFEST-033](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-033).

<span id="example-wf-manifest-033"></span>
**Worked example.** Evidence search exposes its code and docs branch entries in declaration order, one join node, and pure_or_read mode. The viewer uses this record without inventing a group from edge geometry.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-034 — Prompt digesting uses normalized prompt bytes and

<span id="explanation-wf-manifest-034"></span>
**Plain-language explanation.** Prompt digesting uses normalized prompt bytes and canonical paths in stable order. Applications with no prompts share one well-defined empty-sequence digest. This explains [WF-MANIFEST-034](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-034).

<span id="example-wf-manifest-034"></span>
**Worked example.** Editing prompt_rank_evidence.md.tmpl changes prompt_digest while preserving source_digest; compiling a separate application with no prompts yields the specified digest of the empty canonical prompt sequence.

<span id="evidence-vector-wf-manifest-034-3"></span>
**Proposed evidence vector.**

```text
no-prompt application digest vector -> SHA-256 of the empty canonical prompt sequence
```

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-manifest-034-3).

#### WF-MANIFEST-035 — The configuration digest pins the fully resolved

<span id="explanation-wf-manifest-035"></span>
**Plain-language explanation.** The configuration digest pins the fully resolved behavior after schema validation and secret redaction. Policy and model bindings affect it, but secret material never enters the hash or manifest. This explains [WF-MANIFEST-035](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-035).

<span id="example-wf-manifest-035"></span>
**Worked example.** Changing the configured model binding changes configuration_digest. Rotating the underlying credential behind the same secret reference does not expose credential bytes in the projection.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-036 — A graph's public contract carries its major

<span id="explanation-wf-manifest-036"></span>
**Plain-language explanation.** A graph's public contract carries its major version, purpose, semantics, reachable outcomes, and fixed meaning for each outcome. The short graph description derives only from purpose, keeping display text and contract meaning consistent. This explains [WF-MANIFEST-036](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-036).

<span id="example-wf-manifest-036"></span>
**Worked example.** Issue triage lists only outcomes the compiler can reach in canonical order and derives its description from the adjacent Graph comment's purpose sentence.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go).

#### WF-MANIFEST-037 — Every reachable graph outcome has exactly one

<span id="explanation-wf-manifest-037"></span>
**Plain-language explanation.** Every reachable graph outcome has exactly one bounded standard meaning, and no unreachable outcome receives a behavior entry. Applications cannot redefine success, empty, failure, partial completion, or uncertainty. This explains [WF-MANIFEST-037](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-037).

<span id="example-wf-manifest-037"></span>
**Worked example.** The evidence-search context can return succeeded and failed, so outcome_behavior contains those two exact standard meanings only. Adding a custom entry for unreachable empty is invalid.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-MANIFEST-038 — Tool public contracts mirror graph contract discipline

<span id="explanation-wf-manifest-038"></span>
**Plain-language explanation.** Tool public contracts mirror graph contract discipline with tool-specific outcomes. Compiler analysis must conservatively include every reachable constructor and uncertainty introduced by an external-effect crash window. This explains [WF-MANIFEST-038](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-038).

<span id="example-wf-manifest-038"></span>
**Worked example.** The write tool's public contract includes unknown because the external commit can outlive a lost acknowledgement. Removing unknown understates a reachable result.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go).

#### WF-MANIFEST-039 — Tool effects are complete unique and canonically

<span id="explanation-wf-manifest-039"></span>
**Plain-language explanation.** Tool effects are complete, unique, and canonically ordered everywhere they appear. Pure stands alone; destroy includes write; communication may accompany other external effects. This explains [WF-MANIFEST-039](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-039).

<span id="example-wf-manifest-039"></span>
**Worked example.** A tool that writes and communicates is emitted as write, communicate in canonical order. communicate, write or pure, read both fail validation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/effect-order-and-combinations.json` (implementation gate).

#### WF-VISUAL-001 — Canonical JavaScript Object Notation JSON is the

<span id="explanation-wf-visual-001"></span>
**Plain-language explanation.** Canonical JavaScript Object Notation (JSON) is the complete visualization source. Mermaid and the Graphviz DOT language are reproducible views that retain stable identifiers in machine-readable form, so conversion never becomes a second graph definition. This explains [WF-VISUAL-001](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-001).

<span id="example-wf-visual-001"></span>
**Worked example.** Render the golden manifest twice as Mermaid and twice as Graphviz DOT; both formats are byte-stable and carry every graph, node, and edge identifier in machine-readable comments or attributes while JSON remains the lossless input.

<span id="evidence-vector-wf-visual-001-2"></span>
**Proposed evidence vector.**

```text
wayfoundry visualize docs/examples/issue-triage/fixtures/manifest.json --format mermaid|dot -> byte-stable outputs with all stable IDs in comments or attributes
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-visual-001-2).

#### WF-VISUAL-002 — Diagrams preserve graph-instance and category boundaries connect

<span id="explanation-wf-visual-002"></span>
**Plain-language explanation.** Diagrams preserve graph-instance and category boundaries, connect subgraph calls to exact children, and show tool effects, approvals, and joins as semantic shapes. Meaning survives theme or color changes. This explains [WF-VISUAL-002](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-002).

<span id="example-wf-visual-002"></span>
**Worked example.** Render an issue-triage run with orchestrator, context, and task instances grouped separately; the subgraph call links to its exact child definition, create-issue carries a write badge, and approval and join nodes retain distinct non-color kinds.

<span id="evidence-vector-wf-visual-002-3"></span>
**Proposed evidence vector.**

```text
visualization semantic snapshot for issue-triage -> instance/category groups, exact child links, write badge, approval kind, and join kind
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/run-projection.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-visual-002-3).

#### WF-VISUAL-003 — Run overlays have distinct textual or structural

<span id="explanation-wf-visual-003"></span>
**Plain-language explanation.** Run overlays have distinct textual or structural representations for every operational state, including uncertainty and partial completion. Color enhances those signals but never carries them alone. This explains [WF-VISUAL-003](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-003).

<span id="example-wf-visual-003"></span>
**Worked example.** The viewer writes succeeded, waiting approval, skipped, and unknown in node details and adds state-specific markers that remain meaningful in grayscale.

**Concrete evidence.** [artifact](../assets/viewer/viewer.js), [artifact](../assets/viewer/viewer.css).

#### WF-VISUAL-004 — An edge overlay reports how often and

<span id="explanation-wf-visual-004"></span>
**Plain-language explanation.** An edge overlay reports how often and when a path was traversed. Current location is the full set of ready, running, and waiting nodes, which can contain several branches at once. This explains [WF-VISUAL-004](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-004).

<span id="example-wf-visual-004"></span>
**Worked example.** Project a parallel evidence-search prefix where code and docs are both ready; both appear in the current set, and every traversed edge displays count plus first and last source sequence.

<span id="evidence-vector-wf-visual-004-4"></span>
**Proposed evidence vector.**

```text
historical parallel-prefix projection -> two current nodes and exact edge traversal count/first/last sequence labels
```

**Concrete evidence.** [artifact](../assets/viewer/viewer.js), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/run-projection.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-visual-004-4).

#### WF-VISUAL-005 — A historical diagram folds only the event

<span id="explanation-wf-visual-005"></span>
**Plain-language explanation.** A historical diagram folds only the event prefix through its labelled sequence. Definition nodes that exist later stay visible as not yet visited rather than disappearing or appearing completed. This explains [WF-VISUAL-005](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-005).

<span id="example-wf-visual-005"></span>
**Worked example.** Render issue triage at sequence 20 using only events 1 through 20; issue creation remains visible from the manifest as not yet visited, and the overlay is labelled `as of sequence 20`.

<span id="evidence-vector-wf-visual-005-3"></span>
**Proposed evidence vector.**

```text
wayfoundry visualize <golden-run-id> --at 20 -> labelled sequence-20 overlay with future definition nodes not-yet-visited
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-visual-005-3).

#### WF-VISUAL-006 — Source links come directly from compiled source

<span id="explanation-wf-visual-006"></span>
**Plain-language explanation.** Source links come directly from compiled source maps and stay repository-relative. A viewer never reverse-engineers filenames from definition IDs or guesses missing paths. This explains [WF-VISUAL-006](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-006).

<span id="example-wf-visual-006"></span>
**Worked example.** Build a source link for issue triage from its recorded repository-relative graph.go range; when the source entry is removed, rendering omits the link instead of deriving a filename from the graph ID.

<span id="evidence-vector-wf-visual-006-2"></span>
**Proposed evidence vector.**

```text
visualization source-link vector with present then removed source-map entry -> exact recorded link then explicit missing-source state
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-visual-006-2).

#### WF-VISUAL-007 — Visualization starts from the least sensitive view

<span id="explanation-wf-visual-007"></span>
**Plain-language explanation.** Visualization starts from the least sensitive view. Tooltips and exported diagrams pass through the same authorization and redaction decisions as JSON, so a different format cannot reveal hidden content. This explains [WF-VISUAL-007](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-007).

<span id="example-wf-visual-007"></span>
**Worked example.** Render the same approval through authorized inspection JSON, a tooltip, and an exported diagram; when proposal arguments are redacted in JSON, both visual forms omit the same arguments and state the redaction.

<span id="evidence-vector-wf-visual-007-2"></span>
**Proposed evidence vector.**

```text
visualization authorization vector for approval payload -> JSON, tooltip, and export expose the same authorized field set
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-visual-007-2).

#### WF-VISUAL-008 — Layout is presentation state not workflow meaning

<span id="explanation-wf-visual-008"></span>
**Plain-language explanation.** Layout is presentation state, not workflow meaning. Coordinates may be cached by definition digest, but moving a node cannot change the canonical manifest or semantic digest. This explains [WF-VISUAL-008](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-008).

<span id="example-wf-visual-008"></span>
**Worked example.** Apply two different coordinate maps to the same golden manifest; both renders retain identical manifest bytes and definition digest, and an optional cache stores coordinates only under that digest key.

<span id="evidence-vector-wf-visual-008-3"></span>
**Proposed evidence vector.**

```text
visualization layout-cache vector with two coordinate maps -> unchanged manifest/digest and cache key equal to definition_digest
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../reference/schemas/graph-manifest.schema.json), [proposed input output](observability-and-visualization.md#evidence-vector-wf-visual-008-3).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
