---
title: Authoring API
status: draft
audience: application, compiler, and runtime implementer
normative: true
requirements:
  - WF-AUTHOR-001
  - WF-AUTHOR-013
  - WF-AUTHOR-026
---

# Authoring API

## 1. Scope and notation

This document fixes the Go source surface that the Wayfoundry compiler recognizes. It specifies application-facing declarations, not runtime implementation types. Package names such as `flow`, `tool`, `model`, and `artifact` are normative API names; this specification intentionally chooses no Go module or import path.

Signatures use ordinary Go notation. A **closed** type has no application-implementable variants; an **opaque** value has no application-constructible representation.

- <a id="wf-author-001"></a> **WF-AUTHOR-001:** The compiler and generated bindings MUST implement the API and static semantics in this document without requiring reflection, package `init` registration, string definition IDs, or an application-selected module path.
- <a id="wf-author-002"></a> **WF-AUTHOR-002:** Argument, node/edge builders, graph/tool references, and outcome representations are closed. Application code MUST NOT implement, serialize, or persist runtime representations.
- <a id="wf-author-003"></a> **WF-AUTHOR-003:** An `any` parameter in a topology signature is only a syntactic slot for the statically listed handler or topology forms in this document. It is not dynamic dispatch; `wayfoundry check` MUST reject every other value before generation.

## 2. Graph declarations

### 2.1 Definition and dependency signatures

```go
type Definition[I, S, O any] struct { /* opaque */ }
type Argument interface { /* closed */ }
type NodeDeclaration interface { /* closed */ }
type EdgeDeclaration interface { /* closed */ }

func Orchestrator[I, S, O any](args ...Argument) Definition[I, S, O]
func ContextGraph[I, S, O any](args ...Argument) Definition[I, S, O]
func Task[I, S, O any](args ...Argument) Definition[I, S, O]

func Uses(refs ...tool.Reference) Argument
func Models(names ...string) Argument
func Limits(value LimitSet) Argument
func Init[I, S any](handler InitHandler[I, S]) Argument

func Chain(steps ...any) Argument
func Nodes(nodes ...any) Argument
func Edges(edges ...EdgeDeclaration) Argument

type LimitSet struct {
    WallClockMS uint64
    Transitions uint32
    ModelCalls  uint32
    ToolCalls   uint32
    Retries     uint32
    Concurrency uint16
}
```

- <a id="wf-author-004"></a> **WF-AUTHOR-004:** Graph constructors accept optional `Uses`, `Models`, `Limits`, `Init`, `Nodes`, and region declarations (`Parallel`, `Collection`, `Loop`) in any order, plus exactly one `Chain` or `Edges` connectivity declaration. Omitted dependency sets are empty and omitted limits inherit finite defaults. Duplicate option blocks are invalid.
- <a id="wf-author-005"></a> **WF-AUTHOR-005:** A standard Go doc comment on `Graph` populates the manifest `description` for documentation and inspection; it is not subject to rigid sentence-structure parsing and MUST NOT affect `definition_digest`. The graph major version is derived from its `v<major>` directory.
- <a id="wf-author-006"></a> **WF-AUTHOR-006:** The compiler derives `possible_outcomes` cleanly from graph structure and declared dependencies without requiring whole-program call-graph theorem proving: every graph includes `failed`; every graph with a reachable `Finish` includes `succeeded` and `empty`; and a graph whose reachable tools or child graphs can produce `partial` or `unknown` outcomes includes `partially_completed` or `outcome_unknown`.

The compiler generates graph `outcome_behavior` from this fixed profile table:

| Status | Canonical behavior |
| --- | --- |
| `succeeded` | The graph returned contract-valid `Output` through `flow.Finish`. |
| `empty` | The graph completed with no qualifying domain result and no ordinary failure. |
| `failed` | The graph ended with a structured failure and did not report success. |
| `partially_completed` | The graph preserved known completed work together with an unmet promised result. |
| `outcome_unknown` | The graph could not prove whether a reachable external effect completed. |

