---
title: Authoring graphs
summary: A contract-first workflow for writing readable, bounded, and inspectable Wayfoundry graphs.
status: validated
audience: graph authors and graph reviewers
normative: false
requirements: ["WF-GRAPH-001", "WF-GRAPH-005", "WF-DSL-003", "WF-CONTRACT-007", "WF-STATE-002", "WF-LIMIT-001", "WF-FILE-010", "WF-AUTHOR-004", "WF-AUTHOR-008", "WF-AUTHOR-011", "WF-AUTHOR-013", "WF-AUTHOR-014", "WF-AUTHOR-015", "WF-AUTHOR-016", "WF-AUTHOR-017", "WF-AUTHOR-018", "WF-AUTHOR-019", "WF-AUTHOR-020", "WF-AUTHOR-021", "WF-AUTHOR-022", "WF-AUTHOR-023", "WF-AUTHOR-024", "WF-AUTHOR-025", "WF-AUTHOR-026", "WF-AUTHOR-027", "WF-AUTHOR-028", "WF-AUTHOR-029", "WF-AUTHOR-052", "WF-AUTHOR-058", "WF-AUTHOR-059", "WF-AUTHOR-060", "WF-AUTHOR-061", "WF-AUTHOR-062", "WF-AUTHOR-063", "WF-AUTHOR-064", "WF-AUTHOR-066"]
---

# Authoring graphs

> **Explanatory, non-normative.** If this page and the specification differ, the specification wins.
>
> Wayfoundry is a proposed, unimplemented design. Governing rules: [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), notably `WF-GRAPH-*`, `WF-CATEGORY-*`, `WF-DSL-*`, `WF-CONTRACT-*`, `WF-STATE-*`, and `WF-LIMIT-*`.

## What is it?

You are authoring a versioned graph package: a public contract, bounded private state, a declarative topology, named node implementations, declared graph/tool/model dependencies, limits, and tests. The compiler expands this package into a manifest that can be inspected without running the workflow.

## Why does it exist?

Starting with topology tends to produce a sequence that “does things” without a crisp public meaning. Starting with input, output, failure meaning, and category makes it easier to decide what belongs inside the graph, what should be a child graph, and which capabilities are legitimate.

### Who owns each part?

The graph owns its private state and routing. Each node owns a small transformation or invocation boundary. The caller owns only the input it supplies and output it receives. Tools own external capability adaptation. Pure shared algorithms belong in `app/core`, not in a generic node utility layer that performs hidden input/output (I/O).

### When should a graph be split?

Create a child graph when a unit has a useful independent contract, a distinct category boundary, reusable lifecycle, separately testable failure meaning, or clearer capability scope. Keep a node inside its parent when it is only a local implementation step.

A large number of nodes is not by itself a reason to split. A new contract or responsibility usually is.

### Where does authored material go?

Place the package at `app/<plural-category>/<lower_snake_name>/v1/`. Put public and state types in `contract.go`, the topology in `graph.go`, behavior in `node_<name>.go`, model prompts in matching templates, and graph tests beside them. See [Application layout](application-layout.md).

### How do you author a graph?

### 1. Write the public meaning

Define input and output data with transport-safe semantics. Give `Graph` its conventional two-sentence comment: a short purpose followed by observable semantics. Wayfoundry supplies one fixed meaning for each status and derives the reachable status set, so application code does not repeat outcome prose. Keep provider clients, functions, credentials, and runtime-native objects out of contracts and persisted state.

### 2. Pick the category

Use `flow.Orchestrator`, `flow.ContextGraph`, or `flow.Task` according to responsibility. Category is an enforced capability boundary, not a label for diagrams.

### 3. Design bounded state

State carries only what continuation needs: progress, selected values, bounded working data, results, identifiers, and artifact references. Large evidence, reports, and durable files live in artifact storage. Child-private state stays behind the child contract.

Contract tags are deliberately small. JavaScript Object Notation (JSON) names are explicit lower snake case. `validate` may use only optionality, required/nonempty, length bounds, nonnegative numeric bounds, or the built-in resource-name rule. Nested values are checked from their own type; there is no `dive` or custom validator hook. Time, duration, Uniform Resource Identifier (URI), universally unique identifier (UUID), and decimal values use Wayfoundry wrappers with one canonical JSON encoding. This keeps schema generation independent of whichever validation library an implementation happens to use.

Wayfoundry validates public `Input` before creating private `State`. It generates that mapping only when matching JSON fields have identical schemas and every additional state field accepts its zero value. Otherwise make the first outer sequence element `flow.Init(Initialize)`. Every successful route ends in `flow.Finish`, whose typed handler explicitly maps private state to public `Output`; output projection is never inferred.

### 4. Declare topology with a small vocabulary

Read the declaration top to bottom as a flow chart. Prefer explicit `flow.Seq`, `flow.Par(...).Join(...)`, `flow.Switch(...).Case(...).Default(...)`, `flow.ForEach(...).Key(...).Join(...)`, `flow.Repeat(...).Max(...)`, `flow.Call`, `flow.Approve`, and `flow.Finish` over hidden routing inside node bodies.

The following uses the specified/proposed declaration shape; the runtime is not implemented yet:

```go
// Graph: Review and apply issue labels. Return the reviewed label set while preserving any uncertain update outcome.
var Graph = flow.Task[Input, State, Output](
    flow.Uses(getissue.V1, updatelabels.V1),
    flow.Models("classifier"),
    flow.Limits(flow.LimitSet{
        WallClockMS: 120_000,
        Transitions: 40,
        ModelCalls:  4,
        ToolCalls:   6,
        Retries:     4,
        Concurrency: 2,
    }),
    flow.Seq(
        LoadIssue,
        flow.Switch(Classify).
            Case("no_change", KeepUnchanged).
            Case("apply", ApplyLabels).
            Default(RequestReview),
        flow.Finish(PresentResult),
    ),
)
```

The compiler, rather than visualizer-specific code, expands this into canonical nodes and edges.

`flow.Limits` narrows a graph's inherited budget. A nonzero field must be no greater than the inherited value; zero means “inherit,” not “unlimited.” Child graphs spend the caller's remaining budget instead of receiving a new one. Omit `flow.Limits` when the framework defaults are already appropriate.

For a repeated scalar, the declaration may use a direct compile-time constant instead of repeating a primitive literal. The constant must be declared in the same `graph.go`, have one explicit literal value, and be referenced directly. The compiler rejects aliases, `iota`, selectors, conversions, arithmetic, concatenation, and variables. It resolves the value and records both the value and source location without running the application:

```go
const classifierProfile = "classifier"
const maxRefinementPasses uint16 = 3

flow.Models(classifierProfile)
flow.Repeat(RefineDraft, NeedsAnotherPass).Max(maxRefinementPasses)
```

The same form may supply switch case keys and numeric limit fields. Handler and generated graph/tool symbols remain direct references; builders and topology fragments can never be hidden in constants or variables.

### 5. Keep nodes locally understandable

A node receives explicit state/input and runtime context, returns a declared update or result, and makes cancellation/errors visible. A model node validates structured output. A tool node calls through the runtime tool boundary. A deterministic node calls pure core code directly.

A model node contains one typed model call. Its literal profile must appear in `flow.Models`; its adjacent `prompt_<node>.md.tmpl` is derived from the handler name, so code does not repeat the prompt path. The same-file constant allowance above applies to the topology declaration in `graph.go`; `model.Structured` deliberately uses a direct literal in its node file, and the compiler rejects it if that resolved profile is absent from `flow.Models`:

```go
type RankPrompt struct {
    Evidence []Evidence `json:"evidence" validate:"max=32"`
}

type RankedEvidence struct {
    Items []Evidence `json:"items" validate:"max=32"`
}

func RankEvidence(ctx flow.NodeContext, state State) (State, error) {
    ranked, err := model.Structured[RankPrompt, RankedEvidence](
        ctx,
        "evidence_ranker",
        RankPrompt{Evidence: state.Evidence},
    )
    if err != nil {
        return state, err
    }
    state.Ranked = ranked.Items
    return state, nil
}
```

The compiler checks prompt variables against `RankPrompt` and generates the response schema from `RankedEvidence`. Provider identity and credentials come from trusted configuration, never this node.

An ordinary named node may commit a bounded artifact when state would otherwise become too large. The call returns only after immutable bytes and metadata are durable:

```go
func CommitSummary(ctx flow.NodeContext, state State) (State, error) {
    ref, err := artifact.CommitJSON(
        ctx,
        "issue_triage_summary",
        artifact.Confidential,
        state.Summary,
    )
    if err != nil {
        return state, err
    }
    state.SummaryArtifact = &ref
    return state, nil
}
```

The reference contains identity, digest, media type, size, role, and sensitivity—not a file path, object key, credential, or signed address. `CommitBytes` stores bounded non-JSON bytes; `ReadJSON` and `ReadBytes` authorize the exact reference, verify size and digest, and return no partial value on failure. Artifact commit and read calls are permitted only in an ordinary graph node. A tool cannot create or read one during its handler, though typed tool input and outcomes may carry an already committed reference.

When a decision genuinely needs the current time or randomness, the node asks its context instead of reading the process clock or random device:

```go
observedAt, err := ctx.Now("observed_at")
if err != nil {
    return state, err
}
bucket, err := ctx.RandomUint64("sample_bucket", 100)
if err != nil {
    return state, err
}
state.ObservedAt = observedAt
state.SampleBucket = bucket
return state, nil
```

The literal key names the recorded value. Wayfoundry persists the value before returning it, reuses it when recovering the same attempt, and creates a new value for a true retry. Random values are workflow inputs, not credentials. These calls are unavailable in routers, joins, initializers, approval handlers, model nodes, call mappers, predicates, and finish handlers so hidden nondeterminism cannot change topology.

### 6. Make fan-out and loops deterministic

Parallel branches declare a join. Fan-out declares a stable item key and bounded concurrency. Repetition declares a finite maximum and an exit path. Merge behavior does not depend on incidental completion order.

These proposed fragments show the complete author-visible shape of each construct:

```go
// Two fixed branches, presented to the join in declaration order.
flow.Par(SearchCode, SearchDocs).Join(MergeEvidence)

// A bounded collection whose stable keys survive restart and reordering.
flow.ForEach(SelectIssues, InspectIssue).
    Key(IssueKey).
    Join(MergeInspections)

// At least one pass, never more than three.
flow.Repeat(RefineDraft, NeedsAnotherPass).Max(3)
```

Before any `ForEach` item begins, Wayfoundry evaluates every key. An empty or duplicate key is a validation failure, so no partial fan-out starts under ambiguous identity. A repeat body runs at least once. If its predicate still requests another pass after the maximum body execution, the graph fails with `budget_exhausted`; the remaining transition budget can stop it sooner.

The same rule applies to routing and coordination: the shape stays in the declaration while typed helpers only map data.

```go
flow.Seq(
    flow.Switch(Classify).
        Case("actionable", PrepareAction).
        Default(RecordNoAction),
    flow.Call(GatherContext, contextgraph.V1).Merge(MergeContext),
    flow.Approve(RequestReview),
    flow.Finish(PresentResult),
)
```

`IndependentEffects()` appears before `Join` when fan-out can mutate distinct resources. It is a checked assertion that normalized scopes do not overlap; it is not permission to perform the effects and does not waive approval.

#### Handler contracts behind the declaration

Each name in the topology is one direct exported Go function in its conventional `node_<name>.go` file. These are the complete proposed author-visible shapes; the bodies contain domain logic, not more topology.

An ordinary node receives the current private state and returns the complete next state. An explicit initializer is different because it receives validated public input:

