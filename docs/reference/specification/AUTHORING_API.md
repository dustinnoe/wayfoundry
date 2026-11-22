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

This document fixes the proposed Go source surface that the Wayfoundry compiler recognizes. It specifies application-facing declarations, not runtime implementation types. Package names such as `flow` and `tool` are normative API names; this specification intentionally chooses no Go module or import path.

Signatures below use ordinary Go notation. A type described as **closed** has no application-implementable variants. A value described as **opaque** has no application-constructible representation. The implementation MAY use different unexported representations, but conforming source and generated bindings MUST type-check as if the signatures and behavior below were present.

- <a id="wf-author-001"></a> **WF-AUTHOR-001:** The compiler and generated bindings MUST implement the API and static semantics in this document without requiring reflection, package `init` registration, string definition IDs, or an application-selected module path.
- <a id="wf-author-002"></a> **WF-AUTHOR-002:** `Argument`, `Topology`, graph/tool references, builder values, `Outcome`, `Branches`, and reconciliation results are closed or opaque as marked. Application code MUST NOT implement, construct, serialize, or persist their runtime representation.
- <a id="wf-author-003"></a> **WF-AUTHOR-003:** An `any` parameter in a topology signature is only a syntactic slot for one of the statically listed handler or topology forms in this document. It is not dynamic dispatch. `wayfoundry check` MUST reject every other value before generation.

## 2. Graph declarations

### 2.1 Definition and dependency signatures

```go
type Definition[I, S, O any] struct { /* opaque */ }
type Argument interface { /* closed */ }
type Topology interface { Argument /* closed */ }

func Orchestrator[I, S, O any](args ...Argument) Definition[I, S, O]
func ContextGraph[I, S, O any](args ...Argument) Definition[I, S, O]
func Task[I, S, O any](args ...Argument) Definition[I, S, O]

func Uses(refs ...tool.Reference) Argument
func Models(names ...string) Argument
func Limits(value LimitSet) Argument

type LimitSet struct {
    WallClockMS uint64
    Transitions uint32
    ModelCalls  uint32
    ToolCalls   uint32
    Retries     uint32
    Concurrency uint16
}

```

- <a id="wf-author-004"></a> **WF-AUTHOR-004:** A top-level graph constructor receives, in canonical order, zero or one `Uses`, zero or one `Models`, zero or one `Limits`, and exactly one final `Topology`. An omitted `Uses` or `Models` means an empty set; an omitted `Limits` resolves to the specification defaults. Duplicate, reordered, or post-topology arguments are a compile error.
- <a id="wf-author-005"></a> **WF-AUTHOR-005:** The required declaration comment has the exact form `Graph: <purpose>. <semantics>`. The first sentence after `Graph:` is the nonempty externally meaningful purpose. All remaining normalized sentences are the nonempty observable semantics. Both are bounded UTF-8 semantic input to the definition digest. The graph major is derived from its `v<major>` directory, not supplied in source.
- <a id="wf-author-006"></a> **WF-AUTHOR-006:** The compiler derives `possible_outcomes` by closed-world analysis. Every graph includes `failed`; a reachable `Finish` includes `succeeded`; and reachable propagated empty, partial, or uncertain child/tool outcomes include `empty`, `partially_completed`, or `outcome_unknown`. The compiler MAY omit an outcome only when it proves every reachable occurrence is handled. If it cannot determine a conservative closed set through the permitted static call graph, compilation fails.

The compiler generates graph `outcome_behavior` from this fixed profile table; applications do not repeat it:

| Status | Canonical behavior |
| --- | --- |
| `succeeded` | The graph returned contract-valid `Output` through `flow.Finish`. |
| `empty` | The graph completed with no qualifying domain result and no ordinary failure. |
| `failed` | The graph ended with a structured failure and did not report success. |
| `partially_completed` | The graph preserved known completed work together with an unmet promised result. |
| `outcome_unknown` | The graph could not prove whether a reachable external effect completed. |
- <a id="wf-author-007"></a> **WF-AUTHOR-007:** `Uses` accepts only exact generated `tool.Ref[I,O]` values, erases their type only for the declaration set, and contains no duplicate tool ID. `Models` accepts unique nonempty profile names supplied as direct string literals or permitted constants under WF-DSL-005. Both sets are canonicalized in the manifest; declaration order grants no runtime priority.
- <a id="wf-author-008"></a> **WF-AUTHOR-008:** Every nonzero field supplied to `Limits` lowers the corresponding resolved default. Each field value is a direct integer literal or permitted constant under WF-DSL-005. Zero means “not overridden,” never unlimited. A value above an inherited or absolute ceiling is a compile error rather than a widening request.

### 2.2 Canonical category declarations

The following declarations show the complete shape. Contract and handler bodies remain in their conventional files.

```go
// Graph: Route one support request. Call one typed child and return its reviewed result.
var Graph = flow.Orchestrator[Input, State, Output](
    flow.Seq(
        ChooseWork,
        flow.Call(BuildTaskInput, workitem.V1).Merge(MergeTaskOutput),
        flow.Finish(PresentResult),
    ),
)
```

```go
// Graph: Gather issue evidence. Read declared sources and return bounded evidence without domain mutation.
var Graph = flow.ContextGraph[Input, State, Output](
    flow.Uses(getissue.V1),
    flow.Seq(LoadIssue, flow.Finish(ProjectEvidence)),
)
```

```go
// Graph: Create a reviewed issue. Create at most one issue after a durable approval.
var Graph = flow.Task[Input, State, Output](
    flow.Uses(createissue.V1),
    flow.Seq(
        PrepareIssue,
        flow.Approve(RequestApproval),
        CreateIssue,
        flow.Finish(ProjectCreatedIssue),
    ),
)
```

- <a id="wf-author-009"></a> **WF-AUTHOR-009:** `Orchestrator`, `ContextGraph`, and `Task` MUST agree with the conventional category directory and category capability matrix. Their type arguments MUST be the package's exported `Input`, `State`, and `Output` contract structs.
- <a id="wf-author-010"></a> **WF-AUTHOR-010:** `Graph` declaration arguments MUST be direct approved calls, handler/generated references, primitive literals, approved composite literals, or direct permitted scalar constants under WF-DSL-005. Metadata or builder values assigned to variables, returned by helpers, selected by conditions, or assembled from slices are invalid even if their Go types are assignable.

## 3. Handler types and stable node names

