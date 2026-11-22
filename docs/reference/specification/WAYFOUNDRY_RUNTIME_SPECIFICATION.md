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

This document specifies **Wayfoundry 0.1 draft**, an opinionated Go runtime and compiler for AI workflow graphs. It is a pre-implementation contract, not a description of an existing release.

Profile identity: **`WAYFOUNDRY-RUNTIME 0.1.0-draft`**

The key words **MUST**, **MUST NOT**, **REQUIRED**, **SHOULD**, **SHOULD NOT**, and **MAY** are to be interpreted as described by RFC 2119 and RFC 8174 when, and only when, they appear in capitals.

- <a id="wf-spec-001"></a> **WF-SPEC-001:** An implementation claiming Wayfoundry 0.1 conformance MUST satisfy every requirement in this document and its normative companions, except requirements explicitly marked for an optional capability it does not claim.
- <a id="wf-spec-002"></a> **WF-SPEC-002:** Public behavior not specified here is unspecified. An implementation MUST NOT infer guarantees from examples or explanatory documentation.
- <a id="wf-spec-003"></a> **WF-SPEC-003:** The runtime specification and generated schema version is `0.1.0-draft`. Each generated manifest and persisted run MUST record this version.
- <a id="wf-spec-006"></a> **WF-SPEC-006:** Every compatibility header, capability statement, generated artifact, conformance result, and public build-info response that identifies this profile MUST use the exact identity `WAYFOUNDRY-RUNTIME 0.1.0-draft`. A display name or package version is not a substitute.

Normative companions:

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
- <a id="wf-go-001"></a> **WF-GO-001:** The public source profile targets Go language version `1.27`. The implementation repository MUST pin an exact supported Go 1.27 patch release in its toolchain declaration and release metadata.
- <a id="wf-go-002"></a> **WF-GO-002:** Generated application code MUST be formatted with the canonical Go 1.27 formatter and MUST pass `go vet` plus the Wayfoundry analyzer.
- <a id="wf-go-003"></a> **WF-GO-003:** Public APIs MUST use Go generics where they preserve contract types. They MUST NOT require reflection, `init` registration, build tags, or source-order side effects in application code.

### 2.1 Core obligation mapping

The authoritative row-level mapping is the [Core compatibility matrix](CORE_COMPATIBILITY_MATRIX.md). It maps each core obligation independently to profile requirements, tests, and any declared limitation; grouped ranges are not evidence of compatibility. The generated traceability report required by WF-CORE-003 is its executable counterpart.

## 3. Design contract

Wayfoundry follows five non-negotiable design rules.

1. **Convention carries metadata.** Category, version, identifier, and handler role are derived from directories and file names.
2. **The graph is data before it runs.** A restricted, statically evaluated Go declaration produces a canonical manifest.
3. **Functional core, effectful shell.** Node handlers transform typed state; all external effects cross declared tool or model boundaries.
4. **Finite by default.** Every run has time, transition, call, retry, concurrency, and payload limits.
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

Runtime entity IDs (`workflow_id`, `run_id`, `attempt_id`, `graph_instance_id`, `node_attempt_id`, `operation_id`, `approval_id`, `event_id`, and `artifact_id`) are UUIDv7 values. A `workflow_id` is the harness-owned logical request; a `run_id` is Wayfoundry's execution of it; an `attempt_id` identifies one process-lifetime execution/resume attempt of that run.

- <a id="wf-graph-007"></a> **WF-GRAPH-007:** Source directory names MUST determine canonical definition IDs according to [Application conventions](APPLICATION_CONVENTIONS.md). A declaration MUST NOT override its derived ID.
- <a id="wf-graph-008"></a> **WF-GRAPH-008:** A breaking input, output, state, effect, or semantic change MUST create a new major directory. Compatible additions MAY retain the major and MUST change the definition digest.
- <a id="wf-graph-009"></a> **WF-GRAPH-009:** A persisted run MUST remain pinned to its exact `runtime_spec_version`, `core_source_commit`, `build_id`, `definition_digest`, contract digests, and resolved configuration digest.
- <a id="wf-graph-010"></a> **WF-GRAPH-010:** Display labels and descriptions MAY change without changing an ID. They MUST NOT be used for joins, recovery, policy lookup, or event correlation.

## 5. Authoring API

The source layout is normative; see [Application conventions](APPLICATION_CONVENTIONS.md) for complete files and naming rules. The following is the canonical shape of a graph definition:

```go
package triageissue

// Graph: Triage one issue. Classify one issue and return a reviewable decision.
var Graph = flow.Task[Input, State, Output](
    flow.Uses(getissue.V1, createissue.V1),
    flow.Models("classifier"),
    flow.Seq(
        LoadContext,
        flow.Switch(Classify).
            Case("actionable", CreateIssue).
            Case("question", DraftAnswer).
            Default(RequestReview),
        flow.Finish(PresentResult),
    ),
)
```

No application-supplied ID, category, registry call, or serialization annotation is needed. The directory, declaration constructor, typed contracts, and symbol references carry that meaning.

### 5.1 Graph constructors and combinators