- <a id="wf-author-007"></a> **WF-AUTHOR-007:** `Uses` accepts only exact generated `tool.Ref[I,O]` values with no duplicate tool ID. `Models` accepts unique nonempty profile names supplied as string literals or permitted same-file constants. Both sets are canonicalized in the manifest.
- <a id="wf-author-008"></a> **WF-AUTHOR-008:** Every nonzero field supplied to `Limits` lowers the corresponding resolved default. Zero means "inherit," never unlimited. A value above an inherited or absolute ceiling is a compile error.

### 2.2 Canonical category declarations

All three categories share the exact same concise authoring syntax:

```go
// Coordinate one item through a child graph and return public output.
var Graph = flow.Orchestrator[Input, State, Output](
    flow.Chain(
        flow.Call(BuildInput, child.V1).Reduce(ReduceResult),
        flow.Finish(Present),
    ),
)
```

```go
// Gather and normalize data without mutation.
var Graph = flow.ContextGraph[Input, State, Output](
    flow.Chain(Prepare, flow.Finish(Present)),
)
```

```go
// Perform one bounded unit of work and project a validated result.
var Graph = flow.Task[Input, State, Output](
    flow.Chain(Prepare, flow.Finish(Present)),
)
```

- <a id="wf-author-009"></a> **WF-AUTHOR-009:** `Orchestrator`, `ContextGraph`, and `Task` MUST agree with the conventional category directory and category capability matrix. Their type arguments MUST be the package's exported `Input`, `State`, and `Output` contract structs.
- <a id="wf-author-010"></a> **WF-AUTHOR-010:** Graph declarations MUST contain only approved static forms. Computed or stored topology builders are invalid.

## 3. Handler types and stable node names

```go
type NodeHandler[S any] func(NodeContext, S) (S, error)
type InitHandler[I, S any] func(NodeContext, I) (S, error)
type Router[S any] func(NodeContext, S) (Route, error)
type JoinHandler[S any] func(NodeContext, Branches[S]) (S, error)
type Reducer[S, O any] func(NodeContext, S, O) (S, error)
type FinishHandler[S, O any] func(NodeContext, S) (O, error)

type Route string
type NodeContext interface {
    tool.Invoker
    model.Invoker
    artifact.Invoker

    Deadline() (time.Time, bool)
    Done() <-chan struct{}
    Err() error
    Now(key string) (time.Time, error)
    RandomUint64(key string, upperExclusive uint64) (uint64, error)
    /* closed: application implementations are invalid */
}
type CapabilityError struct { /* opaque runtime-issued value */ }
func (e *CapabilityError) Error() string
func (e *CapabilityError) Failure() tool.Failure
func Empty() error
func Fail(failure tool.Failure) error
```

`NodeContext` is a runtime-provided, nonserializable capability interface. Tool, model, and artifact access respects the enclosing node kind and graph category. It MUST NOT appear in `Input`, `State`, `Output`, tool contracts, events, artifacts, or public API payloads.

- <a id="wf-author-011"></a> **WF-AUTHOR-011:** Ordinary nodes in any graph category have signature `func(flow.NodeContext, State) (State, error)`. Initializers, routers, joins, collection items, approvals, call mappers, reducers, and finish handlers MUST use their specialized signatures.
- <a id="wf-author-012"></a> **WF-AUTHOR-012:** Handler references MUST be direct exported functions declared in `nodes.go` (or optional split files such as `node_<name>.go` in the same graph package). Node IDs derive mechanically from the exported symbol name, never function pointers or display labels.
- <a id="wf-author-013"></a> **WF-AUTHOR-013:** A handler receives an immutable logical state snapshot and returns a complete next value. On `nil` error, the runtime validates and commits the returned state before scheduling successors. On any non-nil error, the returned state is discarded while already durable tool outcomes, approvals, and artifacts remain facts. Error interpretation uses the closed precedence below:

1. `flow.Empty()` is accepted only from a finish handler and produces `empty`.
2. `flow.Fail(failure)` produces `failed` with that validated failure.
3. The sealed error returned directly by `tool.Outcome.Err()` preserves `empty`, `failed`, `partial` as `partially_completed`, or `unknown` as `outcome_unknown`.
4. A runtime-created `flow.CapabilityError` returned directly by `model.Structured`, an `artifact` call, `Now`, or `RandomUint64` produces `failed` with its validated `Failure`.
5. Direct `context.Canceled` (corroborated by durable cancellation) produces `cancelled`; direct `context.DeadlineExceeded` produces `timeout` or `budget_exhausted`.
6. Every other non-nil error is a redacted `bug` failure.