```go
type NodeHandler[S any] func(NodeContext, S) (S, error)
type Router[S any] func(NodeContext, S) (Route, error)
type JoinHandler[S any] func(NodeContext, Branches[S]) (S, error)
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

`NodeContext` is a runtime-provided, nonserializable capability interface. `Deadline`, `Done`, and `Err` expose only the attempt deadline and cooperative cancellation; `Err` returns only `nil`, `context.Canceled`, or `context.DeadlineExceeded`. There is no `Value` method or ambient dependency container. Tool, model, and artifact use still depends on the enclosing node kind and graph category. Wayfoundry emits attempt observations automatically; 0.1 has no application-authored log or event capability on this interface. It is not a public workflow data transfer object (DTO) and MUST NOT appear in `Input`, `State`, `Output`, tool contracts, events, artifacts, or process/language API payloads.

- <a id="wf-author-011"></a> **WF-AUTHOR-011:** A direct node element has semantic signature `func(flow.NodeContext, State) (State, error)`. Initializer, router, join, item, approval, call-mapper, call-merge, repeat-predicate, and finish handlers MUST use their exact specialized signatures below and MUST NOT be substituted for ordinary nodes.
- <a id="wf-author-012"></a> **WF-AUTHOR-012:** Each handler reference is a direct exported function declared in its reversible conventional `node_<lower_snake>.go` file. The compiler derives the lower-snake node ID from that file/symbol mapping. It MUST NOT derive identity from a function pointer, display label, or source order.
- <a id="wf-author-013"></a> **WF-AUTHOR-013:** A handler receives a logical immutable state snapshot. It MUST return a complete next value and MUST NOT retain or mutate aliases after return. On `nil` error, the runtime validates and commits the returned state before a successor is ready. On any non-nil error, the returned state is discarded; already durable tool outcomes, effects, approvals, and artifacts remain facts. Error interpretation uses the closed precedence below; an implementation MUST NOT add another application-visible error class. A handler cannot create topology, select undeclared bindings, or return a caller route.

The direct returned error is interpreted exactly once, without unwrapping application wrappers:

1. `flow.Empty()` is accepted only from a finish handler and produces `empty`.
2. `flow.Fail(failure)` produces `failed` with that validated failure.
3. The sealed error returned directly by `tool.Outcome.Err()` preserves `empty`, `failed`, `partial` as `partially_completed`, or `unknown` as `outcome_unknown`.
4. A runtime-created `flow.CapabilityError` returned directly by `model.Structured`, an `artifact` call, `Now`, or `RandomUint64` produces `failed` with its validated `Failure`. These APIs use `validation`, `dependency`, `timeout`, `budget_exhausted`, `cancelled`, or `incompatible_definition` as applicable and never expose a provider error.
5. A direct `context.Canceled` is `cancelled` only when `ctx.Err()` is also `context.Canceled` and the durable run cancellation already exists. A direct `context.DeadlineExceeded` is `failed` with `timeout`, or `budget_exhausted` when the persisted run deadline or budget caused it.
6. Every other non-nil error, including a wrapped sealed error or a cancellation value not corroborated by the context and durable record, is a redacted `bug` failure.

The runtime resolves a concurrently observed returned error and cancellation by this order; it never changes a known or unknown external-effect result into `cancelled`. `CapabilityError` has no public constructor or writable fields, carries runtime-authenticated provenance, and is not a contract type. A fabricated zero value, copied representation, or application-defined lookalike is an ordinary `bug` error, not a capability error. Runtime capability functions MUST return either `nil` or the applicable sealed error above. This rule gives model, artifact, clock, randomness, cancellation, deadline, validation, and budget failures the same deterministic graph-outcome mapping.

`Now` and `RandomUint64` are the only clock and randomness calls available to graph code. `key` is a direct lower-snake literal unique within the handler and value kind; `upperExclusive` is positive and no greater than `9007199254740991`, so the protected replay record remains interoperable RFC 8785 JSON. Before either method returns, the runtime durably records the UTC time or uniformly sampled integer in a protected attempt-value record and appends `node.value_recorded` with the key, closed kind `clock` or `random`, and value digest. Recovery of the same attempt and key returns the recorded value; a retry receives a new value. Reusing a key with a different method or random bound is `incompatible_definition`, and a handler may record at most 256 values. Raw values are not public events and random values MUST NOT be used as credentials or secret material. Routers, joins, initializers, predicates, model nodes, approval handlers, call mappers/mergers, and finish handlers cannot call clock or randomness methods. `flow.Empty` is legal only as the direct error returned by a finish handler. `flow.Fail` is the only application constructor for a structured graph failure; application code cannot fabricate partial or unknown graph completion.

## 4. Topology combinators

### 4.0 Input initialization

```go
type InitHandler[I, S any] func(NodeContext, I) (S, error)

func Init[I, S any](handler InitHandler[I, S]) Topology
```

- <a id="wf-author-058"></a> **WF-AUTHOR-058:** `flow.Init` may appear only as the first element of the graph's outermost `Seq`, exactly once. Its direct handler receives the validated public `Input`, returns the complete initial `State`, and follows the ordinary node failure and validation rules. Its conventional handler name supplies its node ID.
- <a id="wf-author-059"></a> **WF-AUTHOR-059:** `flow.Init` MAY be omitted only when generated initialization is unambiguous: every `Input` JSON field has exactly one `State` field with the same JSON name, identical generated schema, and compatible requiredness, and every other `State` field is optional or its Go zero value satisfies its declared schema. The generated initializer copies matching fields and zero-initializes only those permitted remaining fields.
- <a id="wf-author-060"></a> **WF-AUTHOR-060:** Generated initialization is a contract-boundary operation, not a node or transition. The generated registry records its exact field mapping, the definition digest covers it, and inspection MUST expand that mapping from the pinned registry. A compiler MUST NOT guess conversions, rename fields, drop input, call user code, or use reflection. If WF-AUTHOR-059 cannot prove one mapping, the author MUST write `flow.Init(Initialize)` and the explicit initializer becomes an ordinary source-mapped node.
- <a id="wf-author-061"></a> **WF-AUTHOR-061:** Public `Input` is available only to the initializer. After its initial validated `State` commits, ordinary nodes receive `State`; a child receives only the input produced by its typed `Call` mapper. A restart restores committed state and MUST NOT rerun a completed initializer.

### 4.1 Sequence

```go
func Seq(elements ...any) Topology
```

- <a id="wf-author-014"></a> **WF-AUTHOR-014:** `Seq` requires at least one element. An element is exactly a direct ordinary node handler or a completed `Init`, `Seq`, `Switch`, `Par`, `ForEach`, `Repeat`, `Call`, `Approve`, or `Finish` form. Elements run in declaration order after successful completion; a non-success outcome propagates unless that combinator explicitly defines different behavior.
- <a id="wf-author-015"></a> **WF-AUTHOR-015:** `Finish` may occur only as the last reachable element of a branch. Every successfully reachable graph path MUST end in an explicit `Finish`; Wayfoundry does not infer or generate a `State -> Output` projection.

### 4.2 Switch

```go
type SwitchBuilder[S any] struct { /* opaque */ }

func Switch[S any](router Router[S]) SwitchBuilder[S]
func (b SwitchBuilder[S]) Case(key string, branch any) SwitchBuilder[S]
func (b SwitchBuilder[S]) Default(branch any) Topology
```

Canonical form:

```go
flow.Switch(Classify).
    Case("actionable", HandleActionable).
    Case("question", HandleQuestion).
    Default(RequestReview)