- <a id="wf-dsl-001"></a> **WF-DSL-001:** The only top-level constructors in 0.1 are `flow.Orchestrator[I,S,O]`, `flow.Task[I,S,O]`, and `flow.ContextGraph[I,S,O]`.
- <a id="wf-dsl-002"></a> **WF-DSL-002:** A graph declaration MUST be a package-level variable named `Graph` initialized by its category constructor. There MUST be exactly one `Graph` declaration per graph directory.
- <a id="wf-dsl-003"></a> **WF-DSL-003:** The compiler MUST support these topology combinators: optional explicit `flow.Init`, `flow.Seq`, `flow.Par(...).Join(...)`, `flow.Switch(...).Case(...).Default(...)`, `flow.ForEach(...).Key(...).Join(...)`, `flow.Repeat(...).Max(...)`, `flow.Call`, `flow.Approve`, and `flow.Finish`.
- <a id="wf-dsl-004"></a> **WF-DSL-004:** The compiler MUST support the optional declaration forms `flow.Uses`, `flow.Models`, and `flow.Limits` in that order and in the exact argument shapes defined by the [Authoring API](AUTHORING_API.md). The single topology argument follows them. Purpose, semantics, version, and outcomes are derived under WF-AUTHOR-005, WF-AUTHOR-006, and WF-AUTHOR-049 rather than repeated as topology metadata.
- <a id="wf-dsl-005"></a> **WF-DSL-005:** The argument grammar is restricted to direct handler/generated references, primitive literals, direct permitted scalar constants, composite literals of approved option types, and calls to approved `flow` constructors. A permitted constant is declared in the same `graph.go` or `tool.go`, has one name and one explicit primitive literal value, and is referenced directly; aliases, `iota`, selectors, conversions, arithmetic or concatenation expressions, and inferred runtime values are not permitted constant forms. The compiler resolves the constant without executing application code and records its canonical value and source in the semantic model. Variables computed by functions, closures, loops, conditions, interface values, reflection, and environment reads are forbidden in topology declarations.
- <a id="wf-dsl-006"></a> **WF-DSL-006:** `flow.Seq(a,b,c)` means `a` is the entry of that sequence, each successful or explicitly routed completion advances to the next item, and `c` returns to the enclosing construct.
- <a id="wf-dsl-007"></a> **WF-DSL-007:** `flow.Switch(router)` MUST have unique statically resolved case keys, each supplied as a direct string literal or permitted constant under WF-DSL-005, and exactly one `Default`. A router result selects the case with the exact matching key; every unmatched value, including an empty route, selects `Default`. A router error still fails the graph, but an unmatched value is not `incompatible_definition` because the required default is executable topology.
- <a id="wf-dsl-008"></a> **WF-DSL-008:** `flow.Par` creates independent branch state copies. Its required join receives branch results in manifest branch order, not completion order.
- <a id="wf-dsl-009"></a> **WF-DSL-009:** `flow.ForEach` MUST declare a stable scalar key with `.Key(...)`, a deterministic input order, a finite collection bound, and a join. Duplicate keys are validation failures before any item starts.
- <a id="wf-dsl-010"></a> **WF-DSL-010:** `flow.Repeat` MUST declare `.Max(n)` with a direct integer literal or permitted constant under WF-DSL-005 and `1 <= n <= 256`. The runtime MUST enforce the smaller of that value and the run's remaining transition budget.
- <a id="wf-dsl-011"></a> **WF-DSL-011:** A `flow.Par` branch or `flow.ForEach` item body that can invoke `write`, `communicate`, or `destroy` tools is a compile error unless its builder chain includes `IndependentEffects()` before `Join(...)`. `IndependentEffects` is an explicit security assertion, is recorded in the manifest, and does not waive authorization or approval. Before starting any potentially concurrent mutation, the runtime MUST prove all relevant normalized resource scopes pairwise disjoint; inability to prove disjointness denies the parallel group. Pure and read-only branches do not require this assertion.

### 5.2 Contracts and handler signatures

Each graph directory defines named `Input`, `State`, and `Output` structs in `contract.go`.

```go
type Input struct { IssueNumber int64 `json:"issue_number"` }
type State struct { Issue Issue `json:"issue"` }
type Output struct { Decision string `json:"decision"` }

func LoadContext(ctx flow.NodeContext, state State) (State, error) { /* ... */ }
```

