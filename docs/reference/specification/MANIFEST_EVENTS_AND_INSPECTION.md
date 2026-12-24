---
title: Manifest, events, and inspection
status: alpha
audience: runtime, tooling, and visualization implementer
normative: true
requirements:
  - WF-MANIFEST-001
  - WF-EVENT-001
  - WF-INSPECT-001
---

# Manifest, events, and inspection

## 1. Purpose

This document specifies the canonical static description of a Wayfoundry application, the immutable execution event stream, and the projections used for inspection and visualization. It is normative for Wayfoundry 0.1 and uses terms from the [glossary](../GLOSSARY.md).

The manifest describes what **can** happen. Events describe what **did** happen. Inspection joins the two without executing application source.

- <a id="wf-manifest-001"></a> **WF-MANIFEST-001:** The generated application manifest is the runtime authority for definition identity, topology, contracts, bindings, effects, limits, and source mapping.
- <a id="wf-event-001"></a> **WF-EVENT-001:** A committed event is immutable. Corrections are later events; storage MUST NOT edit or renumber an existing event.
- <a id="wf-inspect-001"></a> **WF-INSPECT-001:** An inspector MUST derive its result from a pinned manifest, canonical events, and authorized artifact metadata. It MUST NOT execute graph code or infer topology from logs.

## 2. Canonical JSON rules

- <a id="wf-manifest-002"></a> **WF-MANIFEST-002:** Manifest, event, contract, and inspection JSON MUST be UTF-8 and conform to JSON Schema draft 2020-12 schemas published with the runtime specification version.
- <a id="wf-manifest-003"></a> **WF-MANIFEST-003:** Producers MUST reject duplicate object keys, invalid UTF-8, non-finite numbers, integer overflow, lone surrogate code points, and unknown fields where a schema sets `additionalProperties: false`.
- <a id="wf-manifest-004"></a> **WF-MANIFEST-004:** Canonical digest encoding follows RFC 8785 JSON Canonicalization Scheme. Every integer entering canonical JSON MUST stay in the inclusive I-JSON interoperable range `-(2^53-1)..(2^53-1)` (`-9007199254740991..9007199254740991`). A SHA-256 value is encoded as lower-case `sha256:<64 hex characters>`.
- <a id="wf-manifest-005"></a> **WF-MANIFEST-005:** Arrays whose order has semantics retain that order. Set-like arrays MUST be sorted by their canonical scalar or identity key and contain no duplicates.
- <a id="wf-manifest-006"></a> **WF-MANIFEST-006:** All timestamps are RFC 3339 strings normalized to UTC with `Z`; fractional seconds, when present, MUST omit trailing zeroes. Timestamps never establish causal ordering.
- <a id="wf-manifest-007"></a> **WF-MANIFEST-007:** Schema version is a required string. A reader MUST reject an unsupported major schema version and MUST reject unknown fields unless that schema explicitly permits extensions.

## 3. Application manifest

### 3.1 Root document

The generated file `internal/wayfoundrygen/manifest.gen.json` has these root fields:

```json
{
  "schema_version": "0.1.0-alpha",
  "runtime_spec_version": "0.1.0-alpha",
  "core_spec_version": "1.0.0",
  "core_source_commit": "66aeb8342ca2aa459479de80969793dfd946c2e0",
  "application_id": "acme",
  "definition_digest": "sha256:...",
  "configuration_digest": "sha256:...",
  "build_id": "example-build-20261121.1",
  "graphs": [],
  "tools": [],
  "contracts": []
}
```

- <a id="wf-manifest-008"></a> **WF-MANIFEST-008:** Every root field shown above is required (`build_id` is optional for local builds) and no unknown root field is allowed in schema `0.1.0-alpha`.
- <a id="wf-manifest-009"></a> **WF-MANIFEST-009:** `graphs` is sorted by `graph_id`, `tools` by `tool_id`, and `contracts` by `contract_id` using ascending Unicode code-point order.
- <a id="wf-manifest-010"></a> **WF-MANIFEST-010:** When present, `build_id` is a stable 3-to-128-character build-pipeline identifier matching `^[A-Za-z0-9][A-Za-z0-9._:-]{2,127}$` for release traceability; it is excluded from `definition_digest` and does not block compatible run resume.
- <a id="wf-manifest-011"></a> **WF-MANIFEST-011:** The manifest MUST contain no secret, credential, absolute source path, hostname, username, generation timestamp, or environment-specific volatile value. `wayfoundry compile` therefore generates `internal/wayfoundrygen/manifest.gen.json` strictly from the base configuration (`config/application.yaml`, `config/models.yaml`, `config/policies.yaml`); environment overlays in `config/environments/<env>.yaml` are validated by `wayfoundry check --environment <env>` and applied at runtime (`wayfoundry run --environment <env>` / `runtime.Open`) without mutating generated files.