```

- <a id="wf-author-016"></a> **WF-AUTHOR-016:** A switch has one direct router, one or more `Case` calls with unique nonempty statically resolved keys, and exactly one final `Default`. A key is supplied as a direct string literal or permitted constant under WF-DSL-005 and is 1 through 64 ASCII characters matching `^[a-z][a-z0-9_]{0,63}$`. Each branch is one allowed `Seq` element. `Case` after `Default`, an unfinished builder, a computed or out-of-range key, or reuse of a builder variable is invalid.
- <a id="wf-author-017"></a> **WF-AUTHOR-017:** The router is deterministic and effect-free: it MUST NOT call tools, models, artifacts, children, clock, or randomness. Its returned `Route` selects the exact matching literal `Case`; when none matches, including an empty route, the required `Default` branch is selected. A router error is `failed`, and no branch begins. The compiler rejects a missing default, so unmatched routing never requires a runtime-invented edge.

### 4.3 Parallel branches

```go
type ParallelBuilder struct { /* opaque */ }

func Par(branches ...any) ParallelBuilder
func (b ParallelBuilder) IndependentEffects() ParallelBuilder
func (b ParallelBuilder) Join(handler any) Topology
```

The join has semantic signature `func(flow.NodeContext, flow.Branches[State]) (State, error)`. Its read-only inputs are:

```go
type Branches[S any] interface {
    Base() S
    Len() int
    At(index int) Branch[S]
}

type Branch[S any] interface {
    Ordinal() uint32
    Key() string
    Status() BranchStatus
    State() (S, bool)
    Failure() (tool.Failure, bool)
    Err() error
}

type BranchStatus string

const (
    BranchSucceeded          BranchStatus = "succeeded"
    BranchEmpty              BranchStatus = "empty"
    BranchFailed             BranchStatus = "failed"
    BranchPartiallyCompleted BranchStatus = "partially_completed"
    BranchOutcomeUnknown     BranchStatus = "outcome_unknown"
    BranchCancelled          BranchStatus = "cancelled"
)
```

- <a id="wf-author-018"></a> **WF-AUTHOR-018:** `Par` requires at least two allowed branches and exactly one direct join after an optional `IndependentEffects`. Branches receive isolated copies of `Base`; results appear in manifest declaration order regardless of completion order. The join MUST inspect status before reading optional state or failure and explicitly produce the next state. `Branch.Err()` returns `nil` only for `succeeded`; for every other status it returns a sealed propagation error carrying that exact branch status and safe failure, if one exists. Returning that error directly from the join preserves `empty`, `failed`, `partially_completed`, `outcome_unknown`, or cancellation without letting application code construct or collapse an outcome. Wrapping or replacing it loses its sealed identity and is rejected by the analyzer when the branch status can be partial or unknown.
- <a id="wf-author-019"></a> **WF-AUTHOR-019:** If any parallel branch can reach a `write`, `communicate`, or `destroy` tool, the chain MUST contain exactly one `IndependentEffects()` before `Join`. Before starting any such effect, the runtime MUST prove the normalized resource scopes of all potentially concurrent mutating operations pairwise disjoint. Failure to prove disjointness denies the group. The assertion neither authorizes an effect nor waives approval.

### 4.4 Bounded fan-out

```go
type Items[S, I any] func(NodeContext, S) ([]I, error)
type ItemKey[I any] func(I) string
type ItemHandler[S, I any] func(ItemContext[I], S) (S, error)

type ItemContext[I any] interface {
    NodeContext
    Item() I
    Key() string
    Index() uint32
}

type ForEachBuilder[S, I any] struct { /* opaque */ }
type KeyedForEachBuilder[S, I any] struct { /* opaque */ }

func ForEach[S, I any](items Items[S, I], body ItemHandler[S, I]) ForEachBuilder[S, I]
func (b ForEachBuilder[S, I]) Key(key ItemKey[I]) KeyedForEachBuilder[S, I]
func (b KeyedForEachBuilder[S, I]) IndependentEffects() KeyedForEachBuilder[S, I]
func (b KeyedForEachBuilder[S, I]) Join(join JoinHandler[S]) Topology
```

Canonical form:

```go
flow.ForEach(SelectIssues, ProcessIssue).
    Key(IssueKey).
    IndependentEffects().
    Join(MergeIssues)
```

- <a id="wf-author-020"></a> **WF-AUTHOR-020:** The selector, body, key, and join are direct handlers. The selector is deterministic and returns a contract-valid collection within the resolved item limit. The key handler is pure and returns a nonempty, bounded, stable scalar key. All keys are evaluated before item work; an empty or duplicate key fails validation before any item starts.
- <a id="wf-author-021"></a> **WF-AUTHOR-021:** Each item receives an isolated copy of the base state and immutable item context. Join branches are ordered by selector index, not completion time. The canonical chain is `ForEach(...).Key(...)[.IndependentEffects()].Join(...)`; every other method order is invalid. `IndependentEffects` is required and enforced under the same rule as WF-AUTHOR-019 when the body can mutate.

### 4.5 Bounded repetition

```go
type RepeatPredicate[S any] func(NodeContext, S) (bool, error)
type RepeatBuilder[S any] struct { /* opaque */ }

func Repeat[S any](body any, again RepeatPredicate[S]) RepeatBuilder[S]
func (b RepeatBuilder[S]) Max(iterations uint16) Topology
```

Canonical form:

```go
flow.Repeat(Refine, NeedsAnotherPass).Max(3)
```

- <a id="wf-author-022"></a> **WF-AUTHOR-022:** `body` is one allowed `Seq` element and `again` is a direct deterministic, effect-free predicate. The body runs at least once. After each successful body result the predicate runs; `false` exits and `true` repeats. A body non-success or predicate error propagates and the predicate is not called after a non-success body.
- <a id="wf-author-023"></a> **WF-AUTHOR-023:** `Max` is required exactly once with a direct integer literal or permitted constant under WF-DSL-005 in `1..256`. If the predicate requests another iteration after the maximum completed body execution, the graph fails with `budget_exhausted`. The lower remaining transition budget always controls.

### 4.6 Typed child call

Generated child symbols have opaque type `flow.GraphRef[I,O]` and name `V<major>` in their generated version package.

```go
type GraphRef[I, O any] struct { /* opaque */ }
type CallInput[S, I any] func(S) (I, error)
type CallMerge[S, O any] func(S, O) (S, error)
type CallBuilder[S, O any] struct { /* opaque */ }

func Call[S, I, O any](input CallInput[S, I], child GraphRef[I, O]) CallBuilder[S, O]
func (b CallBuilder[S, O]) Merge(merge CallMerge[S, O]) Topology
```

Canonical form:

```go
flow.Call(GatherEvidence, evidencesearch.V1).Merge(MergeEvidence)
```

- <a id="wf-author-024"></a> **WF-AUTHOR-024:** The mapper is first so its conventional handler name becomes the call node ID. Mapper and merge are direct, deterministic, effect-free functions with no `NodeContext`; they can use only their typed arguments. `Merge` is required exactly once. The child reference is generated, exact-major, and category-compatible.
- <a id="wf-author-025"></a> **WF-AUTHOR-025:** The runtime validates mapped input before starting the child. Only `succeeded` validates the child output and invokes merge. `empty`, `failed`, `partially_completed`, and `outcome_unknown` propagate unchanged and do not invoke merge. Child state, checkpoints, messages, candidates, attempts, retries, contexts, registry objects, and store objects never cross the call; only validated `I` and `O` do.

### 4.7 Durable approval

```go
type ApprovalRequest[P any] struct {
    Summary        string
    Preview        P
    ExpiresAfterMS uint64
}