- <a id="wf-contract-001"></a> **WF-CONTRACT-001:** `Input`, `State`, `Output`, and every tool contract MUST be exported, concrete Go structs with JSON field names. Pointer, map, slice, and scalar fields MAY be nested only from schema-supported types.
- <a id="wf-contract-002"></a> **WF-CONTRACT-002:** The compiler MUST generate JSON Schema draft 2020-12 for every contract and MUST reject unsupported, cyclic, ambiguous, or unbounded types.
- <a id="wf-contract-003"></a> **WF-CONTRACT-003:** Unknown JSON fields, duplicate object keys, invalid UTF-8, non-finite numbers, and integer overflow MUST be rejected at every external contract boundary.
- <a id="wf-contract-004"></a> **WF-CONTRACT-004:** JSON object keys MUST be strings; map keys other than strings are forbidden. `any`, functions, channels, unsafe pointers, complex numbers, and implementation-specific serialized forms are forbidden in contracts.
- <a id="wf-contract-005"></a> **WF-CONTRACT-005:** Required versus optional fields MUST be explicit. In 0.1, a pointer or `wayfoundry.Option[T]` represents optionality; omitting `omitempty` from a value field represents required input. The compiler MUST reject conflicting tags.
- <a id="wf-contract-006"></a> **WF-CONTRACT-006:** All contract values MUST validate both before a handler receives them and after a handler returns them. Validation failure is `validation` and MUST NOT be retried.
- <a id="wf-contract-007"></a> **WF-CONTRACT-007:** Node handlers have the exact semantic signature `func(flow.NodeContext, State) (State, error)`. Router handlers return `flow.Route`. Join handlers receive `flow.Branches[State]`. Adapter helpers MAY preserve those semantics with generics.
- <a id="wf-contract-008"></a> **WF-CONTRACT-008:** `Input -> State` initialization is generated only under the exact proof in WF-AUTHOR-059; otherwise an explicit first `flow.Init` handler is REQUIRED. Every successful path MUST use an explicit typed `flow.Finish` handler for `State -> Output`; output projection is never inferred.
- <a id="wf-contract-009"></a> **WF-CONTRACT-009:** Every graph and tool public contract MUST contain its path-derived major version, comment-defined purpose and observable semantics, compiler-resolved possible terminal outcomes, and the profile-defined behavior of failure, empty, partial, and unknown outcomes where applicable. The compiler MUST derive these facts from their single authoritative sources under WF-AUTHOR-005, WF-AUTHOR-006, WF-AUTHOR-033, and WF-AUTHOR-049 and emit them in the manifest.
- <a id="wf-contract-010"></a> **WF-CONTRACT-010:** A public graph contract consists only of its versioned `Input` and `Output` DTOs plus the declared outcome semantics. Internal `State`, `NodeContext`, child-private execution data, runtime registry/store objects, and adapter-native values are not public contract fields.

### 5.3 State isolation

- <a id="wf-state-001"></a> **WF-STATE-001:** A node receives an immutable logical snapshot. Mutating reference fields after return MUST NOT alter a committed state snapshot.
- <a id="wf-state-002"></a> **WF-STATE-002:** The runtime MUST canonicalize, validate, hash, and durably commit state before scheduling successors.
- <a id="wf-state-003"></a> **WF-STATE-003:** Node handlers MUST be deterministic functions of validated state, compiled declaration semantics, and recorded values obtained through the provided context. Runtime configuration affects only its declared boundary—such as model resolution, limits, policy, storage, or adapter assembly—and is not an ambient graph input. Reading process environment, configuration files, wall time, random devices, filesystem, network, or global mutable state directly is forbidden and MUST be caught where statically detectable.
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

- <a id="wf-category-001"></a> **WF-CATEGORY-001:** An orchestrator MUST NOT call a tool directly or contain a tool-effect node.
- <a id="wf-category-002"></a> **WF-CATEGORY-002:** A context graph MUST NOT call a task or orchestrator and MUST NOT bind `write`, `communicate`, or `destroy` effects.
- <a id="wf-category-003"></a> **WF-CATEGORY-003:** A task MAY call context graphs and declared tools. It MUST NOT call another task or an orchestrator in 0.1; task-to-task composition goes through an orchestrator.
- <a id="wf-category-004"></a> **WF-CATEGORY-004:** Child calls MUST name an exact major definition ID and typed input/output mapping. Runtime selection of arbitrary graph IDs is forbidden.
- <a id="wf-category-005"></a> **WF-CATEGORY-005:** A child graph inherits the parent's remaining budgets and MAY further reduce them. It MUST NOT increase them.
- <a id="wf-category-006"></a> **WF-CATEGORY-006:** A child failure is a typed outcome visible to its caller; it MUST NOT silently complete the parent as successful.

## 7. Tools, effects, and approvals

Tools are typed boundary adapters. A canonical declaration is intentionally small:

```go
// Tool: Create one issue. Create at most one issue in the normalized repository scope.
var Tool = tool.Write[Input, Output](
    Run,
    tool.Scope("github:repository/{repository}/issues"),
    tool.Idempotency(func(in Input) string { return in.Repository + ":" + in.RequestID }),
)

func Run(ctx tool.Context, in Input) tool.Outcome[Output] { /* ... */ }
```

- <a id="wf-tool-001"></a> **WF-TOOL-001:** The only effect constructors are `tool.Pure`, `tool.Read`, `tool.Write`, `tool.Communicate`, and `tool.Destroy`.
- <a id="wf-tool-002"></a> **WF-TOOL-002:** They map respectively to Wayfoundry profile wire spellings `pure`, `read`, `write`, `communicate`, and `destroy`. For core compatibility, profile `communicate` means core `external-communication`, and profile `destroy` means core `destructive`; these shorter spellings MUST NOT narrow the core meanings. A `destroy` tool also declares `write`.
- <a id="wf-tool-003"></a> **WF-TOOL-003:** A tool handler has semantic signature `func(tool.Context, Input) tool.Outcome[Output]`; panics MUST be contained and converted to a `bug` failure without exposing secrets.
- <a id="wf-tool-004"></a> **WF-TOOL-004:** A tool MUST declare at least one literal resource-scope template under the exact WF-AUTHOR-035 grammar. Runtime expansion MUST produce normalized scopes before authorization, for example `github:repository/acme/widgets/issues`; no component may reinterpret or decode that canonical value for policy or disjointness comparison.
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