`Now` and `RandomUint64` record their yielded values under a handler-local literal `key` (and append `node.value_recorded` with kind and digest) so attempt recovery replays the exact same value. Pure control handlers (`Router`, `Join`, `Init`, `Approve`, `Call` mapper, `Reduce`, `Finish`) cannot call clock or randomness methods.

## 4. Topology combinators

### 4.1 Input initialization

- <a id="wf-author-058"></a> **WF-AUTHOR-058:** `flow.Init` MAY appear at most once in a graph constructor. Its handler receives validated public `Input` and returns initial `State`, becoming the first executable node with a generated edge to the entry node.
- <a id="wf-author-059"></a> **WF-AUTHOR-059:** `flow.Init` MAY be omitted whenever `State` embeds `Input` directly (`type State struct { Input; ... }`) with zero-valid extra fields, OR when every `Input` JSON field matches a `State` field of identical schema and compatible requiredness and every remaining `State` field is optional or zero-valid.
- <a id="wf-author-060"></a> **WF-AUTHOR-060:** Generated initialization is a contract-boundary mapping, not a node or transition. The generated registry records its field mapping and `definition_digest` covers it. If `WF-AUTHOR-059` cannot prove a single mapping, the author writes `flow.Init(Initialize)`.
- <a id="wf-author-061"></a> **WF-AUTHOR-061:** Public `Input` is available only to the initializer. After initial `State` commits, ordinary nodes receive `State`. A restart restores committed state and MUST NOT rerun a completed initializer.

### 4.2 Chain, edges, routing, regions, and child calls

```go
func StartAt(node any) EdgeDeclaration
func Edge(from, to any) EdgeBuilder
func Router[S any](handler Router[S]) NodeDeclaration
func Join[S any](handler JoinHandler[S]) NodeDeclaration
func Call[S, I, O any](mapper func(S) (I, error), child GraphRef[I, O]) CallBuilder[S, O]
func (b CallBuilder[S, O]) Reduce(reducer Reducer[S, O]) NodeDeclaration
func Parallel(name string, fork any, branches ...any) ParallelBuilder
func Collection[S, I any](name string, selectFn any, keyFn any, itemFn any) CollectionBuilder
func Loop(name string) LoopBuilder
```

`Branches[S]` exposes immutable `Base`, `Len`, and declaration-ordered `At`; each branch exposes `Ordinal`, `Key`, `Status`, optional `State`, safe `Failure`, and sealed `Err`. `ItemContext[I]` extends `NodeContext` with `Item`, `Key`, and `Index`.