type ApprovalHandler[S, P any] func(NodeContext, S) (ApprovalRequest[P], error)

func Approve[S, P any](request ApprovalHandler[S, P]) Topology
```

Canonical form:

```go
func RequestApproval(ctx flow.NodeContext, state State) (flow.ApprovalRequest[IssuePreview], error) {
    return flow.ApprovalRequest[IssuePreview]{
        Summary:        "Create issue after review",
        Preview:        IssuePreview{/* bounded safe fields */},
        ExpiresAfterMS: 86_400_000,
    }, nil
}

flow.Approve(RequestApproval)
```

- <a id="wf-author-026"></a> **WF-AUTHOR-026:** The approval handler is direct and returns a nonempty safe summary, a contract-valid bounded preview, and a finite positive expiry. On first reach the runtime evaluates it once, commits the request, and waits. Resume uses the committed request and MUST NOT invoke the handler again.
- <a id="wf-author-027"></a> **WF-AUTHOR-027:** An approved decision completes the node with state unchanged. Rejected, expired, or cancelled decisions terminate it with the corresponding structured failure and schedule no successor. `flow.Approve` is workflow control only; it does not replace per-operation authorization or any approval required for a later tool effect.

### 4.8 Typed finish

```go
func Finish[S, O any](handler FinishHandler[S, O]) Topology
```

Canonical form:

```go
flow.Finish(Summarize)
```

- <a id="wf-author-028"></a> **WF-AUTHOR-028:** A finish handler is direct, deterministic, and effect-free. It MUST NOT call tools, models, children, artifacts, clock, or randomness. Returning `(output, nil)` validates `Output` and terminates that graph instance as `succeeded`. Returning `(zero, flow.Empty())` terminates it as `empty` with no output. Returning `flow.Fail(failure)` terminates it as `failed`; every other non-nil error is a redacted `bug` failure. The compiler accepts `flow.Empty()` only as a direct finish return, and no successor or caller route can be returned.
- <a id="wf-author-029"></a> **WF-AUTHOR-029:** A finish output contains only the graph's versioned public `Output` DTO, including credential-free artifact references where applicable. Private state and runtime-native values MUST NOT be embedded or returned by alias.

### 4.9 Transition accounting

- <a id="wf-author-030"></a> **WF-AUTHOR-030:** A transition is charged as specified by WF-LIMIT-003 whenever an executable node attempt is durably accepted into `running`. Explicit initialization, ordinary, router, join, call, approval, finish, repeat-body, retry, and each `ForEach` item attempt count. Generated input mapping is boundary validation rather than a node and does not count. A child consumes the same parent budget. A synthetic fork, edge, builder, or loop bookkeeping step does not add a transition unless the manifest represents it as an executable node attempt.
- <a id="wf-author-031"></a> **WF-AUTHOR-031:** Waiting and resuming an approval does not charge a second transition for the same attempt. A retry is a new attempt and does. `transitions` is the only configuration and manifest field name; `steps`, `hops`, and `iterations` are not aliases.

### 4.10 Structured model invocation

Model calls use a package function for the same Go type-system reason as tool calls. The node's conventional name selects its adjacent prompt file; source does not repeat that path.

```go
package model

type Invoker interface { /* closed capability */ }

func Structured[V, O any](ctx Invoker, profile string, view V) (O, error)
```

`flow.NodeContext` implements `model.Invoker`; `tool.Context`, router inputs, and core packages do not.

```go
func RankEvidence(ctx flow.NodeContext, state State) (State, error) {
    ranked, err := model.Structured[RankPrompt, RankedEvidence](
        ctx,
        "evidence_ranker",
        RankPrompt{Evidence: state.Merged},
    )
    if err != nil {
        return state, err
    }
    state.Ranked = ranked.Items
    return state, nil
}
```

The trusted runtime/provider boundary is separate from the application-facing generic call. It has this exact semantic Go surface; `Request` is runtime-created and read-only to providers, while provider implementations return provider-neutral bytes and evidence rather than software-development-kit objects:

```go
package model

import (
    "context"
    "time"
)

type Provider interface {
    Invoke(context.Context, Request) (Response, *ProviderError)
}

type Request interface {
    ModelCallID() string
    ProviderAttempt() uint32
    ProviderKey() string
    ProviderModel() string
    Prompt() []byte
    ResponseSchema() []byte
    ResponseSchemaDigest() string
    Parameters() Parameters
    Deadline() time.Time
    providerRequest() // sealed: only the runtime constructs requests
}

type Parameters struct {
    Temperature     *float64
    TopP            *float64
    MaxOutputTokens *uint64
    Seed            *uint64
}

type UsageSource string

const (
    UsageProvider    UsageSource = "provider"
    UsageEstimated   UsageSource = "estimated"
    UsageUnavailable UsageSource = "unavailable"
)

type Usage struct {
    Source         UsageSource
    InputTokens    *uint64
    OutputTokens   *uint64
    CostMicrounits *uint64
}

type Response struct {
    StructuredJSON  []byte
    ProviderRequestID string
    Usage           Usage
}

type ProviderErrorKind string

const (
    ProviderCancelled      ProviderErrorKind = "cancelled"
    ProviderTimeout        ProviderErrorKind = "timeout"
    ProviderRateLimited    ProviderErrorKind = "rate_limited"
    ProviderUnavailable    ProviderErrorKind = "unavailable"
    ProviderRefused        ProviderErrorKind = "refused"
    ProviderInvalidResponse ProviderErrorKind = "invalid_response"
    ProviderInternal       ProviderErrorKind = "internal"
)

type ProviderError struct {
    Kind              ProviderErrorKind
    SafeMessage       string
    Retryable         bool
    ProviderRequestID string
    Usage             Usage
}