- <a id="wf-security-001"></a> **WF-SECURITY-001:** Authorization MUST evaluate the authenticated principal ID and class, graph and tool IDs, the complete effect set, every exact normalized resource scope, environment, requested action (`invoke` or `approve`), and current policy digest before an effect begins or an approval decision is accepted. An authorization grant matches only when principal class, graph, tool, every effect and scope, environment, and action all match its closed fields; there are no wildcards or omitted dimensions in 0.1.
- <a id="wf-security-002"></a> **WF-SECURITY-002:** Missing, invalid, expired, or unavailable policy information MUST deny the operation. There is no permissive fallback. Rule IDs are globally unique across authorization grants and approval rules. `policy_digest` is SHA-256 over the RFC 8785 encoding of the fully schema-validated resolved `policies.yaml` object; no secret or ambient identity enters that projection.
- <a id="wf-security-003"></a> **WF-SECURITY-003:** Every tool authorization evaluation MUST emit `tool.authorization_decided` with decision, policy digest, matched grant rule ID (or `null` for the default denial), the complete authenticated principal reference including class, action, environment, complete effects and normalized scopes, nullable approval ID, redacted reason, and a structured failure only for denial. The schema's allowed/denied discriminator is normative; an allowed record without a named grant is invalid.
- <a id="wf-security-004"></a> **WF-SECURITY-004:** Secret material MUST be delivered only through opaque secret references in the execution context. It MUST NOT appear in source, prompts, manifests, state, events, normal tool inputs or results, artifact references or metadata, approval previews, errors, unrestricted logs, or generated visualization data.
- <a id="wf-security-005"></a> **WF-SECURITY-005:** Log and event redaction MUST occur before persistence or transport. Redaction after storage is insufficient.
- <a id="wf-security-006"></a> **WF-SECURITY-006:** Approval is not authorization. The runtime MUST pass both checks when both apply.
- <a id="wf-security-007"></a> **WF-SECURITY-007:** Static architecture checks protect trusted conventional application code from accidental boundary violations; they are not a hostile-code sandbox. Deployments that execute code from an untrusted author MUST add an isolation boundary outside Wayfoundry and MUST NOT describe analyzer enforcement alone as containment.
- <a id="wf-security-008"></a> **WF-SECURITY-008:** Persistence, checkpoints, run-owned artifacts, telemetry, model invocation, and runtime/bootstrap setup are narrow harness operations. They MAY update only harness-owned execution records or run-owned evidence. They MUST NOT become alternate routes to mutate, publish, delete, communicate with, or update shared authoritative domain resources; those actions require a category-compatible declared tool.

## 8. Model calls and prompts

The exact application call is `model.Structured[V,O](ctx, profile, view)` as defined by `WF-AUTHOR-052` through `WF-AUTHOR-057` in the [Authoring API](AUTHORING_API.md).

- <a id="wf-model-001"></a> **WF-MODEL-001:** Graphs MUST bind named model profiles through `flow.Models`; application source MUST NOT embed provider credentials or ungoverned provider model IDs.
- <a id="wf-model-002"></a> **WF-MODEL-002:** `config/models.yaml` resolves a profile to a provider key, provider model, the closed parameter set, timeout, retry ceiling, token/cost ceilings, and response-contract policy defined by `models-config.schema.json`. The provider key MUST name exactly one entry in `application.yaml.model_providers` and exactly one generated `model.Provider` binding; missing, unused, or duplicate provider bindings fail assembly. Provider-specific untyped parameter bags are invalid. `parameter_digest` is SHA-256 over the RFC 8785 encoding of the profile's resolved `parameters` object only; omitted optional parameter keys remain omitted and framework/provider defaults do not enter the digest because they cannot vary outside the pinned provider/model binding.
- <a id="wf-model-003"></a> **WF-MODEL-003:** A model node MUST name a file `prompt_<node>.md.tmpl` in its graph directory. Inline production prompts are forbidden.
- <a id="wf-model-004"></a> **WF-MODEL-004:** Prompt templates MUST be parsed and variable-checked at compile time. Variables MUST come only from a declared prompt view derived from validated state.
- <a id="wf-model-005"></a> **WF-MODEL-005:** Model output controlling execution MUST satisfy a generated JSON Schema. Free text MUST NOT select edges without a validated routing adapter.
- <a id="wf-model-006"></a> **WF-MODEL-006:** The runtime MUST durably identify each logical model call and record, for every provider attempt, profile, provider key/model, positive provider-attempt number, prompt source/digest, prompt-view contract/digest, response contract/schema digest, resolved parameter digest, provider request reference when supplied, usage source and values (including explicit unavailable values), latency, redacted response digest or structured failure, and the containing node attempt. `model.started` and `model.completed` carry this closed evidence and the same `model_call_id`.
- <a id="wf-model-007"></a> **WF-MODEL-007:** Provider retry MUST stay within the model call, retry, time, token, and cost budgets. Every provider attempt emits its own paired `model.started` and `model.completed` events with a contiguous `provider_attempt`; attempts after the first consume both retry and model-call budgets. A provider response accepted for one attempt MUST NOT be reassigned to another call or attempt.
- <a id="wf-model-008"></a> **WF-MODEL-008:** Prompts and responses are sensitive by default. Full content MAY be stored only as an authorized artifact under an explicit retention policy; events contain digests and safe summaries.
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
- <a id="wf-schedule-002"></a> **WF-SCHEDULE-002:** Every node attempt and ready-work record carries one structural schedule key. The key contains an ordered graph-call path, the node's zero-based topology ordinal, an ordered nested iteration path, and the positive node-attempt number. Each graph-call-path frame contains the exact graph ID, the parent call-node ID (null only on the root frame), and that call site's iteration path; this invocation coordinate prevents two children created by the same call inside `ForEach` or `Repeat` from colliding. Iteration frames are closed and typed: a parallel frame carries its zero-based manifest branch ordinal, a `ForEach` frame carries its canonical stable key and zero-based input index, and a `Repeat` frame carries its one-based iteration. Keys compare lexicographically in the order `(graph_call_path, topology_ordinal, iteration_path, node_attempt_number)`. Graph-call paths compare frame by frame as `(graph_id, call_node_id, invocation_path)`, with null before a string; iteration paths compare outermost frame first as `(kind_rank, value...)`, where `parallel = 0`, `foreach = 1`, and `repeat = 2`; a `ForEach` stable key compares by its RFC 8785 canonical JSON bytes before its numeric input index. Canonical IDs compare by ASCII byte value, unsigned integers compare numerically, and a proper prefix sorts before the longer sequence. UUIDs, acceptance times, eligibility times, deadlines, and other wall-clock values MUST NOT determine order.
- <a id="wf-schedule-003"></a> **WF-SCHEDULE-003:** The runtime MAY execute independent ready nodes concurrently up to the effective limit, but commits for simultaneously ready siblings MUST be serialized in logical ready order.
- <a id="wf-schedule-004"></a> **WF-SCHEDULE-004:** An edge is traversed only after its source outcome and checkpoint commit atomically succeed. The resulting `edge.traversed` event names the manifest edge identity.
- <a id="wf-schedule-005"></a> **WF-SCHEDULE-005:** A join becomes ready only when every non-cancelled branch reaches a terminal branch outcome. Wayfoundry 0.1 has no join-local early-exit mode: absent run-level cancellation, every branch settles within the remaining shared budgets.
- <a id="wf-schedule-006"></a> **WF-SCHEDULE-006:** Cancellation is cooperative for in-process pure work and best-effort for external operations. The runtime MUST preserve any effect outcome learned after cancellation and MUST NOT rewrite it as if the effect did not happen.
- <a id="wf-schedule-007"></a> **WF-SCHEDULE-007:** Fairness is per run: no run may consume more than `concurrency` active slots, and the integrated scheduler SHOULD round-robin runs with equal priority.
- <a id="wf-schedule-008"></a> **WF-SCHEDULE-008:** The clock used for deadlines MUST be monotonic during a process lifetime. Persisted deadlines MUST also carry UTC timestamps for recovery.
- <a id="wf-schedule-009"></a> **WF-SCHEDULE-009:** Execution is sequential unless topology explicitly declares fan-out with `flow.Par` or `flow.ForEach`. No handler, tool result, model result, configuration value, or plugin may create implicit concurrency or change the compiled fan-out structure.