### 3.2 Source location

Every graph, executable node, and tool manifest record includes a declaration source object:

```json
{
  "path": "app/tasks/triage_issue/v1/graph.go",
  "start_line": 10,
  "start_column": 1,
  "end_line": 22,
  "end_column": 2,
  "digest": "sha256:..."
}
```

- <a id="wf-manifest-012"></a> **WF-MANIFEST-012:** `path` is repository-relative, slash-separated, Unicode-normalized NFC, and contains no `.` or `..` segment.
- <a id="wf-manifest-013"></a> **WF-MANIFEST-013:** Line and column numbers are one-based and count Unicode scalar values after LF normalization. `end` is exclusive.
- <a id="wf-manifest-014"></a> **WF-MANIFEST-014:** Graph source paths match `app/(orchestrators|tasks|contexts)/<name>/v<major>/graph.go`; tool source paths match `app/tools/<namespace>/<name>/v<major>/tool.go`. Node handlers live in `nodes.go` or optional `.go` files inside the graph package.
- <a id="wf-manifest-015"></a> **WF-MANIFEST-015:** A source-location digest covers the normalized bytes of the identified file.

### 3.3 Graph records

Each graph record contains:

| Field | Meaning |
|---|---|
| `graph_id` | Canonical path-derived definition ID |
| `category` | `orchestrator`, `task`, or `context` |
| `major_version` | Integer directory major |
| `description` | Optional human summary from Go doc comment (excluded from digest) |
| `public_contract` | Versioned major and terminal-outcome behavior |
| `source` | Source location object |
| `input_schema` | Contract ID |
| `state_schema` | Contract ID |
| `output_schema` | Contract ID |
| `entry_node` | Canonical node ID |
| `terminal_nodes` | Sorted unique node IDs |
| `initialization` | Explicit or generated `Input -> State` initialization |
| `nodes` | Explicit executable work records in declaration order |
| `edges` | Authoritative declared connectivity |
| `parallel_groups` | Authoritative parallel region declarations |
| `collections` | Explicit selector/key/item/join region records |
| `loops` | Named headers with maximum admission counts |
| `declared_graphs` | Sorted exact child graph IDs |
| `declared_tools` | Sorted exact tool IDs |
| `declared_models` | Sorted model profile names |
| `limits` | Fully resolved finite limits |
| `recovery` | Checkpoint and resume policy |

- <a id="wf-manifest-016"></a> **WF-MANIFEST-016:** The explicit `initialization`, `nodes`, `edges`, `parallel_groups`, `collections`, and `loops` records are the sole execution authority. Recursive `topology` trees MUST be rejected.
- <a id="wf-manifest-017"></a> **WF-MANIFEST-017:** Work node kinds are `deterministic`, `model`, `subgraph`, `tool`, `artifact`, `router`, `join`, `approval`, `init`, and `finish`. A `subgraph` node MAY record an optional `reducer` source/symbol binding. Model nodes retain prompt source/digest and view/response contract IDs.
- <a id="wf-manifest-018"></a> **WF-MANIFEST-018:** A manifest MUST be self-sufficient for scheduling, capability validation, inspection, and visualization without Go source. The compiler and loader validate references, region boundaries, route exhaustiveness, and bounded cycles.
- <a id="wf-manifest-019"></a> **WF-MANIFEST-019:** `limits` contains integer `wall_clock_ms`, `transitions`, `model_calls`, `tool_calls`, `retries`, and `concurrency`; omitted or unlimited values are forbidden.
- <a id="wf-manifest-020"></a> **WF-MANIFEST-020:** `recovery` is compiler-resolved from the selected durability profile: L1 records `checkpoint_policy: "none"` and `resume_policy: "restart_only"`; L2 records `checkpoint_policy: "node_boundaries"` and `resume_policy: "pinned_definition"`.
- <a id="wf-manifest-033"></a> **WF-MANIFEST-033:** `parallel_groups` MUST record `group_id`, `fork_node`, ordered `branch_entry_nodes`, `join_node`, and `effect_mode`. All categories use isolated branch state with deterministic declaration-order joins.
- <a id="wf-manifest-036"></a> **WF-MANIFEST-036:** Every graph record includes `public_contract` containing `major_version`, `possible_outcomes`, and `outcome_behavior`. Graph outcomes use canonical order `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`.
- <a id="wf-manifest-037"></a> **WF-MANIFEST-037:** `outcome_behavior` contains the canonical string from the `WF-AUTHOR-006` or `WF-AUTHOR-033` table for each value in `possible_outcomes` and no other property.

