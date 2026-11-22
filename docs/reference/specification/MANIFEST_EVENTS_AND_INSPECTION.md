---
title: Manifest, events, and inspection
status: draft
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

The manifest describes what **can** happen. Events describe what **did** happen or what is known not to be observable. Inspection joins the two without re-evaluating application source.

- <a id="wf-manifest-001"></a> **WF-MANIFEST-001:** The generated application manifest is the runtime authority for definition identity, topology, contracts, bindings, effects, limits, and source mapping.
- <a id="wf-event-001"></a> **WF-EVENT-001:** A committed event is immutable. Corrections are later events; storage MUST NOT edit or renumber an existing event.
- <a id="wf-inspect-001"></a> **WF-INSPECT-001:** An inspector MUST derive its result from a pinned manifest, canonical events, and authorized artifact metadata. It MUST NOT execute graph code or infer topology from logs.

## 2. Canonical JSON rules

- <a id="wf-manifest-002"></a> **WF-MANIFEST-002:** Manifest, event, contract, and inspection JSON MUST be UTF-8 and conform to JSON Schema draft 2020-12 schemas published with the runtime specification version.
- <a id="wf-manifest-003"></a> **WF-MANIFEST-003:** Producers MUST reject duplicate object keys, invalid UTF-8, non-finite numbers, integer overflow, lone surrogate code points, and unknown fields where a schema sets `additionalProperties: false`.
- <a id="wf-manifest-004"></a> **WF-MANIFEST-004:** Canonical encoding follows RFC 8785 JSON Canonicalization Scheme. Every integer that can enter canonical JSON MUST be in the inclusive I-JSON interoperable range `-(2^53-1)..(2^53-1)` (`-9007199254740991..9007199254740991`); non-negative machine counters use the shared `ijson_uint` schema with maximum `9007199254740991`. Producers MUST reject an out-of-range integer before hashing rather than round it, encode it as a different number, or apply arbitrary-precision non-RFC-8785 behavior. A narrower contract range wins. A SHA-256 value is encoded as lower-case `sha256:<64 hex characters>`.
- <a id="wf-manifest-005"></a> **WF-MANIFEST-005:** Arrays whose order has semantics retain that order. Set-like arrays MUST be sorted by their canonical scalar or identity key and contain no duplicates.
- <a id="wf-manifest-006"></a> **WF-MANIFEST-006:** All timestamps are RFC 3339 strings normalized to UTC with `Z`; fractional seconds, when present, MUST omit trailing zeroes. For example, both `2026-11-21T22:30:14Z` and `2026-11-21T22:30:14.123456Z` are canonical. Timestamps never establish causal ordering.
- <a id="wf-manifest-007"></a> **WF-MANIFEST-007:** Schema version is a required string. A reader MUST reject an unsupported major schema version and MUST reject unknown fields unless that schema explicitly defines an extension location.

## 3. Application manifest

### 3.1 Root document

The generated file `internal/wayfoundrygen/manifest.gen.json` has exactly these root fields:

```json
{
  "schema_version": "0.1.0-draft",
  "runtime_spec_version": "0.1.0-draft",
  "core_spec_version": "1.0.0",
  "core_source_commit": "66aeb8342ca2aa459479de80969793dfd946c2e0",
  "application_id": "acme",
  "definition_digest": "sha256:...",
  "source_digest": "sha256:...",
  "prompt_digest": "sha256:...",
  "configuration_digest": "sha256:...",
  "build_id": "example-build-20261121.1",
  "graphs": [],
  "tools": [],
  "contracts": [],
  "requirement_refs": ["WF-MANIFEST-001"]
}
```

- <a id="wf-manifest-008"></a> **WF-MANIFEST-008:** Every root field shown above is required and no other root field is allowed in schema `0.1.0-draft`.
- <a id="wf-manifest-009"></a> **WF-MANIFEST-009:** `graphs` is sorted by `graph_id`, `tools` by `tool_id`, and `contracts` by `contract_id` using ascending Unicode code-point order.
- <a id="wf-manifest-010"></a> **WF-MANIFEST-010:** `build_id` is a stable 3-to-128-character build-pipeline identifier matching `^[A-Za-z0-9][A-Za-z0-9._:-]{2,127}$`. It MUST identify immutable release metadata containing compiler version, exact Go toolchain, locked module graph digest, generated-registry digest, schema version, and enabled capabilities; it need not itself be a digest.
- <a id="wf-manifest-011"></a> **WF-MANIFEST-011:** The manifest MUST contain no secret, credential, absolute source path, hostname, username, generation timestamp, or environment-specific volatile value.

### 3.2 Source location

