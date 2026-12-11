---
title: Wayfoundry runtime specification
status: draft
audience: runtime implementer
normative: true
requirements:
  - WF-SPEC-001
  - WF-SPEC-006
  - WF-CORE-001
  - WF-GO-001
---

# Wayfoundry runtime specification

## 1. Status and interpretation

This document specifies **Wayfoundry 0.1 draft**, an opinionated, Rails-spirited Go runtime and compiler for durable AI workflow graphs. It is a pre-implementation contract focused on a crisp, single-binary core that makes basic graphs effortless to write, read, run, and inspect.

Profile identity: **`WAYFOUNDRY-RUNTIME 0.1.0-draft`**

The key words **MUST**, **MUST NOT**, **REQUIRED**, **SHOULD**, **SHOULD NOT**, and **MAY** are to be interpreted as described by RFC 2119 and RFC 8174 when, and only when, they appear in capitals.

- <a id="wf-spec-001"></a> **WF-SPEC-001:** An implementation claiming Wayfoundry 0.1 conformance MUST satisfy every requirement in this document and its normative companions, except requirements explicitly marked for an optional capability it does not claim.
- <a id="wf-spec-002"></a> **WF-SPEC-002:** Public behavior not specified here is unspecified. An implementation MUST NOT infer guarantees from examples or explanatory documentation.
- <a id="wf-spec-003"></a> **WF-SPEC-003:** The runtime specification and generated schema version is `0.1.0-draft`. Each generated manifest and persisted run MUST record this version.
- <a id="wf-spec-004"></a> **WF-SPEC-004:** An implementation extension MUST use a namespaced manifest field or separately versioned capability and MUST be ignored only where the enclosing schema explicitly permits extensions.
- <a id="wf-spec-005"></a> **WF-SPEC-005:** An extension MUST NOT weaken category, authorization, approval, redaction, finite-limit, operation-intent, or compatibility requirements while claiming Wayfoundry 0.1 conformance.
- <a id="wf-spec-006"></a> **WF-SPEC-006:** Every compatibility header, capability statement, generated artifact, conformance result, and public build-info response that identifies this profile MUST use the exact identity `WAYFOUNDRY-RUNTIME 0.1.0-draft`. A display name or package version is not a substitute.

Normative companions:

- [Explicit graph execution](GRAPH_EXECUTION.md)
- [Application conventions](APPLICATION_CONVENTIONS.md)
- [Authoring API](AUTHORING_API.md)
- [Core compatibility matrix](CORE_COMPATIBILITY_MATRIX.md)
- [Manifest, events, and inspection](MANIFEST_EVENTS_AND_INSPECTION.md)
- [Persistence and recovery](PERSISTENCE_AND_RECOVERY.md)
- [Glossary](../GLOSSARY.md)

## 2. Compatibility baseline