### 3.4 Tool and target records

Each tool record contains `tool_id`, `major_version`, optional `description`, `public_contract`, `source`, `input_schema`, `output_schema`, `effects`, `resource_scopes`, `approval_required`, `retry_policy`, and optional resolved `target` (recording `base_target_id`, sorted `overrides`, `consistency`, `settle_window_ms`, `max_reconcile_attempts`, `idempotency_keys`, `reconcilable`, and `unverifiable`).

When an application declares shared targets under `app/targets/<name>/target.go`, the manifest root also includes a sorted `targets` array containing each target's `target_id`, optional `description`, `source`, and declared baseline capabilities.

- <a id="wf-manifest-021"></a> **WF-MANIFEST-021:** `effects` uses only `pure`, `read`, `write`, `communicate`, and `destroy`. A `destroy` tool lists both `write` and `destroy` in that order.
- <a id="wf-manifest-022"></a> **WF-MANIFEST-022:** `approval_required` is the conservative compile-time default. Runtime policy may require approval in more cases and may waive it only under `WF-TOOL-009`.
- <a id="wf-manifest-023"></a> **WF-MANIFEST-023:** `resource_scopes` stores declared scope templates with literal segments and named placeholders, never runtime resource values.
- <a id="wf-manifest-024"></a> **WF-MANIFEST-024:** `retry_policy` is `safe_retry`, `idempotency_key`, `reconcile`, or `never_auto_retry`.
- <a id="wf-manifest-038"></a> **WF-MANIFEST-038:** A tool `public_contract` contains `major_version`, `possible_outcomes` (canonical order `ok`, `empty`, `partial`, `failed`, `unknown`), and `outcome_behavior` derived under `WF-AUTHOR-033`.
- <a id="wf-manifest-039"></a> **WF-MANIFEST-039:** `effects` is the complete effect set in canonical order `pure`, `read`, `write`, `communicate`, `destroy`, with absent values omitted; `pure` MUST be the sole value when present; `destroy` MUST include `write`.

### 3.5 Contract records

Each contract record contains `contract_id`, `kind`, `schema_ref`, `version`, and `digest`.

- <a id="wf-manifest-025"></a> **WF-MANIFEST-025:** Contract IDs preserve the complete application/category/name owner path and major (`graph_input`, `graph_state`, `graph_output`, `tool_input`, `tool_output`, `model_view`, `model_response`).
- <a id="wf-manifest-026"></a> **WF-MANIFEST-026:** `schema_ref` is the collision-free URN `urn:wayfoundry:contract:<segments>` derived from `contract_id`. Compiler-emitted contract schemas are self-contained JSON Schema draft 2020-12 documents with no network `$ref` resolution.
- <a id="wf-manifest-027"></a> **WF-MANIFEST-027:** `version` is semantic version and `digest` is SHA-256 over the canonical schema object.

### 3.6 Digests

Wayfoundry 0.1 keeps digests minimal and meaningful:

- <a id="wf-manifest-028"></a> **WF-MANIFEST-028:** `definition_digest` is SHA-256 over the RFC 8785 canonical semantic projection of the manifest: runtime/core/application identities, compiled graph nodes/edges/regions/contracts/prompts/limits/recovery, shared targets, and tool contracts/effects/scopes/retry policies/resolved targets.
- <a id="wf-manifest-029"></a> **WF-MANIFEST-029:** `definition_digest` MUST exclude doc-comment `description` strings, edge `label` values, `build_id`, Go source line/column ranges, and timestamps. Editing a comment or formatting a file never invalidates persisted runs.
- <a id="wf-manifest-031"></a> **WF-MANIFEST-031:** A manifest's own `definition_digest` field is omitted from its hash projection; recursive hashing is forbidden.
- <a id="wf-manifest-035"></a> **WF-MANIFEST-035:** `configuration_digest` is SHA-256 over the resolved, schema-validated, secret-redacted configuration (`application`, optional `models`, optional `policies`, and optional `environment` overlay at runtime; compiled `manifest.gen.json` pins the base configuration so it remains environment-agnostic under `WF-MANIFEST-011`). Secret values never enter the projection; opaque `secret://...` references remain reference strings.