Every graph, executable node, and tool manifest record includes a declaration source object. Edge and contract ranges, plus topology-only handlers such as call mergers, `ForEach` selectors/keys, and repeat predicates, remain available in `source_map.gen.json` because their closed manifest records do not contain `source`:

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
- <a id="wf-manifest-014"></a> **WF-MANIFEST-014:** Graph source paths match `app/(orchestrators|tasks|contexts)/<name>/v<major>/graph.go`; tool source paths match `app/tools/<namespace>/<name>/v<major>/tool.go`.
- <a id="wf-manifest-015"></a> **WF-MANIFEST-015:** A source-location digest covers the normalized bytes of the identified complete file, not merely the indicated range.

### 3.3 Graph records

Each graph record contains exactly:

| Field | Meaning |
|---|---|
| `graph_id` | Canonical path-derived definition ID |
| `category` | `orchestrator`, `task`, or `context` |
| `major_version` | Integer directory major |
| `description` | Normalized `public_contract.purpose` followed by one ASCII period |
| `public_contract` | Versioned purpose, semantics, and terminal-outcome behavior |
| `source` | Source location object |
| `input_schema` | Contract ID |
| `state_schema` | Contract ID |
| `output_schema` | Contract ID |
| `entry_node` | Canonical node ID |
| `terminal_nodes` | Sorted unique node IDs |
| `topology` | Closed recursive execution structure compiled from the `flow` declaration |
| `nodes` | Derived topology-order executable-node projection |
| `edges` | Derived topology-order visualization-edge projection |
| `parallel_groups` | Derived topology-order parallel visualization projection |
| `declared_graphs` | Sorted exact child graph IDs |
| `declared_tools` | Sorted exact tool IDs |
| `declared_models` | Sorted model profile names |
| `limits` | Fully resolved finite limits |
| `recovery` | Checkpoint and resume policy |

- <a id="wf-manifest-016"></a> **WF-MANIFEST-016:** `topology` is the authoritative closed recursive structure. It uses exactly the variants below; a compiler MUST NOT encode a combinator only as inferred flat edges. Every referenced graph, executable node, and non-executable handler is exact-major, belongs to the enclosing definition where applicable, and has a source-map entry. Array order is declaration order and therefore semantic.

| `kind` | Required fields and meaning |
|---|---|
| `init` | `mode: generated` plus ordered `mappings[{input_field,state_field}]`, or `mode: explicit` plus executable `node` |
| `node` | Executable `node` for one ordinary handler |
| `seq` | Nonempty recursive `elements` |
| `switch` | Executable `router`, one or more ordered `cases[{key,branch}]`, and recursive `default` |
| `par` | Two or more recursive `branches`, executable `join`, and `effect_mode` |
| `foreach` | Topology-only `selector`, executable `item`, topology-only `key`, executable `join`, and `effect_mode` |
| `repeat` | Recursive `body`, topology-only `predicate`, and literal `max` in `1..256` |
| `call` | Executable mapper/call `mapper`, exact child graph `child`, and topology-only `merge` handler |
| `approve` | Executable approval `node` |
| `finish` | Executable finish `node` |

The top-level structure is a `seq` whose first element is exactly one `init`. A generated initializer is boundary mapping and is not a node or transition; an explicit initializer is. `merge`, `selector`, `key`, and `predicate` use stable handler IDs but do not appear in `nodes` merely for having source. `effect_mode` is `pure_or_read` or `declared_independent` and has the WF-DSL-011 meaning.

- <a id="wf-manifest-017"></a> **WF-MANIFEST-017:** `nodes`, `edges`, `entry_node`, `terminal_nodes`, and `parallel_groups` are deterministic projections of `topology`, never a second execution definition. A non-model node record contains exactly `node_id`, `kind`, `description`, `source`, and the applicable optional `uses_graph` or `uses_tool`. A model node contains exactly those common fields plus `uses_model`, `prompt_source`, `model_view_schema`, and `model_response_schema`; `prompt_source` is the complete conventional prompt file range and file digest, and the two schema IDs resolve to `model_view` and `model_response` contract records owned by that node. `kind` is `deterministic`, `model`, `subgraph`, `tool`, `artifact`, `router`, `join`, or `approval`. `description` is derived exactly by WF-FILE-011. Nodes appear in their WF-AUTHOR-050 executable-ordinal order. An edge contains exactly `edge_id`, `from`, `to`, `on`, optional `route_key`, and optional safe `label`. The closed `on` vocabulary is `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`, `approved`, `route`, or `default`. Edge IDs are derived only by WF-NAME-009. A route key MUST NOT be misrepresented as an outcome such as `empty`.

The flat projection is computed with this closed recursive algorithm. Each topology value returns ordered entry nodes and ordered normal-exit nodes while appending its internal edges:

1. An explicit `init`, ordinary `node`, `call`, `approve`, or `finish` has its one executable node as its entry. Every form except `finish` also returns that node as a normal exit. Generated `init` has no entry or exit.
2. A `seq` visits elements left to right. It connects every normal exit of the preceding nonempty element to every entry of the next nonempty element, then returns the first entries and last normal exits. The connection is `approved` when the source node is an approval and otherwise `succeeded`.
3. A `switch` uses its router as the sole entry. In case source order it appends one `route` edge from the router to the case branch's sole entry with the literal `route_key`, then one `default` edge to the default branch's sole entry. It returns the concatenated normal exits of cases followed by default. A case/default whose first executable frontier is not exactly one node is invalid; authors place a named deterministic node before nested fan-out.
4. A `par` returns every branch entry in declaration order as its entries. Each branch must have exactly one entry. After projecting a branch, the compiler appends branch-exit-to-join edges in branch order and canonical outcome order `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`, including only outcomes its closed analysis says the join can receive. The join is the region's sole normal exit. Branch completion timing never changes this order.
5. A `foreach` returns item then join as its possible entries: item is selected for a nonempty collection and join for an empty collection. It appends item-to-join edges in the same canonical receiveable-outcome order as `par`; dynamic item multiplicity and stable keys remain in recursive topology and run events rather than synthetic flat nodes or self-edges. The join is its sole normal exit.
6. A `repeat` returns its body's entries. It appends a `succeeded` loop edge from every body normal exit to every body entry after the body's internal edges. It also returns those body exits so an enclosing sequence can append the false-predicate exit edge. The recursive `predicate` and `max`, not the flat edge label, govern execution.
7. `terminal_nodes` is the topology-order list of executable nodes left with no normal successor after the whole root projection; every successful path still ends at `finish`. The required `entry_node` is the sole first executable node after root initialization. A graph whose root executable frontier contains zero or multiple nodes is invalid; begin it with one named node before fan-out.

Edges are appended at the step that creates them, in the exact orders above; a cross-element sequence edge is appended before the destination element's internal edges. Duplicate `(from,to,on,route_key)` records are retained when they represent distinct structural possibilities and receive WF-NAME-009 collision suffixes. `succeeded` connects ordinary continuation or loop work; `empty`, `failed`, `partially_completed`, and `outcome_unknown` appear only on `par` or `foreach` branch-to-join projections. A rejected, expired, or cancelled approval is terminal and therefore has no projected successor. The compiler and loader recompute this projection byte-for-byte and reject any mismatch.
- <a id="wf-manifest-018"></a> **WF-MANIFEST-018:** A graph record MUST be self-sufficient for execution, topology visualization, category validation, and expansion of every combinator without loading Go source. The compiler and loader MUST reject disagreement between recursive topology and any derived node, edge, entry, terminal, or parallel projection.
- <a id="wf-manifest-019"></a> **WF-MANIFEST-019:** `limits` contains exactly integer `wall_clock_ms`, `transitions`, `model_calls`, `tool_calls`, `retries`, and `concurrency`; omitted or unlimited values are forbidden. State, value, collection, and event-size ceilings remain pinned in resolved configuration and run records.
- <a id="wf-manifest-020"></a> **WF-MANIFEST-020:** `recovery` is compiler-resolved from the selected durability profile and is not author-configurable in 0.1. L1 records exactly `checkpoint_policy: "none"` plus `resume_policy: "restart_only"`. L2 records exactly `checkpoint_policy: "node_boundaries"` plus `resume_policy: "pinned_definition"`; `node_boundaries` includes every required external-effect, durable-wait, and successor-making node checkpoint. Any other pair is invalid.
- <a id="wf-manifest-033"></a> **WF-MANIFEST-033:** `parallel_groups` is a required derived array, empty when the graph has no `par` region. Records appear by the join node's WF-AUTHOR-050 ordinal. Each contains exactly `group_id`, ordered `branch_entry_nodes`, `join_node`, and `effect_mode`, copied from the matching recursive `par`. `group_id` is exactly `<graph_id>#parallel/p<join_topology_ordinal>` with the unsigned ordinal in base 10 and no leading zero except `0`; it is not authored. `branch_entry_nodes` contains the one required entry of each branch in declaration order. `effect_mode` is `pure_or_read` or `declared_independent`; the latter records the `IndependentEffects` assertion required by WF-DSL-011. A viewer MAY use the projection for layout but MUST treat `topology` as authoritative and MUST reject disagreement rather than guessing parallel semantics from edge shape.
- <a id="wf-manifest-036"></a> **WF-MANIFEST-036:** Every graph record includes `public_contract`, a closed object containing exactly integer `major_version`, string `purpose`, string `semantics`, array `possible_outcomes`, and object `outcome_behavior`. Major, purpose, semantics, and possible outcomes are derived under WF-AUTHOR-005, WF-AUTHOR-006, and WF-AUTHOR-049. Its major MUST equal the graph record and ID. The graph record's `description` is exactly `public_contract.purpose` followed by one ASCII period; it does not include semantics or the `Graph:` marker. Graph outcomes use canonical order `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`; the list contains only compiler-resolved possibilities.
- <a id="wf-manifest-037"></a> **WF-MANIFEST-037:** `outcome_behavior` contains exactly one bounded canonical string from the applicable WF-AUTHOR-006 or WF-AUTHOR-033 table for each value in `possible_outcomes` and no other property. The outcome set and fixed status meanings are semantic input to the definition digest; application source MUST NOT restate or override them.