## 11. Outcomes, statuses, and failures

Run status is exactly:

`queued | running | waiting_approval | suspended | succeeded | empty | failed | partially_completed | outcome_unknown | cancelled`

Node status is exactly:

`pending | ready | running | waiting_approval | succeeded | empty | failed | partially_completed | skipped | cancelled | outcome_unknown`

Approval status is exactly:

`pending | approved | rejected | expired | cancelled | superseded`

- <a id="wf-error-001"></a> **WF-ERROR-001:** A terminal graph outcome is `succeeded`, `empty`, `failed`, `partially_completed`, or `outcome_unknown`. Cancellation is a run termination reason, not evidence that external effects were rolled back.
- <a id="wf-error-002"></a> **WF-ERROR-002:** Failure kind is exactly one of `validation`, `authentication`, `authorization`, `approval_required`, `not_found`, `conflict`, `rate_limited`, `timeout`, `cancelled`, `budget_exhausted`, `dependency`, `permanent`, `bug`, or `incompatible_definition`.
- <a id="wf-error-003"></a> **WF-ERROR-003:** A failure value MUST contain a kind, stable code, safe message, and retryability, and MAY contain only bounded safe string details and one cause. Cause chains MUST be acyclic and bounded to 16 entries. Execution ownership is carried once by the containing outcome, event envelope, run projection, or public API error: it MUST identify the applicable source definition and operation, model call, node attempt, or run when that identity exists. A failure value MUST NOT duplicate execution identity that can disagree with its containing record.
- <a id="wf-error-004"></a> **WF-ERROR-004:** `partially_completed` means at least one promised result or effect completed and at least one did not. `outcome_unknown` means the runtime cannot prove whether an external effect occurred. Neither may be collapsed into success or ordinary failure.
- <a id="wf-error-005"></a> **WF-ERROR-005:** Only `rate_limited`, `timeout`, and explicitly classified `dependency` failures are transient by default. A declaration or adapter MAY narrow retryability but MUST NOT broaden it without a conformance-tested policy.
- <a id="wf-error-006"></a> **WF-ERROR-006:** An unhandled panic is `bug`; invalid persisted data is `incompatible_definition` or `dependency` according to ownership. The runtime MUST retain diagnostic correlation without leaking unsafe content.

## 12. Deterministic defaults and limits

All runs are finite. The first six limits below may be lowered by `flow.Limits` and typed configuration. `state_bytes` may be lowered by typed configuration. The remaining value, collection, and event-size limits are fixed profile limits in 0.1; their absence from an authoring/configuration surface never means unlimited. The defaults are:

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
| `ForEach` items | 256 | 10,000 |
| Event `data` after redaction | 256 KiB | 1 MiB |