## 4. Event envelope

Every persisted event has this envelope:

```json
{
  "schema_version": "0.1.0-alpha",
  "event_id": "019abf2b-8b51-7abc-8def-0123456789ab",
  "run_id": "019abf2a-e40a-7abc-8def-0123456789ab",
  "sequence": 17,
  "occurred_at": "2026-11-21T22:30:14Z",
  "type": "node.completed",
  "subject": { "kind": "node", "id": "acme/task/triage-issue/v1#classify" },
  "execution": {
    "graph_id": "acme/task/triage-issue/v1",
    "node_id": "acme/task/triage-issue/v1#classify",
    "graph_instance_id": "019abf2a-f000-7abc-8def-0123456789ab",
    "node_attempt_id": "019abf2b-0000-7abc-8def-0123456789ab",
    "attempt": 1
  },
  "data": { "status": "succeeded" },
  "causation_event_id": "019abf2b-7000-7abc-8def-0123456789ab",
  "correlation_id": "019abf2a-e40a-7abc-8def-0123456789ac",
  "redaction": { "classification": "internal", "redacted_fields": [] }
}
```

- <a id="wf-event-002"></a> **WF-EVENT-002:** Required envelope fields are `schema_version`, `event_id`, `run_id`, `sequence`, `occurred_at`, `type`, `subject`, `execution`, `data`, `causation_event_id`, `correlation_id`, and `redaction`. Nullable fields remain present as JSON `null`.
- <a id="wf-event-003"></a> **WF-EVENT-003:** `event_id` and `run_id` are UUIDv7. `sequence` is a positive I-JSON integer beginning at 1 for each run.
- <a id="wf-event-004"></a> **WF-EVENT-004:** Committed sequences for a run are unique, strictly increasing, and gap-free. Causal ordering uses `sequence`, never timestamp or UUID order.
- <a id="wf-event-005"></a> **WF-EVENT-005:** `subject` contains `kind` (`run`, `graph`, `node`, `edge`, `model`, `tool`, `approval`, `effect`, `checkpoint`, `artifact`, or `recovery`) and `id`.
- <a id="wf-event-006"></a> **WF-EVENT-006:** `execution` contains applicable `graph_id`, `node_id`, `tool_id`, `graph_instance_id`, `node_attempt_id`, `model_call_id`, `operation_id`, and enclosing run `attempt`.
- <a id="wf-event-007"></a> **WF-EVENT-007:** `causation_event_id` names the direct causal event in the same run or `null` for the root. `correlation_id` is a caller-supplied UUIDv7 or `null`.
- <a id="wf-event-008"></a> **WF-EVENT-008:** `data` is selected by the envelope's `type` discriminator and MUST validate against that event type's closed payload schema.
- <a id="wf-event-009"></a> **WF-EVENT-009:** `redaction` contains `classification` (`public`, `internal`, `confidential`, or `restricted`) and sorted unique JSON Pointer `redacted_fields`.
- <a id="wf-event-010"></a> **WF-EVENT-010:** An event MUST be redacted before persistence. A redacted field never contains a reversible encoding of a secret.

## 5. Canonical event types

The 0.1 event type set is closed (27 types):

```text
run.created                         run.started
run.status_changed                  run.completed
graph.started                       graph.completed
node.ready                          node.started
node.value_recorded                 node.retry_scheduled
node.completed
edge.traversed
model.started                       model.completed
tool.authorization_decided
approval.requested                  approval.decided
effect.intent_recorded              effect.started
effect.completed                    effect.reconciliation_started
effect.reconciliation_completed
checkpoint.committed                artifact.committed
recovery.started                    recovery.completed
observation.gap
```