func (e *ProviderError) Error() string
```

`Request.Prompt` and `ResponseSchema` each return a fresh copy, and `Parameters` returns a value whose non-nil scalar pointers refer to fresh copies; provider mutation cannot change runtime-owned request evidence. The runtime likewise copies `Response.StructuredJSON` before validation or persistence. A provider implementation obtains credentials and clients only in trusted bootstrap construction; they are never fields of `Request`. Exactly one of a `Response` and `*ProviderError` is valid. A successful response must contain nonempty structured JSON; an error kind and safe message are required on failure. Success and failure usage both obey the same invariant: `UsageProvider` means all three usage pointers are non-nil values reported by the provider; `UsageEstimated` means all three are non-nil runtime/provider-adapter estimates; `UsageUnavailable` means all three are nil. Mixed availability is invalid rather than silently converting an unknown cost or token count to zero. Counts are nonnegative and at most `2^53-1`. `ProviderRequestID` is an opaque, redacted correlation value of 1–256 Unicode scalar values when nonempty; it is never an authority, credential, idempotency key, or success proof. `Retryable` is advisory and cannot override profile ceilings, budgets, cancellation, or the closed kind-to-failure mapping: `cancelled` maps to `cancelled`, `timeout` to `timeout`, `rate_limited` to `rate_limited`, `unavailable` and `internal` to `dependency`, `refused` to `permanent`, and `invalid_response` to `validation`. The runtime assigns the stable codes `MODEL_PROVIDER_CANCELLED`, `MODEL_PROVIDER_TIMEOUT`, `MODEL_PROVIDER_RATE_LIMITED`, `MODEL_PROVIDER_UNAVAILABLE`, `MODEL_PROVIDER_INTERNAL`, `MODEL_PROVIDER_REFUSED`, and `MODEL_PROVIDER_INVALID_RESPONSE` respectively. A provider panic is contained as a redacted `bug` failure with code `MODEL_PROVIDER_PANIC`.

- <a id="wf-author-052"></a> **WF-AUTHOR-052:** `model.Structured` is the only application-facing model invocation in 0.1. Its `ctx` MUST be the current `flow.NodeContext`; `profile` MUST be a nonempty literal listed by the enclosing graph's `flow.Models`; and `V` and `O` MUST be explicit concrete schema-supported contract structs.
- <a id="wf-author-053"></a> **WF-AUTHOR-053:** A model node MUST contain exactly one direct `model.Structured` call and no tool, child-graph, artifact-write, clock, randomness, or second model call. Additional model work is expressed as another named node so topology, budgets, attempts, prompts, and visualization remain explicit.
- <a id="wf-author-054"></a> **WF-AUTHOR-054:** The compiler derives `prompt_<node>.md.tmpl` from the direct handler's conventional node name, parses it without executing application code, and requires every template variable to resolve to one bounded field of `V`. Source MUST NOT supply a prompt path, inline production prompt, provider name, provider model ID, credential, or unbounded template value.
- <a id="wf-author-055"></a> **WF-AUTHOR-055:** The generated response schema comes from `O`. The runtime MUST validate provider output against that exact schema before returning it; invalid or missing structured output returns a structured `validation` or `dependency` failure and no partially decoded `O`.
- <a id="wf-author-056"></a> **WF-AUTHOR-056:** `model.Structured` resolves profile configuration, budgets, prompt and response digests, redaction, retry, usage, and observation through the runtime-owned `model.Provider` boundary above. Generated bootstrap supplies exactly one provider for each referenced provider key before work is accepted. Application code MUST NOT invoke a provider software development kit directly or use model output to widen bindings, policy, approval, effects, or topology. Provider credentials live only in the trusted provider implementation closure and never cross the request, event, manifest, state, or contract boundary.
- <a id="wf-author-057"></a> **WF-AUTHOR-057:** A model node record MUST contain its profile, exact prompt source range/digest, prompt-view contract/digest, and response contract/digest; pinned model configuration supplies provider/model identity and the resolved non-secret parameter digest. Each start/completion event repeats the applicable identities and digests, names one durable model-call ID and positive provider attempt, and records closed usage/latency/outcome evidence. Prompt and response content remain omitted unless explicit authorized artifact capture is configured.

### 4.11 Run-owned artifacts

Artifact calls create or read durable run-owned evidence. They do not authorize mutation of a shared domain system; that remains a declared tool effect.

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

func (r Ref) ArtifactID() string
func (r Ref) Version() uint64
func (r Ref) MediaType() string
func (r Ref) SizeBytes() uint64
func (r Ref) Digest() string
func (r Ref) LogicalRole() string
func (r Ref) Sensitivity() Sensitivity
```

`flow.NodeContext` implements `artifact.Invoker`; tool contexts, core packages, routers, joins, finish handlers, call mappers, and call mergers do not. In 0.1 a tool may receive a committed `artifact.Ref` in its validated input and attach an already committed reference to its outcome, but it cannot create or read an artifact inside its handler.

- <a id="wf-author-062"></a> **WF-AUTHOR-062:** `logicalRole`, `sensitivity`, `mediaType`, and `maxBytes` are direct bounded literals. `logicalRole` matches `^[a-z][a-z0-9_]{0,63}$`; `mediaType` is required for bytes; and `maxBytes` is positive and no larger than the remaining artifact-read budget. `CommitJSON` derives `application/json` and requires schema-supported bounded `V`.
- <a id="wf-author-063"></a> **WF-AUTHOR-063:** A commit canonicalizes and hashes content, writes bytes and private locator metadata through the configured adapter, verifies the result, and durably commits the immutable positive version before returning `artifact.Ref`. Failure before that boundary returns no visible reference; an ambiguous adapter result is reconciled or remains a structured dependency failure without inventing a reference.
- <a id="wf-author-064"></a> **WF-AUTHOR-064:** `artifact.Ref` is the locator-free `ArtifactRef` contract defined by WF-ARTIFACT-002. It exposes stable metadata through exactly the accessors listed above and through validated JSON serialization, but has no public constructor or writable fields. Its positive version and non-negative byte size MUST be no greater than `9007199254740991`; the runtime fails a commit that cannot be represented without violating that I-JSON bound. Application code may store the resulting DTO in state or output.
- <a id="wf-author-065"></a> **WF-AUTHOR-065:** Reads authorize the exact `(artifact_id, version, digest)`, resolve the private locator inside the adapter, enforce sensitivity and size, verify digest and byte count, and only then decode or return bytes. `ReadJSON[V]` validates decoded `V`; failures return no partial value.
- <a id="wf-author-066"></a> **WF-AUTHOR-066:** Artifact commit/read calls are permitted only in an ordinary named graph node. A node that commits an artifact is manifest kind `artifact`; calls are budgeted, observed, and source-mapped. Tool handlers, including `Pure` handlers, receive no artifact capability and MUST NOT call an artifact API. Artifact calls also MUST NOT appear in deterministic routers, joins, initializers, finish handlers, topology declarations, prompt templates, or core code. The compiler enforces the source boundary and the runtime accepts only its unforgeable `flow.NodeContext` invoker.
- <a id="wf-author-067"></a> **WF-AUTHOR-067:** A tool may attach only already committed references to `tool.Outcome` with `tool.WithArtifacts`. Artifact capture MUST NOT expose a provider secret, storage locator, unrestricted model content, or data beyond the declared sensitivity/retention policy.
- <a id="wf-author-068"></a> **WF-AUTHOR-068:** The built-in L1 in-memory artifact backend, integrated L2 filesystem adapter, and production L2 object-store adapter implement the same commit/read contract and locator-free `artifact.Ref`. L1 accepts no artifact locator or storage secret and loses its artifact bytes with the process. L2 adapter choice, bucket/root paths, credentials, encryption keys, and signed access URLs are trusted configuration and never graph/tool input, state, output, or events.

### 4.12 Trusted storage assembly

Storage is a runtime bootstrap capability, not a graph or tool capability. The only pluggable 0.1 boundary is secret resolution; the four storage kinds themselves are built into the runtime:

```go
package storage

import "context"

type SecretRef string

type SecretResolver interface {
    Resolve(context.Context, SecretRef) ([]byte, error)
}

type Config interface { /* sealed, created by the validated configuration loader */ }
type Backends interface {
    Close() error
    /* sealed, accepted only by runtime assembly */
}

func Open(context.Context, Config, SecretResolver) (Backends, error)
```