- <a id="wf-limit-001"></a> **WF-LIMIT-001:** Effective limits are the minimum of runtime ceiling, environment policy, parent remaining budget, and graph declaration.
- <a id="wf-limit-002"></a> **WF-LIMIT-002:** A limit MUST be checked before starting work and again before committing its result. Exhaustion produces `budget_exhausted` and no successor is scheduled.
- <a id="wf-limit-003"></a> **WF-LIMIT-003:** One graph transition is charged whenever a node attempt is durably accepted into `running`, including branch, loop, child-graph, failed, and retried attempts. Child graphs consume the parent's counters, and no attempt may start when the transition budget is exhausted.
- <a id="wf-limit-004"></a> **WF-LIMIT-004:** The default retry behavior is: pure nodes, no retry; read tools and model calls, up to two retries after the initial attempt for transient failures; mutating tools, no automatic retry without declared idempotency or reconciliation.
- <a id="wf-limit-005"></a> **WF-LIMIT-005:** Default retry delay is deterministic exponential backoff of 250 ms, 1 s, then 4 s, capped at 30 s, with deterministic jitter derived from the operation ID in the range ±10 percent. The chosen delay is recorded.
- <a id="wf-limit-006"></a> **WF-LIMIT-006:** Defaults are part of the runtime spec version and never ambient. A build MUST resolve wall-clock, transition, model-call, tool-call, retry, and concurrency limits into every graph manifest record. It MUST pin effective state, value, collection, and event-size limits in the resolved configuration/run record as specified by WF-MANIFEST-019; the runtime MUST reject a run whose recorded limits are absent, wider than the profile ceiling, or incompatible with its pinned configuration digest.

## 13. Configuration

Required files are `config/application.yaml`, `config/models.yaml`, `config/policies.yaml`, and an optional `config/environments/<environment>.yaml`.

- <a id="wf-config-001"></a> **WF-CONFIG-001:** Configuration precedence, highest to lowest, is trusted process flags, allowlisted environment variables and resolved secret references, the selected environment YAML, `application.yaml`, then runtime specification defaults. Model and policy files occupy separate typed namespaces.
- <a id="wf-config-002"></a> **WF-CONFIG-002:** Environment selection precedence is the trusted `--environment <lower_snake>` process flag, then `WAYFOUNDRY_ENV`, then the `development` default for local commands. An explicitly supplied flag wins over the variable; an empty or invalid value fails. A production service MUST supply the flag or variable and MUST NOT accept the default. Every environment-variable and trusted-flag mapping MUST be schema-declared; unknown mappings fail.
- <a id="wf-config-003"></a> **WF-CONFIG-003:** Unknown keys, duplicate YAML keys, anchors or aliases, custom tags, merge keys, and type coercion are errors. `application.yaml`, `models.yaml`, `policies.yaml`, and an environment overlay MUST validate respectively against `application-config.schema.json`, `models-config.schema.json`, `policies-config.schema.json`, and `environment-config.schema.json` from this specification version before precedence is applied; the merged application value MUST validate again before defaults are resolved. Tool-adapter keys are the exact path-derived `<namespace>/<name>/v<major>` suffixes defined by WF-GENERATOR-002; model-provider keys are the exact keys referenced by model profiles. Their closed records contain deployment connection fields only, never a free-form implementation selector. Tool, model-provider, and storage assembly use only the closed typed records in those schemas.
- <a id="wf-config-004"></a> **WF-CONFIG-004:** Secret values MUST be opaque references such as `secret://provider/name`; plain secret material is rejected in known sensitive fields.
- <a id="wf-config-005"></a> **WF-CONFIG-005:** The resolved, secret-redacted configuration MUST have a canonical SHA-256 digest stored with the build and run.
- <a id="wf-config-006"></a> **WF-CONFIG-006:** Changing configuration does not alter an active run. A resumed run MUST use its pinned resolved configuration or fail compatibility validation.
- <a id="wf-config-007"></a> **WF-CONFIG-007:** Configuration at every precedence layer may narrow source-declared graphs, tools, effects, resource scopes, model profiles, approvals, and limits, but MUST NOT widen the capabilities compiled into the manifest.
- <a id="wf-config-008"></a> **WF-CONFIG-008:** Storage selection is durability-dependent and closed. With `durability: L1`, the `storage` field MUST be absent; the runtime selects its built-in in-memory metadata and in-memory artifact pair, which has no locator or secret configuration. With `durability: L2`, `storage` MAY be absent, in which case the resolved value is integrated `sqlite` metadata at `var/wayfoundry/runtime.db` plus `filesystem` artifacts at `var/wayfoundry/artifacts`, or it MAY be exactly one complete `sqlite`/`filesystem` or `postgres`/`object` pair. Defaults are applied only after overlay merge and merged-value validation. Cross-pairing, an L1 `storage` field, custom storage kinds, and topology-changing storage plugins are invalid in 0.1.
- <a id="wf-config-009"></a> **WF-CONFIG-009:** Storage locators are decomposed typed fields, never connection or provider URIs. A PostgreSQL record names host, port, database, username, password secret reference, and verify-full TLS settings. An object record names host, port, bucket, a required nonempty prefix, region, S3 addressing style, credential secret references, verify-full TLS settings, and provider-managed or customer-provided encryption. Hosts are DNS names or dotted IPv4 text under the closed schema; raw IPv6 literals are not supported in 0.1. Object access is always confined below the prefix and never uses the bucket root. User information, passwords, access keys, query parameters, fragments, signed URLs, and inline certificates or keys are not accepted in a locator field.
- <a id="wf-config-010"></a> **WF-CONFIG-010:** Startup resolves and validates all precedence layers before opening storage. For L1 it constructs exactly the built-in in-memory metadata and artifact backends, performs no storage-secret resolution, locator probe, persistent identity check, ownership acquisition, or restart recovery, and retains both backends only for the process lifetime. For L2 it resolves only the secret references required by the selected closed metadata-store/artifact-store pair, constructs exactly that built-in pair, and verifies its persistent identity and required Transport Layer Security (TLS) or encryption mode. Both profiles then resolve the generated build-pinned binding configuration, construct each tool/model client from its matching typed binding accessor, assemble the generated registry, and complete the profile-applicable store checks before accepting work. Any forbidden, missing, unused, duplicate, unresolvable, mismatched, cross-build, or unhealthy storage/adapter/provider binding is a startup failure; no graph, tool, model, or viewer receives the resulting clients, credentials, or locators.
- <a id="wf-config-011"></a> **WF-CONFIG-011:** A tool-adapter or model-provider `endpoint`, when present, is one absolute `https` URI with a schema-valid DNS/dotted-IPv4 host, optional port `1..65535`, and optional path. User information, query, fragment, raw IPv6 literal, non-TLS scheme, relative URI, control character, and whitespace are forbidden. Credentials are accepted only by the adjacent `credential` field as a `secret://` reference; neither endpoint paths nor any provider default chain may carry or discover a credential.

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
| `wayfoundry new APP_ID PATH [--pretend]` | Plan or create an application skeleton after preview and confirmation |
| `wayfoundry generate graph CATEGORY NAME --major N [--pretend]` | Plan or generate a conventional graph directory |
| `wayfoundry generate tool NAMESPACE NAME --effect EFFECT --major N [--pretend]` | Plan or generate a typed tool directory |
| `wayfoundry destroy DEFINITION_ID --pretend` | Show the reversible removal plan; execution requires confirmation |
| `wayfoundry compile` | Parse and type-check source without executing it, then atomically emit the deterministic registry, schemas, manifest, digests, and source map |
| `wayfoundry check [--release]` | Compile entirely in memory, validate policy/config, and reject stale committed generated output without writing it |
| `wayfoundry manifest [--format json]` | Read and emit the compiled canonical application manifest; fail if generated output is stale |
| `wayfoundry graph GRAPH_ID --format json|dot|mermaid` | Render definition topology |
| `wayfoundry run GRAPH_ID --input FILE` | Start a run in the selected environment |
| `wayfoundry inspect RUN_ID [--at SEQUENCE] [--format table|json]` | Project current or historical execution state |
| `wayfoundry events RUN_ID [--after SEQUENCE]` | Stream canonical events |
| `wayfoundry approvals list|show|approve|reject` | Inspect and decide approvals |
| `wayfoundry resume RUN_ID` | Recover a suspended compatible run |
| `wayfoundry doctor` | Check toolchain, config, store, policy, and generated artifacts |
| `wayfoundry conformance` | Run the required conformance suite |