- <a id="wf-event-011"></a> **WF-EVENT-011:** Event type names use lower-case dot-separated past-tense facts.
- <a id="wf-event-012"></a> **WF-EVENT-012:** A new event type requires an event-schema minor version. Reinterpreting an existing type or field requires a major version.

### 5.1 Core event data

| Type | Required `data` fields |
|---|---|
| `run.created` | `workflow_id`, `status`, `definition_digest` |
| `run.started` | `attempt_id`, `status` |
| `run.status_changed` | `from`, `to` |
| `run.completed` | `status` |
| `graph.started` | `parent_graph_instance_id` (nullable) |
| `graph.completed` | `status` |
| `node.ready` | `status` |
| `node.started` | `status` |
| `node.value_recorded` | `key`, `kind`, `value_digest` |
| `node.retry_scheduled` | `delay_ms`, `failure` |
| `node.completed` | `status` |
| `edge.traversed` | `on`, `from`, `to`, `edge_id`; `route_key` exactly when `on` is `route` |
| `model.started` | `profile`, `provider`, `provider_model`, `provider_attempt`, prompt/view/response/parameter digests |
| `model.completed` | `status`, profile/provider identity, `provider_attempt`, response contract/digest, `latency_ms`, closed `usage`, nullable `failure` |
| `tool.authorization_decided` | decision, policy/rule/principal/action/environment evidence, effects/scopes, nullable approval, reason, nullable failure |
| `approval.requested` | `status`, `binding_digest`, argument/preview/policy digests, rule, expiry, requesting principal |
| `approval.decided` | status/source, `binding_digest`, nullable resume/principal/policy/rule evidence, reason |
| `effect.intent_recorded` | `arguments_digest`, `approval_id` (nullable) |
| `effect.started` | `operation_attempt`, `effects`, `authorization` |
| `effect.completed` | `operation_attempt`, `outcome_id`, `status` |
| `effect.reconciliation_started` | `reconciliation_attempt` |
| `effect.reconciliation_completed` | `status` (`completed`, `absent`, `pending`, or `unknown`; optional `outcome_id`, `reason`, `failure`) |
| `checkpoint.committed` | `checkpoint_id`, `run_status` |
| `artifact.committed` | `artifact_id`, `version`, `digest` |
| `recovery.started` | `recovery_id`, `owner_epoch` |
| `recovery.completed` | `recovery_id`, `status` |
| `observation.gap` | `scope`, `from_external_position`, `to_external_position`, `reason`, `permanent` |

- <a id="wf-event-013"></a> **WF-EVENT-013:** Minimum fields are always present. `node.value_recorded` exposes only key, kind (`clock` or `random`), and digest, never raw sensitive values. `edge.traversed` reproduces the selected manifest edge's `on`, `from`, `to`, `edge_id`, and `route_key` when `on` is `route`.
- <a id="wf-event-014"></a> **WF-EVENT-014:** An outcome digest is computed from the validated outcome before redaction and exposed only subject to policy.
- <a id="wf-event-015"></a> **WF-EVENT-015:** `observation.gap` records missing external observer evidence while occupying one normal gap-free Wayfoundry sequence number.
- <a id="wf-event-016"></a> **WF-EVENT-016:** An initial `tool.authorization_decided` MUST precede `effect.intent_recorded`; `effect.intent_recorded` MUST precede approval request or effect start. When approval is required, `approval.decided: approved` MUST be followed by a fresh allowed `tool.authorization_decided` before `effect.started`.

## 6. State machines

### 6.1 Run status

| From | To |
|---|---|
| `queued` | `running`, `cancelled`, `failed` |
| `running` | `waiting_approval`, `suspended`, `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`, `cancelled` |
| `waiting_approval` | `running`, `suspended`, `failed`, `outcome_unknown`, `cancelled` |
| `suspended` | `queued`, `failed`, `outcome_unknown`, `cancelled` |

- <a id="wf-event-017"></a> **WF-EVENT-017:** Every run-status change emits `run.status_changed` in the same transaction as the materialized status. Terminal change is followed by one `run.completed`.
- <a id="wf-event-018"></a> **WF-EVENT-018:** Recovery resume transitions `suspended -> queued`; the normal scheduler transitions `queued -> running`. Restoring ownership of a `waiting_approval` run preserves that business status.
- <a id="wf-event-019"></a> **WF-EVENT-019:** `cancelled` says the runtime stopped pursuing the run. If an already-started external effect remains uncertain, the terminal status MUST be `outcome_unknown` or `partially_completed`.