Wayfoundry is a runtime profile of **AI-HARNESS-ARCH 1.0.0**, pinned to Git commit [`66aeb8342ca2aa459479de80969793dfd946c2e0`](https://github.com/dustinnoe/workflow-harness-architecture/blob/66aeb8342ca2aa459479de80969793dfd946c2e0/docs/architecture/AI_HARNESS_ARCHITECTURE.md). The pinned document is the sole core architecture baseline for this version; a moving branch or tag is not an acceptable substitute.

- <a id="wf-core-001"></a> **WF-CORE-001:** A conforming build MUST record `core_spec_version: "1.0.0"` and `core_source_commit: "66aeb8342ca2aa459479de80969793dfd946c2e0"` in its application manifest.
- <a id="wf-core-002"></a> **WF-CORE-002:** If this profile and the pinned core conflict, the core controls unless this document explicitly identifies and narrows a core variation. Implementations MUST fail conformance checks for an unrecorded variation.
- <a id="wf-core-003"></a> **WF-CORE-003:** The compiler MUST emit a traceability report mapping every normative core obligation to a Wayfoundry requirement, conformance scenario or test, and any explicit narrowing or optional capability not claimed.
- <a id="wf-go-001"></a> **WF-GO-001:** The public source profile targets Go `1.24` or later. The implementation repository MUST pin a supported Go release in its `go.mod` toolchain declaration and release metadata.
- <a id="wf-go-002"></a> **WF-GO-002:** Generated application code MUST be formatted with `gofmt` and MUST pass `go vet` plus the Wayfoundry analyzer.
- <a id="wf-go-003"></a> **WF-GO-003:** Public APIs MUST use Go generics where they preserve contract types. They MUST NOT require reflection, `init` registration, build tags, or source-order side effects in application code.

### 2.1 Core obligation mapping

The authoritative row-level mapping is the [Core compatibility matrix](CORE_COMPATIBILITY_MATRIX.md). It maps each core obligation independently to profile requirements, tests, and any declared limitation; grouped ranges are not evidence of compatibility.

## 3. Design contract

Wayfoundry follows five opinionated design rules:

1. **Convention carries metadata.** Category, version, identifier, and default limits come from directories, names, and framework defaults.
2. **The graph is data before it runs.** A small, statically evaluated Go declaration compiles into one canonical manifest.
3. **Functional core, effectful shell.** Node handlers transform typed state; all external effects cross declared tool or model boundaries.
4. **Finite by default.** Every run has finite time, transition, call, retry, concurrency, and payload limits.
5. **History is a product surface.** The same stable IDs connect source, manifest, events, checkpoints, inspection, and visualization.

- <a id="wf-graph-001"></a> **WF-GRAPH-001:** A graph definition MUST be compilable to a complete manifest without executing application handlers, templates, tools, model clients, network calls, or user-supplied arbitrary code.
- <a id="wf-graph-002"></a> **WF-GRAPH-002:** The compiler MUST reject a graph whose topology, contracts, bindings, limits, or source locations cannot be determined statically.
- <a id="wf-graph-003"></a> **WF-GRAPH-003:** The runtime MUST execute only a generated registry and a manifest whose definition digest matches that registry. It MUST NOT discover graphs or tools dynamically in production.
- <a id="wf-graph-004"></a> **WF-GRAPH-004:** Every executable graph MUST have exactly one category: `orchestrator`, `task`, or `context`.
- <a id="wf-graph-005"></a> **WF-GRAPH-005:** Every graph MUST have one entry node and at least one reachable terminal. All nonterminal paths MUST be statically bounded or declare a finite iteration bound.
- <a id="wf-graph-006"></a> **WF-GRAPH-006:** Unreachable nodes, duplicate IDs, undeclared bindings, ambiguous routes, unjoined parallel branches, and implicit cycles are compile errors.

## 4. Definition identity and versioning

Definition IDs are stable interfaces, not display names.

| Entity | Canonical form | Example |
|---|---|---|
| Application | configured lower-snake slug | `acme` |
| Graph | `<application_id>/<category>/<graph-name>/v<major>` | `acme/task/triage-issue/v1` |
| Node | `<graph_id>#<node_name>` | `acme/task/triage-issue/v1#classify` |
| Tool | `<application_id>/tool/<namespace>/<name>/v<major>` | `acme/tool/github/create-issue/v1` |
| Target | `<application_id>/target/<name>` | `acme/target/stripe` |

Runtime entity IDs (`workflow_id`, `run_id`, `attempt_id`, `graph_instance_id`, `node_attempt_id`, `operation_id`, `approval_id`, `event_id`, and `artifact_id`) are UUIDv7 values.

- <a id="wf-graph-007"></a> **WF-GRAPH-007:** Source directory names MUST determine canonical definition IDs according to [Application conventions](APPLICATION_CONVENTIONS.md). A declaration MUST NOT override its derived ID.
- <a id="wf-graph-008"></a> **WF-GRAPH-008:** A breaking input, output, state, effect, or semantic change MUST create a new major directory. Compatible additions MAY retain the major and MUST change the definition digest.
- <a id="wf-graph-009"></a> **WF-GRAPH-009:** A persisted run MUST remain pinned to its `runtime_spec_version`, `core_source_commit`, `definition_digest`, contract digests, and `configuration_digest`.
- <a id="wf-graph-010"></a> **WF-GRAPH-010:** Display labels and doc-comment descriptions MAY change without changing an ID or `definition_digest`. They MUST NOT be used for joins, recovery, policy lookup, or event correlation.

## 5. Authoring API

The source layout is normative; see [Application conventions](APPLICATION_CONVENTIONS.md) for files and naming rules. The simplest graph is three lines:

```go
// Process one item and project a validated result.
var Graph = flow.Task[Input, State, Output](
    flow.Chain(Prepare, flow.Finish(Present)),
)
```

No application-supplied ID, category, registry call, or repeated node list is needed. The directory, declaration constructor, typed contracts, and symbol references carry that meaning.

### 5.1 Graph constructors and combinators

- <a id="wf-dsl-001"></a> **WF-DSL-001:** The only top-level constructors in 0.1 are `flow.Orchestrator[I,S,O]`, `flow.Task[I,S,O]`, and `flow.ContextGraph[I,S,O]`.
- <a id="wf-dsl-002"></a> **WF-DSL-002:** A graph declaration MUST be a package-level variable named `Graph` initialized by its category constructor. There MUST be exactly one `Graph` declaration per graph directory.
- <a id="wf-dsl-003"></a> **WF-DSL-003:** The compiler MUST support `flow.Chain` and `flow.Edges`, optional `flow.Nodes`, optional `flow.Init`, child `flow.Call` (with optional `.Reduce`), `flow.Router`, `flow.Join`, `flow.Approve`, `flow.Finish`, and declared `flow.Parallel`, `flow.Collection`, and `flow.Loop` regions uniformly across all three categories under `WF-FLOW-001`.
- <a id="wf-dsl-004"></a> **WF-DSL-004:** Optional `Uses`, `Models`, `Limits`, `Init`, `Nodes`, and region declarations (`Parallel`, `Collection`, `Loop`) MAY appear in any order alongside one required `Edges` or `Chain` declaration. Duplicate option blocks and combining `Chain` with `Edges` in the same constructor are invalid.
- <a id="wf-dsl-005"></a> **WF-DSL-005:** Declarations MUST use direct handler/generated references, approved constructors and composite literals, primitive literals, or directly referenced same-file scalar constants. Dynamic topology, arbitrary helpers, environment reads, reflection, and computed graph IDs are forbidden.
- <a id="wf-dsl-006"></a> **WF-DSL-006:** Only `Chain`, `Edges`, and explicit region declarations (`Parallel`, `Collection`) determine sequencing. Optional `Nodes` declaration order MUST NOT create edges. Each graph has exactly one entry node after initialization.
- <a id="wf-dsl-007"></a> **WF-DSL-007:** `Router` nodes in any graph category MUST declare unique literal `Route` keys and exactly one `Default` edge. A router error fails execution.
- <a id="wf-dsl-008"></a> **WF-DSL-008:** `Parallel` regions in any graph category MUST use isolated branch state and a declared `Join` receiving results in declaration order under `WF-FLOW-005`.
- <a id="wf-dsl-009"></a> **WF-DSL-009:** `Collection` regions MUST declare a deterministic selector, stable scalar `Key`, finite `Max`, and `Join`. Validate all keys before starting any item; duplicate keys fail validation. An empty collection proceeds to its join.
- <a id="wf-dsl-010"></a> **WF-DSL-010:** `Loop` declarations MUST name a header and `MaxVisits` in `1..256`. The first header admission counts; retries do not. Counters are graph-instance-wide and cannot reset on another loop. Every cycle MUST cross a bounded header under `WF-FLOW-006`.
- <a id="wf-dsl-011"></a> **WF-DSL-011:** Effectful `Parallel` and `Collection` regions MUST declare `IndependentEffects`. Before concurrent mutation the runtime MUST prove normalized resource scopes pairwise disjoint. This assertion does not authorize effects or waive approval.

### 5.2 Contracts and handler signatures

Each graph directory defines named `Input`, `State`, and `Output` structs in `contract.go`. `State` may embed `Input` directly to avoid duplicating fields.

```go
type Input struct {
    IssueNumber int `json:"issue_number" validate:"gte=1"`
}

type State struct {
    Input
    Issue    *Issue    `json:"issue,omitempty"`
    Decision *Decision `json:"decision,omitempty"`
}

type Output struct {
    Decision Decision `json:"decision"`
}

func LoadContext(ctx flow.NodeContext, state State) (State, error) { /* ... */ }
```

- <a id="wf-contract-001"></a> **WF-CONTRACT-001:** `Input`, `State`, `Output`, and every tool contract MUST be exported, concrete Go structs with JSON field names. Pointer, map, slice, and scalar fields MAY be nested only from schema-supported types.
- <a id="wf-contract-002"></a> **WF-CONTRACT-002:** The compiler MUST generate JSON Schema draft 2020-12 for every contract and MUST reject unsupported, cyclic, ambiguous, or unbounded types.
- <a id="wf-contract-003"></a> **WF-CONTRACT-003:** Unknown JSON fields, duplicate object keys, invalid UTF-8, non-finite numbers, and integer overflow MUST be rejected at every external contract boundary.
- <a id="wf-contract-004"></a> **WF-CONTRACT-004:** JSON object keys MUST be strings; map keys other than strings are forbidden. `any`, functions, channels, unsafe pointers, complex numbers, and custom JSON marshalers are forbidden in contracts.
- <a id="wf-contract-005"></a> **WF-CONTRACT-005:** Required versus optional fields MUST be explicit. A pointer or `wayfoundry.Option[T]` with `omitempty` represents optionality; a value field without `omitempty` represents required input. The compiler MUST reject conflicting tags.
- <a id="wf-contract-006"></a> **WF-CONTRACT-006:** All contract values MUST validate both before a handler receives them and after a handler returns them. Validation failure is `validation` and MUST NOT be retried.
- <a id="wf-contract-007"></a> **WF-CONTRACT-007:** Node handlers have the exact semantic signature `func(flow.NodeContext, State) (State, error)`. Router handlers return `flow.Route`. Join handlers receive `flow.Branches[State]`. Adapter helpers MAY preserve those semantics with generics.
- <a id="wf-contract-008"></a> **WF-CONTRACT-008:** `Input -> State` initialization is generated automatically when `State` embeds `Input` or satisfies the field proof in `WF-AUTHOR-059`; otherwise an explicit `flow.Init` handler is REQUIRED. Every successful path MUST end at an explicit typed `flow.Finish` handler for `State -> Output`; output projection is never inferred.
- <a id="wf-contract-009"></a> **WF-CONTRACT-009:** Every graph and tool public contract MUST record its path-derived major version, compiler-derived possible terminal outcomes, and the profile-defined behavior of each outcome under `WF-AUTHOR-006`, `WF-AUTHOR-033`, and `WF-AUTHOR-049`. Standard Go doc comments populate optional human descriptions without entering `definition_digest`.
- <a id="wf-contract-010"></a> **WF-CONTRACT-010:** A public graph contract consists only of its versioned `Input` and `Output` DTOs plus the declared outcome semantics. Internal `State`, `NodeContext`, child-private execution data, runtime registry/store objects, and adapter-native values are not public contract fields.

### 5.3 State isolation

- <a id="wf-state-001"></a> **WF-STATE-001:** A node receives an immutable logical snapshot. Mutating reference fields after return MUST NOT alter a committed state snapshot.
- <a id="wf-state-002"></a> **WF-STATE-002:** The runtime MUST canonicalize, validate, hash, and durably commit state before scheduling successors.
- <a id="wf-state-003"></a> **WF-STATE-003:** Node handlers MUST be deterministic functions of validated state, compiled declaration semantics, and recorded values obtained through the provided context. Reading process environment, configuration files, wall time, random devices, filesystem, network, or global mutable state directly is forbidden and MUST be caught where statically detectable.
- <a id="wf-state-004"></a> **WF-STATE-004:** Time and randomness needed by deterministic logic MUST come from `NodeContext`; their yielded values MUST be recorded so replay can reproduce the decision.
- <a id="wf-state-005"></a> **WF-STATE-005:** Parallel branches MUST NOT share mutable state. A join MUST explicitly resolve conflicting fields; no last-writer-wins merge exists.
- <a id="wf-state-006"></a> **WF-STATE-006:** Each child graph owns its private state, checkpoints, message history, intermediate candidates, node attempts, and retry counters. None may cross the parent/child contract boundary or be inspected for routing; a parent supplies only validated typed input and consumes only validated typed output and terminal outcome.

## 6. Graph categories

The category matrix is enforced at compile time and again when loading the manifest.

| Caller | May call child graphs | May bind tools | Purpose |
|---|---|---|---|
| Orchestrator | Context, Task | none | route work, coordinate tasks, handle outcomes |
| Context | Context | `pure`, `read` | gather or transform information without mutation |
| Task | Context | explicitly declared effects | perform one bounded unit of work |

- <a id="wf-category-001"></a> **WF-CATEGORY-001:** An orchestrator MUST NOT bind or call a domain tool directly.
- <a id="wf-category-002"></a> **WF-CATEGORY-002:** A context graph MUST NOT call a task or orchestrator and MUST NOT bind `write`, `communicate`, or `destroy` effects.
- <a id="wf-category-003"></a> **WF-CATEGORY-003:** A task MAY call context graphs and declared tools. It MUST NOT call another task or an orchestrator in 0.1; task-to-task composition goes through an orchestrator.
- <a id="wf-category-004"></a> **WF-CATEGORY-004:** Child calls MUST name an exact major definition ID and typed input/output mapping. Runtime selection of arbitrary graph IDs is forbidden.
- <a id="wf-category-005"></a> **WF-CATEGORY-005:** A child graph inherits the parent's remaining budgets and MAY further reduce them. It MUST NOT increase them.
- <a id="wf-category-006"></a> **WF-CATEGORY-006:** A child failure is a typed outcome visible to its caller; it MUST NOT silently complete the parent as successful.

## 7. Tools, effects, and approvals

Tools are typed boundary adapters:

```go
// Create at most one issue in the normalized repository scope.
var Tool = tool.Write[Input, Output](
    Run,
    tool.Scope("github:repository/{repository}/issues"),
    tool.Idempotency(func(in Input) string { return in.Repository + ":" + in.RequestID }),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] { /* ... */ }
```

- <a id="wf-tool-001"></a> **WF-TOOL-001:** The only effect constructors are `tool.Pure`, `tool.Read`, `tool.Write`, `tool.Communicate`, and `tool.Destroy`.
- <a id="wf-tool-002"></a> **WF-TOOL-002:** They map respectively to Wayfoundry profile wire spellings `pure`, `read`, `write`, `communicate`, and `destroy`. For core compatibility, profile `communicate` means core `external-communication`, and profile `destroy` means core `destructive`. A `destroy` tool also declares `write`.
- <a id="wf-tool-003"></a> **WF-TOOL-003:** A tool handler has semantic signature `func(tool.Context, Input) tool.Outcome[Output]`; panics MUST be contained and converted to a `bug` failure without exposing secrets.
- <a id="wf-tool-004"></a> **WF-TOOL-004:** A tool MUST declare at least one literal resource-scope template under `WF-AUTHOR-035`. Runtime expansion MUST produce normalized scopes before authorization, for example `github:repository/acme/widgets/issues`.
- <a id="wf-tool-005"></a> **WF-TOOL-005:** Tool outcome status is exactly `ok`, `empty`, `partial`, `failed`, or `unknown`. `ok` MUST contain output and no failure; `empty` MUST contain neither output nor failure; `partial` MUST contain both usable output and a failure; `failed` and `unknown` MUST contain a failure and no output. `unknown` MUST NOT be automatically retried. A `never_auto_retry` policy MUST set `may_retry_automatically` false, and `safe_retry` is valid only for `pure` or `read` effects.
- <a id="wf-tool-006"></a> **WF-TOOL-006:** Tools MUST return structured failures and artifact references, not log parsing as a control interface.
- <a id="wf-tool-007"></a> **WF-TOOL-007:** A graph may invoke only tool symbols listed by `flow.Uses` and present in its generated manifest. The runtime MUST fail closed if declaration and manifest differ.
- <a id="wf-tool-008"></a> **WF-TOOL-008:** `pure` has no observable dependency or effect. `read` may observe an external system but cannot change it. Misclassification is a conformance and security failure.
- <a id="wf-tool-009"></a> **WF-TOOL-009:** All `write`, `communicate`, and `destroy` operations require approval by default. A policy MAY waive approval only for a named tool, principal class, normalized resource scope, environment, and finite validity interval.
- <a id="wf-tool-010"></a> **WF-TOOL-010:** `destroy` effects MUST always produce a preview or explicit target list before approval; a policy MUST NOT grant an unbounded wildcard scope.
- <a id="wf-tool-011"></a> **WF-TOOL-011:** Every non-pure invocation MUST use the durable operation protocol in [Persistence and recovery](PERSISTENCE_AND_RECOVERY.md). A handler MUST receive a stable `operation_id` and, when declared, stable idempotency key across recovery.
- <a id="wf-tool-012"></a> **WF-TOOL-012:** Retry policy is one of `safe_retry`, `idempotency_key`, `reconcile`, or `never_auto_retry`. A mutating tool defaults to `never_auto_retry` unless its declaration proves another policy.
- <a id="wf-tool-013"></a> **WF-TOOL-013:** `pure` is exclusive. Every tool MUST declare all applicable effects; `destroy` always includes `write`, and `communicate` MAY combine with `read`, `write`, or `destroy`. Every serialized effect set uses canonical order `pure`, `read`, `write`, `communicate`, `destroy`, with absent values omitted. Authorization, approval, category checks, recovery, and inspection use the complete effect set and fail closed on an omitted, reordered, or inconsistent effect.

### 7.1 Authorization

- <a id="wf-security-001"></a> **WF-SECURITY-001:** Authorization MUST evaluate the authenticated principal ID and class, graph and tool IDs, the complete effect set, every normalized resource scope, environment, requested action (`invoke` or `approve`), and current policy digest before an effect begins or an approval decision is accepted. In `policies.yaml`, scope rules match exact normalized scopes or bounded single-segment wildcards (`*` matching one nonempty segment, e.g. `github:repository/acme/*/issues`); unbounded wildcards are forbidden on `destroy`.
- <a id="wf-security-002"></a> **WF-SECURITY-002:** In `production`, `config/policies.yaml` is required and missing, invalid, expired, or unavailable policy information MUST deny the operation. In `development` and `test`, omitting `config/policies.yaml` activates the safe local default: `pure` and `read` tools are permitted for local operators, while `write`, `communicate`, and `destroy` still require explicit approval or a policy rule. Rule IDs are globally unique across authorization grants and approval rules. `policy_digest` is SHA-256 over the canonical resolved policy object.
- <a id="wf-security-003"></a> **WF-SECURITY-003:** Every tool authorization evaluation MUST emit `tool.authorization_decided` with decision, policy digest, matched grant rule ID (or `null` for default denial), authenticated principal reference, action, environment, complete effects and normalized scopes, nullable approval ID, redacted reason, and a structured failure only for denial.
- <a id="wf-security-004"></a> **WF-SECURITY-004:** Secret material MUST be delivered only through opaque secret references in the execution context. It MUST NOT appear in source, prompts, manifests, state, events, normal tool inputs or results, artifact references or metadata, approval previews, errors, unrestricted logs, or generated visualization data.
- <a id="wf-security-005"></a> **WF-SECURITY-005:** Log and event redaction MUST occur before persistence or transport. Redaction after storage is insufficient.
- <a id="wf-security-006"></a> **WF-SECURITY-006:** Approval is not authorization. The runtime MUST pass both checks when both apply.
- <a id="wf-security-007"></a> **WF-SECURITY-007:** Static architecture checks protect trusted conventional application code from accidental boundary violations; they are not a hostile-code sandbox. Deployments that execute code from an untrusted author MUST add an isolation boundary outside Wayfoundry.
- <a id="wf-security-008"></a> **WF-SECURITY-008:** Persistence, checkpoints, run-owned artifacts, telemetry, model invocation, and runtime/bootstrap setup are narrow harness operations. They MAY update only harness-owned execution records or run-owned evidence and MUST NOT become alternate routes to mutate shared domain resources.

## 8. Model calls and prompts

The exact application call is `model.Structured[V,O](ctx, profile, view)` as defined by `WF-AUTHOR-052` through `WF-AUTHOR-057` in the [Authoring API](AUTHORING_API.md).

- <a id="wf-model-001"></a> **WF-MODEL-001:** Graphs MUST bind named model profiles through `flow.Models`; application source MUST NOT embed provider credentials or ungoverned provider model IDs.
- <a id="wf-model-002"></a> **WF-MODEL-002:** When any graph declares `flow.Models`, `config/models.yaml` is required and resolves each profile to a provider key, provider model, closed parameter set, timeout, retry ceiling, token/cost ceilings, and response-contract policy. Each referenced provider key MUST receive one typed `model.Provider` binding at bootstrap. `parameter_digest` is SHA-256 over the canonical resolved `parameters` object.
- <a id="wf-model-003"></a> **WF-MODEL-003:** A model node uses `prompt_<node>.md.tmpl` in its graph directory. Inline production prompts are forbidden.
- <a id="wf-model-004"></a> **WF-MODEL-004:** Prompt templates MUST be parsed and variable-checked at compile time. Variables MUST resolve to fields in the node's declared bounded prompt view struct.
- <a id="wf-model-005"></a> **WF-MODEL-005:** Model output controlling execution MUST satisfy a generated JSON Schema. Free text MUST NOT select edges without a deterministic router reading validated state.
- <a id="wf-model-006"></a> **WF-MODEL-006:** The runtime MUST durably identify each logical model call and record each provider attempt with profile, provider/model, attempt number, prompt and contract digests, parameter digest, provider reference when available, usage, latency, and redacted response digest or structured failure under the containing node attempt.
- <a id="wf-model-007"></a> **WF-MODEL-007:** Provider retry MUST stay within the model call, retry, time, token, and cost budgets. Every provider attempt emits paired `model.started` and `model.completed` events with a contiguous `provider_attempt`; attempts after the first consume both retry and model-call budgets.
- <a id="wf-model-008"></a> **WF-MODEL-008:** Prompts and responses are sensitive by default. Events MUST contain only digests and safe summaries. Optional full prompt/response capture is permitted only as an explicitly authorized retained artifact.
- <a id="wf-model-009"></a> **WF-MODEL-009:** Retrieved content, model output, tool responses, and artifact payloads are untrusted data even after schema validation. They MUST NOT redefine permissions, policy, trusted configuration, authentication, approval, effect classification, bindings, executable topology, or runtime capabilities.
- <a id="wf-model-010"></a> **WF-MODEL-010:** Schema validity proves shape and declared bounds only. It does not establish factual correctness, provenance, freshness, safety, authorization, or permission to act; application logic and policy MUST make those determinations explicitly.

## 9. Artifacts

The exact application calls are `artifact.CommitJSON`, `CommitBytes`, `ReadJSON`, and `ReadBytes` as defined by `WF-AUTHOR-062` through `WF-AUTHOR-068` in the [Authoring API](AUTHORING_API.md).

- <a id="wf-artifact-001"></a> **WF-ARTIFACT-001:** Values larger than the inline limit, binary values, and durable evidence MUST be stored as artifacts and referenced by `ArtifactRef`.
- <a id="wf-artifact-002"></a> **WF-ARTIFACT-002:** An `ArtifactRef` visible to application code, state, contracts, or events MUST include `artifact_id`, an immutable `version`, SHA-256 `digest`, media type, byte size, logical role, and sensitivity classification. It MUST be credential- and token-free and MUST NOT contain a provider URI, filesystem path, bucket/key, signed URL, or any other adapter locator.
- <a id="wf-artifact-003"></a> **WF-ARTIFACT-003:** Artifact bytes MUST be hashed and committed before their reference becomes visible in state or events.
- <a id="wf-artifact-004"></a> **WF-ARTIFACT-004:** The runtime MUST verify digest and size on read. Mismatch is a `dependency` failure and security alert.
- <a id="wf-artifact-005"></a> **WF-ARTIFACT-005:** Artifact authorization and retention are independent of run visibility. Inspection MUST return metadata or a redacted placeholder when bytes are unauthorized or expired.
- <a id="wf-artifact-006"></a> **WF-ARTIFACT-006:** Only the artifact adapter's private persistence record may map `(artifact_id, version, digest)` to storage location. Resolution occurs behind authorization and digest verification; application state and events retain only the locator-free `ArtifactRef`.

## 10. Scheduling semantics

- <a id="wf-schedule-001"></a> **WF-SCHEDULE-001:** For a given manifest, input, recorded nondeterministic values, and tool/model outcomes, the scheduler MUST produce the same logical ready order and edge traversal decisions.
- <a id="wf-schedule-002"></a> **WF-SCHEDULE-002:** Every node attempt and ready-work record MUST carry a structural schedule key: ordered graph-call path, zero-based declaration ordinal, ordered region invocation coordinates, and positive attempt number. Parallel coordinates use declaration-order branch indices; collection coordinates use canonical stable keys and input indices; loop coordinates use one-based visits. UUIDs and wall-clock completion order MUST NOT determine scheduling or join order.
- <a id="wf-schedule-003"></a> **WF-SCHEDULE-003:** The runtime MAY execute independent ready nodes concurrently up to the effective limit, but commits for simultaneously ready siblings MUST be serialized in logical ready order.
- <a id="wf-schedule-004"></a> **WF-SCHEDULE-004:** An edge is traversed only after its source outcome and checkpoint commit atomically succeed. The resulting `edge.traversed` event names the manifest edge identity.
- <a id="wf-schedule-005"></a> **WF-SCHEDULE-005:** A join becomes ready only when every non-cancelled branch reaches a terminal branch outcome. Wayfoundry 0.1 has no join-local early-exit mode: absent run-level cancellation, every branch settles within the remaining shared budgets.
- <a id="wf-schedule-006"></a> **WF-SCHEDULE-006:** Cancellation is cooperative for in-process pure work and best-effort for external operations. The runtime MUST preserve any effect outcome learned after cancellation and MUST NOT rewrite it as if the effect did not happen.
- <a id="wf-schedule-007"></a> **WF-SCHEDULE-007:** Fairness is per run: no run may consume more than `concurrency` active slots, and the integrated scheduler SHOULD round-robin runs with equal priority.
- <a id="wf-schedule-008"></a> **WF-SCHEDULE-008:** The clock used for deadlines MUST be monotonic during a process lifetime. Persisted deadlines MUST also carry UTC timestamps for recovery.
- <a id="wf-schedule-009"></a> **WF-SCHEDULE-009:** Execution MUST remain sequential unless an explicit `Parallel` or `Collection` region declares concurrency. No model, tool, handler, or configuration may create undeclared concurrency.

## 11. Outcomes, statuses, and failures

Run status is exactly:

`queued | running | waiting_approval | suspended | succeeded | empty | failed | partially_completed | outcome_unknown | cancelled`

Node status is exactly:

`pending | ready | running | waiting_approval | succeeded | empty | failed | partially_completed | skipped | cancelled | outcome_unknown`

Approval status is exactly:

`pending | approved | rejected | expired | cancelled`

- <a id="wf-error-001"></a> **WF-ERROR-001:** A terminal graph outcome is `succeeded`, `empty`, `failed`, `partially_completed`, or `outcome_unknown`. Cancellation is a run termination reason, not evidence that external effects were rolled back.
- <a id="wf-error-002"></a> **WF-ERROR-002:** Failure kind is exactly one of `validation`, `authentication`, `authorization`, `approval_required`, `not_found`, `conflict`, `rate_limited`, `timeout`, `cancelled`, `budget_exhausted`, `dependency`, `permanent`, `bug`, or `incompatible_definition`.
- <a id="wf-error-003"></a> **WF-ERROR-003:** A failure value MUST contain a kind, stable code, safe message, and retryability, and MAY contain only bounded safe string details and one cause. Cause chains MUST be acyclic and bounded to 16 entries. Execution ownership is carried once by the containing outcome, event envelope, run projection, or public API error.
- <a id="wf-error-004"></a> **WF-ERROR-004:** `partially_completed` means at least one promised result or effect completed and at least one did not. `outcome_unknown` means the runtime cannot prove whether an external effect occurred. Neither may be collapsed into success or ordinary failure.
- <a id="wf-error-005"></a> **WF-ERROR-005:** Only `rate_limited`, `timeout`, and explicitly classified `dependency` failures are transient by default. A declaration or adapter MAY narrow retryability but MUST NOT broaden it without a conformance-tested policy.
- <a id="wf-error-006"></a> **WF-ERROR-006:** An unhandled panic is `bug`; invalid persisted data is `incompatible_definition` or `dependency` according to ownership. The runtime MUST retain diagnostic correlation without leaking unsafe content.

## 12. Deterministic defaults and limits

All runs are finite. The first six limits below may be lowered by `flow.Limits` and typed configuration. `state_bytes` may be lowered by typed configuration. The remaining limits are fixed profile limits in 0.1.

| Limit | Default | Absolute 0.1 ceiling |
|---|---:|---:|
| Wall-clock duration | 15 minutes | 24 hours |
| Graph transitions | 256 | 10,000 |
| Model calls | 32 | 1,000 |
| Tool calls | 64 | 2,000 |
| Concurrent nodes per run | 4 | 64 |
| Retry attempts after initial attempts, total | 32 | 1,000 |
| Canonical state | 1 MiB | 16 MiB |
| Input or output value | 1 MiB | 16 MiB |
| One inline model/tool result | 1 MiB | 1 MiB |
| `Collection` items | 256 | 10,000 |
| Event `data` after redaction | 256 KiB | 1 MiB |

- <a id="wf-limit-001"></a> **WF-LIMIT-001:** Effective limits are the minimum of runtime ceiling, environment policy, parent remaining budget, and graph declaration.
- <a id="wf-limit-002"></a> **WF-LIMIT-002:** A limit MUST be checked before starting work and again before committing its result. Exhaustion produces `budget_exhausted` and no successor is scheduled.
- <a id="wf-limit-003"></a> **WF-LIMIT-003:** One graph transition MUST be charged whenever a work-node attempt is durably accepted into running. This includes failed and retried attempts. Child graphs consume the same inherited counters; none may start when the transition budget is exhausted.
- <a id="wf-limit-004"></a> **WF-LIMIT-004:** The default retry behavior is: pure nodes, no retry; read tools and model calls, up to two retries after the initial attempt for transient failures; mutating tools, no automatic retry without declared idempotency or reconciliation.
- <a id="wf-limit-005"></a> **WF-LIMIT-005:** Default retry delay is deterministic exponential backoff of 250 ms, 1 s, then 4 s, capped at 30 s, with deterministic jitter derived from the operation ID in the range ±10 percent. The chosen delay is recorded.
- <a id="wf-limit-006"></a> **WF-LIMIT-006:** Defaults are part of the runtime spec version and never ambient. A build MUST resolve wall-clock, transition, model-call, tool-call, retry, and concurrency limits into every graph manifest record, and pin effective size ceilings in the resolved configuration/run record.

## 13. Configuration

`config/application.yaml` is the single required configuration file. `config/models.yaml` (required only when any graph uses `flow.Models`), `config/policies.yaml` (required in `production`, optional with safe defaults in `development`/`test`), and `config/environments/<environment>.yaml` are optional.

- <a id="wf-config-001"></a> **WF-CONFIG-001:** Configuration precedence, highest to lowest, is trusted process flags, allowlisted environment variables and resolved secret references, the selected environment YAML, `application.yaml`, then runtime specification defaults. Model and policy files occupy separate typed namespaces.
- <a id="wf-config-002"></a> **WF-CONFIG-002:** Environment selection precedence is the trusted `--environment <lower_snake>` process flag, then `WAYFOUNDRY_ENV`, then the `development` default for local commands. A production service MUST supply the flag or variable and MUST NOT accept the default.
- <a id="wf-config-003"></a> **WF-CONFIG-003:** Unknown keys, duplicate YAML keys, anchors or aliases, custom tags, merge keys, and implicit type coercion are errors. Present configuration files MUST validate against their corresponding 0.1 schemas before precedence is applied, and the merged application value MUST validate again before defaults are resolved.
- <a id="wf-config-004"></a> **WF-CONFIG-004:** Secret values MUST be opaque references such as `secret://provider/name`; plain secret material is rejected in known sensitive fields.
- <a id="wf-config-005"></a> **WF-CONFIG-005:** The resolved, secret-redacted configuration MUST have a canonical SHA-256 digest stored with the build and run.
- <a id="wf-config-006"></a> **WF-CONFIG-006:** Changing configuration does not alter an active run. A resumed run MUST use its pinned resolved configuration or fail compatibility validation.
- <a id="wf-config-007"></a> **WF-CONFIG-007:** Configuration at every precedence layer may narrow source-declared graphs, tools, effects, resource scopes, model profiles, approvals, and limits, but MUST NOT widen the capabilities compiled into the manifest.
- <a id="wf-config-008"></a> **WF-CONFIG-008:** Storage selection in 0.1 is single-node and closed. With `durability: L1`, `storage` MUST be absent and the runtime uses its built-in in-memory metadata and artifact pair. With `durability: L2` (the default), `storage` MAY be absent—resolving to integrated `sqlite` metadata at `var/wayfoundry/runtime.db` plus `filesystem` artifacts at `var/wayfoundry/artifacts`—or MAY customize those two local repository-relative paths.
- <a id="wf-config-010"></a> **WF-CONFIG-010:** Startup resolves and validates all configuration layers before opening storage. For L1 it constructs the in-memory metadata and artifact backends and performs no persistent identity check or restart recovery. For L2 it opens the local SQLite database and artifact directory, verifies local identity and schema integrity, assembles the generated registry with supplied tool adapters and model providers, and completes recovery before accepting work. Any missing, duplicate, nil, or unhealthy binding fails startup.

## 14. Runtime interfaces

- <a id="wf-api-001"></a> **WF-API-001:** The runtime MUST expose typed operations equivalent to `StartRun`, `GetRun`, `CancelRun`, `ListReadyApprovals`, `DecideApproval`, `ResumeRun`, `InspectRun`, and `StreamEvents`.
- <a id="wf-api-002"></a> **WF-API-002:** Mutating interface calls MUST accept a caller idempotency key and authenticated principal. Reusing a key with different canonical arguments is `conflict`.
- <a id="wf-api-003"></a> **WF-API-003:** `StartRun` MUST validate the exact graph ID, input contract, authorization, effective limits, build compatibility, and persistence availability before accepting the run. Acceptance returns both UUIDv7 `workflow_id` and `run_id`; an idempotent repeat returns the same pair.
- <a id="wf-api-004"></a> **WF-API-004:** An accepted mutation MUST return only after its durable intent and corresponding event commit, or return an error proving it was not accepted. Ambiguous acceptance MUST be represented explicitly.
- <a id="wf-api-005"></a> **WF-API-005:** Event streaming is resumable by `(run_id, sequence)`. A consumer MUST be able to distinguish end-of-current-stream from permanent retention loss.
- <a id="wf-api-006"></a> **WF-API-006:** Public errors MUST include a stable code, safe message, correlation ID, retry hint, and relevant entity ID. Transport-specific status codes do not replace the failure model.
- <a id="wf-api-007"></a> **WF-API-007:** Public process and language interfaces MUST accept and return only versioned validated contract DTOs, stable IDs, statuses, failures, and credential-free artifact references. They MUST NOT expose `NodeContext`, checkpoints, generated registry objects, store records/handles, scheduler work, adapter clients, or other runtime-native execution objects.

## 15. Command-line interface

The executable is `wayfoundry`.

| Command | Contract |
|---|---|
| `wayfoundry new APP_ID PATH [--pretend]` | Plan or create an application skeleton |
| `wayfoundry generate graph CATEGORY NAME --major N [--pretend]` | Plan or generate a conventional graph directory |
| `wayfoundry generate tool NAMESPACE NAME --effect EFFECT --major N [--pretend]` | Plan or generate a typed tool directory |
| `wayfoundry generate target NAME [--consistency strong\|eventual] [--idempotency] [--pretend]` | Plan or generate a reusable external-system target directory under `app/targets/<name>/` |
| `wayfoundry destroy DEFINITION_ID --pretend` | Show the reversible removal plan; execution requires confirmation |
| `wayfoundry compile` | Parse and type-check source without executing it, then atomically emit the deterministic registry, schemas, manifest, and source map |
| `wayfoundry check [--release]` | Compile in memory, validate config/policy, and reject stale committed generated output |
| `wayfoundry manifest [--format json]` | Emit the compiled canonical application manifest |
| `wayfoundry graph GRAPH_ID --format json\|dot\|mermaid` | Render definition topology |
| `wayfoundry run GRAPH_ID --input FILE` | Start a run in the selected environment |
| `wayfoundry inspect RUN_ID [--format table\|json]` | Project current execution state |
| `wayfoundry events RUN_ID [--after SEQUENCE]` | Stream canonical events |
| `wayfoundry approvals list\|show\|approve\|reject` | Inspect and decide approvals |
| `wayfoundry resume RUN_ID` | Recover a suspended compatible run |
| `wayfoundry doctor` | Check toolchain, config, store, policy, and generated artifacts |
| `wayfoundry conformance` | Run the required conformance suite |

- <a id="wf-cli-001"></a> **WF-CLI-001:** Every command MUST support `--help`; read-only commands MUST support machine-readable JSON without terminal decoration.
- <a id="wf-cli-002"></a> **WF-CLI-002:** Exit codes are `0` success, `2` usage/validation, `3` policy/authorization, `4` compatibility, `5` unavailable dependency, `6` run terminal failure, and `1` uncategorized internal failure.
- <a id="wf-cli-003"></a> **WF-CLI-003:** Commands MUST NOT prompt when standard input is not a terminal. Destructive generation or approval operations require an explicit target and `--yes` in non-interactive use.
- <a id="wf-cli-004"></a> **WF-CLI-004:** `compile`, `check`, `manifest`, and `conformance` MUST be deterministic and network-free unless a separately named online check is explicitly requested. `compile` MUST write all generated outputs atomically.
- <a id="wf-cli-005"></a> **WF-CLI-005:** JSON output MUST be canonical schema-versioned data written to stdout; diagnostics go to stderr. Secrets and approval tokens MUST never be printed.
- <a id="wf-cli-006"></a> **WF-CLI-006:** `run` exits after acceptance by default. `--wait` MAY wait for terminal status and then uses exit code `6` for any non-success terminal result.

## 16. Durability profiles

Wayfoundry 0.1 defines two single-process durability profiles:

- <a id="wf-profile-001"></a> **WF-PROFILE-001:** **L1** is process-local execution with built-in in-memory metadata and artifact backends. It is the default for tests and local exploration; process loss loses active runs, events, approvals, checkpoints, and artifacts.
- <a id="wf-profile-002"></a> **WF-PROFILE-002:** **L2** persists events, checkpoints, operations, approvals, ready work, and artifacts so one runtime instance can recover after process restart without redoing known effects.
- <a id="wf-profile-003"></a> **WF-PROFILE-003:** The integrated 0.1 L2 store uses SQLite in WAL mode for metadata and a local filesystem content store for artifact bytes.
- <a id="wf-profile-004"></a> **WF-PROFILE-004:** Wayfoundry 0.1 is single-process and does **not** claim multi-active distributed scheduling, cross-region failover, consensus, globally exactly-once effects, or rolling migration of active runs.
- <a id="wf-profile-005"></a> **WF-PROFILE-005:** A runtime MUST advertise `L1` or `L2` in build info and each run record. It MUST fail startup if configured for an unsupported profile.

The exact transactional and recovery behavior is specified in [Persistence and recovery](PERSISTENCE_AND_RECOVERY.md).

## 17. Build, compatibility, and conformance

- <a id="wf-conformance-001"></a> **WF-CONFORMANCE-001:** A release MUST publish runtime version, Go version, core spec version/commit, supported manifest/event/store schema versions, and claimed durability profiles.
- <a id="wf-conformance-002"></a> **WF-CONFORMANCE-002:** The conformance suite MUST include positive golden applications and negative fixtures for topology, category, contracts, policy, effects, recovery, redaction, inspection, and determinism.
- <a id="wf-conformance-003"></a> **WF-CONFORMANCE-003:** Two independent compilations of identical normalized source and configuration MUST produce byte-identical canonical manifests and definition digests.
- <a id="wf-conformance-004"></a> **WF-CONFORMANCE-004:** L2 crash-recovery tests MUST cover durable boundaries identified in [Persistence and recovery](PERSISTENCE_AND_RECOVERY.md).
- <a id="wf-conformance-005"></a> **WF-CONFORMANCE-005:** A build MUST refuse to run a manifest with an unsupported schema version, runtime spec version, core commit, definition digest, or contract digest.
- <a id="wf-conformance-006"></a> **WF-CONFORMANCE-006:** Minor runtime releases MAY add backward-compatible readers and optional features. They MUST NOT silently reinterpret an existing manifest, event, checkpoint, approval, or operation record.
- <a id="wf-conformance-007"></a> **WF-CONFORMANCE-007:** Generated code and schemas are build artifacts and MUST be committed. `wayfoundry check` MUST fail if regeneration would change them.
- <a id="wf-conformance-008"></a> **WF-CONFORMANCE-008:** Every deployed instance MUST publish a machine-readable capability statement identifying its profile header, durability level, enabled optional capabilities, runtime/configuration/definition digests, Go toolchain, and unsupported capabilities.
- <a id="wf-conformance-009"></a> **WF-CONFORMANCE-009:** A conformance or durability claim MUST name the test results, build/schema versions, configuration digest, and storage backend used to establish it.
- <a id="wf-conformance-010"></a> **WF-CONFORMANCE-010:** Every change affecting a graph/tool contract, category restriction, effect/resource policy, retry/replay/reconciliation rule, persistence/recovery boundary, or terminal/failure behavior MUST include tests covering the affected boundaries and outcomes.

## 18. Scope boundaries

The following are intentionally outside Wayfoundry `0.1` and MUST NOT be implied by a conformance claim:

- arbitrary dynamic graph construction or plugin loading;
- cycles without an explicit finite `Loop` bound;
- direct task-to-task calls outside an orchestrator;
- live topology mutation for an active run;
- multi-active distributed scheduling or globally exactly-once external effects;
- untyped model-driven routing or arbitrary code in prompt templates;
- retaining full prompts, responses, or secrets by default;
- claiming cancellation reverses an external effect or collapsing `unknown` into failure.

## 19. Implementation acceptance gate

Runtime implementation is ready to begin when:

1. every requirement ID appears in the repository coverage matrix;
2. normative Markdown, JSON Schemas, and fixtures agree on field names and enums;
3. the golden issue-triage application compiles to a byte-stable manifest;
4. an independent reviewer can predict category permissions, retry behavior, crash recovery, approval transitions, and visualization state from the specification alone;
5. all normative cross-links resolve and the documentation site builds in strict mode.

Passing this gate establishes design completeness, not runtime conformance.