- <a id="wf-author-014"></a> **WF-AUTHOR-014:** Connectivity MUST be declared with either `flow.Chain` or `flow.Edges` (plus optional region declarations). Nodes referenced in `Chain`, `Edges`, `Parallel`, or `Collection` are inferred automatically; optional `flow.Nodes` order never implies execution. A non-success propagates unless an explicit outcome edge or region semantics handles it.
- <a id="wf-author-015"></a> **WF-AUTHOR-015:** `Finish` MUST be terminal and explicitly project `State` to public `Output`. Every successfully reachable path ends at `Finish`; output is never inferred.
- <a id="wf-author-016"></a> **WF-AUTHOR-016:** `flow.Router` MAY appear in any graph category (`Orchestrator`, `Task`, or `ContextGraph`) and MUST have unique literal `.Route(key)` edges plus exactly one `.Default()` edge. A route selects its matching edge; an unmatched or empty route selects `.Default()`.
- <a id="wf-author-017"></a> **WF-AUTHOR-017:** Router handlers MUST be deterministic and effect-free (no model, tool, child, artifact, clock, or randomness calls). Router errors fail the graph.
- <a id="wf-author-018"></a> **WF-AUTHOR-018:** `flow.Parallel` MAY appear in any graph category and MUST declare a fork, at least two ordered branches, and one `Join`. Each branch receives an isolated copy of base state; the join sees terminal branch results in declaration order. `flow.Parallel` implies its fork-to-branch and branch-to-join edges without repeating them in `flow.Edges`. Sealed `partial` and `unknown` outcomes retain their certainty.
- <a id="wf-author-019"></a> **WF-AUTHOR-019:** Any `Parallel` or `Collection` region with potentially mutating concurrent branches MUST declare `IndependentEffects()` and pass runtime disjoint-scope proof before concurrent mutation begins.
- <a id="wf-author-020"></a> **WF-AUTHOR-020:** `Collection` selector, item, key, and join handlers MUST be direct references. The selector returns a bounded deterministic slice; every key MUST be nonempty, stable, and unique before any item starts.
- <a id="wf-author-021"></a> **WF-AUTHOR-021:** Collection items MUST use isolated state and stable item identity. Join order is selector order; empty collections still execute the join. Effectful item execution requires `IndependentEffects()` and runtime disjointness proof.
- <a id="wf-author-022"></a> **WF-AUTHOR-022:** Explicit edges MAY form cycles only through declared bounded `Loop` headers. A deterministic `Router` chooses whether to follow a feedback edge or exit.
- <a id="wf-author-023"></a> **WF-AUTHOR-023:** `MaxVisits` MUST be a direct integer literal or same-file constant in `1..256`. Exceeding `MaxVisits` fails with `budget_exhausted`; lower inherited budgets stop execution sooner.
- <a id="wf-author-024"></a> **WF-AUTHOR-024:** A `Call` mapper and child reference MUST be direct and typed; the mapper is deterministic and receives only parent `State`. `.Reduce(fn)` is optional; when provided, `fn` is deterministic, effect-free, and updates parent `State` from validated `ChildOutput`. When omitted, a succeeded child leaves parent `State` unchanged.
- <a id="wf-author-025"></a> **WF-AUTHOR-025:** Only a `succeeded` child supplies validated `Output` to a reducer. Explicit `empty` or `failed` edges MAY route non-success outcomes without output; unhandled outcomes propagate. `partially_completed` and `outcome_unknown` preserve certainty. Child-private state never crosses the boundary.

### 4.3 Durable approval

```go
type ApprovalRequest[P any] struct {
    Summary        string
    Preview        P
    ExpiresAfterMS uint64
}

type ApprovalHandler[S, P any] func(NodeContext, S) (ApprovalRequest[P], error)
func Approve[S, P any](request ApprovalHandler[S, P]) NodeDeclaration
```

- <a id="wf-author-026"></a> **WF-AUTHOR-026:** The approval handler is direct and returns a nonempty safe summary, a contract-valid bounded preview, and a finite positive expiry. On first reach the runtime evaluates it once, commits the request, and waits; resume reuses the committed request.
- <a id="wf-author-027"></a> **WF-AUTHOR-027:** An approved decision completes the node with state unchanged. Rejected, expired, or cancelled decisions terminate it with the corresponding structured failure and schedule no successor. `flow.Approve` is workflow control only and does not waive per-operation tool authorization or approval.

### 4.4 Typed finish

```go
func Finish[S, O any](handler FinishHandler[S, O]) NodeDeclaration
```

- <a id="wf-author-028"></a> **WF-AUTHOR-028:** A finish handler is direct, deterministic, and effect-free. Returning `(output, nil)` validates `Output` and terminates the graph as `succeeded`. Returning `(zero, flow.Empty())` terminates it as `empty`. Returning `flow.Fail(failure)` terminates it as `failed`; any other error is a redacted `bug` failure.
- <a id="wf-author-029"></a> **WF-AUTHOR-029:** A finish output contains only the graph's versioned public `Output` DTO (including locator-free artifact references where applicable). Private state and runtime-native values MUST NOT leak.

### 4.5 Transition accounting

- <a id="wf-author-030"></a> **WF-AUTHOR-030:** Each admitted work-node attempt consumes one transition. Provider attempts also consume model/retry budgets. Edges, generated initialization, and loop bookkeeping are not independently charged. Child graphs share the parent's resource envelope.
- <a id="wf-author-031"></a> **WF-AUTHOR-031:** Waiting and resuming an approval does not charge a second transition for the same attempt; a retry is a new attempt and does. `transitions` is the sole configuration and manifest field name.