- <a id="wf-cli-001"></a> **WF-CLI-001:** Every command MUST support `--help`; read-only commands MUST support machine-readable JSON without terminal decoration.
- <a id="wf-cli-002"></a> **WF-CLI-002:** Exit codes are `0` success, `2` usage/validation, `3` policy/authorization, `4` compatibility, `5` unavailable dependency, `6` run terminal failure, and `1` uncategorized internal failure.
- <a id="wf-cli-003"></a> **WF-CLI-003:** Commands MUST NOT prompt when standard input is not a terminal. Destructive generation or approval operations require an explicit target and `--yes` in non-interactive use.
- <a id="wf-cli-004"></a> **WF-CLI-004:** `compile`, `check`, `manifest`, and `conformance` MUST be deterministic and network-free unless a separately named online check is explicitly requested. `compile` MUST write all generated outputs through a temporary sibling and atomic replacement so a failure cannot leave a mixed generated set.
- <a id="wf-cli-005"></a> **WF-CLI-005:** JSON output MUST be canonical schema-versioned data written to stdout; diagnostics go to stderr. Secrets and approval tokens MUST never be printed.
- <a id="wf-cli-006"></a> **WF-CLI-006:** `run` exits after acceptance by default. `--wait` MAY wait for terminal status and then uses exit code `6` for any non-success terminal result.

## 16. Durability profiles

Wayfoundry 0.1 defines two implementable profiles and explicitly excludes distributed durability.

- <a id="wf-profile-001"></a> **WF-PROFILE-001:** **L1** is process-local execution with one built-in in-memory metadata backend and one built-in in-memory artifact backend. It is suitable for tests and local exploration; process loss loses active runs, events, approvals, checkpoints, artifact metadata, and artifact bytes. It accepts no configured `storage` value and makes no persistence or restart-recovery claim.
- <a id="wf-profile-002"></a> **WF-PROFILE-002:** **L2** persists events, checkpoints, operations, approvals, ready work, and artifact metadata so one runtime instance can recover after process restart without redoing known effects.
- <a id="wf-profile-003"></a> **WF-PROFILE-003:** The integrated L2 adapter MUST use SQLite in WAL mode for metadata and a filesystem content store for artifact bytes. Alternative adapters MAY claim L2 only if they pass the same conformance suite.
- <a id="wf-profile-004"></a> **WF-PROFILE-004:** Wayfoundry 0.1 does **not** claim L3: multi-active distributed scheduling, cross-region failover, consensus, globally exactly-once effects, or transparent rolling migration of active runs.
- <a id="wf-profile-005"></a> **WF-PROFILE-005:** A runtime MUST advertise `L1` or `L2` in build info and each run record. It MUST fail startup if configured for an unsupported profile.
- <a id="wf-profile-006"></a> **WF-PROFILE-006:** The production adapter path is PostgreSQL metadata plus object-storage artifacts under WF-PERSIST-047 through WF-PERSIST-050. Adapter choice does not change L2 semantics or imply distributed L3 execution.