`storage.Open` is called once before generated registry assembly and run acceptance. `Config` is the immutable resolved durability-dependent storage selection. For L1 it contains only the in-memory profile selection and no locator or secret reference. For L2 it contains the resolved `storage` value after defaults, the complete environment-field replacement, and the named flag/environment secret-reference overrides. `Backends` contains exactly one metadata backend and one artifact backend but exposes neither to semantic application code.

- <a id="wf-author-072"></a> **WF-AUTHOR-072:** `SecretResolver.Resolve` accepts only a syntactically validated `secret://` reference and returns a fresh caller-owned nonempty byte slice or an error. It MUST NOT return a provider object, configuration fragment, endpoint, locator, or reference rewrite. The runtime copies bytes only as required to construct the selected client, never serializes or logs them, overwrites caller-owned temporary slices promptly, and contains resolver panics as a redacted startup dependency failure.
- <a id="wf-author-073"></a> **WF-AUTHOR-073:** `storage.Open` maps L1 to the exact built-in `memory` metadata/`memory` artifact pair, and maps L2 to exactly `sqlite`/`filesystem` or `postgres`/`object`; it accepts no other pair. It does not scan packages, invoke `init`, consult provider default credential chains, read home-directory configuration, or accept a factory/plugin from application code. The opened value is opaque and cannot appear in a graph declaration, handler, contract, state, event, artifact reference, approval, manifest, checkpoint, or generated registry binding.
- <a id="wf-author-074"></a> **WF-AUTHOR-074:** L1 invokes no storage secret resolver and rejects every storage-secret override. For L2, secret references are resolved once per assembly after the complete redacted configuration validates, in this exact order when present: PostgreSQL password, PostgreSQL TLS certificate authority, object access-key ID, object secret-access key, object session token, object TLS certificate authority, object encryption key. A repeated reference MAY reuse one protected resolved value during that assembly, but values are never cached across process starts. An unselected or unused reference is rejected, and an unavailable, empty, or invalid secret closes every partially opened backend and prevents run acceptance.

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
    /* closed: application implementations are invalid */
}
type PreviewContext interface {
    Deadline() (time.Time, bool)
    Done() <-chan struct{}
    Err() error
    OperationID() string
    Effects() []Effect
    Scopes() []string
    /* closed: no adapter, artifact, secret, clock, or randomness capability */
}

func Adapter[A any](ctx Context) A

type Handler[I, O any] func(Context, I) Outcome[O]

func Pure[I, O any](run Handler[I, O], options ...Option) Definition[I, O]
func Read[I, O any](run Handler[I, O], options ...Option) Definition[I, O]
func Write[I, O any](run Handler[I, O], options ...Option) Definition[I, O]
func Communicate[I, O any](run Handler[I, O], options ...Option) Definition[I, O]
func Destroy[I, O any](run Handler[I, O], options ...Option) Definition[I, O]

type Effect string

const (
    EffectRead        Effect = "read"
    EffectWrite       Effect = "write"
    EffectCommunicate Effect = "communicate"
    EffectDestroy     Effect = "destroy"
)

func Scope(template string) Option
func Also(effects ...Effect) Option
func Idempotency[I any](key func(I) string) Option
func Reconcile[I, O any](handler ReconcileHandler[I, O]) Option
func NeverAutoRetry() Option
func Preview[I, P any](handler PreviewHandler[I, P]) Option