### 6.2 Node status

| From | To |
|---|---|
| `pending` | `ready`, `skipped`, `cancelled` |
| `ready` | `running`, `cancelled` |
| `running` | `waiting_approval`, `ready` (retry), `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`, `cancelled` |
| `waiting_approval` | `running`, `failed`, `outcome_unknown`, `cancelled` |

- <a id="wf-event-020"></a> **WF-EVENT-020:** A retry creates a new `node_attempt_id` rather than reopening a completed attempt.
- <a id="wf-event-021"></a> **WF-EVENT-021:** `skipped` is legal only for work on a declared route not selected by a router. Cancelled, failed, or budget-exhausted work records its actual terminal status.

### 6.3 Approval status

`pending` may transition once to `approved`, `rejected`, `expired`, or `cancelled`; all are terminal.

- <a id="wf-event-022"></a> **WF-EVENT-022:** An approval decision is compare-and-swap from `pending`. Competing decisions receive `conflict` and do not emit `approval.decided`.
- <a id="wf-event-023"></a> **WF-EVENT-023:** An approval record is immutable once decided and is never reopened.

## 7. Projections and inspection

- <a id="wf-inspect-002"></a> **WF-INSPECT-002:** The runtime MUST maintain or derive: run summary, graph-instance tree, node-attempt history, traversed-edge history, operation/effect ledger, approval ledger, artifact index, budget counters, and current ready/waiting sets.
- <a id="wf-inspect-003"></a> **WF-INSPECT-003:** A projection records the highest applied sequence. Reapplying the same event is a no-op; skipping a sequence or applying a conflicting event is an error.
- <a id="wf-inspect-004"></a> **WF-INSPECT-004:** A projection MUST be rebuildable from sequence 1 and match the online materialized view.
- <a id="wf-inspect-006"></a> **WF-INSPECT-006:** Inspection output contains `schema_version`, run/definition pins, `as_of_sequence`, status, graph tree, nodes, edges, effects, approvals, artifacts, budgets, warnings, and redaction summary.
- <a id="wf-inspect-007"></a> **WF-INSPECT-007:** Current status is a projection, not a replacement for event history.
- <a id="wf-inspect-008"></a> **WF-INSPECT-008:** `events RUN_ID --after N` returns events with sequence greater than `N` in ascending sequence order.
- <a id="wf-inspect-009"></a> **WF-INSPECT-009:** Access is authorized for the run and independently for sensitive event fields and artifacts.
- <a id="wf-inspect-011"></a> **WF-INSPECT-011:** Filtering is applied after authorization and preserves original `sequence` numbers without renumbering.
- <a id="wf-inspect-012"></a> **WF-INSPECT-012:** Retention loss MUST be reported explicitly with the earliest available sequence and policy reason rather than appearing as an empty result.

## 8. Definition and execution visualization

`wayfoundry graph GRAPH_ID` renders the manifest definition; adding `--run RUN_ID` overlays execution.

- <a id="wf-visual-001"></a> **WF-VISUAL-001:** JSON is the lossless visualization input. DOT and Mermaid are deterministic derived formats including stable IDs.
- <a id="wf-visual-002"></a> **WF-VISUAL-002:** Nodes are grouped by graph instance and category. Subgraph-call nodes link to the child definition; tool nodes show effect badges; approval gates, routers, and joins have distinct semantic kinds independent of color.
- <a id="wf-visual-003"></a> **WF-VISUAL-003:** A run overlay distinguishes pending, ready, running, waiting approval, succeeded, empty, failed, partially completed, skipped, cancelled, and unknown using text or shape in addition to color.
- <a id="wf-visual-004"></a> **WF-VISUAL-004:** Traversed edges display traversal count and first/last sequence. Current execution location shows every ready, running, and waiting node.
- <a id="wf-visual-006"></a> **WF-VISUAL-006:** Source links use manifest source maps and repository-relative paths rather than synthesizing paths from IDs.
- <a id="wf-visual-007"></a> **WF-VISUAL-007:** Sensitive values are omitted by default in tooltips and exported diagrams under the same redaction rules as JSON inspection.
- <a id="wf-visual-008"></a> **WF-VISUAL-008:** Layout coordinates are not part of the canonical manifest or `definition_digest`.