The exact transactional and recovery behavior is specified in [Persistence and recovery](PERSISTENCE_AND_RECOVERY.md).

## 17. Build, compatibility, and conformance

- <a id="wf-conformance-001"></a> **WF-CONFORMANCE-001:** A release MUST publish runtime version, Go patch version, core spec version/commit, supported manifest/event/store schema versions, and claimed durability profiles.
- <a id="wf-conformance-002"></a> **WF-CONFORMANCE-002:** The conformance suite MUST include positive golden applications and negative fixtures for topology, category, contracts, policy, effects, recovery, redaction, inspection, and determinism.
- <a id="wf-conformance-003"></a> **WF-CONFORMANCE-003:** Two independent compilations of identical normalized source and configuration MUST produce byte-identical canonical manifests and definition digests.
- <a id="wf-conformance-004"></a> **WF-CONFORMANCE-004:** Fault-injection tests MUST cover every durable boundary identified in [Persistence and recovery](PERSISTENCE_AND_RECOVERY.md).
- <a id="wf-conformance-005"></a> **WF-CONFORMANCE-005:** A build MUST refuse to run a manifest with an unsupported schema version, runtime spec version, core commit, registry digest, or contract digest.
- <a id="wf-conformance-006"></a> **WF-CONFORMANCE-006:** Minor runtime releases MAY add backward-compatible readers and optional features. They MUST NOT silently reinterpret an existing manifest, event, checkpoint, approval, or operation record.
- <a id="wf-conformance-007"></a> **WF-CONFORMANCE-007:** Generated code and schemas are build artifacts and MUST be committed. `wayfoundry check` MUST fail if regeneration would change them.
- <a id="wf-conformance-008"></a> **WF-CONFORMANCE-008:** Every deployed instance MUST publish a machine-readable capability statement for its actual configured topology and adapters. It identifies the exact profile header, durability level, enabled optional capabilities, canonical store/artifact/model-provider/tool-adapter binding keys, runtime/build/configuration/definition and locked-module-graph digests, Go toolchain, and unsupported capabilities; source or framework capability alone is not a deployment claim. Concrete implementation identity comes from conventional package paths and immutable build evidence, not a configuration selector.
- <a id="wf-conformance-009"></a> **WF-CONFORMANCE-009:** A conformance, durability, compatibility, or change-safety claim MUST name the immutable test results and fault scenarios, build/dependency provenance, manifest and schema versions, configuration digest, adapter topology, and environment class used to establish it. A materially changed adapter, topology, build, or configuration requires new evidence before the claim is carried forward.
- <a id="wf-conformance-010"></a> **WF-CONFORMANCE-010:** Every change affecting a graph/tool contract, category or capability restriction, effect/resource policy, retry/replay/reconciliation rule, persistence/recovery boundary, or terminal/failure behavior MUST include tests for the affected contract validation, allowed and denied capability paths, and applicable success, empty, failure, partial, unknown, retry, and crash-window behavior. A change without those tests cannot pass release checking.

## 18. Deliberate 0.1 limitations

The following are out of scope and MUST NOT be implied by a 0.1 conformance claim:

- arbitrary dynamic graph construction or plugin loading;
- cycles without an explicit finite `Repeat` bound;
- task-to-task calls outside an orchestrator;
- live topology mutation for an active run;
- distributed multi-active scheduling or globally exactly-once external effects;
- automatic state or effect migration across breaking graph majors;
- compensating transactions unless an application models and authorizes them explicitly;
- untyped model-driven routing, arbitrary code in prompt templates, or provider-specific contracts in graph code;
- retention of full prompt, response, secret, or artifact content by default;
- a claim that cancellation reverses an effect or that an `unknown` outcome is a failure.

- <a id="wf-spec-004"></a> **WF-SPEC-004:** An implementation extension MUST use a namespaced manifest field or separately versioned capability and MUST be ignored only where the enclosing schema explicitly permits extensions.
- <a id="wf-spec-005"></a> **WF-SPEC-005:** An extension MUST NOT weaken category, authorization, approval, redaction, finite-limit, operation-intent, or compatibility requirements while claiming Wayfoundry 0.1 conformance.

## 19. Implementation acceptance gate

Runtime implementation is ready to begin only when:

1. every requirement ID appears in the repository coverage matrix;
2. normative Markdown, JSON Schemas, and fixtures agree on field names and enums;
3. the golden issue-triage application compiles to a byte-stable manifest;
4. an independent reviewer can predict category permissions, retry behavior, crash recovery, approval transitions, and visualization state from the specification alone;
5. all normative cross-links resolve and the documentation site builds in strict mode.

Passing this gate establishes design completeness, not runtime conformance.