### 4.6 Structured model invocation

```go
package model

type Invoker interface { /* closed capability */ }
func Structured[V, O any](ctx Invoker, profile string, view V) (O, error)
```

`flow.NodeContext` implements `model.Invoker`; `tool.Context`, routers, joins, reducers, and core packages do not. The runtime/provider boundary is a simple provider-neutral interface wired via `wayfoundrygen.Providers`:

```go
package model

type Provider interface {
    Invoke(context.Context, Request) (Response, *ProviderError)
}
```

`Request` exposes read-only `ModelCallID`, `ProviderAttempt`, `ProviderKey`, `ProviderModel`, `Prompt`, `ResponseSchema`, `ResponseSchemaDigest`, `Parameters`, and `Deadline`. `Response` carries `StructuredJSON`, optional `ProviderRequestID`, and closed `Usage` (`provider`, `estimated`, or `unavailable`). `ProviderError` carries closed `Kind` (`cancelled`, `timeout`, `rate_limited`, `unavailable`, `refused`, `invalid_response`, `internal`), `SafeMessage`, `Retryable`, optional `ProviderRequestID`, and `Usage`.

- <a id="wf-author-052"></a> **WF-AUTHOR-052:** `model.Structured` is the only application-facing model invocation. Its context MUST be the current ordinary node's `flow.NodeContext`, its literal profile MUST appear in `flow.Models`, and `V` and `O` MUST be concrete schema-supported contracts.
- <a id="wf-author-053"></a> **WF-AUTHOR-053:** Each model node MUST contain one direct `model.Structured` call and no tool, child, artifact, clock, or randomness call. Additional model steps are declared as separate named nodes in the graph.
- <a id="wf-author-054"></a> **WF-AUTHOR-054:** The compiler derives `prompt_<node>.md.tmpl` from the handler's conventional node name, parses it statically, and requires every template variable to resolve to a field of `V`.
- <a id="wf-author-055"></a> **WF-AUTHOR-055:** The generated response schema comes from `O`. The runtime MUST validate provider output against that schema before returning it; invalid output returns a structured `validation` or `dependency` failure.
- <a id="wf-author-056"></a> **WF-AUTHOR-056:** `model.Structured` resolves profile configuration, budgets, digests, redaction, retry, and usage through the wired `model.Provider` boundary. Application code MUST NOT call provider SDKs directly or let model output widen bindings, policy, approval, effects, or topology.
- <a id="wf-author-057"></a> **WF-AUTHOR-057:** A model node manifest record MUST contain its profile, prompt source/digest, prompt-view contract/digest, and response contract/digest. Start and completion events record the durable `model_call_id`, `provider_attempt`, digests, latency, usage, and outcome without leaking raw prompts or responses by default.

### 4.7 Run-owned artifacts

```go
package artifact

type Invoker interface { /* closed capability */ }
type Ref struct { /* immutable, versioned public DTO */ }
type Sensitivity string

const (
    Public       Sensitivity = "public"
    Internal     Sensitivity = "internal"
    Confidential Sensitivity = "confidential"
    Restricted   Sensitivity = "restricted"
)

func CommitJSON[V any](ctx Invoker, logicalRole string, sensitivity Sensitivity, value V) (Ref, error)
func CommitBytes(ctx Invoker, logicalRole, mediaType string, sensitivity Sensitivity, value []byte) (Ref, error)
func ReadJSON[V any](ctx Invoker, ref Ref) (V, error)
func ReadBytes(ctx Invoker, ref Ref, maxBytes uint64) ([]byte, error)
```

`Ref` exposes `ArtifactID()`, `Version()`, `MediaType()`, `SizeBytes()`, `Digest()`, `LogicalRole()`, and `Sensitivity()`.