### 3.4 Tool records

Each tool record contains exactly `tool_id`, `tool_definition_digest`, `major_version`, `description`, `public_contract`, `source`, `input_schema`, `output_schema`, `effects`, `resource_scopes`, `approval_required`, and `retry_policy`.

- <a id="wf-manifest-021"></a> **WF-MANIFEST-021:** `effects` uses only `pure`, `read`, `write`, `communicate`, and `destroy`. A `destroy` tool lists both `write` and `destroy` in that order.
- <a id="wf-manifest-022"></a> **WF-MANIFEST-022:** `approval_required` is the conservative compile-time default. Runtime policy may require approval in more cases and may waive it only under WF-TOOL-009; the manifest is not an authorization grant.
- <a id="wf-manifest-023"></a> **WF-MANIFEST-023:** `resource_scopes` stores the declared scope templates, preserving literal segments and named placeholders but never containing runtime resource values.
- <a id="wf-manifest-024"></a> **WF-MANIFEST-024:** `retry_policy` is `safe_retry`, `idempotency_key`, `reconcile`, or `never_auto_retry`. The compiler separately verifies the source declaration required by the selected policy. `tool_definition_digest` is SHA-256 over the RFC 8785 object containing exactly `tool_id`, `major_version`, `public_contract`, `input_contract` (`contract_id` and resolved contract `digest`), `output_contract` (the same two fields), `effects`, `resource_scopes`, `approval_required`, and `retry_policy`. Description, source, and the digest field itself are excluded. This is the tool digest bound into operations and approvals.
- <a id="wf-manifest-038"></a> **WF-MANIFEST-038:** A tool `public_contract` has the same closed fields and derivation as WF-MANIFEST-036 and WF-MANIFEST-037, using canonical outcome order `ok`, `empty`, `partial`, `failed`, `unknown` and WF-AUTHOR-033 analysis. Its `major_version` is path-derived and MUST match the tool ID. The tool record's `description` is exactly `public_contract.purpose` followed by one ASCII period; it does not include semantics or the `Tool:` marker. A tool record whose compiler-resolved outcomes do not conservatively cover its statically reachable outcome constructors and crash-window uncertainty is invalid.
- <a id="wf-manifest-039"></a> **WF-MANIFEST-039:** `effects` is the complete effect set. Its canonical order is `pure`, `read`, `write`, `communicate`, `destroy`, with absent values omitted; `pure` MUST be the sole value when present; `destroy` MUST be accompanied by `write`; `communicate` MAY be accompanied by other non-pure effects. This exact order is used in manifests, policies, operations, approvals, events, outcomes, projections, and digests. The profile spellings `communicate` and `destroy` map to core `external-communication` and `destructive` respectively.

### 3.5 Contract records

Each contract record contains exactly `contract_id`, `kind`, `schema_ref`, `version`, and `digest`.

- <a id="wf-manifest-025"></a> **WF-MANIFEST-025:** `contract_id` is `<application_id>/contract/<owner-path>/<role>/v<major>`. `kind` is `graph_input`, `graph_state`, `graph_output`, `tool_input`, `tool_output`, `model_view`, or `model_response`; it determines the role and permitted owner. The owner path is the complete canonical definition path between the application ID and version, including its category: graph `<application_id>/<category>/<name>/v<major>` uses `<category>/<name>`, and tool `<application_id>/tool/<namespace>/<name>/v<major>` uses `tool/<namespace>/<name>`. Graph and tool contracts append their `input`/`state`/`output` role. A model node named `<node>` in a graph appends the node's canonical kebab-case name and `view` or `response` to that graph owner path. For example, `acme/context/evidence-search/v1` uses `acme/contract/context/evidence-search/input/v1`, while `acme/tool/search/code/v1` uses `acme/contract/tool/search/code/input/v1`. Removing a category or joining adjacent path segments is invalid because it can collide with another legal owner.
- <a id="wf-manifest-026"></a> **WF-MANIFEST-026:** `schema_ref` is the collision-free URN obtained from `contract_id`: remove its literal `contract` segment, preserve every other canonical path segment and its boundaries, join those segments with `:`, and prefix `urn:wayfoundry:contract:`. Thus `acme/contract/tool/search/code/input/v1` becomes `urn:wayfoundry:contract:acme:tool:search:code:input:v1`. The generated registry resolves that URN to one closed JSON Schema draft 2020-12 document; network retrieval at compile or run time is forbidden. Every compiler-emitted application contract schema MUST use that URN as its `$id` and MUST be self-contained: `$ref` values may use only same-document fragments such as `#/$defs/...`. Shared runtime-shaped values, including artifact references, are copied into the application schema's `$defs` so a transitive shared-schema change cannot escape the contract digest.
- <a id="wf-manifest-027"></a> **WF-MANIFEST-027:** `version` is semantic version and `digest` is computed over the resolved canonical schema object. The runtime MUST resolve the reference and verify the digest before execution.

