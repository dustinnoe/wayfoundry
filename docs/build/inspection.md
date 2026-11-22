---
title: Inspection
summary: How to examine compiled topology, configuration, capability bindings, and run history without guessing from source or logs.
status: validated
audience: workflow authors, reviewers, and operators
normative: false
requirements: ["WF-CLI-001", "WF-MANIFEST-001", "WF-EVENT-001", "WF-INSPECT-001", "WF-INSPECT-004"]
---

# Inspection

> **Explanatory, non-normative.** If this page and the specification differ, the specification wins. Command-line interface (CLI) shapes on this page describe the proposed, unimplemented design.

## What is it?

Inspection is Wayfoundry’s read-only view of an application or run. It turns the compiled **manifest** and immutable execution **events** into answers such as:

- Which graphs and tools exist?
- What can this graph call?
- Which effects and approvals are involved?
- Where did this node come from in source?
- Which route did this run take?
- What is waiting, retrying, failed, or complete?

Inspection does not execute a graph and does not authorize a pending effect.

## Why does it exist?

Compact domain-specific language (DSL) code relies on inference. If the framework cannot explain the expanded result, the convenience becomes hidden magic. Inspection is the companion to convention: every discovered component, inferred edge, default, and policy binding can be presented in canonical form and traced back to source.

## What do I write or configure?

Authors do not maintain a separate visualization file. They write conventional graph/tool packages and configuration. The compiler emits the manifest, the runtime emits events, and inspection reads them.

The proposed `wayfoundry` CLI provides the canonical manifest, machine-readable JavaScript Object Notation (JSON), topology export, validation diagnostics, and run-oriented history/status views. Use `wayfoundry --help` and subcommand help as the implementation source once the CLI exists; exact command grammar is governed by `WF-CLI-001` through `WF-CLI-006` rather than this guide.

An inspection adapter can also consume the same schemas through an application programming interface (API). It does not need to parse arbitrary Go or scrape terminal output.

## What does Wayfoundry guarantee?

For a successfully compiled application, inspection is based on the canonical manifest used by the runtime. Stable identifiers (IDs), graph category, contracts, nodes, edges, dependencies, effects, source locations, and relevant definition/configuration digests come from that representation.

For a selected run, inspection correlates events by run, graph, node, attempt, operation, and causal identity. A current-state view is a projection of the event history; it is not a second mutable truth. Redacted or unavailable evidence is labeled as a gap rather than silently presented as complete.

## What can fail?

- Compilation can fail before an inspectable manifest exists.
- A source path can be stale when inspecting an artifact from a different checkout.
- The selected manifest can differ from the manifest that started a historical run.
- Event retention, redaction, or loss can make a history incomplete.
- A run can be waiting on approval even when all previously scheduled nodes succeeded.
- A remote effect can have an unknown outcome; inspection does not rewrite it as success or failure.
- Access control can hide private state, prompts, secrets, or protected evidence from an ordinary viewer.

## Where is it specified?