- <a id="wf-author-062"></a> **WF-AUTHOR-062:** `logicalRole` (`^[a-z][a-z0-9_]{0,63}$`), `sensitivity`, `mediaType`, and `maxBytes` are bounded literals. `CommitJSON` derives `application/json` and requires schema-supported `V`.
- <a id="wf-author-063"></a> **WF-AUTHOR-063:** A commit canonicalizes and hashes content, writes bytes and private locator metadata through the configured backend, verifies the result, and durably commits the immutable positive version before returning `artifact.Ref`.
- <a id="wf-author-064"></a> **WF-AUTHOR-064:** `artifact.Ref` is the locator-free `ArtifactRef` DTO defined by `WF-ARTIFACT-002`. Version and byte size MUST fit within the I-JSON safe integer ceiling (`9007199254740991`).
- <a id="wf-author-065"></a> **WF-AUTHOR-065:** Reads authorize `(artifact_id, version, digest)`, resolve the private locator inside the backend, enforce sensitivity and size, verify digest and byte count, and only then return data.
- <a id="wf-author-066"></a> **WF-AUTHOR-066:** Artifact commit/read calls are permitted in ordinary named nodes in any graph category (Orchestrator, Task, or ContextGraph); a node that commits an artifact has manifest kind `artifact`. Tools, routers, joins, reducers, initializers, finish handlers, and `app/core` cannot call artifact commit/read APIs.
- <a id="wf-author-067"></a> **WF-AUTHOR-067:** A tool MAY attach already committed `artifact.Ref` values to `tool.Outcome` with `tool.WithArtifacts`, without exposing secrets or storage locators.
- <a id="wf-author-068"></a> **WF-AUTHOR-068:** The built-in L1 in-memory artifact backend and integrated L2 local filesystem backend implement the same commit/read contract and locator-free `artifact.Ref`. Storage roots and locators remain runtime configuration, never graph state or events.

## 5. Tool declarations

### 5.1 Definition, references, effects, and options

```go
type Definition[I, O any] struct { /* opaque */ }
type Reference interface { /* closed */ }
type Ref[I, O any] struct { /* opaque, implements Reference */ }
type Option interface { /* closed */ }
type Context interface {
    Deadline() (time.Time, bool)
    Done() <-chan struct{}
    Err() error
    Cancellation() context.Context
    OperationID() string
    Attempt() uint32
    Effects() []Effect
    Scopes() []string
    IdempotencyKey() (string, bool)
    /* closed */
}
type PreviewContext interface {
    Deadline() (time.Time, bool)
    Done() <-chan struct{}
    Err() error
    OperationID() string
    Effects() []Effect
    Scopes() []string
    /* closed */
}

func Adapter[A any](ctx Context) A

func Pure[I, O any](run Handler[I, O], options ...Option) Definition[I, O]
func Read[I, O any](run Handler[I, O], options ...Option) Definition[I, O]
func Write[I, O any](run Handler[I, O], options ...Option) Definition[I, O]
func Communicate[I, O any](run Handler[I, O], options ...Option) Definition[I, O]
func Destroy[I, O any](run Handler[I, O], options ...Option) Definition[I, O]

func Scope(template string) Option
func Also(effects ...Effect) Option
func Idempotency[I any](key func(I) string) Option
func Reconcile[I, O any](handler ReconcileHandler[I, O]) Option
func NeverAutoRetry() Option
func Target(options ...TargetOption) Option
func DefineTarget(options ...TargetProfileOption) TargetProfile
func StrongConsistency() TargetProfileOption
func EventualConsistency(settleWindow time.Duration, options ...EventualOption) TargetProfileOption
func MaxProbes(n uint32) EventualOption
func SupportsIdempotencyKeys(options ...IdempotencyOption) TargetProfileOption
func NoIdempotencyKeys() TargetProfileOption
func Retention(d time.Duration) IdempotencyOption
func Unverifiable() TargetProfileOption
func IdempotencyKey[I any](key func(I) string, options ...IdempotencyOption) TargetOption
func VerifyWith[I, O any](handler ReconcileHandler[I, O]) TargetOption
func Preview[I, P any](handler PreviewHandler[I, P]) Option
```