### 3.6 Digests

- <a id="wf-manifest-028"></a> **WF-MANIFEST-028:** `definition_digest` is SHA-256 over a canonical projection containing `runtime_spec_version`, pinned core version/commit, application ID, graph semantics, contract schemas, prompt digests, tool semantics, resolved defaults, and policy/model profile binding digests.
- <a id="wf-manifest-029"></a> **WF-MANIFEST-029:** The definition projection excludes display descriptions, source ranges, handler-body bytes, `source_digest`, `build_id`, and all timestamps. A change to compiled topology, contracts, bindings, prompts, resolved limits, recovery policy, authorization/effect semantics, or output semantics MUST affect the definition digest. A handler-body or other semantic Go-source change that leaves that compiled model unchanged MAY leave the definition digest unchanged, but it MUST affect `source_digest` and the immutable `build_id`; compatibility checks require those independent pins and MUST NOT treat a matching definition digest as proof of matching executable code.
- <a id="wf-manifest-030"></a> **WF-MANIFEST-030:** `source_digest` is SHA-256 over tuples of canonical path and normalized semantic Go source bytes sorted by path. Prompts and generated output are excluded.
- <a id="wf-manifest-031"></a> **WF-MANIFEST-031:** A manifest's own `definition_digest` and `source_digest` fields are omitted from their respective hash projections; recursive hashing is forbidden. `build_id` is assigned by the immutable build pipeline and is not self-hashed.
- <a id="wf-manifest-032"></a> **WF-MANIFEST-032:** A compiler MUST expose a deterministic command that explains which canonical projection fields changed between two manifests.
- <a id="wf-manifest-034"></a> **WF-MANIFEST-034:** `prompt_digest` is SHA-256 over canonical prompt paths and normalized prompt bytes sorted by path. An application with no prompts uses the digest of the empty canonical sequence.
- <a id="wf-manifest-035"></a> **WF-MANIFEST-035:** `configuration_digest` is SHA-256 over the fully resolved, schema-validated, secret-redacted configuration, including model and policy binding digests but never resolved secret material. It is the configuration pin used for run compatibility.

All four digest projections use the same exact framing: construct the JSON value described below, encode it with RFC 8785, hash those bytes with SHA-256, and prefix the lower-case hexadecimal result with `sha256:`. There is no newline, platform path separator, length prefix, or implementation-defined serialization outside that canonical JSON value.

- `source_digest` hashes an array sorted by `path`; each element is exactly `{"path": <repository-relative path>, "content_digest": <SHA-256 of that file's UTF-8/LF-normalized bytes>}`. It includes every semantic `.go` file below `app/` and excludes prompts, tests, configuration, and generated output.
- `prompt_digest` uses the same array shape and ordering for every required `prompt_<node>.md.tmpl`. The empty application hashes the canonical empty array `[]`.
- `configuration_digest` hashes one object with exactly `application`, `models`, `policies`, and `environment` keys. Values are the fully schema-validated result after the selected environment overlay and allowlisted flag/environment mappings. Secret *values* never enter the object; an unresolved opaque `secret://...` reference remains its canonical reference string. There is no selected overlay key when no environment file exists: `environment` is `{}`.
- `definition_digest` hashes the manifest's semantic projection: root runtime/core/application identities and prompt/configuration digests; each graph with `graph_id`, category, major, `public_contract`, contract IDs, generated initialization mapping, closed `topology`, nodes without description or Go-handler `source` but retaining a model node's prompt source path/digest and view/response contract IDs, edges without display label, parallel groups, declarations, limits, and recovery; each tool with ID and `tool_definition_digest`, major, `public_contract`, contract IDs, effects, scope templates, approval default, and retry policy; and each contract record including its resolved schema digest. Arrays keep the canonical ordering required elsewhere. It excludes root definition/source digests, build ID, requirement references, every display `description`/edge `label`, and every non-prompt source object. Public-contract purpose and semantics are not display descriptions and remain included.

## 4. Event envelope

Every persisted event has exactly this envelope:

```json
{
  "schema_version": "0.1.0-draft",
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
- <a id="wf-event-003"></a> **WF-EVENT-003:** `event_id` and `run_id` are UUIDv7. `sequence` is a positive I-JSON interoperable integer beginning at 1 for each run and no greater than `9007199254740991`.
- <a id="wf-event-004"></a> **WF-EVENT-004:** Committed sequences for a run are unique, strictly increasing, and gap-free. Causal and projection ordering uses `sequence`, never timestamp or UUID lexical order.
- <a id="wf-event-005"></a> **WF-EVENT-005:** `subject` contains exactly `kind` and `id`. Kind is `run`, `graph`, `node`, `edge`, `model`, `tool`, `approval`, `effect`, `checkpoint`, `artifact`, or `recovery`; ID is the corresponding definition or runtime identity.
- <a id="wf-event-006"></a> **WF-EVENT-006:** `execution` is a closed object containing only applicable `graph_id`, `node_id`, `tool_id`, UUIDv7 `graph_instance_id`, UUIDv7 `node_attempt_id`, UUIDv7 `model_call_id`, UUIDv7 `operation_id`, and positive integer `attempt`. It may be empty for a run-level event. `attempt` is the enclosing run-attempt ordinal, beginning at one and remaining constant for every event owned by that run attempt; it is not a node retry, model-provider attempt, or effect-invocation count. Node retries are distinguished by `node_attempt_id`, logical model calls by `model_call_id` plus `data.provider_attempt`, and logical external effects and their retries or reconciliation by `operation_id` plus `data.operation_attempt`.
- <a id="wf-event-007"></a> **WF-EVENT-007:** `causation_event_id` names the direct causal event in the same run or is `null` for the root. `correlation_id` is a caller-supplied UUIDv7 or `null`.
- <a id="wf-event-008"></a> **WF-EVENT-008:** `data` is selected by the envelope's `type` discriminator and MUST validate against that event type's closed payload schema. It MUST contain the fields required by that schema and MAY carry only additional safe evidence fields explicitly named by that schema version; control logic MUST depend only on versioned fields.
- <a id="wf-event-009"></a> **WF-EVENT-009:** `redaction` contains exactly `classification` (`public`, `internal`, `confidential`, or `restricted`) and sorted unique JSON Pointer `redacted_fields`. An empty array means no field was removed; classification still governs access.
- <a id="wf-event-010"></a> **WF-EVENT-010:** An event MUST be redacted before its canonical bytes and digest are committed. A redacted field is omitted or replaced only as its event schema permits; it never contains a reversible encoding of a secret.

## 5. Canonical event types

The 0.1 event type set is closed:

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

- <a id="wf-event-011"></a> **WF-EVENT-011:** Event type names use lower-case dot-separated past-tense facts. Implementations MUST NOT publish command names as facts.
- <a id="wf-event-012"></a> **WF-EVENT-012:** A new event type requires an event-schema minor version. Reinterpreting an existing type or field requires a major version.

### 5.1 Core event data

The fields below are the minimum `data` fields for the draft schemas. Event-specific schemas MAY add safe evidence fields; those additions are versioned and MUST NOT change the meaning of the minimum fields. A referenced `failure` follows the runtime failure schema.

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
| `model.started` | `profile`, `provider`, `provider_model`, `provider_attempt`, prompt source/digest, view contract/digest, response contract/digest, `parameter_digest` |
| `model.completed` | `status`, profile/provider identity, `provider_attempt`, response contract/digest, nullable response/provider-request evidence, `latency_ms`, closed `usage`, nullable `failure` |
| `tool.authorization_decided` | decision, policy/rule/principal/action/environment evidence, effects/scopes, nullable approval, reason, nullable failure |
| `approval.requested` | `status`, `binding_digest`, argument/preview/policy digests, rule, expiry, requesting principal |
| `approval.decided` | status/source, `binding_digest`, nullable resume/principal/policy/rule evidence, reason |
| `effect.intent_recorded` | `arguments_digest`, `approval_id` (nullable) |
| `effect.started` | `operation_attempt`, `effects`, `authorization` |
| `effect.completed` | `operation_attempt`, `outcome_id`, `status` |
| `effect.reconciliation_started` | `reconciliation_attempt` |
| `effect.reconciliation_completed` | `status` |
| `checkpoint.committed` | `checkpoint_id`, `run_status` |
| `artifact.committed` | `artifact_id`, `version`, `digest` |
| `recovery.started` | `recovery_id`, `owner_epoch` |
| `recovery.completed` | `recovery_id`, `status` |
| `observation.gap` | `scope`, `from_external_position`, `to_external_position`, `reason`, `permanent` |

- <a id="wf-event-013"></a> **WF-EVENT-013:** Minimum fields are always present. The event-specific schema determines which evidence fields are optional and which minimum fields accept `null`; producers MUST NOT use omission to make a required fact ambiguous. A public `node.value_recorded` event exposes only its literal key, closed value kind (`clock` or `random`), and digest. The replay value is stored in a separately authorized durable record bound to the run, graph instance, node attempt, key, and digest; a raw sensitive value MUST NOT appear in public event data. An `edge.traversed` payload MUST reproduce the selected manifest edge's `on`, `from`, `to`, and `edge_id`; it MUST include that edge's literal `route_key` exactly when `on` is `route`, so branch selection is reconstructable without private state.
- <a id="wf-event-014"></a> **WF-EVENT-014:** An outcome digest is computed from the complete validated outcome before redaction. Exposing that digest is subject to policy because low-entropy values can be guessed.
- <a id="wf-event-015"></a> **WF-EVENT-015:** `observation.gap` records that an external observer or adapter cannot supply a range of external evidence. It occupies one normal, gap-free Wayfoundry sequence number and MUST NOT be used to disguise a missing Wayfoundry event sequence.
- <a id="wf-event-016"></a> **WF-EVENT-016:** An initial `tool.authorization_decided` MUST precede `effect.intent_recorded`; `effect.intent_recorded` MUST precede approval request or effect start. When approval is required, `approval.decided: approved` MUST be followed by a fresh allowed `tool.authorization_decided` for the same operation and approval before `effect.started`. An effect completion MUST follow an effect start with the same operation ID and `operation_attempt`; operation-attempt values begin at one and are contiguous per operation.

## 6. State machines

### 6.1 Run status

Allowed run transitions are:

| From | To |
|---|---|
| `queued` | `running`, `cancelled`, `failed` |
| `running` | `waiting_approval`, `suspended`, `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`, `cancelled` |
| `waiting_approval` | `running`, `suspended`, `failed`, `outcome_unknown`, `cancelled` |
| `suspended` | `queued`, `failed`, `outcome_unknown`, `cancelled` |

Terminal statuses have no outgoing transition.

- <a id="wf-event-017"></a> **WF-EVENT-017:** Every run-status change emits `run.status_changed` in the same transaction as the materialized status. Terminal change is followed by exactly one `run.completed`.
- <a id="wf-event-018"></a> **WF-EVENT-018:** A business-status recovery resume transitions `suspended -> queued`; the normal scheduler then transitions `queued -> running`. Recovery MUST NOT conceal these transitions. Process and ownership restoration for a run already in `waiting_approval` emits `recovery.started` and `recovery.completed` but does not itself change that business status; only a separate accepted approval command and `run.status_changed` may advance the run.
- <a id="wf-event-019"></a> **WF-EVENT-019:** `cancelled` says the runtime stopped pursuing the run. If an already-started external effect remains uncertain, the terminal status MUST be `outcome_unknown` or `partially_completed`, not `cancelled` alone.

### 6.2 Node status

Allowed node transitions are:

| From | To |
|---|---|
| `pending` | `ready`, `skipped`, `cancelled` |
| `ready` | `running`, `cancelled` |
| `running` | `waiting_approval`, `ready` (retry), `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`, `cancelled` |
| `waiting_approval` | `running`, `failed`, `outcome_unknown`, `cancelled` |

- <a id="wf-event-020"></a> **WF-EVENT-020:** A retry creates a new `node_attempt_id`; it does not move a completed attempt back to ready. The node projection may return to `ready` while retaining every prior attempt.
- <a id="wf-event-021"></a> **WF-EVENT-021:** `skipped` is legal only for a node in a branch not selected by a `Switch`. It is not a graph outcome. A cancelled, failed, or budget-exhausted node records its actual terminal status rather than `skipped`.

### 6.3 Approval status

`pending` may transition once to `approved`, `rejected`, `expired`, `cancelled`, or `superseded`; all are terminal.

- <a id="wf-event-022"></a> **WF-EVENT-022:** An approval decision is compare-and-swap from `pending`. Competing decisions receive `conflict` and do not emit `approval.decided`.
- <a id="wf-event-023"></a> **WF-EVENT-023:** A replacement request marks the prior pending approval `superseded` and creates a new approval ID. An approval record is never reopened.

## 7. Projections and inspection

### 7.1 Required projections

- <a id="wf-inspect-002"></a> **WF-INSPECT-002:** The runtime MUST maintain or reproducibly derive: run summary, graph-instance tree, node-attempt history, traversed-edge history, operation/effect ledger, approval ledger, artifact index, budget counters, and current ready/waiting sets. Each traversed-edge projection record contains the event's exact `edge_id`, `on`, `sequence`, and `traversed_at`, plus `route_key` exactly when `on` is `route`; it MUST reproduce the selected manifest condition rather than substitute a node outcome. Run-attempt results preserve `running`, `suspended`, `succeeded`, `empty`, `failed`, `partially_completed`, `outcome_unknown`, and `cancelled`. A terminal `succeeded` projection contains output and no failure; `empty` contains neither; `failed` and `outcome_unknown` contain failure and no output; `partially_completed` contains failure and MAY contain contract-valid completed output; `cancelled` contains neither output nor failure. A cancellation that leaves an external result uncertain is instead `outcome_unknown` or `partially_completed` under the recovery rules.
- <a id="wf-inspect-003"></a> **WF-INSPECT-003:** A projection records the highest applied sequence. Applying the same event again is a no-op; applying a lower conflicting event or skipping a sequence is an error.
- <a id="wf-inspect-004"></a> **WF-INSPECT-004:** A projection MUST be rebuildable from sequence 1 and MUST produce the same canonical result as the online materialized view.
- <a id="wf-inspect-005"></a> **WF-INSPECT-005:** `wayfoundry inspect RUN_ID --at N` replays through sequence `N` inclusively. It MUST reject `N` beyond the committed head and report an explicit retention gap when required history is unavailable.
- <a id="wf-inspect-006"></a> **WF-INSPECT-006:** Inspection output contains `schema_version`, run/definition/build pins, `as_of_sequence`, status, graph tree, nodes, edges, effects, approvals, artifacts, budgets, warnings, and redaction summary.
- <a id="wf-inspect-007"></a> **WF-INSPECT-007:** Current status is a projection, not a replacement for event history. A store MUST NOT claim historical inspection if it retained only current rows.

### 7.2 Query and stream behavior

- <a id="wf-inspect-008"></a> **WF-INSPECT-008:** `events RUN_ID --after N` returns events with sequence greater than `N` in ascending sequence order. The resume cursor is the last fully received sequence.
- <a id="wf-inspect-009"></a> **WF-INSPECT-009:** Access is authorized for the run and independently for sensitive event fields and artifacts. A caller may receive topology and redacted metadata without receiving protected content.
- <a id="wf-inspect-010"></a> **WF-INSPECT-010:** Pagination tokens are opaque, authenticated, bound to principal/query/snapshot, and expire. They MUST NOT grant access beyond a fresh authorization decision.
- <a id="wf-inspect-011"></a> **WF-INSPECT-011:** Filtering is applied after authorization and before pagination. A filtered stream still reports source `sequence` values and MUST NOT renumber them.
- <a id="wf-inspect-012"></a> **WF-INSPECT-012:** Retention loss MUST be explicit with the earliest available sequence and policy reason. It MUST NOT appear as an empty successful result.

## 8. Definition and execution visualization

`wayfoundry graph GRAPH_ID` renders the manifest definition; adding `--run RUN_ID` overlays execution.

- <a id="wf-visual-001"></a> **WF-VISUAL-001:** JSON is the lossless visualization input. DOT and Mermaid are deterministic derived formats and MUST include stable IDs in machine-readable attributes or comments.
- <a id="wf-visual-002"></a> **WF-VISUAL-002:** Nodes are grouped by graph instance and category. Subgraph-call nodes link to the exact child definition; tool nodes show effect badges; approval gates and joins have distinct semantic kinds independent of color.
- <a id="wf-visual-003"></a> **WF-VISUAL-003:** A run overlay distinguishes at least pending, ready, running, waiting approval, succeeded, empty, failed, partially completed, skipped, cancelled, and unknown. Text or shape MUST carry meaning so color is not the only signal.
- <a id="wf-visual-004"></a> **WF-VISUAL-004:** Traversed edges display traversal count and first/last sequence. The current execution location consists of every ready, running, and waiting node; parallel runs need not have one current node.
- <a id="wf-visual-005"></a> **WF-VISUAL-005:** Historical visualization at sequence `N` uses only events through `N`, retains future definition nodes as not-yet-visited, and clearly labels the projection sequence.
- <a id="wf-visual-006"></a> **WF-VISUAL-006:** Source links use manifest source maps and repository-relative paths. A viewer MUST NOT synthesize file paths from IDs.
- <a id="wf-visual-007"></a> **WF-VISUAL-007:** Sensitive values are omitted by default. Tooltips and exported diagrams are subject to the same authorization/redaction rules as JSON inspection.
- <a id="wf-visual-008"></a> **WF-VISUAL-008:** Layout coordinates are not part of the canonical manifest or definition digest. A visualization may cache layout keyed by definition digest without changing semantics.

## 9. Retention and export

- <a id="wf-inspect-013"></a> **WF-INSPECT-013:** Retention policy separately covers events, checkpoints, operation evidence, approval evidence, artifact metadata, and artifact bytes. Deleting one class MUST leave explicit tombstone metadata where another retained record references it.
- <a id="wf-inspect-014"></a> **WF-INSPECT-014:** A run export contains the pinned manifest, event range, projection, authorized artifact metadata, schema versions, and digests. It MUST state omitted/redacted content and retention gaps.
- <a id="wf-inspect-015"></a> **WF-INSPECT-015:** Import is validation-only in 0.1. An exported run MUST NOT be resumed in a different store merely because it validates.
- <a id="wf-inspect-016"></a> **WF-INSPECT-016:** Export verification MUST validate canonical encodings, event sequence, causation references, state-machine transitions, manifest pins, and all available content digests without executing application code.