```

Canonical declaration:

```go
// Tool: Create one issue. Create at most one issue in the normalized repository scope.
var Tool = tool.Write[Input, Output](
    Run,
    tool.Scope("github:repository/{repository}/issues"),
    tool.Idempotency(func(in Input) string { return in.Repository + ":" + in.RequestID }),
)
```

- <a id="wf-author-032"></a> **WF-AUTHOR-032:** A tool constructor receives one direct `Run` handler followed, in canonical order, by one or more `Scope`, zero or one `Also`, zero or one retry option, and the preview option when applicable. `Destroy` and `Communicate` require exactly one `Preview`; `Write` and `Read` permit zero or one; `Pure` permits none. Options may not be assigned, computed, reordered, or repeated except `Scope`. The required declaration comment has exact form `Tool: <purpose>. <semantics>` and is parsed under WF-AUTHOR-005; the tool major is path-derived.
- <a id="wf-author-033"></a> **WF-AUTHOR-033:** The compiler derives tool `possible_outcomes` by closed-world analysis of reachable `OK`, `Empty`, `Partial`, `Fail`, and `Unknown` constructors and reconciliation results. Every tool includes `failed` because validation, authorization, or dependency boundaries can fail. `write`, `communicate`, and `destroy` tools include `unknown` because an external commit may outlive local certainty. If the compiler cannot determine a conservative closed set through the permitted static call graph, compilation fails.

The compiler generates tool `outcome_behavior` from this fixed profile table:

| Status | Canonical behavior |
| --- | --- |
| `ok` | The tool returned contract-valid `Output` and confirmed completion. |
| `empty` | The tool found no qualifying result and did not fail. |
| `partial` | The tool returned usable contract-valid `Output` together with a structured failure for incomplete work. |
| `failed` | The tool returned a structured failure and no `Output`. |
| `unknown` | The runtime could not prove whether the external effect completed; the tool returned no ordinary success. |
- <a id="wf-author-034"></a> **WF-AUTHOR-034:** Constructor base effect sets are: `Pure` = `{pure}`, `Read` = `{read}`, `Write` = `{write}`, `Communicate` = `{communicate}`, and `Destroy` = `{write,destroy}`. `pure` is exclusive and has no `EffectPure` value for `Also`. `Also` adds every other applicable effect; adding `destroy` also adds `write`. `communicate` may combine with `read`, `write`, or `destroy`. The compiler emits the complete set in canonical order `pure`, `read`, `write`, `communicate`, `destroy`, omitting absent values. Omitting an applicable effect is a compile/conformance failure.
- <a id="wf-author-035"></a> **WF-AUTHOR-035:** One or more `Scope` templates supplied as direct string literals or permitted constants under WF-DSL-005 are required for every tool. Placeholders bind required scalar input fields. Scope order is canonical source order after duplicate removal; runtime expansion and normalization occur before authorization, approval, effect start, or parallel-disjointness evaluation.

A scope template has the exact form `<namespace>:<path>`. The namespace matches `^[a-z][a-z0-9_-]{0,63}$`; the path has 1 through 32 slash-separated segments. A template segment is either a lower-case literal matching `^[a-z][a-z0-9_.-]{0,63}$` or one whole placeholder `{lower_snake_input_field}`. A placeholder binds a required normalized string or integer input field. An integer becomes canonical base-10. A string is Unicode NFC-normalized, split on `/`, rejects empty, `.` and `..` segments, and percent-encodes every byte outside RFC 3986 unreserved characters with upper-case hexadecimal. The final scope is at most 1024 bytes, contains no braces, and is the only representation used by authorization, approval, operation identity, events, and adapter context.

Two resolved scopes overlap exactly when their namespaces match and either segment vector is a prefix of the other; otherwise they are disjoint. Equality therefore overlaps. Every pair of potentially concurrent mutating operations must be disjoint across all scopes. Policy scope values use the same resolved grammar and match exactly in 0.1; wildcard, glob, regular-expression, decoded-string, and implementation-specific prefix matching are forbidden.
- <a id="wf-author-036"></a> **WF-AUTHOR-036:** `Read` defaults to `safe_retry`. A mutating or communicating tool defaults to `never_auto_retry`. It may select exactly one `Idempotency`, `Reconcile`, or `NeverAutoRetry`. `Pure` accepts none. An idempotency function is a direct function or a statically analyzable single-expression literal over normalized input and returns a bounded nonempty key.
- <a id="wf-author-037"></a> **WF-AUTHOR-037:** A preview handler has signature `func(tool.PreviewContext, Input) (Preview, error)`, is deterministic and effect-free, and returns a bounded redacted contract DTO. `Destroy` and `Communicate` require it; `Write` and `Read` MAY use it. After input validation, scope normalization, authorization, operation-ID allocation, and durable intent, the runtime creates `PreviewContext`, runs the preview, validates and canonicalizes it, and persists its digest before requesting approval. It does not create `tool.Context` or expose an adapter, artifact, secret, clock, randomness, model, nested-tool, or configuration capability. Preview failure terminally fails the attempt and no approval request or external effect begins. When a `Write` has no declared preview, the runtime uses exactly the canonical safe object `{tool_id, effects, normalized_scopes, input_digest}` as its approval preview; field names and array order are fixed, and no input value is copied into it. `Pure` and an unapproved `Read` need no approval preview.

`tool.Context` is created only after validation, binding, scope normalization, authorization, durable effect intent, preview persistence when applicable, and any required approval. Its cancellation and deadline apply to the current operation attempt; `Cancellation` returns a standard Go context whose `Value` always returns `nil`. It exposes the stable logical operation ID, positive operation-attempt number, complete immutable effect/scope lists, and the raw idempotency value only when the declaration selected `tool.Idempotency`; returned slices are copies. It has no secret, configuration, environment, logger, model, nested-tool, or provider-client getter. `tool.Adapter[A]` resolves the one generated binding for the current tool package; assembly fails before accepting runs if it is absent, duplicated, or does not implement `A`. It never performs service location, reflection-based discovery, or package initialization during an attempt.

- <a id="wf-author-069"></a> **WF-AUTHOR-069:** Every non-`Pure` tool declares exactly one exported interface named `Adapter` in conventional `adapter.go`. `Run` acquires it only as `tool.Adapter[Adapter](ctx)`. The generated registry binds that interface to the matching conventional implementation at assembly and verifies the type without application `init` functions. `Pure` tools MUST NOT declare or acquire an adapter.
- <a id="wf-author-070"></a> **WF-AUTHOR-070:** An adapter method receives `tool.Context`, application-owned input, and no runtime store or registry. Provider clients, credentials, endpoints, and adapter-native values remain behind that interface. It returns application-owned data plus `*tool.AdapterError`; it MUST NOT return `tool.Outcome`, a graph status, route, credential, provider object, or raw provider error.
- <a id="wf-author-071"></a> **WF-AUTHOR-071:** `AdapterError` certainty is exactly `not_performed` or `outcome_unknown`. An error known not to have committed uses `not_performed`; ambiguous external completion uses `outcome_unknown`, which is invalid for `Pure` and `Read`. Its `Failure` is already bounded and safe; provider payloads and raw errors remain in restricted adapter telemetry. `Run` MUST visibly map the adapter result to direct `OK`, `Empty`, `Partial`, `Fail`, or `Unknown` calls so the compiler's outcome inference remains closed-world.

### 5.2 Invocation from a graph

Go does not permit methods with their own type parameters. Typed graph-side invocation is therefore a package function, not `ctx.Tools().Call`:

```go
type Invoker interface { /* closed capability */ }

func Call[I, O any](ctx Invoker, ref Ref[I, O], input I) Outcome[O]
```

`flow.NodeContext` implements `tool.Invoker`; `tool.Context` does not.

```go
func CreateIssue(ctx flow.NodeContext, state State) (State, error) {
    result := tool.Call(ctx, createissue.V1, createissue.Input{/* mapped fields */})
    if result.Status() != tool.StatusOK {
        return state, result.Err()
    }
    output, _ := result.Output()
    state.CreatedIssue = output.Issue
    return state, nil
}
```

- <a id="wf-author-038"></a> **WF-AUTHOR-038:** `tool.Call` validates input, checks the exact reference appears in `flow.Uses`, resolves scopes, authorizes, obtains any required approval, and executes through the durable operation protocol. A direct `Run` call, a string tool ID, an undeclared reference, or invocation from `tool.Context` is invalid.
- <a id="wf-author-039"></a> **WF-AUTHOR-039:** Tool/core code may return only its typed result; it MUST NOT select, return, inject, or mutate caller routes, edges, fan-out, successors, or graph topology. The calling graph alone interprets the outcome under compiled topology.

### 5.3 Tool outcomes and failures

```go
type Outcome[O any] struct { /* opaque */ }
type OutcomeOption interface { /* closed */ }
type Failure struct { /* opaque immutable safe DTO */ }
type FailureOption interface { /* closed */ }
type FailureKind string
type Status string
type CompletionCertainty string
type AdapterError struct { /* opaque immutable safe failure */ }

const (
    StatusOK      Status = "ok"
    StatusEmpty   Status = "empty"
    StatusPartial Status = "partial"
    StatusFailed  Status = "failed"
    StatusUnknown Status = "unknown"
)

const (
    CompletionNotPerformed CompletionCertainty = "not_performed"
    CompletionUnknown      CompletionCertainty = "outcome_unknown"
)

const (
    FailureValidation             FailureKind = "validation"
    FailureAuthentication         FailureKind = "authentication"
    FailureAuthorization          FailureKind = "authorization"
    FailureApprovalRequired       FailureKind = "approval_required"
    FailureNotFound               FailureKind = "not_found"
    FailureConflict               FailureKind = "conflict"
    FailureRateLimited            FailureKind = "rate_limited"
    FailureTimeout                FailureKind = "timeout"
    FailureCancelled              FailureKind = "cancelled"
    FailureBudgetExhausted        FailureKind = "budget_exhausted"
    FailureDependency             FailureKind = "dependency"
    FailurePermanent              FailureKind = "permanent"
    FailureBug                    FailureKind = "bug"
    FailureIncompatibleDefinition FailureKind = "incompatible_definition"
)

func OK[O any](output O, options ...OutcomeOption) Outcome[O]
func Empty[O any](options ...OutcomeOption) Outcome[O]
func Partial[O any](output O, failure Failure, options ...OutcomeOption) Outcome[O]
func Fail[O any](failure Failure, options ...OutcomeOption) Outcome[O]
func Unknown[O any](failure Failure, options ...OutcomeOption) Outcome[O]
func WithArtifacts(refs ...artifact.Ref) OutcomeOption

func NewAdapterError(ctx Context, failure Failure, certainty CompletionCertainty) *AdapterError
func (e *AdapterError) Error() string
func (e *AdapterError) Failure() Failure
func (e *AdapterError) Completion() CompletionCertainty