```go
func LoadIssue(ctx flow.NodeContext, state State) (State, error)
func Initialize(ctx flow.NodeContext, input Input) (State, error)

flow.Init(Initialize) // only first in the outer sequence, when needed
```

A switch router returns a `flow.Route`. A matching statically resolved case runs; an unmatched or empty route runs the required default:

```go
func Classify(ctx flow.NodeContext, state State) (flow.Route, error) {
    return flow.Route("actionable"), nil
}
```

A parallel or fan-out join receives `flow.Branches[State]`. `Base()` is the state before the fork. `Len()` and `At(i)` expose results in declaration or selector order, never completion order. Each branch exposes its stable key, status, optional state, optional failure, and a sealed `Err()` that preserves a non-success outcome. The join checks status before reading optional values and returns one deterministic next state:

```go
func MergeEvidence(ctx flow.NodeContext, branches flow.Branches[State]) (State, error)
func MergeInspections(ctx flow.NodeContext, branches flow.Branches[State]) (State, error)
```

`ForEach` uses three additional handlers. The selector returns the bounded items, the pure key function gives every item a unique stable identity, and the item handler gets that item plus an isolated copy of the base state:

```go
func SelectIssues(ctx flow.NodeContext, state State) ([]Issue, error)
func IssueKey(item Issue) string
func InspectIssue(ctx flow.ItemContext[Issue], state State) (State, error) {
    item := ctx.Item()
    key := ctx.Key()
    index := ctx.Index()
    // Use item, key, and index to produce the complete branch state.
    return inspect(state, item, key, index)
}
```

The repeat predicate runs after each successful body result. `true` asks for another pass and `false` exits; `.Max(...)` is still the hard upper bound with the `budget_exhausted` behavior described above:

```go
func NeedsAnotherPass(ctx flow.NodeContext, state State) (bool, error)
```

A child call has two effect-free mappers and no context parameter. The first creates the child's public input; the second merges only a successful child output into parent state. Non-success child outcomes propagate without calling the merge:

```go
func GatherContext(state State) (evidencesearch.Input, error)
func MergeContext(state State, output evidencesearch.Output) (State, error)
```

An approval handler creates the exact bounded proposal that a human or trusted policy will decide. Wayfoundry commits it once and reuses it after a restart:

```go
func RequestReview(ctx flow.NodeContext, state State) (flow.ApprovalRequest[IssuePreview], error) {
    return flow.ApprovalRequest[IssuePreview]{
        Summary:        "Create the reviewed issue",
        Preview:        IssuePreview{Title: state.Title},
        ExpiresAfterMS: 86_400_000,
    }, nil
}
```

Finally, a finish handler maps private state to the public result. It returns ordinary output, `flow.Empty()` for a valid no-result completion, or `flow.Fail(...)` for a structured failure:

```go
func PresentResult(ctx flow.NodeContext, state State) (Output, error)
```

Routers, joins, selectors, keys, predicates, call mappers, approval handlers, and finish handlers have the restricted capabilities stated above. Keeping these signatures fixed lets the compiler recognize every node and lets readers understand a graph without executing it.

### 7. Declare dependencies and finish paths

The `Graph:` comment is the single source for purpose and semantics. `flow.Uses` and `flow.Models` make capability and model dependencies inspectable. The compiler derives possible outcomes from reachable code and applies the profile's fixed meanings. Every successful route reaches `flow.Finish`; non-success outcomes propagate according to the compiled contract. Limits remain finite across child delegation rather than resetting into an unlimited budget.

A finish handler returns `(output, nil)` for success. When “nothing qualified” is a valid domain result, it may instead return the zero output and `flow.Empty()` directly; Wayfoundry then publishes no output and ends the graph as `empty`. `flow.Empty()` is not a general control-flow error and cannot be wrapped, saved, or returned by another node. An ordinary node may return `tool.Outcome.Err()` unchanged to preserve an unhandled tool `empty`, `partial`, `failed`, or `unknown` status; its returned state is discarded on every non-nil error, while already committed external evidence remains durable.

Return model, artifact, clock, or randomness errors unchanged too. Those boundaries issue sealed errors carrying a safe structured failure. A matching durable cancellation becomes `cancelled`, and a matching deadline becomes a timeout or exhausted-budget failure. A normal Go error—or a wrapped or seemingly forged special error—is treated as a redacted bug. That strict rule prevents helper code from accidentally turning one outcome class into another.

### 8. Compile and inspect before running

Use compiler checks to catch unreachable nodes, missing defaults, incompatible contracts, forbidden tool bindings, unbounded repeats, unstable fan-out, and undeclared dependencies. Inspect the expanded graph and source links, then run contract, branch, limit, effect, and recovery tests relevant to the graph.

## What do I write or configure?

The author writes the graph package and its tests. Model aliases and policy live in their typed configuration namespaces; credentials and provider clients stay in runtime adapters. Generated bindings and manifest data come from `wayfoundry compile`, not a hand-written registry. `wayfoundry check` performs the same compilation in memory and fails if committed generated output is stale.

## What does Wayfoundry guarantee?

The restricted declaration has one canonical expansion, with deterministic node/edge identifiers (IDs) and source locations. Contract values are validated before and after handlers, state snapshots are canonicalized before successors, and graph-category restrictions are checked at compile and load time. Defaults and finite limits resolve into the manifest.

## What can fail?

Static compilation can reject dynamic topology, invalid contracts, incomplete routes, implicit cycles, unjoined branches, category violations, or undeclared dependencies. At run time, handlers can return typed failures, outputs can fail validation, budgets can exhaust, policy can deny effects, and current code can be incompatible with a saved run.

## Where is it specified?

- [Runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): graph, domain-specific language (DSL), contract, state, category, scheduling, and limit families.
- [Authoring application programming interface (API)](../reference/specification/AUTHORING_API.md): exact proposed Go signatures, declaration argument order, semantic-comment derivation, handler forms, and combinator chains.
- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): exact graph package grammar and compiler checks.
- [Manifest, events, and inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): canonical expansion and source map.

### Terms used here

| Term | Meaning |
| --- | --- |
| State update | A node’s declared change to its owning graph’s private continuation data. |
| Dependency declaration | An inspectable list of tools, child graphs, or model aliases used by a graph. |
| Stable item key | A deterministic identity for one fan-out item across attempts and recovery. |
| Model node | A node that invokes a configured model and validates the resulting structure. |
| Capability boundary | The enforced set of domain operations available to a graph category and invocation. |

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-AUTHOR-001 — The authoring surface is statically implemented by

<span id="explanation-wf-author-001"></span>
**Plain-language explanation.** The authoring surface is statically implemented by compiler and generated typed bindings; applications do not need reflection, initialization side effects, string IDs, or a framework-chosen Go module name. This explains [WF-AUTHOR-001](../reference/specification/AUTHORING_API.md#wf-author-001).

<span id="example-wf-author-001"></span>
**Worked example.** Compile issue-triage under two different temporary module paths and compare generated semantic output; both resolve the same path-derived definitions without init calls or reflection.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), planned fixture `docs/reference/conformance/cases/author/module-path-independence/expected.json` (implementation gate).

#### WF-AUTHOR-002 — Topology tokens references builders outcomes branch collections