- <a id="wf-author-032"></a> **WF-AUTHOR-032:** A tool constructor receives one direct `Run` handler followed by one or more `Scope` options and optional `Also`, retry (`Idempotency`, `Reconcile`, or `NeverAutoRetry`), and `Preview` options in any order (duplicates other than `Scope` are invalid). `Destroy` and `Communicate` require one `Preview`; `Pure` permits none. Standard Go doc comments populate `description` without entering `definition_digest`.
- <a id="wf-author-033"></a> **WF-AUTHOR-033:** The compiler derives tool `possible_outcomes` from its declared effect class without whole-program call-graph theorem proving: `pure` and `read` tools have `ok`, `empty`, `partial`, and `failed`; `write`, `communicate`, and `destroy` tools additionally include `unknown`.
- <a id="wf-author-034"></a> **WF-AUTHOR-034:** Constructor base effect sets are: `Pure` = `{pure}`, `Read` = `{read}`, `Write` = `{write}`, `Communicate` = `{communicate}`, and `Destroy` = `{write,destroy}`. `Also` adds additional non-pure effects; adding `destroy` also adds `write`. Complete effect sets serialize in canonical order `pure`, `read`, `write`, `communicate`, `destroy`.
- <a id="wf-author-035"></a> **WF-AUTHOR-035:** One or more `Scope` templates are required for every tool. A template has the form `<namespace>:<path>` where path segments are lowercase literals or `{lower_snake_input_field}` placeholders bound to required scalar input fields. Runtime expansion NFC-normalizes strings, rejects `.`/`..`/empty segments, and percent-encodes non-unreserved bytes with upper-case hex. Two resolved scopes overlap when their namespaces match and either segment vector is a prefix of the other; concurrent mutating operations MUST be pairwise disjoint.
- <a id="wf-author-036"></a> **WF-AUTHOR-036:** `Read` defaults to `safe_retry`; mutating or communicating tools default to `never_auto_retry` unless they declare `Idempotency` or `Reconcile`. `Pure` accepts no retry option.
- <a id="wf-author-037"></a> **WF-AUTHOR-037:** A preview handler (`func(tool.PreviewContext, Input) (Preview, error)`) is deterministic and effect-free and runs before approval. When a `Write` has no declared preview, the runtime generates the safe metadata preview `{tool_id, effects, normalized_scopes, input_digest}`.
- <a id="wf-author-069"></a> **WF-AUTHOR-069:** A non-`Pure` tool that talks to an external client MAY declare an exported `Adapter` interface in `tool.go` or `adapter.go` and acquire it via `tool.Adapter[Adapter](ctx)`. The generated `wayfoundrygen.Adapters` struct wires that interface directly at bootstrap. `Pure` tools MUST NOT declare or acquire an adapter.
- <a id="wf-author-070"></a> **WF-AUTHOR-070:** An adapter method receives `tool.Context` and application-owned input, keeps provider clients and credentials behind the interface, and returns application-owned data plus `*tool.AdapterError` (never `tool.Outcome`, routes, or raw provider errors).
- <a id="wf-author-071"></a> **WF-AUTHOR-071:** `AdapterError` certainty is `not_performed` or `outcome_unknown` (the latter valid only for mutating/communicating tools). `Run` maps adapter results to `OK`, `Empty`, `Partial`, `Fail`, or `Unknown`.

### 5.2 Invocation from a graph

```go
type Invoker interface { /* closed capability */ }
func Call[I, O any](ctx Invoker, ref Ref[I, O], input I) Outcome[O]
```

- <a id="wf-author-038"></a> **WF-AUTHOR-038:** `tool.Call` validates input, verifies the reference appears in `flow.Uses`, expands scopes, authorizes, obtains any required approval, and executes through the durable operation protocol. Direct `Run` calls, string tool IDs, undeclared references, and nested calls from `tool.Context` are invalid.
- <a id="wf-author-039"></a> **WF-AUTHOR-039:** Tool and `app/core` code may return only typed results or tool outcomes and MUST NOT select, inject, or mutate caller routes or graph topology.

### 5.3 Tool outcomes and failures

```go
func OK[O any](output O, options ...OutcomeOption) Outcome[O]
func Empty[O any](options ...OutcomeOption) Outcome[O]
func Partial[O any](output O, failure Failure, options ...OutcomeOption) Outcome[O]
func Fail[O any](failure Failure, options ...OutcomeOption) Outcome[O]
func Unknown[O any](failure Failure, options ...OutcomeOption) Outcome[O]
func WithArtifacts(refs ...artifact.Ref) OutcomeOption

func NewFailure(code string, kind FailureKind, safeMessage string, options ...FailureOption) Failure
func Retryable(value bool) FailureOption
func Detail(key, safeValue string) FailureOption
func Because(cause Failure) FailureOption
```