func (o Outcome[O]) Status() Status
func (o Outcome[O]) Output() (O, bool)
func (o Outcome[O]) Failure() (Failure, bool)
func (o Outcome[O]) Artifacts() []artifact.Ref
func (o Outcome[O]) Err() error

func NewFailure(code string, kind FailureKind, safeMessage string, options ...FailureOption) Failure
func Retryable(value bool) FailureOption
func Detail(key, safeValue string) FailureOption
func Because(cause Failure) FailureOption
```

- <a id="wf-author-040"></a> **WF-AUTHOR-040:** `OK` requires valid output and no failure; `Empty` has neither; `Partial` requires valid usable output and a failure; `Fail` and `Unknown` require a failure and no output. All may carry committed credential-free artifact references. `Unknown` is never automatically retryable. Invalid combinations fail before the operation result commits.
- <a id="wf-author-041"></a> **WF-AUTHOR-041:** `Outcome` can be created only by these constructors. `Output` returns true only for `ok` or `partial`; `Failure` returns true only for `partial`, `failed`, or `unknown`; `Err` preserves the structured status/failure for graph propagation and returns nil only for `ok`. Callers MUST inspect status when empty or partial behavior differs from failure.
- <a id="wf-author-042"></a> **WF-AUTHOR-042:** `NewFailure` requires a stable code matching `^[A-Z][A-Z0-9_]{2,63}$`, accepts only WF-ERROR-002 kinds, and requires a bounded redacted safe message. `Retryable(true)` is valid only where the declared retry policy and failure kind permit it. Each `Detail` key matches `^[a-z][a-z0-9_]{0,63}$`; its value is a redacted string of at most 512 Unicode scalar values. A failure has at most 32 detail entries. `Because` adds at most one already validated immutable failure; cycles and a total cause depth above 16 are invalid. Details and bounded causes MUST NOT contain secrets, provider payloads, stack traces, or executable configuration. Runtime-created failures use the same schema and stable-code rules.

`AdapterError.Error` returns only the failure's bounded safe message. Adapter implementations map raw provider errors to `NewAdapterError(ctx, ...)` and retain raw text only in protected diagnostics. The constructor uses the unforgeable current context to reject `outcome_unknown` unless that exact tool can mutate or communicate, and it rejects a retryable unknown failure. It does not infer effects from a caller-supplied value.

### 5.4 Reconciliation

```go
type ReconcileRequest[I any] struct {
    OperationID          string
    Input                I
    IdempotencyKeyDigest string
    Attempt              uint32
}

type ReconcileHandler[I, O any] func(Context, ReconcileRequest[I]) ReconcileResult[O]
type ReconcileResult[O any] struct { /* opaque */ }
type PreviewHandler[I, P any] func(PreviewContext, I) (P, error)

func Reconciled[O any](outcome Outcome[O]) ReconcileResult[O]
func Absent[O any]() ReconcileResult[O]
func ReconcileUnknown[O any](failure Failure) ReconcileResult[O]
```

- <a id="wf-author-043"></a> **WF-AUTHOR-043:** A reconcile handler is direct and read-only. It receives the stable operation ID, validated original input, credential-free idempotency-key digest or empty string, and current positive attempt. It returns exactly known completed `Reconciled`, proven-not-performed `Absent`, or `ReconcileUnknown`; it MUST NOT perform or retry the proposed mutation.
- <a id="wf-author-044"></a> **WF-AUTHOR-044:** `Reconciled` accepts a valid non-`unknown` tool outcome learned from authoritative evidence. `Absent` permits a later retry only when policy and remaining budgets permit. `ReconcileUnknown` requires a structured failure and leaves the operation unknown. Reconciliation results and evidence are committed before any scheduling decision.

## 6. Static grammar and invalid forms

- <a id="wf-author-045"></a> **WF-AUTHOR-045:** The compiler MUST reject: computed or aliased topology; a builder stored in a variable; raw `any` values; closures in graph topology; maps or map iteration; a route/model/scope/limit/max scalar that is neither a direct primitive literal nor a direct permitted constant under WF-DSL-005; duplicate or reordered declaration arguments; an invalid or incomplete `Graph:`/`Tool:` comment; unfinished or reordered method chains; and any approved constructor call nested in an unapproved helper.
- <a id="wf-author-046"></a> **WF-AUTHOR-046:** It MUST also reject: a handler with the wrong state/contract type; a category-incompatible child/tool; `Call` without `Merge`; `Switch` without `Default`; `Par` or `ForEach` without `Join`; effectful fan-out without `IndependentEffects`; `ForEach` without `Key`; `Repeat` without one statically resolved `Max`; nonterminal `Finish`; an undeclared tool reference; `Pure` with `Also`; `Destroy` or `Communicate` without `Preview`; a preview on `Pure`; incompatible retry options; and a manually constructed outcome.
- <a id="wf-author-047"></a> **WF-AUTHOR-047:** The analyzer MUST reject public contract DTOs containing `NodeContext`, `tool.Context`, `Outcome`, builder/reference/registry/store/checkpoint objects, adapter clients, function values, or other runtime-native execution objects. Public process and language APIs exchange only versioned validated contract DTOs and stable IDs.
- <a id="wf-author-048"></a> **WF-AUTHOR-048:** Compilation MUST be closed-world and application-directed: graph/tool source may import conforming pure `app/core` helpers, but neither core nor tools may import graph packages or generated runtime internals, and no called package may control its caller's routing. A static check that cannot prove this boundary fails closed.

## 7. Manifest projection

- <a id="wf-author-049"></a> **WF-AUTHOR-049:** Each graph and tool record MUST project a required `public_contract` object containing exactly `major_version`, `purpose`, `semantics`, `possible_outcomes`, and `outcome_behavior`. Major comes from the conventional path; purpose and semantics come from the normalized declaration comment; possible outcomes come from closed-world analysis; and outcome behavior comes from the fixed tables in this document. The outcome list uses canonical status order, and `outcome_behavior` contains exactly one canonical property for every listed status and no property for an impossible status.
- <a id="wf-author-050"></a> **WF-AUTHOR-050:** Builder chains compile to manifest nodes, edges, parallel groups, bindings, source ranges, and topology ordinals without executing a handler. Each executable node occurrence receives a zero-based ordinal from one depth-first, declaration-order walk: explicit `init` visits its node; `node`, `approve`, and `finish` visit their node; `seq` visits elements; `switch` visits its router, cases in source order, then default; `par` visits branches in source order, then its join; `foreach` visits item, then join; `repeat` visits its body once; and `call` visits its mapper/call node. Generated initialization and topology-only selector, key, predicate, and merge handlers receive no executable ordinal. Reusing an executable handler/node ID in a second topology occurrence is a compile error. Method-chain source order is semantic; formatting, comments other than required descriptions, and local variable addresses are not.
- <a id="wf-author-051"></a> **WF-AUTHOR-051:** Generated `GraphRef` and `tool.Ref` values bind canonical ID, major, input/output Go types, contract IDs/digests, definition digest, and category/effect metadata. Application code may pass them only to the approved signatures above and cannot fabricate one.