- [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): `WF-MANIFEST-*`, `WF-EVENT-*`, `WF-INSPECT-*`.
- [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-CLI-*`, `WF-SECURITY-*`.
- [Graph manifest schema](../reference/schemas/graph-manifest.schema.json) and [event envelope schema](../reference/schemas/event-envelope.schema.json).

### How to read an inspection view

Start with the application and manifest identity. Then check graph category and contract version, declared tools/models/children, effects and policy bindings, expanded topology, and source locations. For a run, follow causal order rather than wall-clock order alone; parallel work can overlap. Distinguish a node attempt from the logical node and a tool attempt from the logical external operation.

### Terms used here

| Term | Meaning |
| --- | --- |
| Static inspection | Reading compiled application structure without selecting a run. |
| Dynamic inspection | Reading event history or a projection for one run. |
| Projection | A derived current view calculated from immutable events. |
| Source location | The authored file and position associated with a manifest element. |
| Causal order | The happens-before relationship between events, including across parallel branches. |

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-CLI-001 — Every command explains itself and read-only commands

<span id="explanation-wf-cli-001"></span>
**Plain-language explanation.** Every command explains itself, and read-only commands can return undecorated structured JSON. People and automation can use the same executable without scraping terminal formatting. This explains [WF-CLI-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-001).

<span id="example-wf-cli-001"></span>
**Worked example.** wayfoundry inspect --help describes the complete command, while wayfoundry manifest --format json writes only canonical schema-versioned JSON to standard output for automation.

<span id="evidence-vector-wf-cli-001-1"></span>
**Proposed evidence vector.**

```text
wayfoundry manifest --format json -> complete canonical schema-versioned manifest on stdout with no American National Standards Institute (ANSI) terminal decoration or diagnostic text; wayfoundry manifest --help -> usage and options
```

**Concrete evidence.** [proposed input output](inspection.md#evidence-vector-wf-cli-001-1).

#### WF-CLI-002 — Exit codes group outcomes into stable categories

<span id="explanation-wf-cli-002"></span>
**Plain-language explanation.** Exit codes group outcomes into stable categories for scripts: success, input, policy, compatibility, dependency, run failure, and unexpected internal failure. Commands do not invent per-command numeric meanings. This explains [WF-CLI-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-002).

<span id="example-wf-cli-002"></span>
**Worked example.** An invalid flag exits 2, denied approval exits 3, incompatible resume exits 4, and a waited run ending failed exits 6.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/cli/exit-code-matrix.json` (implementation gate).

#### WF-CLI-003 — Noninteractive commands never stop to ask a

<span id="explanation-wf-cli-003"></span>
**Plain-language explanation.** Noninteractive commands never stop to ask a question. Dangerous generation or approval actions require both a named target and explicit confirmation, making unattended automation fail closed. This explains [WF-CLI-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-003).

<span id="example-wf-cli-003"></span>
**Worked example.** Piping input to a destructive command without --yes returns a usage failure immediately; adding --yes and the exact definition target allows evaluation.

<span id="evidence-vector-wf-cli-003-1"></span>
**Proposed evidence vector.**

```text
wayfoundry destroy acme/task/resolve-issue/v1 --yes -> exit 0
```

**Concrete evidence.** [proposed input output](inspection.md#evidence-vector-wf-cli-003-1).

#### WF-CLI-004 — Offline build and inspection commands are deterministic

<span id="explanation-wf-cli-004"></span>
**Plain-language explanation.** Offline build and inspection commands are deterministic and do not contact external services. Compilation stages the whole generated set beside its destination and replaces it atomically only after success. This explains [WF-CLI-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-004).

<span id="example-wf-cli-004"></span>
**Worked example.** Running compile twice over unchanged issue-triage source emits identical registry, schemas, and manifest. Killing compilation before replacement leaves the prior complete set intact.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), planned fixture `docs/reference/conformance/cases/cli/atomic-compile-failure.json` (implementation gate).

#### WF-CLI-005 — Machine output is canonical versioned JSON on

<span id="explanation-wf-cli-005"></span>
**Plain-language explanation.** Machine output is canonical versioned JSON on standard output, while human diagnostics use standard error. Secret values and approval tokens never appear on either channel. This explains [WF-CLI-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-005).

<span id="example-wf-cli-005"></span>
**Worked example.** A failed approval command writes a safe structured failure to stdout in JSON mode and a redacted diagnostic to stderr; the supplied token is absent from both.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/cli/stdout-stderr-redaction.json` (implementation gate).

#### WF-CLI-006 — Starting a run returns after acceptance unless

<span id="explanation-wf-cli-006"></span>
**Plain-language explanation.** Starting a run returns after acceptance unless the caller explicitly waits. Wait mode follows the run to a terminal state and converts every non-success terminal result to the stable run-failure exit category. This explains [WF-CLI-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-006).

<span id="example-wf-cli-006"></span>
**Worked example.** wayfoundry run accepts issue triage and exits 0 while work continues. With --wait, a terminal failed or outcome_unknown run exits 6.

<span id="evidence-vector-wf-cli-006-1"></span>
**Proposed evidence vector.**

```text
wayfoundry run acme/orchestrator/issue-triage/v1 --input issue.json -> exit 0 immediately after acceptance
```

<span id="evidence-vector-wf-cli-006-2"></span>
**Proposed evidence vector.**

```text
wayfoundry run acme/orchestrator/issue-triage/v1 --input issue.json --wait -> exit 6 when terminal status is failed
```

**Concrete evidence.** [proposed input output](inspection.md#evidence-vector-wf-cli-006-1), [proposed input output](inspection.md#evidence-vector-wf-cli-006-2).

#### WF-INSPECT-001 — Inspection is replay and projection not workflow

<span id="explanation-wf-inspect-001"></span>
**Plain-language explanation.** Inspection is replay and projection, not workflow execution. It combines the pinned definition, canonical history, and only artifact metadata the caller may see; logs cannot invent graph shape. This explains [WF-INSPECT-001](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-001).

<span id="example-wf-inspect-001"></span>
**Worked example.** Rebuild issue-triage inspection from its pinned manifest, canonical event journal, and authorized artifact metadata; use the checked-in projection only as a comparison oracle, and refuse possible-flow display when the manifest is absent.

<span id="evidence-vector-wf-inspect-001-5"></span>
**Proposed evidence vector.**

```text
wayfoundry inspect <golden-run-id> --rebuild --format json -> projection equals authorized golden oracle without loading graph.go or logs
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [artifact](../examples/issue-triage/fixtures/run-projection.json), [proposed input output](inspection.md#evidence-vector-wf-inspect-001-5).

#### WF-INSPECT-002 — The run view preserves every operational ledger

<span id="explanation-wf-inspect-002"></span>
**Plain-language explanation.** The run view preserves every operational ledger and current work set needed to explain past and present execution. Terminal output and failure fields follow the exact meaning of each status, and traversed edges preserve manifest conditions. This explains [WF-INSPECT-002](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-002).

<span id="example-wf-inspect-002"></span>
**Worked example.** Replay the golden journal and manifest to derive the run summary, graph-instance tree, attempt and edge histories, effect and approval ledgers, artifact index, budgets, and current sets; the succeeded terminal contains output and no failure, and each route traversal retains its literal route key.

<span id="evidence-vector-wf-inspect-002-5"></span>
**Proposed evidence vector.**

```text
wayfoundry inspect <golden-run-id> --rebuild --format json -> complete summary/tree/attempt/edge/effect/approval/artifact/budget/current projection with status-valid terminal
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/run-projection.json), [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [proposed input output](inspection.md#evidence-vector-wf-inspect-002-5).

#### WF-INSPECT-003 — A projection remembers the highest event it

<span id="explanation-wf-inspect-003"></span>
**Plain-language explanation.** A projection remembers the highest event it has folded. Reapplying the identical event does nothing, while a conflicting old event or a skipped sequence signals corruption. This explains [WF-INSPECT-003](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-003).

<span id="example-wf-inspect-003"></span>
**Worked example.** Applying golden sequence 42 twice leaves the projection digest unchanged. Applying a different sequence-42 payload or jumping to 44 fails.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/run-projection.json).

#### WF-INSPECT-004 — Rebuilding from the first event must yield

<span id="explanation-wf-inspect-004"></span>
**Plain-language explanation.** Rebuilding from the first event must yield the same canonical view as the online materialized projection. This makes projections disposable caches rather than a second history authority. This explains [WF-INSPECT-004](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-004).

<span id="example-wf-inspect-004"></span>
**Worked example.** Folding all golden events from sequence one produces the same complete canonical run projection as the online materialized view, including its exact applied-sequence boundary.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/run-projection.json).

#### WF-INSPECT-005 — Historical inspection includes exactly the requested sequence

<span id="explanation-wf-inspect-005"></span>
**Plain-language explanation.** Historical inspection includes exactly the requested sequence and nothing later. A request beyond the committed head or inside removed history returns a clear error rather than a misleading partial view. This explains [WF-INSPECT-005](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-005).

<span id="example-wf-inspect-005"></span>
**Worked example.** Inspecting the golden run at sequence 42 includes event 42 and projects only that prefix. Asking for sequence 89 when the head is 88 is rejected.

<span id="evidence-vector-wf-inspect-005-2"></span>
**Proposed evidence vector.**

```text
wayfoundry inspect 019a9f51 --at 42 --format json -> {"as_of_sequence":42}
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [proposed input output](inspection.md#evidence-vector-wf-inspect-005-2).

#### WF-INSPECT-006 — Inspection output has a stable comprehensive shape

<span id="explanation-wf-inspect-006"></span>
**Plain-language explanation.** Inspection output has a stable comprehensive shape: compatibility pins, historical boundary, status, graph and node flow, ledgers, artifacts, budgets, warnings, and redaction summary. This explains [WF-INSPECT-006](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-006).

<span id="example-wf-inspect-006"></span>
**Worked example.** Inspect the golden run in JSON mode and verify the response contains schema and compatibility pins, as-of sequence, status, graph tree, nodes, edges, effects, approvals, artifacts, budgets, warnings, and a redaction summary.

<span id="evidence-vector-wf-inspect-006-4"></span>
**Proposed evidence vector.**

```text
wayfoundry inspect <golden-run-id> --format json -> closed inspection document with every WF-INSPECT-006 field
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/run-projection.json), [proposed input output](inspection.md#evidence-vector-wf-inspect-006-4).

#### WF-INSPECT-007 — Current rows are a convenient snapshot not

<span id="explanation-wf-inspect-007"></span>
**Plain-language explanation.** Current rows are a convenient snapshot, not historical evidence. A storage adapter can claim time-travel inspection only when it retained the journal needed to reproduce earlier views. This explains [WF-INSPECT-007](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-007).

<span id="example-wf-inspect-007"></span>
**Worked example.** A database containing only the final succeeded row cannot answer what was running at sequence 20, even though it can return current status quickly.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/current-row-only.json` (implementation gate).

#### WF-INSPECT-008 — Event streaming returns only sequences after the

<span id="explanation-wf-inspect-008"></span>
**Plain-language explanation.** Event streaming returns only sequences after the cursor, in ascending order. Consumers advance their cursor only to the last event fully received. This explains [WF-INSPECT-008](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-008).

<span id="example-wf-inspect-008"></span>
**Worked example.** Requesting golden events after 41 begins at 42. If delivery ends after 44, the next request resumes after 44 rather than the originally requested cursor.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-INSPECT-009 — Viewing a run sensitive event fields and

<span id="explanation-wf-inspect-009"></span>
**Plain-language explanation.** Viewing a run, sensitive event fields, and artifact content are separate authorization decisions. A caller can understand safe topology and metadata without receiving protected values. This explains [WF-INSPECT-009](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-009).

<span id="example-wf-inspect-009"></span>
**Worked example.** An operator may see that issue creation ran and that an artifact exists while the event payload field and artifact bytes appear redacted.

<span id="evidence-vector-wf-inspect-009-3"></span>
**Proposed evidence vector.**

```text
inspection authorization vector -> run topology and safe artifact metadata visible while protected event fields and artifact bytes remain redacted
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/run-projection.json), [artifact](../examples/issue-triage/fixtures/artifact-reference.json), [proposed input output](inspection.md#evidence-vector-wf-inspect-009-3).

#### WF-INSPECT-010 — Pagination tokens are tamper-resistant continuations tied to

<span id="explanation-wf-inspect-010"></span>
**Plain-language explanation.** Pagination tokens are tamper-resistant continuations tied to the caller, query, and snapshot, with an expiration. Presenting a token never bypasses a new authorization check. This explains [WF-INSPECT-010](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-010).

<span id="example-wf-inspect-010"></span>
**Worked example.** A token issued to Ada for one event filter and snapshot fails when Bob presents it, Ada changes the filter, the snapshot changes, the token expires, or current authorization no longer permits the run.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/pagination-token-binding.json` (implementation gate).

#### WF-INSPECT-011 — Authorization removes inaccessible records first filtering narrows

<span id="explanation-wf-inspect-011"></span>
**Plain-language explanation.** Authorization removes inaccessible records first, filtering narrows the authorized set second, and pagination slices last. Surviving events keep their source sequence numbers rather than being renumbered. This explains [WF-INSPECT-011](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-011).

<span id="example-wf-inspect-011"></span>
**Worked example.** Authorize Ada for safe events, remove one restricted event, filter the remaining stream to approvals, and then take a one-record page; the result retains its original source sequence and the continuation starts after that authorized filtered record.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/inspection/filter-pagination-order.json` (implementation gate).

#### WF-INSPECT-012 — When retained history no longer covers a

<span id="explanation-wf-inspect-012"></span>
**Plain-language explanation.** When retained history no longer covers a request, inspection names the first available sequence and why older data is gone. It never turns loss into an empty successful page. This explains [WF-INSPECT-012](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-012).

<span id="example-wf-inspect-012"></span>
**Worked example.** A request after sequence 10 against a store whose earliest retained event is 40 returns retention_lost with 40 and the applicable policy reason.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/retention-loss.json` (implementation gate).

#### WF-INSPECT-013 — Retention treats event checkpoint effect approval artifact

<span id="explanation-wf-inspect-013"></span>
**Plain-language explanation.** Retention treats event, checkpoint, effect, approval, artifact metadata, and artifact bytes as distinct evidence classes. References to removed content leave safe tombstones instead of dangling silently. This explains [WF-INSPECT-013](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-013).

<span id="example-wf-inspect-013"></span>
**Worked example.** Artifact bytes may expire while the run and artifact metadata remain. Inspection then shows an expired-content tombstone with identity and digest metadata.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/artifact-retention-tombstone.json` (implementation gate).

#### WF-INSPECT-014 — A run export is a verifiable package

<span id="explanation-wf-inspect-014"></span>
**Plain-language explanation.** A run export is a verifiable package of its definition pin, selected history, projection, authorized artifact metadata, schema versions, and digests. It explicitly lists every omission, redaction, and retention gap. This explains [WF-INSPECT-014](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-014).

<span id="example-wf-inspect-014"></span>
**Worked example.** Exporting issue triage bundles the golden manifest, event range, projection, and safe artifact reference while recording that restricted bytes were omitted.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/run-export.json` (implementation gate).

#### WF-INSPECT-015 — Version 0 1 imports only to validate

<span id="explanation-wf-inspect-015"></span>
**Plain-language explanation.** Version 0.1 imports only to validate an export. A valid package does not become runnable state in a different store and cannot resume work there. This explains [WF-INSPECT-015](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-015).

<span id="example-wf-inspect-015"></span>
**Worked example.** The issue-triage export can be checked for integrity on another machine, but no ready-work row or resumable run is created.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/import-validation-only.json` (implementation gate).

#### WF-INSPECT-016 — Export verification checks canonical bytes sequence and

<span id="explanation-wf-inspect-016"></span>
**Plain-language explanation.** Export verification checks canonical bytes, sequence and causation, state transitions, pinned definition identity, and every available digest through data validation alone. It never loads or runs application handlers. This explains [WF-INSPECT-016](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-016).

<span id="example-wf-inspect-016"></span>
**Worked example.** A verifier detects a changed event payload by digest and sequence checks even when no Go toolchain or application binary is installed.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/export-verification.json` (implementation gate).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