- <a id="wf-author-040"></a> **WF-AUTHOR-040:** `OK` requires output and no failure; `Empty` has neither; `Partial` requires both output and failure; `Fail` and `Unknown` require failure and no output. `Unknown` is never automatically retryable.
- <a id="wf-author-041"></a> **WF-AUTHOR-041:** `Outcome` is constructed only through the closed constructors above. `Err()` returns `nil` only for `ok` and otherwise preserves `empty`, `partial`, `failed`, or `unknown` for graph propagation.
- <a id="wf-author-042"></a> **WF-AUTHOR-042:** `NewFailure` requires a stable uppercase code (`^[A-Z][A-Z0-9_]{2,63}$`), a closed `WF-ERROR-002` kind, and a bounded redacted safe message. Details are bounded to 32 safe string entries (≤ 512 scalars each) and acyclic cause chains to depth 16.

### 5.4 Reconciliation

```go
type ReconcileRequest[I any] struct {
    OperationID          string
    Input                I
    IdempotencyKeyDigest string
    Attempt              uint32
}

type ReconcileHandler[I, O any] func(Context, ReconcileRequest[I]) ReconcileResult[O]
func Reconciled[O any](outcome Outcome[O]) ReconcileResult[O]
func Absent[O any]() ReconcileResult[O]
func ReconcilePending[O any](safeReason string) ReconcileResult[O]
func ReconcileUnknown[O any](failure Failure) ReconcileResult[O]
```

- <a id="wf-author-043"></a> **WF-AUTHOR-043:** A reconcile handler is direct and read-only. It returns `Reconciled`, `Absent`, `ReconcilePending`, or `ReconcileUnknown` from external evidence and MUST NOT perform or retry the mutation itself. `Absent` is forbidden for eventually consistent targets.
- <a id="wf-author-044"></a> **WF-AUTHOR-044:** `Reconciled` accepts a known non-`unknown` outcome; `Absent` permits a retry on strongly consistent targets when policy and budgets allow; `ReconcilePending` schedules bounded read-only re-probing within the settle window and probe ceiling without re-running the write; `ReconcileUnknown` leaves the operation `unknown`.

## 6. Static grammar and invalid forms

- <a id="wf-author-045"></a> **WF-AUTHOR-045:** Static checking MUST reject dynamic connectivity, unknown constructors, hidden concurrency, arbitrary builder variables, closures in topology declarations, computed identities, and duplicate option blocks.
- <a id="wf-author-046"></a> **WF-AUTHOR-046:** Checking MUST reject ambiguous successors, missing router defaults, unjoined parallel/collection groups, unkeyed collections, unbounded cycles, nonterminal `Finish`, undeclared bindings, incompatible category/effect combinations, and manually fabricated outcomes.
- <a id="wf-author-047"></a> **WF-AUTHOR-047:** The analyzer MUST reject public contract DTOs containing `NodeContext`, `tool.Context`, `Outcome`, builder/reference/registry/store/checkpoint objects, adapter clients, or function values.
- <a id="wf-author-048"></a> **WF-AUTHOR-048:** Compilation MUST be closed-world and application-directed: graph and tool packages may import conforming `app/core` helpers, but neither `app/core` nor tools may import graph packages or generated runtime internals.

## 7. Manifest projection

- <a id="wf-author-049"></a> **WF-AUTHOR-049:** Each graph and tool manifest record MUST project a `public_contract` object containing `major_version`, `possible_outcomes`, and `outcome_behavior`. Major comes from the directory path, possible outcomes from `WF-AUTHOR-006`/`WF-AUTHOR-033`, and outcome behavior from the fixed profile tables.
- <a id="wf-author-050"></a> **WF-AUTHOR-050:** The compiler MUST derive the manifest without executing handlers. Explicit initialization (when present) is first, followed by work nodes in deterministic declaration order and edges in declaration order.
- <a id="wf-author-051"></a> **WF-AUTHOR-051:** Generated `GraphRef` and `tool.Ref` values bind canonical ID, major version, typed `Input`/`Output` aliases, contract digests, and category/effect metadata. Application code cannot fabricate them.