<span id="explanation-wf-author-002"></span>
**Plain-language explanation.** Topology tokens, references, builders, outcomes, branch collections, and reconciliation values are framework-controlled capabilities, not application data structures to fabricate or persist. This explains [WF-AUTHOR-002](../reference/specification/AUTHORING_API.md#wf-author-002).

<span id="example-wf-author-002"></span>
**Worked example.** Attempt to instantiate a tool.Ref with a struct literal and serialize flow.Topology into State; type and analyzer checks reject both uses.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/opaque-values/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/opaque-values/contract.go` (implementation gate).

#### WF-AUTHOR-003 — An any-typed topology parameter is only a

<span id="explanation-wf-author-003"></span>
**Plain-language explanation.** An any-typed topology parameter is only a parser slot for the documented direct forms; it does not permit arbitrary runtime values or dynamic dispatch. This explains [WF-AUTHOR-003](../reference/specification/AUTHORING_API.md#wf-author-003).

<span id="example-wf-author-003"></span>
**Worked example.** Pass a string and an application struct into flow.Seq; ordinary Go assignment may accept any, but wayfoundry check rejects both before generation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/any-is-static/graph.go` (implementation gate).

#### WF-AUTHOR-004 — A graph constructor has one predictable argument

<span id="explanation-wf-author-004"></span>
**Plain-language explanation.** A graph constructor has one predictable argument sequence: optional Uses, Models, and Limits, followed by exactly one topology; omissions mean empty declarations or framework limits. This explains [WF-AUTHOR-004](../reference/specification/AUTHORING_API.md#wf-author-004).

<span id="example-wf-author-004"></span>
**Worked example.** Compile the context example with Uses and Models in canonical order, then swap them and add a second Limits; the changed form fails with positional diagnostics.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/author/constructor-argument-order/graph.go` (implementation gate).

#### WF-AUTHOR-005 — The Graph comment is semantic input its

<span id="explanation-wf-author-005"></span>
**Plain-language explanation.** The Graph comment is semantic input: its first bounded sentence is purpose, remaining bounded sentences are observable semantics, and the major version comes only from the directory. This explains [WF-AUTHOR-005](../reference/specification/AUTHORING_API.md#wf-author-005).

<span id="example-wf-author-005"></span>
**Worked example.** Parse the issue-triage Graph comment into purpose and semantics, then remove the second sentence; checking reports an empty semantics section and no public contract is emitted.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/author/graph-comment/invalid.go` (implementation gate).

#### WF-AUTHOR-006 — Possible graph outcomes are computed conservatively from

<span id="explanation-wf-author-006"></span>
**Plain-language explanation.** Possible graph outcomes are computed conservatively from reachable behavior: failure is always possible, Finish adds success, and propagated empty, partial, or uncertain results add their matching statuses unless handling is proven. This explains [WF-AUTHOR-006](../reference/specification/AUTHORING_API.md#wf-author-006).

<span id="example-wf-author-006"></span>
**Worked example.** The resolve-issue task reaches Finish and a write tool that can be unknown, so its public contract includes failed, succeeded, and outcome_unknown in canonical order.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/author/outcome-analysis/expected.json` (implementation gate).

#### WF-AUTHOR-007 — Uses contains unique generated typed tool references

<span id="explanation-wf-author-007"></span>
**Plain-language explanation.** Uses contains unique generated typed tool references, while Models contains unique nonempty static profile names; both become canonical sets whose source ordering grants no priority. This explains [WF-AUTHOR-007](../reference/specification/AUTHORING_API.md#wf-author-007).

<span id="example-wf-author-007"></span>
**Worked example.** Declare searchCode.Tool twice and two equal model-profile constants; compilation reports both duplicate identities before manifest emission. The recorded result makes the WF-AUTHOR-007 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/author/duplicate-uses-models/graph.go` (implementation gate).

#### WF-AUTHOR-008 — A nonzero graph limit can only tighten

<span id="explanation-wf-author-008"></span>
**Plain-language explanation.** A nonzero graph limit can only tighten its inherited default; zero keeps the current value, and a larger number is an invalid widening rather than infinity. This explains [WF-AUTHOR-008](../reference/specification/AUTHORING_API.md#wf-author-008).

<span id="example-wf-author-008"></span>
**Worked example.** Set ToolCalls to 10 under an inherited ceiling of 8 and Transitions to 0; the first is rejected while the second resolves to the inherited transition value.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/limit-narrowing/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/limit-narrowing/expected.json` (implementation gate).

#### WF-AUTHOR-009 — The chosen graph constructor agrees with its

<span id="explanation-wf-author-009"></span>
**Plain-language explanation.** The chosen graph constructor agrees with its conventional directory and capability category, and its three generic arguments are that package's exported Input, State, and Output structs. This explains [WF-AUTHOR-009](../reference/specification/AUTHORING_API.md#wf-author-009).

<span id="example-wf-author-009"></span>
**Worked example.** Use flow.ContextGraph in app/tasks and substitute AnotherState as the middle type; checking reports both path-category and contract-type mismatches.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/category-and-types/app/tasks/sample/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/category-and-types/app/tasks/sample/v1/contract.go` (implementation gate).

#### WF-AUTHOR-010 — Graph metadata and builders appear directly as

<span id="explanation-wf-author-010"></span>
**Plain-language explanation.** Graph metadata and builders appear directly as approved calls, references, literals, option literals, or simple permitted constants; helper-returned, conditional, variable-held, and slice-built forms are not statically meaningful. This explains [WF-AUTHOR-010](../reference/specification/AUTHORING_API.md#wf-author-010).

<span id="example-wf-author-010"></span>
**Worked example.** Assign flow.Switch(Route).Default(Noop) to a local variable and pass it to Graph; the compiler rejects the variable even though Go types it correctly.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/direct-graph-forms/graph.go` (implementation gate).

#### WF-AUTHOR-011 — Each topology role has its own exact

<span id="explanation-wf-author-011"></span>
**Plain-language explanation.** Each topology role has its own exact function signature; an ordinary state-transforming node cannot stand in for an initializer, router, join, item, approval, call mapper, merger, predicate, or finish handler. This explains [WF-AUTHOR-011](../reference/specification/AUTHORING_API.md#wf-author-011).

<span id="example-wf-author-011"></span>
**Worked example.** Pass MergeEvidence, whose argument is flow.Branches[State], directly into Seq; role checking reports the expected ordinary NodeContext/State signature.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_merge_evidence.go), planned fixture `docs/reference/conformance/cases/author/specialized-handler-as-node/graph.go` (implementation gate).

#### WF-AUTHOR-012 — A node reference points directly to an

<span id="explanation-wf-author-012"></span>
**Plain-language explanation.** A node reference points directly to an exported handler in its matching node_lower_snake file, and that reversible file/symbol convention supplies identity instead of pointers, labels, or declaration order. This explains [WF-AUTHOR-012](../reference/specification/AUTHORING_API.md#wf-author-012).

<span id="example-wf-author-012"></span>
**Worked example.** Move CreateIssue into helpers.go while keeping the same function and label; checking reports the missing node_create_issue.go mapping and retains no pointer-derived identity.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/node_create_issue.go), planned fixture `docs/reference/conformance/cases/author/node-file-identity/helpers.go` (implementation gate).

#### WF-AUTHOR-013 — A node receives an immutable logical state

<span id="explanation-wf-author-013"></span>
**Plain-language explanation.** A node receives an immutable logical state, returns a complete replacement, commits it only after validation on success, and discards it on error while preserving already durable external facts. This explains [WF-AUTHOR-013](../reference/specification/AUTHORING_API.md#wf-author-013).

<span id="example-wf-author-013"></span>
**Worked example.** A handler writes an artifact, modifies state, then returns a structured error; the new state is absent, the artifact remains recorded, and no new error category is invented.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/node-error-state/expected-events.json` (implementation gate), [artifact](../examples/issue-triage/fixtures/artifact-reference.json).

#### WF-AUTHOR-014 — Seq contains at least one direct allowed

<span id="explanation-wf-author-014"></span>
**Plain-language explanation.** Seq contains at least one direct allowed element, runs elements in source order after handled success, and propagates any other outcome unless a nested combinator defines handling. This explains [WF-AUTHOR-014](../reference/specification/AUTHORING_API.md#wf-author-014).

<span id="example-wf-author-014"></span>
**Worked example.** Use an empty Seq and a second fixture where the first child returns empty; the empty declaration fails compilation, and the second fixture starts no later sequence element.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/seq-shape/empty.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/seq-shape/non-success-events.json` (implementation gate).

#### WF-AUTHOR-015 — Finish appears only at the end of

<span id="explanation-wf-author-015"></span>
**Plain-language explanation.** Finish appears only at the end of a reachable branch, and every successful path explicitly projects State to Output rather than relying on an inferred projection. This explains [WF-AUTHOR-015](../reference/specification/AUTHORING_API.md#wf-author-015).

<span id="example-wf-author-015"></span>
**Worked example.** Place Finish before CreateIssue and omit Finish from the switch default; path analysis reports the nonterminal finish and unfinished successful branch.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/finish-paths/graph.go` (implementation gate).

#### WF-AUTHOR-016 — A switch directly names one router at

<span id="explanation-wf-author-016"></span>
**Plain-language explanation.** A switch directly names one router, at least one unique bounded lower-snake case key, and one final default; incomplete, computed, reordered, or reused builders are invalid. This explains [WF-AUTHOR-016](../reference/specification/AUTHORING_API.md#wf-author-016).

<span id="example-wf-author-016"></span>
**Worked example.** Declare duplicate create cases, append a case after Default, and store the builder in a variable; checking reports all three structural defects.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/switch-shape/graph.go` (implementation gate).

#### WF-AUTHOR-017 — A router is deterministic and effect-free exact

<span id="explanation-wf-author-017"></span>
**Plain-language explanation.** A router is deterministic and effect-free; exact keys choose cases, unmatched or empty values choose Default, and a router error fails before any branch begins. This explains [WF-AUTHOR-017](../reference/specification/AUTHORING_API.md#wf-author-017).

<span id="example-wf-author-017"></span>
**Worked example.** Return empty route from DecideResolution and observe the declared default; then return an error and observe zero branch starts. The recorded result makes the WF-AUTHOR-017 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_decide_resolution.go), planned fixture `docs/reference/conformance/cases/author/router-outcomes/expected-events.json` (implementation gate).

#### WF-AUTHOR-018 — Parallel topology has at least two branches

<span id="explanation-wf-author-018"></span>
**Plain-language explanation.** Parallel topology has at least two branches and one direct join; isolated results arrive in declaration order, and the join preserves non-success statuses by inspecting them and returning sealed propagation errors directly. This explains [WF-AUTHOR-018](../reference/specification/AUTHORING_API.md#wf-author-018).

<span id="example-wf-author-018"></span>
**Worked example.** Let branch two finish first and branch one return partial; the join sees branch one first and directly returns Branch.Err, preserving partially_completed.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_merge_evidence.go), planned fixture `docs/reference/conformance/cases/author/par-status-order/expected.json` (implementation gate).

#### WF-AUTHOR-019 — Parallel branches that can mutate require exactly

<span id="explanation-wf-author-019"></span>
**Plain-language explanation.** Parallel branches that can mutate require exactly one independence assertion, followed at runtime by proof that every normalized mutation scope is disjoint; authorization and approval still apply. This explains [WF-AUTHOR-019](../reference/specification/AUTHORING_API.md#wf-author-019).

<span id="example-wf-author-019"></span>
**Worked example.** Use IndependentEffects with writes to acme/a and acme/b, then verify both proceed only after separate authorization and approval; changing both to acme/a denies the group.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/par-independent-effects/disjoint-events.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/par-independent-effects/overlap-events.json` (implementation gate).

#### WF-AUTHOR-020 — ForEach uses direct selector item body key

<span id="explanation-wf-author-020"></span>
**Plain-language explanation.** ForEach uses direct selector, item body, key, and join handlers; selection is deterministic and bounded, while all stable nonempty scalar keys are validated before any item work. This explains [WF-AUTHOR-020](../reference/specification/AUTHORING_API.md#wf-author-020).

<span id="example-wf-author-020"></span>
**Worked example.** Select [a,b] but return an empty key for b; key validation fails and neither a nor b starts even though a's key is valid.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/foreach-key-preflight/input.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/foreach-key-preflight/expected-events.json` (implementation gate).

#### WF-AUTHOR-021 — Each fan-out item receives isolated base state

<span id="explanation-wf-author-021"></span>
**Plain-language explanation.** Each fan-out item receives isolated base state and immutable item context; joins follow selector index, and the only valid chain is ForEach, Key, optional IndependentEffects, then Join. This explains [WF-AUTHOR-021](../reference/specification/AUTHORING_API.md#wf-author-021).

<span id="example-wf-author-021"></span>
**Worked example.** Finish items in reverse order and confirm the join still receives selector indices 0 then 1; a Join-before-Key fixture fails compilation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/foreach-order/expected.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/foreach-order/invalid-chain.go` (implementation gate).

#### WF-AUTHOR-022 — Repeat runs its body once before testing

<span id="explanation-wf-author-022"></span>
**Plain-language explanation.** Repeat runs its body once before testing a direct pure predicate; true repeats, false exits, and any body non-success or predicate error propagates without an extra predicate call. This explains [WF-AUTHOR-022](../reference/specification/AUTHORING_API.md#wf-author-022).

<span id="example-wf-author-022"></span>
**Worked example.** Make the second body attempt fail after the first predicate returned true; the predicate call count stays one and failure propagates.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/repeat-semantics/expected-events.json` (implementation gate).

#### WF-AUTHOR-023 — Repeat has exactly one static maximum from

<span id="explanation-wf-author-023"></span>
**Plain-language explanation.** Repeat has exactly one static maximum from 1 through 256; asking for another iteration after that many completed bodies ends with budget_exhausted, and a smaller remaining transition budget wins. This explains [WF-AUTHOR-023](../reference/specification/AUTHORING_API.md#wf-author-023).

<span id="example-wf-author-023"></span>
**Worked example.** Use Max(2) and a predicate that always returns true; after two completed bodies the next request fails with budget_exhausted.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/repeat-max/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/repeat-max/expected-events.json` (implementation gate).

#### WF-AUTHOR-024 — A child call starts with a direct

<span id="explanation-wf-author-024"></span>
**Plain-language explanation.** A child call starts with a direct pure typed mapper whose conventional name identifies the call node, ends with one direct pure merger, and names a generated exact-major compatible child reference. This explains [WF-AUTHOR-024](../reference/specification/AUTHORING_API.md#wf-author-024).

<span id="example-wf-author-024"></span>
**Worked example.** Remove Merge from GatherEvidence and replace evidenceSearch.V1 with a helper-selected reference; checking reports the incomplete call and dynamic child selection.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/author/call-shape/graph.go` (implementation gate).

#### WF-AUTHOR-025 — Mapped child input is validated before start

<span id="explanation-wf-author-025"></span>
**Plain-language explanation.** Mapped child input is validated before start, only child success validates output and invokes merge, and every other terminal status propagates without exposing child-private execution data. This explains [WF-AUTHOR-025](../reference/specification/AUTHORING_API.md#wf-author-025).

<span id="example-wf-author-025"></span>
**Worked example.** Return outcome_unknown from evidence-search; MergeEvidence is not invoked, the parent sees outcome_unknown, and the child's checkpoint and retries remain inaccessible.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_gather_evidence.go), planned fixture `docs/reference/conformance/cases/author/call-outcomes/expected-events.json` (implementation gate).

#### WF-AUTHOR-026 — An approval handler directly produces one safe

<span id="explanation-wf-author-026"></span>
**Plain-language explanation.** An approval handler directly produces one safe summary, bounded preview, and positive finite expiry; the runtime evaluates and commits that request once, then resumes from the committed record. This explains [WF-AUTHOR-026](../reference/specification/AUTHORING_API.md#wf-author-026).

<span id="example-wf-author-026"></span>
**Worked example.** Crash after committing the ReviewChange workflow-approval request and then resume; the handler call count remains one, and the decision refers to the original summary, preview digest, and expiry.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/approval-once/node_review_change.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/approval-once/expected-events.json` (implementation gate).

#### WF-AUTHOR-027 — Approval leaves state unchanged when granted rejection

<span id="explanation-wf-author-027"></span>
**Plain-language explanation.** Approval leaves state unchanged when granted; rejection, expiry, or cancellation ends the node with its matching structured failure, and workflow approval never replaces later tool authorization or approval. This explains [WF-AUTHOR-027](../reference/specification/AUTHORING_API.md#wf-author-027).

<span id="example-wf-author-027"></span>
**Worked example.** Approve a ReviewChange workflow node before reaching issues/create; the approval node leaves state unchanged, and the later write still performs its own authorization and operation-approval check.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/approval-does-not-authorize/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/approval-does-not-authorize/expected-events.json` (implementation gate).

#### WF-AUTHOR-028 — A finish handler is direct deterministic and

<span id="explanation-wf-author-028"></span>
**Plain-language explanation.** A finish handler is direct, deterministic, and effect-free; it returns validated success output, explicit empty, explicit structured failure, or a redacted bug for any other error, with no successor route. This explains [WF-AUTHOR-028](../reference/specification/AUTHORING_API.md#wf-author-028).

<span id="example-wf-author-028"></span>
**Worked example.** Exercise four finish returns: valid output, flow.Empty, flow.Fail, and errors.New; terminal statuses become succeeded, empty, failed, and failed with bug respectively.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/finish-outcomes/expected.json` (implementation gate), [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_summarize.go).

#### WF-AUTHOR-029 — Finish returns only the versioned public Output

<span id="explanation-wf-author-029"></span>
**Plain-language explanation.** Finish returns only the versioned public Output value and safe artifact references; private state and runtime-native objects cannot leak directly or through retained aliases. This explains [WF-AUTHOR-029](../reference/specification/AUTHORING_API.md#wf-author-029).

<span id="example-wf-author-029"></span>
**Worked example.** Add a checkpoint store and pointer to mutable private State inside Output; public contract and alias analysis reject both. The recorded result makes the WF-AUTHOR-029 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/contract.go), planned fixture `docs/reference/conformance/cases/author/private-finish-output/contract.go` (implementation gate).

#### WF-AUTHOR-030 — One transition is charged when an executable

<span id="explanation-wf-author-030"></span>
**Plain-language explanation.** One transition is charged when an executable node attempt durably enters running; actual node roles, retries, child attempts, and fan-out items count, while generated input mapping and topology bookkeeping do not. This explains [WF-AUTHOR-030](../reference/specification/AUTHORING_API.md#wf-author-030).

<span id="example-wf-author-030"></span>
**Worked example.** Run a graph with generated initialization, node, two fan-out items, join, and finish; transition count is five, with no charge for mapping, fork, edges, or builders.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/transition-accounting/expected-events.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/transition-accounting/expected-budget.json` (implementation gate).

#### WF-AUTHOR-031 — Waiting and resuming the same approval attempt

<span id="explanation-wf-author-031"></span>
**Plain-language explanation.** Waiting and resuming the same approval attempt does not consume another transition, while a genuine retry does; the sole field name for this budget is transitions. This explains [WF-AUTHOR-031](../reference/specification/AUTHORING_API.md#wf-author-031).

<span id="example-wf-author-031"></span>
**Worked example.** Pause and resume one approval, then retry a later node; budget decreases once for the approval and twice for the two node attempts, and config key steps is rejected.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/approval-transition-accounting/expected.json` (implementation gate), [artifact](../reference/schemas/application-config.schema.json).

#### WF-AUTHOR-032 — A tool declaration directly orders Run one

<span id="explanation-wf-author-032"></span>
**Plain-language explanation.** A tool declaration directly orders Run, one or more scopes, optional additional effects, one retry choice, and any allowed preview; its Tool comment supplies purpose and semantics while path supplies major version. This explains [WF-AUTHOR-032](../reference/specification/AUTHORING_API.md#wf-author-032).

<span id="example-wf-author-032"></span>
**Worked example.** Move Scope after Idempotency and omit Preview from a Communicate tool; checking reports option order and required preview, while the comment remains the only descriptive source.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/author/tool-constructor-shape/tool.go` (implementation gate).

#### WF-AUTHOR-033 — A tool's possible statuses come from reachable

<span id="explanation-wf-author-033"></span>
**Plain-language explanation.** A tool's possible statuses come from reachable outcome and reconciliation constructors; failure is always included, and mutating or communicating tools conservatively include unknown. This explains [WF-AUTHOR-033](../reference/specification/AUTHORING_API.md#wf-author-033).

<span id="example-wf-author-033"></span>
**Worked example.** Analyze a write fixture whose handler directly returns only OK; its public contract still includes failed for runtime boundaries and unknown because external completion can outlive local certainty.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/tool-outcome-analysis/write-ok-only.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/tool-outcome-analysis/expected.json` (implementation gate).

#### WF-AUTHOR-034 — Each constructor supplies its base effects Also

<span id="explanation-wf-author-034"></span>
**Plain-language explanation.** Each constructor supplies its base effects, Also adds applicable non-pure effects, destroy always adds write, and serialization emits the complete canonical effect order. This explains [WF-AUTHOR-034](../reference/specification/AUTHORING_API.md#wf-author-034).

<span id="example-wf-author-034"></span>
**Worked example.** Declare tool.Communicate with Also(write) and observe [write, communicate]; adding destroy produces [write, communicate, destroy] automatically, while attempting Also(pure) is rejected.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/effect-construction/expected.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/effect-construction/invalid.go` (implementation gate).

#### WF-AUTHOR-035 — Every tool has one or more direct

<span id="explanation-wf-author-035"></span>
**Plain-language explanation.** Every tool has one or more direct static scope templates whose placeholders name required scalar inputs; duplicate templates are removed in source order and normalized expansions precede all security and concurrency checks. This explains [WF-AUTHOR-035](../reference/specification/AUTHORING_API.md#wf-author-035).

<span id="example-wf-author-035"></span>
**Worked example.** Repeat the same issues scope twice and expand repository; manifest keeps one template, while authorization and approval receive its single normalized expansion.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/author/scope-template-canonicalization/expected.json` (implementation gate).

#### WF-AUTHOR-036 — Reads default to safe retry mutating or

<span id="explanation-wf-author-036"></span>
**Plain-language explanation.** Reads default to safe retry, mutating or communicating tools default to no automatic retry, and such a tool can select one direct idempotency, reconciliation, or no-retry strategy; pure tools select none. This explains [WF-AUTHOR-036](../reference/specification/AUTHORING_API.md#wf-author-036).

<span id="example-wf-author-036"></span>
**Worked example.** Compile search/code with no retry option and observe safe_retry, then compile issues/create with none and observe never_auto_retry; adding a retry option to Pure fails.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/search/code/v1/tool.go), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/author/retry-defaults/expected.json` (implementation gate).

#### WF-AUTHOR-037 — A preview is a direct deterministic bounded

<span id="explanation-wf-author-037"></span>
**Plain-language explanation.** A preview is a direct deterministic bounded redacted transformation with no external capabilities; destroy and communicate require it, write and read may use it, and pure cannot. It runs after durable intent and before approval. A write without one uses only the fixed safe metadata object, and preview failure prevents approval and effect start. This explains [WF-AUTHOR-037](../reference/specification/AUTHORING_API.md#wf-author-037).

<span id="example-wf-author-037"></span>
**Worked example.** Make a destroy preview return invalid oversized data and observe intent followed by failure but no approval or effect. For a write without a preview, observe exactly tool_id, effects, normalized_scopes, and input_digest in the approval preview, with no copied input values.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/preview-failure/preview.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/preview-failure/expected-events.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/write-default-preview/expected.json` (implementation gate).

#### WF-AUTHOR-038 — tool Call is the only graph invocation

<span id="explanation-wf-author-038"></span>
**Plain-language explanation.** tool.Call is the only graph invocation path: it validates input, verifies Uses, normalizes scopes, authorizes, obtains approval where needed, and follows the durable operation protocol. This explains [WF-AUTHOR-038](../reference/specification/AUTHORING_API.md#wf-author-038).

<span id="example-wf-author-038"></span>
**Worked example.** Replace tool.Call with a direct issuescreate.Run call; analysis rejects the bypass before it can skip declaration, authorization, approval, or durability.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/node_create_issue.go), planned fixture `docs/reference/conformance/cases/author/direct-tool-run/node_create.go` (implementation gate).

#### WF-AUTHOR-039 — Tool and core functions return typed data

<span id="explanation-wf-author-039"></span>
**Plain-language explanation.** Tool and core functions return typed data only; they cannot decide or modify caller routes, edges, fan-out, successors, or any other compiled topology. This explains [WF-AUTHOR-039](../reference/specification/AUTHORING_API.md#wf-author-039).

<span id="example-wf-author-039"></span>
**Worked example.** Have app/core return a flow.Route and let tool output inject a successor name; closed-world dataflow analysis rejects both control channels.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/tool-core-topology/app/core/route.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/tool-core-topology/app/tools/sample/v1/tool.go` (implementation gate).

#### WF-AUTHOR-040 — Outcome constructors enforce fixed combinations of status

<span id="explanation-wf-author-040"></span>
**Plain-language explanation.** Outcome constructors enforce fixed combinations of status, output, failure, and already committed safe artifact references; unknown cannot be automatically retried and invalid combinations never commit. This explains [WF-AUTHOR-040](../reference/specification/AUTHORING_API.md#wf-author-040).

<span id="example-wf-author-040"></span>
**Worked example.** Build Partial without usable output and Unknown with output; validation rejects both before operation completion, while the golden partial fixture has both output and failure.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/tool-outcome-search.json), planned fixture `docs/reference/conformance/cases/author/outcome-constructor-invalid/expected.json` (implementation gate).

#### WF-AUTHOR-041 — Only closed constructors create Outcome its accessors

<span id="explanation-wf-author-041"></span>
**Plain-language explanation.** Only closed constructors create Outcome; its accessors expose output for ok/partial, failure for partial/failed/unknown, and a sealed propagation error for every status except ok, so callers inspect status when empty or partial differ. This explains [WF-AUTHOR-041](../reference/specification/AUTHORING_API.md#wf-author-041).

<span id="example-wf-author-041"></span>
**Worked example.** Call accessors on all five golden outcome variants and compare the boolean presence matrix and Err status with the documented table.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/outcome-accessors/vectors.json` (implementation gate), [artifact](../examples/issue-triage/fixtures/tool-outcome-docs.json).

#### WF-AUTHOR-042 — Structured failures use bounded stable codes closed

<span id="explanation-wf-author-042"></span>
**Plain-language explanation.** Structured failures use bounded stable codes, closed kinds, redacted safe messages, constrained details, one immutable acyclic cause chain, and retryability consistent with policy and kind. This explains [WF-AUTHOR-042](../reference/specification/AUTHORING_API.md#wf-author-042).

<span id="example-wf-author-042"></span>
**Worked example.** Create a failure with lowercase code, 33 details, a cyclic cause, and a secret-looking stack trace; validation reports every bound and commits none of it.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/failure.json), planned fixture `docs/reference/conformance/cases/author/failure-validation/invalid.json` (implementation gate).

#### WF-AUTHOR-043 — A reconciliation handler is a direct read-only

<span id="explanation-wf-author-043"></span>
**Plain-language explanation.** A reconciliation handler is a direct read-only check over stable operation evidence; it reports completed, proven absent, or still unknown and cannot perform or retry the mutation itself. This explains [WF-AUTHOR-043](../reference/specification/AUTHORING_API.md#wf-author-043).

<span id="example-wf-author-043"></span>
**Worked example.** A fake adapter reconciliation attempts CreateIssue while checking status; capability analysis rejects the mutation call, while a read-only lookup returning Absent passes.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/reconcile-read-only/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/reconcile-read-only/expected.json` (implementation gate).

#### WF-AUTHOR-044 — Reconciled carries an authoritative known non-unknown outcome

<span id="explanation-wf-author-044"></span>
**Plain-language explanation.** Reconciled carries an authoritative known non-unknown outcome, Absent permits later retry only under policy and budget, and ReconcileUnknown retains uncertainty with a structured failure; evidence commits before scheduling. This explains [WF-AUTHOR-044](../reference/specification/AUTHORING_API.md#wf-author-044).

<span id="example-wf-author-044"></span>
**Worked example.** Return Absent with no retry budget and observe no retry; return Reconciled(ok) and observe completion; return ReconcileUnknown and observe outcome_unknown.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/reconcile-results/expected-events.json` (implementation gate).

#### WF-AUTHOR-045 — Static source forms stay direct and inspectable

<span id="explanation-wf-author-045"></span>
**Plain-language explanation.** Static source forms stay direct and inspectable: computed topology, stored builders, raw dynamic values, closures, maps, nonliteral semantic scalars, reordered declarations, bad comments, incomplete chains, and hidden constructors are rejected. This explains [WF-AUTHOR-045](../reference/specification/AUTHORING_API.md#wf-author-045).

<span id="example-wf-author-045"></span>
**Worked example.** A negative fixture puts Switch in a helper, stores it, uses a map-derived case key, and omits Tool semantics; checking reports each independent static-form violation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/static-rejection-matrix/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/static-rejection-matrix/expected.json` (implementation gate).

#### WF-AUTHOR-046 — Semantically incomplete or unsafe declarations fail before

<span id="explanation-wf-author-046"></span>
**Plain-language explanation.** Semantically incomplete or unsafe declarations fail before generation, covering type mismatches, category conflicts, unfinished control chains, effectful fan-out without independence, missing keys or bounds, misplaced finish, undeclared bindings, invalid effects, previews, retries, and fabricated outcomes. This explains [WF-AUTHOR-046](../reference/specification/AUTHORING_API.md#wf-author-046).

<span id="example-wf-author-046"></span>
**Worked example.** A table-driven fixture includes one minimal source mutation for every listed invalid semantic form and expects a distinct diagnostic per mutation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/semantic-rejection-matrix/cases.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/semantic-rejection-matrix/expected.json` (implementation gate).

#### WF-AUTHOR-047 — Public data-transfer objects contain only versioned contract

<span id="explanation-wf-author-047"></span>
**Plain-language explanation.** Public data-transfer objects contain only versioned contract data and stable IDs; execution contexts, outcomes, builders, references, stores, registries, checkpoints, clients, functions, and similar runtime values stay internal. This explains [WF-AUTHOR-047](../reference/specification/AUTHORING_API.md#wf-author-047).

<span id="example-wf-author-047"></span>
**Worked example.** Add tool.Context, GraphRef, and func() fields to StartRun output; contract analysis rejects all three before process-boundary schema emission. The recorded result makes the WF-AUTHOR-047 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/public-runtime-types/contract.go` (implementation gate), [artifact](../examples/issue-triage/fixtures/contracts/issue-triage.output.schema.json).

#### WF-AUTHOR-048 — Compilation sees the whole application-directed call graph

<span id="explanation-wf-author-048"></span>
**Plain-language explanation.** Compilation sees the whole application-directed call graph: graph and tool code can use proven-pure core helpers, but core and tools cannot depend upward on graphs or generated internals or control caller routing; uncertainty fails closed. This explains [WF-AUTHOR-048](../reference/specification/AUTHORING_API.md#wf-author-048).

<span id="example-wf-author-048"></span>
**Worked example.** Have app/core import internal/wayfoundrygen through an interface indirection; if analysis cannot prove the edge harmless, compilation rejects the package.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/closed-world-dependencies/app/core/indirect.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/closed-world-dependencies/expected.json` (implementation gate).

#### WF-AUTHOR-049 — Every graph and tool manifest record has

<span id="explanation-wf-author-049"></span>
**Plain-language explanation.** Every graph and tool manifest record has exactly five public-contract fields, each derived from path, normalized comment, closed-world outcomes, and fixed outcome behavior with canonical status ordering. This explains [WF-AUTHOR-049](../reference/specification/AUTHORING_API.md#wf-author-049).

<span id="example-wf-author-049"></span>
**Worked example.** Compare resolve-issue public_contract with its source and fixed table; adding a sixth field or behavior for an impossible status makes schema/semantic validation fail.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/author/public-contract-shape/invalid.json` (implementation gate).

#### WF-AUTHOR-050 — The compiler lowers direct builder chains to

<span id="explanation-wf-author-050"></span>
**Plain-language explanation.** The compiler lowers direct builder chains to a complete manifest and assigns executable-node ordinals by one defined depth-first declaration-order walk, while topology-only helpers and generated mapping receive none. This explains [WF-AUTHOR-050](../reference/specification/AUTHORING_API.md#wf-author-050).

<span id="example-wf-author-050"></span>
**Worked example.** Compile the issue-triage graphs twice with formatting changes; topology and node ordinals remain stable while source coordinates update to the new locations, and reusing one executable handler in two positions is rejected.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/author/topology-ordinals/expected.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/topology-ordinals/reused-handler.go` (implementation gate).

#### WF-AUTHOR-051 — Generated graph and tool references bind identity

<span id="explanation-wf-author-051"></span>
**Plain-language explanation.** Generated graph and tool references bind identity, major, Go contract types, contract identities and digests, definition digest, and category or effect metadata; applications can only pass them to approved APIs. This explains [WF-AUTHOR-051](../reference/specification/AUTHORING_API.md#wf-author-051).

<span id="example-wf-author-051"></span>
**Worked example.** Swap search/code and search/docs generated refs in a typed call and attempt a struct-literal ref; type/digest checks reject the mismatch and fabrication.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/bindings/tools/search/code/v1/binding.gen.go), planned fixture `docs/reference/conformance/cases/author/reference-integrity/graph.go` (implementation gate).

#### WF-AUTHOR-052 — Application model work uses one generic Structured

<span id="explanation-wf-author-052"></span>
**Plain-language explanation.** Application model work uses one generic Structured call with the current NodeContext, one nonempty statically declared profile, and explicit concrete bounded view and response structs. This explains [WF-AUTHOR-052](../reference/specification/AUTHORING_API.md#wf-author-052).

<span id="example-wf-author-052"></span>
**Worked example.** Change RankEvidence to pass tool.Context, a computed profile name, and map[string]any response; checking reports all three boundary violations.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_rank_evidence.go), planned fixture `docs/reference/conformance/cases/author/model-structured-shape/node_rank.go` (implementation gate).

#### WF-AUTHOR-053 — A model node contains one direct Structured

<span id="explanation-wf-author-053"></span>
**Plain-language explanation.** A model node contains one direct Structured call and no other tool, child, artifact write, clock, randomness, or model call, keeping each costly or nondeterministic action visible as its own node. This explains [WF-AUTHOR-053](../reference/specification/AUTHORING_API.md#wf-author-053).

<span id="example-wf-author-053"></span>
**Worked example.** Add a second Structured call and ctx.Now to RankEvidence; compilation reports both and directs the extra work into separate nodes.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_rank_evidence.go), planned fixture `docs/reference/conformance/cases/author/model-node-single-call/node_rank.go` (implementation gate).

#### WF-AUTHOR-054 — The compiler finds a model prompt from

<span id="explanation-wf-author-054"></span>
**Plain-language explanation.** The compiler finds a model prompt from the handler's conventional node name, validates every variable against one bounded view field, and does not accept source-supplied paths, inline prompts, provider facts, credentials, or unbounded values. This explains [WF-AUTHOR-054](../reference/specification/AUTHORING_API.md#wf-author-054).

<span id="example-wf-author-054"></span>
**Worked example.** RankEvidence resolves prompt_rank_evidence.md.tmpl automatically; passing a different path and exposing an unbounded Raw field both fail. The recorded result makes the WF-AUTHOR-054 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_rank_evidence.go), planned fixture `docs/reference/conformance/cases/author/model-prompt-derivation/invalid.go` (implementation gate).

#### WF-AUTHOR-055 — The response type generates the exact provider-output

<span id="explanation-wf-author-055"></span>
**Plain-language explanation.** The response type generates the exact provider-output schema; only a fully valid structured response becomes the typed value, while invalid or missing data returns one structured failure and no partial decoding. This explains [WF-AUTHOR-055](../reference/specification/AUTHORING_API.md#wf-author-055).

<span id="example-wf-author-055"></span>
**Worked example.** Return RankedEvidence JSON missing items and containing a valid confidence; validation returns a failure and exposes no half-filled response object.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/contracts/evidence-search.rank-evidence-response.schema.json), planned fixture `docs/reference/conformance/cases/author/model-response-validation/invalid-response.json` (implementation gate).

#### WF-AUTHOR-056 — The runtime owns profile resolution budgets prompt

<span id="explanation-wf-author-056"></span>
**Plain-language explanation.** The runtime owns profile resolution, budgets, prompt/schema evidence, redaction, retry, usage, and observations through one assembled provider per referenced key. Application nodes never call provider SDKs or receive credentials, and model output cannot widen bindings, policy, approval, effects, or topology. This explains [WF-AUTHOR-056](../reference/specification/AUTHORING_API.md#wf-author-056).

<span id="example-wf-author-056"></span>
**Worked example.** Import a provider SDK directly in RankEvidence and load its API key; static analysis rejects both, while generated bootstrap supplies one configured provider binding. A schema-valid response requesting a new write edge remains data and cannot change the compiled graph.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/modelproviders/configured_provider/provider.go), [artifact](../examples/issue-triage/source/cmd/issue-triage/main.go), planned fixture `docs/reference/conformance/cases/author/direct-provider-sdk/node_rank.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/model-output-no-widen/expected-events.json` (implementation gate).

#### WF-AUTHOR-057 — A model node's manifest and events carry

<span id="explanation-wf-author-057"></span>
**Plain-language explanation.** A model node's manifest and events carry enough closed identity and digest evidence to explain each call and provider attempt without storing prompt or response bodies by default. This explains [WF-AUTHOR-057](../reference/specification/AUTHORING_API.md#wf-author-057).

<span id="example-wf-author-057"></span>
**Worked example.** Trace RankEvidence from manifest prompt source/digests to its model.started/completed pair and confirm profile, provider, schemas, parameters, call ID, attempt, usage, latency, and outcome align.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/author/model-evidence-crosscheck/expected.json` (implementation gate).

#### WF-AUTHOR-058 — An explicit Init can occur once only

<span id="explanation-wf-author-058"></span>
**Plain-language explanation.** An explicit Init can occur once, only as the first item of the outermost sequence; its direct conventional handler maps validated public Input into complete State under ordinary validation and failure behavior. This explains [WF-AUTHOR-058](../reference/specification/AUTHORING_API.md#wf-author-058).

<span id="example-wf-author-058"></span>
**Worked example.** Place flow.Init after Validate or inside a switch; both fixtures fail position analysis, while first-position Initialize yields its conventional node ID.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/init-position/valid.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/init-position/invalid.go` (implementation gate).

#### WF-AUTHOR-059 — Generated initialization is allowed only when every

<span id="explanation-wf-author-059"></span>
**Plain-language explanation.** Generated initialization is allowed only when every Input field maps by identical JSON name, schema, and requiredness to one State field and every remaining State field has a schema-valid empty value or is optional. This explains [WF-AUTHOR-059](../reference/specification/AUTHORING_API.md#wf-author-059).

<span id="example-wf-author-059"></span>
**Worked example.** The issue-triage Input fields map exactly into State; renaming state.request_id to request_key or adding a required field whose zero value is invalid makes the proof fail and requires explicit Init.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/contract.go), planned fixture `docs/reference/conformance/cases/author/generated-init-proof/invalid-contract.go` (implementation gate).

#### WF-AUTHOR-060 — A proven generated initializer is a digest-covered

<span id="explanation-wf-author-060"></span>
**Plain-language explanation.** A proven generated initializer is a digest-covered contract mapping, not an executable node or transition; registry and inspection expose exact copies and zeros without conversion, renaming, dropped input, user calls, or reflection. This explains [WF-AUTHOR-060](../reference/specification/AUTHORING_API.md#wf-author-060).

<span id="example-wf-author-060"></span>
**Worked example.** Inspect the generated issue-triage field map and transition count; changing one mapped field changes definition digest, while mapping itself has no node ordinal or transition.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/author/generated-init-inspection/registry-fragment.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/generated-init-inspection/expected.json` (implementation gate).

#### WF-AUTHOR-061 — Public Input exists only at initialization after

<span id="explanation-wf-author-061"></span>
**Plain-language explanation.** Public Input exists only at initialization; after initial State commits, ordinary nodes see State, children receive mapper-produced input, and recovery restores committed State without rerunning a completed initializer. This explains [WF-AUTHOR-061](../reference/specification/AUTHORING_API.md#wf-author-061).

<span id="example-wf-author-061"></span>
**Worked example.** Crash after Initialize commits but before the first ordinary node; resume starts from that checkpoint and Initialize call count remains one.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/init-recovery/checkpoint.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/init-recovery/expected-events.json` (implementation gate).

#### WF-AUTHOR-062 — Artifact role sensitivity media type and read

<span id="explanation-wf-author-062"></span>
**Plain-language explanation.** Artifact role, sensitivity, media type, and read size are direct bounded literals; roles follow lower-snake syntax, bytes require media type, reads fit remaining budget, and JSON values are schema-supported and bounded. This explains [WF-AUTHOR-062](../reference/specification/AUTHORING_API.md#wf-author-062).

<span id="example-wf-author-062"></span>
**Worked example.** Call CommitBytes with empty media type and ReadBytes above remaining budget; static/runtime validation rejects each before adapter access. The recorded result makes the WF-AUTHOR-062 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/artifact-argument-bounds/node_commit.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/artifact-argument-bounds/expected.json` (implementation gate).

#### WF-AUTHOR-063 — Artifact commit canonicalizes and hashes content writes

<span id="explanation-wf-author-063"></span>
**Plain-language explanation.** Artifact commit canonicalizes and hashes content, writes and verifies bytes through the adapter, then commits an immutable positive version before returning a reference; failure or unresolved ambiguity cannot invent visibility. This explains [WF-AUTHOR-063](../reference/specification/AUTHORING_API.md#wf-author-063).

<span id="example-wf-author-063"></span>
**Worked example.** Inject a crash after adapter write but before metadata commit; the node receives no reference and recovery reconciles the private write before any visible ArtifactRef appears.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/artifact-commit-boundaries/expected-events.json` (implementation gate), [artifact](../examples/issue-triage/fixtures/artifact-reference.json).

#### WF-AUTHOR-064 — ArtifactRef is an immutable locator-free public value

<span id="explanation-wf-author-064"></span>
**Plain-language explanation.** ArtifactRef is an immutable locator-free public value with only documented metadata accessors; versions are positive and numeric version/size values stay within interoperable JSON integer bounds. This explains [WF-AUTHOR-064](../reference/specification/AUTHORING_API.md#wf-author-064).

<span id="example-wf-author-064"></span>
**Worked example.** Application code cannot construct Ref or set a locator field. If an artifact commit would require version zero or a byte size above 9007199254740991, the runtime fails the commit and returns no reference.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), planned fixture `docs/reference/conformance/cases/author/artifact-ref-bounds/invalid-construction.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/artifact-ref-bounds/oversized-commit.json` (implementation gate).

#### WF-AUTHOR-065 — An artifact read authorizes the exact identity

<span id="explanation-wf-author-065"></span>
**Plain-language explanation.** An artifact read authorizes the exact identity/version/digest, resolves location privately, enforces sensitivity and size, verifies bytes and digest, then decodes; any failure returns no partial value. This explains [WF-AUTHOR-065](../reference/specification/AUTHORING_API.md#wf-author-065).

<span id="example-wf-author-065"></span>
**Worked example.** Read a reference whose stored bytes have the wrong digest; adapter bytes are discarded and ReadJSON returns only a structured failure.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/artifact-read-verification/expected.json` (implementation gate), [artifact](../examples/issue-triage/fixtures/artifact-reference.json).

#### WF-AUTHOR-066 — Artifact APIs are available only to ordinary

<span id="explanation-wf-author-066"></span>
**Plain-language explanation.** Artifact APIs are available only to ordinary named graph nodes through an unforgeable NodeContext; commits become explicit artifact nodes, while tools, routers, joins, initialization, finish, topology, prompts, and core have no artifact capability. This explains [WF-AUTHOR-066](../reference/specification/AUTHORING_API.md#wf-author-066).

<span id="example-wf-author-066"></span>
**Worked example.** Call CommitJSON from a Pure tool and from a finish handler; both are rejected, while CommitSummary in its named node is source-mapped, budgeted, and observed as artifact work.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_commit_summary.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/author/artifact-capability-boundary/invalid.go` (implementation gate).

#### WF-AUTHOR-067 — A tool outcome can attach only references

<span id="explanation-wf-author-067"></span>
**Plain-language explanation.** A tool outcome can attach only references that already committed, and artifact capture cannot expose secrets, private storage locations, unrestricted model bodies, or data outside declared sensitivity and retention. This explains [WF-AUTHOR-067](../reference/specification/AUTHORING_API.md#wf-author-067).

<span id="example-wf-author-067"></span>
**Worked example.** Attach an uncommitted reference containing a signed URL to a tool outcome; outcome validation rejects the reference before commit, while a previously committed locator-free reference under the declared retention policy is accepted.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/artifact-reference.json), planned fixture `docs/reference/conformance/cases/author/tool-artifact-attachment/valid.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/tool-artifact-attachment/invalid.json` (implementation gate).

#### WF-AUTHOR-068 — L1 memory local L2 filesystem and production

<span id="explanation-wf-author-068"></span>
**Plain-language explanation.** L1 memory, local L2 filesystem, and production L2 object storage share one commit/read contract and locator-free reference; L1 has no storage secrets and loses bytes with process, while L2 adapter details stay trusted and private. This explains [WF-AUTHOR-068](../reference/specification/AUTHORING_API.md#wf-author-068).

<span id="example-wf-author-068"></span>
**Worked example.** Commit identical content under each backend and compare public refs, then restart L1 and L2: L1 bytes are gone while L2 bytes remain readable without exposing locator configuration.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/artifact-backend-parity/expected.json` (implementation gate), [artifact](../examples/issue-triage/fixtures/artifact-reference.json).

#### WF-AUTHOR-069 — Every non-pure tool owns one exported Adapter

<span id="explanation-wf-author-069"></span>
**Plain-language explanation.** Every non-pure tool owns one exported Adapter interface in adapter.go and obtains it only through its typed tool context; generated assembly binds the matching implementation without init registration, while pure tools have no adapter. This explains [WF-AUTHOR-069](../reference/specification/AUTHORING_API.md#wf-author-069).

<span id="example-wf-author-069"></span>
**Worked example.** Inspect issues/create Adapter and acquisition, then add adapter.go to a Pure fixture; the effectful tool binds once and the pure fixture fails structure checks.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/adapter.go), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), planned fixture `docs/reference/conformance/cases/author/pure-adapter/adapter.go` (implementation gate).

#### WF-AUTHOR-070 — An adapter method receives tool context and

<span id="explanation-wf-author-070"></span>
**Plain-language explanation.** An adapter method receives tool context and application-owned input, keeps provider clients, credentials, endpoints, and native values behind the interface, and returns application data plus a safe AdapterError rather than graph/runtime control objects. This explains [WF-AUTHOR-070](../reference/specification/AUTHORING_API.md#wf-author-070).

<span id="example-wf-author-070"></span>
**Worked example.** Change Create adapter to accept Registry and return a raw provider error and route; interface validation reports every leaked dependency and result.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/adapter.go), planned fixture `docs/reference/conformance/cases/author/adapter-boundary/adapter.go` (implementation gate).

#### WF-AUTHOR-071 — AdapterError distinguishes only proven not performed from

<span id="explanation-wf-author-071"></span>
**Plain-language explanation.** AdapterError distinguishes only proven not performed from externally uncertain completion; uncertainty is unavailable to pure/read tools, provider details stay restricted, and Run visibly maps results into direct closed outcome constructors. This explains [WF-AUTHOR-071](../reference/specification/AUTHORING_API.md#wf-author-071).

<span id="example-wf-author-071"></span>
**Worked example.** Return outcome_unknown from a read adapter and wrap it in a helper-produced Outcome; checking rejects both invalid certainty and hidden outcome mapping.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/adapter-error-certainty/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/adapter-error-certainty/expected.json` (implementation gate).

#### WF-AUTHOR-072 — Secret resolution accepts only validated secret references

<span id="explanation-wf-author-072"></span>
**Plain-language explanation.** Secret resolution accepts only validated secret references and returns fresh caller-owned nonempty bytes or an error. It cannot rewrite configuration or return providers, endpoints, or locators; the runtime copies only for client construction, never serializes or logs the bytes, promptly overwrites temporary slices, and redacts resolver panics. This explains [WF-AUTHOR-072](../reference/specification/AUTHORING_API.md#wf-author-072).

<span id="example-wf-author-072"></span>
**Worked example.** One invalid resolver implementation attempts to return an endpoint object and fails interface checking. A conforming-signature resolver that panics with secret text causes a redacted startup dependency failure, temporary bytes are cleared, and no work is accepted.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/secret-resolver-boundary/expected.json` (implementation gate), [artifact](../examples/issue-triage/source/cmd/issue-triage/main.go).

#### WF-AUTHOR-073 — Storage opening supports only the fixed L1

<span id="explanation-wf-author-073"></span>
**Plain-language explanation.** Storage opening supports only the fixed L1 memory pair and two exact L2 pairs, uses no discovery or ambient credential defaults, and returns an opaque value that cannot cross into application definitions or records. This explains [WF-AUTHOR-073](../reference/specification/AUTHORING_API.md#wf-author-073).

<span id="example-wf-author-073"></span>
**Worked example.** Request L2 sqlite/object and place the opened Store in State; pair validation and contract analysis reject both the unsupported combination and runtime object leak.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/author/storage-open-pairs/config.yaml` (implementation gate), planned fixture `docs/reference/conformance/cases/author/storage-open-pairs/contract.go` (implementation gate).

#### WF-AUTHOR-074 — L1 never resolves storage secrets L2 validates

<span id="explanation-wf-author-074"></span>
**Plain-language explanation.** L1 never resolves storage secrets; L2 validates redacted configuration first, resolves only selected references once in a fixed order, reuses repeated values only within assembly, and closes partial backends on any invalid or unavailable secret. This explains [WF-AUTHOR-074](../reference/specification/AUTHORING_API.md#wf-author-074).

<span id="example-wf-author-074"></span>
**Worked example.** Configure all PostgreSQL and object-storage secret slots, with the object secret-access key unavailable; resolution follows the documented order and stops there before any backend opens or any run is accepted.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/storage-secret-order/config.yaml` (implementation gate), planned fixture `docs/reference/conformance/cases/author/storage-secret-order/expected-trace.json` (implementation gate).

#### WF-CONTRACT-001 — Graph and tool boundaries use named exported

<span id="explanation-wf-contract-001"></span>
**Plain-language explanation.** Graph and tool boundaries use named exported structs with explicit JSON names, limiting contracts to types that can be represented consistently in generated schemas. This explains [WF-CONTRACT-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-001).

<span id="example-wf-contract-001"></span>
**Worked example.** Replace issue-triage Input with an unexported alias lacking a JSON tag; contract generation reports both defects instead of guessing field names.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/contract.go), planned fixture `docs/reference/conformance/cases/contract/nonconcrete-input/contract.go` (implementation gate).

#### WF-CONTRACT-002 — Every boundary contract has a draft 2020-12

<span id="explanation-wf-contract-002"></span>
**Plain-language explanation.** Every boundary contract has a draft 2020-12 JSON Schema, and shapes that cannot be bounded or represented unambiguously fail at compile time. This explains [WF-CONTRACT-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-002).

<span id="example-wf-contract-002"></span>
**Worked example.** Add a self-referential linked-list field and an unbounded byte slice; schema generation rejects the cycle and missing bound. The recorded result makes the WF-CONTRACT-002 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/contracts/resolve-issue.input.schema.json), planned fixture `docs/reference/conformance/cases/contract/cyclic-unbounded/contract.go` (implementation gate).

#### WF-CONTRACT-003 — External JSON is decoded strictly extra fields

<span id="explanation-wf-contract-003"></span>
**Plain-language explanation.** External JSON is decoded strictly: extra fields, repeated keys, malformed text, non-finite numbers, and out-of-range integers are rejected rather than normalized silently. This explains [WF-CONTRACT-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-003).

<span id="example-wf-contract-003"></span>
**Worked example.** Submit an issue input containing issue_id twice and an extra debug field; boundary validation rejects it before run acceptance. The recorded result makes the WF-CONTRACT-003 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/contracts/issue-triage.input.schema.json), planned fixture `docs/reference/conformance/cases/contract/strict-json/invalid-vectors.json` (implementation gate).

#### WF-CONTRACT-004 — Contract data stays portable by using string

<span id="explanation-wf-contract-004"></span>
**Plain-language explanation.** Contract data stays portable by using string object keys and excluding language- or implementation-specific values such as functions, channels, unsafe pointers, complex numbers, and arbitrary values. This explains [WF-CONTRACT-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-004).

<span id="example-wf-contract-004"></span>
**Worked example.** Add map[int]string and func() fields to State; the analyzer identifies both unsupported shapes before schema generation. The recorded result makes the WF-CONTRACT-004 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/contract/forbidden-types/contract.go` (implementation gate).

#### WF-CONTRACT-005 — Optionality is visible in the Go type

<span id="explanation-wf-contract-005"></span>
**Plain-language explanation.** Optionality is visible in the Go type and JSON tags: pointers or Option values are optional, while an ordinary field without omitempty is required; contradictory signals are errors. This explains [WF-CONTRACT-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-005).

<span id="example-wf-contract-005"></span>
**Worked example.** Mark a required string with omitempty and a pointer with a conflicting required annotation; compilation reports each inconsistent field. The recorded result makes the WF-CONTRACT-005 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/contract.go), planned fixture `docs/reference/conformance/cases/contract/conflicting-optionality/contract.go` (implementation gate).

#### WF-CONTRACT-006 — The runtime validates contract values on both

<span id="explanation-wf-contract-006"></span>
**Plain-language explanation.** The runtime validates contract values on both sides of each handler; invalid input never reaches application code and invalid output becomes a non-retryable validation result. This explains [WF-CONTRACT-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-006).

<span id="example-wf-contract-006"></span>
**Worked example.** Have a node return State with confidence 1.5 where the schema maximum is 1; the successor never starts and retry count stays zero.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/contract/post-handler-validation/expected-events.json` (implementation gate), [artifact](../examples/issue-triage/fixtures/contracts/evidence-search.state.schema.json).

#### WF-CONTRACT-007 — Ordinary nodes routers and joins have distinct

<span id="explanation-wf-contract-007"></span>
**Plain-language explanation.** Ordinary nodes, routers, and joins have distinct typed semantic signatures, preventing one handler role from being substituted for another by a loose interface. This explains [WF-CONTRACT-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-007).

<span id="example-wf-contract-007"></span>
**Worked example.** Pass a router returning flow.Route where Seq expects an ordinary State handler; Go/type analysis reports the specialized-signature mismatch.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_merge_evidence.go), planned fixture `docs/reference/conformance/cases/contract/handler-signature-mismatch/graph.go` (implementation gate).

#### WF-CONTRACT-008 — Automatic input-to-state initialization occurs only for an

<span id="explanation-wf-contract-008"></span>
**Plain-language explanation.** Automatic input-to-state initialization occurs only for an exact provable field mapping; otherwise the author writes an explicit first initializer, and every successful route ends with a typed output projection. This explains [WF-CONTRACT-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-008).

<span id="example-wf-contract-008"></span>
**Worked example.** Rename Input.issue_id to State.ticket_id without an initializer and omit Finish on one branch; checking reports both the unprovable mapping and missing output projection.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/contract/init-and-finish/invalid-graph.go` (implementation gate).

#### WF-CONTRACT-009 — Each public graph and tool record publishes

<span id="explanation-wf-contract-009"></span>
**Plain-language explanation.** Each public graph and tool record publishes version, purpose, observable semantics, possible terminal statuses, and status behavior, all derived from path, comments, static analysis, and fixed profile tables. This explains [WF-CONTRACT-009](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-009).

<span id="example-wf-contract-009"></span>
**Worked example.** Inspect resolve-issue in the golden manifest and compare its public contract with v1 path, Graph comment, reachable Finish and tool outcomes, and the fixed status descriptions.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go).

#### WF-CONTRACT-010 — A graph's public interface exposes only versioned

<span id="explanation-wf-contract-010"></span>
**Plain-language explanation.** A graph's public interface exposes only versioned input, output, and outcome meaning; internal state, execution contexts, child details, stores, registries, and provider-native objects stay private. This explains [WF-CONTRACT-010](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-010).

<span id="example-wf-contract-010"></span>
**Worked example.** Add NodeContext and an adapter client to Output; the public contract analyzer rejects both even though they are available inside runtime code.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/contracts/issue-triage.output.schema.json), planned fixture `docs/reference/conformance/cases/contract/public-runtime-object/contract.go` (implementation gate).

#### WF-DSL-001 — Version 0 1 has exactly three top-level

<span id="explanation-wf-dsl-001"></span>
**Plain-language explanation.** Version 0.1 has exactly three top-level graph constructors, so category is explicit and analyzable rather than invented by extensions. This explains [WF-DSL-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-001).

<span id="example-wf-dsl-001"></span>
**Worked example.** Declare flow.Pipeline for a fourth category; wayfoundry check rejects the constructor while the issue-triage Task, ContextGraph, and Orchestrator declarations pass.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/dsl/unknown-top-level-constructor/graph.go` (implementation gate).

#### WF-DSL-002 — A graph package exposes exactly one package

<span id="explanation-wf-dsl-002"></span>
**Plain-language explanation.** A graph package exposes exactly one package variable named Graph, initialized directly by its category constructor, which gives tools one predictable declaration to inspect. This explains [WF-DSL-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-002).

<span id="example-wf-dsl-002"></span>
**Worked example.** Rename Graph to Workflow and add a second Graph2 declaration; the compiler reports a missing canonical declaration and the extra graph value.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/dsl/graph-declaration-count/app/tasks/sample/v1/graph.go` (implementation gate).

#### WF-DSL-003 — The closed topology language includes initialization sequence

<span id="explanation-wf-dsl-003"></span>
**Plain-language explanation.** The closed topology language includes initialization, sequence, parallel join, branch, keyed fan-out, bounded repeat, child call, approval, and finish, giving complex graphs a small shared vocabulary. This explains [WF-DSL-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-003).

<span id="example-wf-dsl-003"></span>
**Worked example.** Compile a fixture containing one well-formed instance of every combinator and compare its normalized topology kinds with the expected list.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/dsl/all-combinators/app/orchestrators/catalog/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/dsl/all-combinators/expected-manifest-fragment.json` (implementation gate).

#### WF-DSL-004 — Optional tool model and limit declarations appear

<span id="explanation-wf-dsl-004"></span>
**Plain-language explanation.** Optional tool, model, and limit declarations appear once in a fixed order before the sole topology argument; descriptive and outcome metadata are derived from their authoritative sources. This explains [WF-DSL-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-004).

<span id="example-wf-dsl-004"></span>
**Worked example.** Move flow.Models after flow.Seq and add a purpose option; checking rejects both the reordered declaration and repeated metadata.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/dsl/top-level-argument-order/graph.go` (implementation gate).

#### WF-DSL-005 — Topology accepts only direct approved calls references

<span id="explanation-wf-dsl-005"></span>
**Plain-language explanation.** Topology accepts only direct approved calls, references, literals, approved option values, and simple same-file scalar constants; computed values and runtime reads are outside the language. This explains [WF-DSL-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-005).

<span id="example-wf-dsl-005"></span>
**Worked example.** Use a same-file const maxAttempts = 3 successfully, then replace it with 1+2 and an environment-derived route key; both computed forms are rejected without evaluation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/dsl/static-argument-grammar/accepted.go` (implementation gate), planned fixture `docs/reference/conformance/cases/dsl/static-argument-grammar/rejected.go` (implementation gate).

#### WF-DSL-006 — A sequence enters at its first element

<span id="explanation-wf-dsl-006"></span>
**Plain-language explanation.** A sequence enters at its first element, advances in declaration order after a handled success, and returns from its final element to the surrounding construct. This explains [WF-DSL-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-006).

<span id="example-wf-dsl-006"></span>
**Worked example.** Run Seq(Validate, Search, Finish) and inspect events: Validate completes before Search starts, and Finish returns to the graph terminal.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/dsl/sequence-order/expected-events.json` (implementation gate).

#### WF-DSL-007 — A switch has unique static keys and

<span id="explanation-wf-dsl-007"></span>
**Plain-language explanation.** A switch has unique static keys and one default; exact route matches choose a case, while every other returned value chooses the declared default and router errors fail before branching. This explains [WF-DSL-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-007).

<span id="example-wf-dsl-007"></span>
**Worked example.** Return actionable, unknown, empty, and an error from the same router; the first selects its case, the next two select Default, and the error starts no branch.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/dsl/switch-routing/expected-events.json` (implementation gate).

#### WF-DSL-008 — Parallel branches start from separate state copies

<span id="explanation-wf-dsl-008"></span>
**Plain-language explanation.** Parallel branches start from separate state copies, and the join sees their results in declaration order even when they finish in another order. This explains [WF-DSL-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-008).

<span id="example-wf-dsl-008"></span>
**Worked example.** Delay SearchCode so SearchDocs finishes first; MergeEvidence still receives code as branch zero and docs as branch one. The recorded result makes the WF-DSL-008 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_merge_evidence.go), planned fixture `docs/reference/conformance/cases/dsl/parallel-random-completion/expected.json` (implementation gate).

#### WF-DSL-009 — Fan-out identifies each item with a stable

<span id="explanation-wf-dsl-009"></span>
**Plain-language explanation.** Fan-out identifies each item with a stable scalar key, fixes input order and collection size, and joins all results; every key is validated before work begins. This explains [WF-DSL-009](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-009).

<span id="example-wf-dsl-009"></span>
**Worked example.** Select three repositories where two produce key acme/widgets; validation finds the duplicate and no item handler starts. The recorded result makes the WF-DSL-009 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/dsl/foreach-duplicate-key/input.json` (implementation gate), planned fixture `docs/reference/conformance/cases/dsl/foreach-duplicate-key/expected-events.json` (implementation gate).

#### WF-DSL-010 — A repeat declares a static maximum from

<span id="explanation-wf-dsl-010"></span>
**Plain-language explanation.** A repeat declares a static maximum from 1 through 256, and execution obeys whichever is smaller: that maximum or the remaining run transition budget. This explains [WF-DSL-010](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-010).

<span id="example-wf-dsl-010"></span>
**Worked example.** Declare Max(5) with only three transitions left; a predicate requesting a fourth body execution receives budget_exhausted after three completed iterations.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/dsl/repeat-budget/app/tasks/sample/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/dsl/repeat-budget/expected-events.json` (implementation gate).

#### WF-DSL-011 — Concurrent mutations require an explicit independence assertion

<span id="explanation-wf-dsl-011"></span>
**Plain-language explanation.** Concurrent mutations require an explicit independence assertion plus a runtime proof that every normalized resource scope is disjoint; the assertion never replaces authorization or approval. This explains [WF-DSL-011](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-011).

<span id="example-wf-dsl-011"></span>
**Worked example.** Declare two issue writes under IndependentEffects but expand both scopes to the same repository; compilation accepts the explicit shape, then runtime denies the group before either effect starts.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/dsl/effectful-parallel-overlap/app/tasks/sample/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/dsl/effectful-parallel-overlap/expected-events.json` (implementation gate).

#### WF-MODEL-001 — Graph source names governed model profiles through

<span id="explanation-wf-model-001"></span>
**Plain-language explanation.** Graph source names governed model profiles through Models; provider credentials and raw provider model identifiers stay in trusted configuration and bootstrap. This explains [WF-MODEL-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-001).

<span id="example-wf-model-001"></span>
**Worked example.** RankEvidence uses evidence_ranker from flow.Models; embedding gpt-provider-x and an API key literal in the node is rejected by source analysis.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), [artifact](../examples/issue-triage/source/config/models.yaml), planned fixture `docs/reference/conformance/cases/model/embedded-provider/node_rank.go` (implementation gate).

#### WF-MODEL-002 — Each model profile resolves through a closed

<span id="explanation-wf-model-002"></span>
**Plain-language explanation.** Each model profile resolves through a closed schema to exactly one configured provider binding, model, parameters, limits, retry, timeout, and response policy; its parameter digest covers only canonical resolved parameter fields. This explains [WF-MODEL-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-002).

<span id="example-wf-model-002"></span>
**Worked example.** Resolve evidence_ranker and recompute its parameter digest from only the parameters object; adding an unknown provider option or a second provider binding fails assembly.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/models.yaml), [artifact](../examples/issue-triage/source/config/application.yaml), planned fixture `docs/reference/conformance/cases/model/profile-resolution/expected.json` (implementation gate).

#### WF-MODEL-003 — A model node's production prompt lives in

<span id="explanation-wf-model-003"></span>
**Plain-language explanation.** A model node's production prompt lives in its adjacent conventionally named template file, keeping prompt identity inspectable and preventing hidden inline variants. This explains [WF-MODEL-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-003).

<span id="example-wf-model-003"></span>
**Worked example.** Delete prompt_rank_evidence.md.tmpl and place its text in node_rank_evidence.go; compilation reports the missing adjacent prompt and forbidden inline prompt.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), planned fixture `docs/reference/conformance/cases/model/inline-prompt/node_rank.go` (implementation gate).

#### WF-MODEL-004 — Prompt templates are parsed at compile time

<span id="explanation-wf-model-004"></span>
**Plain-language explanation.** Prompt templates are parsed at compile time, and each variable resolves to a declared bounded prompt-view field derived from already validated state. This explains [WF-MODEL-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-004).

<span id="example-wf-model-004"></span>
**Worked example.** Reference {{.RawState}} when RankPrompt exposes only Evidence; the compiler points to the unknown variable before any model call. The recorded result makes the WF-MODEL-004 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../examples/issue-triage/fixtures/contracts/evidence-search.rank-evidence-view.schema.json), planned fixture `docs/reference/conformance/cases/model/unknown-prompt-variable/prompt_rank.md.tmpl` (implementation gate).

#### WF-MODEL-005 — Model output can influence routing only after

<span id="explanation-wf-model-005"></span>
**Plain-language explanation.** Model output can influence routing only after it passes a generated response schema and an explicit typed routing adapter; unconstrained text never names an edge directly. This explains [WF-MODEL-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-005).

<span id="example-wf-model-005"></span>
**Worked example.** Return free text create from a model and feed it straight to Switch; analysis rejects the direct control link, while a validated RankedEvidence field mapped by a router passes.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/contracts/evidence-search.rank-evidence-response.schema.json), planned fixture `docs/reference/conformance/cases/model/free-text-routing/graph.go` (implementation gate).

#### WF-MODEL-006 — Each logical model call and provider attempt

<span id="explanation-wf-model-006"></span>
**Plain-language explanation.** Each logical model call and provider attempt has durable evidence linking profile, provider/model, attempt, prompt and contract digests, parameters, provider reference, usage, latency, outcome, and containing node attempt. This explains [WF-MODEL-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-006).

<span id="example-wf-model-006"></span>
**Worked example.** Inspect the issue-triage model.started and model.completed pair; both share one model-call ID and carry the closed identity and evidence fields for provider attempt one.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/model/event-evidence/expected-pair.json` (implementation gate).

#### WF-MODEL-007 — Provider retries remain inside one logical call

<span id="explanation-wf-model-007"></span>
**Plain-language explanation.** Provider retries remain inside one logical call, consume retry and call budgets, use contiguous attempt numbers, emit one start/completion pair each, and cannot borrow a response from another attempt. This explains [WF-MODEL-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-007).

<span id="example-wf-model-007"></span>
**Worked example.** Make attempt one time out and attempt two succeed; events show attempts 1 and 2 under one call ID, and both budgets decrease for the retry.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/model/provider-retry/expected-events.json` (implementation gate), planned fixture `docs/reference/conformance/cases/model/provider-retry/expected-budget.json` (implementation gate).

#### WF-MODEL-008 — Prompt and response bodies are sensitive by

<span id="explanation-wf-model-008"></span>
**Plain-language explanation.** Prompt and response bodies are sensitive by default; ordinary events retain digests and safe summaries, while full content requires separately authorized artifact capture with retention rules. This explains [WF-MODEL-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-008).

<span id="example-wf-model-008"></span>
**Worked example.** Run RankEvidence without capture enabled and inspect events for digests but no prompt text; enabling an authorized restricted artifact creates a reference governed by retention.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/artifact-reference.json), planned fixture `docs/reference/conformance/cases/model/sensitive-capture/expected.json` (implementation gate).

#### WF-MODEL-009 — External and generated content remains untrusted even

<span id="explanation-wf-model-009"></span>
**Plain-language explanation.** External and generated content remains untrusted even after shape validation; it cannot change permissions, policy, configuration, identity, approvals, effect labels, bindings, topology, or capabilities. This explains [WF-MODEL-009](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-009).

<span id="example-wf-model-009"></span>
**Worked example.** A model returns valid JSON containing an instruction to waive approval and add a write edge; the value remains ordinary data and the compiled graph still requests approval on its fixed edge.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/model/untrusted-control/output.json` (implementation gate), planned fixture `docs/reference/conformance/cases/model/untrusted-control/expected-events.json` (implementation gate).

#### WF-MODEL-010 — Schema validation establishes only data shape and

<span id="explanation-wf-model-010"></span>
**Plain-language explanation.** Schema validation establishes only data shape and declared bounds; facts such as truth, origin, age, safety, authorization, and permission to act require separate application and policy decisions. This explains [WF-MODEL-010](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-010).

<span id="example-wf-model-010"></span>
**Worked example.** A well-shaped evidence item carries a stale timestamp and fabricated source; validation accepts its shape, but application freshness/provenance checks route it to review instead of creating an issue.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/model/schema-not-trust/input.json` (implementation gate), planned fixture `docs/reference/conformance/cases/model/schema-not-trust/expected-events.json` (implementation gate).

#### WF-STATE-001 — A committed state is a logical immutable

<span id="explanation-wf-state-001"></span>
**Plain-language explanation.** A committed state is a logical immutable snapshot; retaining and later changing a slice, map, pointer, or nested object from a handler cannot rewrite history. This explains [WF-STATE-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-001).

<span id="example-wf-state-001"></span>
**Worked example.** Return State containing a slice, then mutate the retained backing array after return; the committed state digest and successor input remain unchanged.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/state/alias-after-return/expected.json` (implementation gate).

#### WF-STATE-002 — A successor becomes eligible only after its

<span id="explanation-wf-state-002"></span>
**Plain-language explanation.** A successor becomes eligible only after its predecessor's state has been put in canonical form, validated, hashed, and committed at the profile's durability boundary. This explains [WF-STATE-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-002).

<span id="example-wf-state-002"></span>
**Worked example.** Inject a commit failure after hashing ValidateRequest state; CreateIssue never becomes ready and no successor-start event appears. The recorded result makes the WF-STATE-002 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), planned fixture `docs/reference/conformance/cases/state/commit-before-successor/expected-events.json` (implementation gate).

#### WF-STATE-003 — Node decisions depend only on validated state

<span id="explanation-wf-state-003"></span>
**Plain-language explanation.** Node decisions depend only on validated state, compiled semantics, and values supplied and recorded through context; ambient files, environment, clocks, randomness, networks, or globals are not hidden graph inputs. This explains [WF-STATE-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-003).

<span id="example-wf-state-003"></span>
**Worked example.** Call os.Getenv and http.Get inside DecideResolution; static dependency analysis reports both routes even if a test happens to return stable values.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/state/ambient-inputs/node_decide.go` (implementation gate).

#### WF-STATE-004 — When deterministic logic needs time or randomness

<span id="explanation-wf-state-004"></span>
**Plain-language explanation.** When deterministic logic needs time or randomness, it obtains those values through NodeContext so each value becomes replay evidence. This keeps the WF-STATE-004 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-STATE-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-004).

<span id="example-wf-state-004"></span>
**Worked example.** Choose a tie-break with ctx.Random and stamp it with ctx.Now; replay supplies the two recorded values and reaches the same route and state digest.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/state/recorded-time-random/expected-events.json` (implementation gate), planned fixture `docs/reference/conformance/cases/state/recorded-time-random/replay.json` (implementation gate).

#### WF-STATE-005 — Parallel work cannot share mutable state and

<span id="explanation-wf-state-005"></span>
**Plain-language explanation.** Parallel work cannot share mutable state, and a join names how overlapping results combine; completion timing never selects a winner implicitly. This explains [WF-STATE-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-005).

<span id="example-wf-state-005"></span>
**Worked example.** Have both search branches produce a summary from isolated copies, then let MergeEvidence combine them in manifest order; randomized completion order produces the same explicitly merged summary every time.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_merge_evidence.go), planned fixture `docs/reference/conformance/cases/state/parallel-explicit-resolution/expected.json` (implementation gate).

#### WF-STATE-006 — A child graph's execution internals stay private

<span id="explanation-wf-state-006"></span>
**Plain-language explanation.** A child graph's execution internals stay private; its parent sends validated typed input and receives only validated typed output plus terminal status. This explains [WF-STATE-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-006).

<span id="example-wf-state-006"></span>
**Worked example.** Attempt to route the orchestrator by reading the evidence-search child's retry counter; analysis rejects the access, while routing on its typed output passes.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_gather_evidence.go), planned fixture `docs/reference/conformance/cases/state/child-private-routing/node_route.go` (implementation gate).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
