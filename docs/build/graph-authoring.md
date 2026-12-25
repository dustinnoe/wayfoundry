---
title: Graph Authoring Guide
summary: Complete guide to authoring Wayfoundry graphs — contracts, flow primitives, parallel branches, collections, bounded loops, child calls, AI models, artifacts, and replay-safe helpers.
status: validated
audience: graph authors and graph reviewers
normative: false
requirements: ["WF-GRAPH-001", "WF-GRAPH-005", "WF-DSL-003", "WF-CONTRACT-007", "WF-STATE-002", "WF-LIMIT-001", "WF-FILE-010", "WF-AUTHOR-004", "WF-AUTHOR-008", "WF-AUTHOR-011", "WF-AUTHOR-013", "WF-AUTHOR-014", "WF-AUTHOR-015", "WF-AUTHOR-016", "WF-AUTHOR-017", "WF-AUTHOR-018", "WF-AUTHOR-019", "WF-AUTHOR-020", "WF-AUTHOR-021", "WF-AUTHOR-022", "WF-AUTHOR-023", "WF-AUTHOR-024", "WF-AUTHOR-025", "WF-AUTHOR-026", "WF-AUTHOR-027", "WF-AUTHOR-028", "WF-AUTHOR-029", "WF-AUTHOR-052", "WF-AUTHOR-058", "WF-AUTHOR-059", "WF-AUTHOR-060", "WF-AUTHOR-061", "WF-AUTHOR-062", "WF-AUTHOR-063", "WF-AUTHOR-064", "WF-AUTHOR-066"]
---

# Graph Authoring Guide

<div class="wf-prologue" markdown="1">

This guide is a complete reference for writing readable, statically verified Wayfoundry graphs. Because Orchestrators, Context Graphs, and Task Graphs all share one unified `flow` vocabulary, every technique here applies across your entire application.

After reading this guide, you will know:

- How to design idiomatic Go contracts (`Input`, `State`, `Output`) with embedded state and validation bounds.
- How to wire linear flows (`flow.Chain`), branching routers (`flow.Edges` + `flow.Router`), parallel branches (`flow.Parallel`), list fan-out (`flow.Collection`), bounded cycles (`flow.Loop`), child graph calls (`flow.Call`), and manual approval gates (`flow.Approve`).
- How to invoke AI models cleanly with `model.Structured` and compile-time-checked prompt templates.
- How to store large payloads as run-owned artifacts and read replay-safe time and randomness.
- How to narrow resource limits per graph and avoid common compile-time mistakes.

</div>

!!! info "Explanatory, non-normative"
    This guide teaches graph authoring in plain English. Official normative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [Explicit Graph Execution](../reference/specification/GRAPH_EXECUTION.md), [Authoring API](../reference/specification/AUTHORING_API.md), and [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md).

---

## 1. The Three-File Graph Package

Every graph package lives under `app/{orchestrators,contexts,tasks}/<snake_name>/v<major>/` with three default files plus tests:

- **`contract.go`** — your `Input`, `State`, and `Output` Go structs.
- **`graph.go`** — `var Graph = flow.<Category>[Input, State, Output](...)` showing topology, tools, models, and limits.
- **`nodes.go`** — your step handler functions (split any large handler into `node_<lower_snake>.go` whenever helpful).
- **`prompt_<step>.md.tmpl`** — only needed when a step calls an AI model via `model.Structured`.
- **`graph_test.go`** — unit tests exercising routes, terminal outcomes, and boundaries (required for `--release`).

---

## 2. Writing Contracts (`contract.go`)

Wayfoundry contracts are ordinary Go structs compiled into strict JSON Schema 2020-12 definitions:

```go
package resolveissue

import "time"

type Input struct {
	Repository string `json:"repository" validate:"required,resource_name"`
	Title      string `json:"title" validate:"required,max=200"`
	Summary    string `json:"summary" validate:"required,max=4000"`
}

type State struct {
	Input
	CreatedIssueID string     `json:"created_issue_id" validate:"max=64"`
	CreatedAt      *time.Time `json:"created_at,omitempty"`
}

type Output struct {
	IssueID string `json:"issue_id" validate:"required,max=64"`
}
```

### 2.1 Built-In Contract Conveniences

- **Embed `Input` in `State`:** Writing `type State struct { Input; ... }` lets Wayfoundry automatically initialize `State` from `Input` without a custom `flow.Init(...)` function, provided every additional required `State` field is zero-valid under its JSON Schema (nil slices/maps canonically encode as `[]`/`{}`; non-zero-valid fields such as `time.Time`, `artifact.Ref`, enums, `UUID`/`URI`/`Decimal`, or `validate:"required"` must either be optional pointers like `*time.Time` / `*artifact.Ref` with `json:"...,omitempty"` or initialized via `flow.Init(InitState)` where `func InitState(ctx flow.NodeContext, in Input) (State, error)`).
- **Everyday Go types:** `string`, `bool`, `int`, `uint`, `int64`, `float64`, `time.Time`, `time.Duration`, structs, pointers, slices, and string-keyed maps all compile cleanly. (`uint64` is rejected by `WF-FILE-008` due to I-JSON 53-bit safe-integer bounds; store `ctx.RandomUint64` draws in `int64`/`int` within safe bounds.)
- **Required JSON keys vs. `validate:"required"`:** Every non-pointer struct field (including `bool`, `int`, `string`, slices, and maps) is a required JSON property key in the compiled schema; `validate:"required"` additionally forbids an empty value (`""`, `[]`, `{}`).
- **Supported `validate:` struct-tag directives (closed set):**
  - Strings: `required`, `min=N`, `max=N` (default `4096`; maximum contract string ceiling `65536` per `WF-FILE-010` — store larger blobs via `artifact.CommitBytes`/`artifact.CommitJSON`), `resource_name`
  - Slices & maps: `required`, `min=N`, `max=N` (default `256`)
  - Integers & floats: `gte=N`, `lte=N` (do **not** use `min`/`max` on numbers — those apply to string/collection lengths)
  - Unknown directives (such as `oneof=...`, `ip`, `rfc3339`, or `url`) are rejected statically at compile time; validate custom formats in pure Go helpers inside `app/core/`.
  - Optional fields: use `*T` or `wayfoundry.Option[T]` (`wayfoundry.Some(v)`, `wayfoundry.None[T]()`, `opt.Value()`) with `json:"field,omitempty"`. `WF-CONTRACT-005` forbids `,omitempty` on bare value fields (`bool`, `int`, `string`), and strict contract validation allows omitting optional keys while rejecting explicit JSON `null`.
- **Plain Go comments:** Doc comments on structs and fields appear in the generated manifest for human readers without altering `definition_digest`.

---

## 3. Declaring Topology (`graph.go`)

Every graph constructor accepts optional configuration clauses (`flow.Uses`, `flow.Models`, `flow.Limits`, `flow.Init`) in **any order**, plus your topology (`flow.Chain` or `flow.Edges` with optional `flow.Parallel`, `flow.Collection`, and `flow.Loop` regions):

### 3.1 Straight-Line Graphs with `flow.Chain`

For linear workflows with no branches:

```go
// Normalizes a name and formats a deterministic greeting.
var Graph = flow.Task[Input, State, Output](
	flow.Chain(
		NormalizeName,
		BuildGreeting,
		flow.Finish(PresentGreeting),
	),
)
```

### 3.2 Branching Graphs with `flow.Edges` and `flow.Router`

Use `flow.Edges(...)` when steps branch. Every `flow.Router(fn)` function returns a typed `flow.Route` (`func(flow.NodeContext, State) (flow.Route, error)`), and the compiler requires a `.Default()` edge so every possible return value has a destination:

```go
// Reviews an issue and applies labels or asks a human when unsure.
var Graph = flow.Task[Input, State, Output](
	flow.Uses(getissue.V1, updatelabels.V1),
	flow.Models("classifier"),
	flow.Edges(
		flow.StartAt(LoadIssue),
		flow.Edge(LoadIssue, flow.Router(Classify)),
		flow.Edge(Classify, KeepUnchanged).Route("no_change"),
		flow.Edge(Classify, ApplyLabels).Route("apply"),
		flow.Edge(Classify, RequestReview).Default(),
		flow.Edge(KeepUnchanged, flow.Finish(PresentResult)),
		flow.Edge(ApplyLabels, PresentResult),
		flow.Edge(RequestReview, PresentResult),
	),
)
```

### 3.3 Calling Child Graphs with `flow.Call(...).Reduce(...)`

To call another graph, import its generated binding from `internal/wayfoundrygen/bindings/...`, write a typed input mapper, and place `flow.Call(...).Reduce(...)` inline inside `flow.Chain` or `flow.Edges` (subsequent edges reference the mapper symbol `BuildEvidenceInput`):

```go
flow.Edges(
	flow.StartAt(Prepare),
	flow.Edge(Prepare, flow.Call(BuildEvidenceInput, evidencesearch.V1).Reduce(MergeEvidence)),
	flow.Edge(BuildEvidenceInput, flow.Finish(PresentResult)),
)
```

- `BuildEvidenceInput` has signature `func(State) (evidencesearch.Input, error)`.
- `MergeEvidence` has signature `func(flow.NodeContext, State, evidencesearch.Output) (State, error)`.
- Child graph `State` stays completely private; only its validated `Output` crosses the boundary.
- Supporting exported types and enum constants from the child's `contract.go` are automatically re-exported by `binding.gen.go`.
- **Compile tip:** Run `wayfoundry compile` right after creating child graphs and tools so their generated `internal/wayfoundrygen/bindings/...` packages exist before wiring parent graphs that import them.

### 3.4 Parallel Branches with `flow.Parallel`

Run independent steps concurrently on isolated copies of `State`, then combine them deterministically in a join handler:

```go
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Uses(searchcode.V1, searchdocs.V1),
	flow.Models("evidence_ranker"),
	flow.Edges(
		flow.StartAt(PrepareSearch),
		flow.Edge(MergeEvidence, RankEvidence),
		flow.Edge(RankEvidence, flow.Finish(ProjectEvidence)),
	),
	flow.Parallel("search_sources", PrepareSearch, SearchCode, SearchDocs).
		Join(MergeEvidence),
)
```

Notice that `flow.Parallel` automatically generates the fork edges (`PrepareSearch -> SearchCode`, `PrepareSearch -> SearchDocs`) and join edges (`SearchCode -> MergeEvidence`, `SearchDocs -> MergeEvidence`) — you do not duplicate them in `flow.Edges`. Each parallel branch is either a single node or a `flow.Call(...)` child graph (for multi-step parallel branches, extract a child graph and invoke it with `flow.Call`).

```go
func MergeEvidence(_ flow.NodeContext, branches flow.Branches[State]) (State, error) {
	state := branches.Base()
	for i := 0; i < branches.Len(); i++ {
		br := branches.At(i)
		if br.Status() != flow.BranchSucceeded {
			if fail, ok := br.Failure(); ok {
				state.Warnings = append(state.Warnings, br.Key()+": "+fail.Message)
			}
			continue
		}
		if bs, ok := br.State(); ok {
			state.Snippets = append(state.Snippets, bs.Snippets...)
		}
	}
	return state, nil
}
```

- Each branch runs on its own snapshot of `State` so branches never race.
- `branches.At(i)` yields settled branches in exact declaration order (`Ordinal()`, `Key()`, `Status()`, `State() (State, bool)`, `Failure() (tool.Failure, bool)`, `Err()`) regardless of completion timing.
- By default, only `succeeded` branches enter `Join`; non-success branch outcomes (`failed`, `partially_completed`, `outcome_unknown`) propagate automatically unless you opt in with `.OnBranchOutcomes("succeeded", "failed")` on `flow.Parallel(...)`. Add `.IndependentEffects()` when parallel branches invoke mutating tools on disjoint resource scopes.
- Default application concurrency is `4` (`limits.concurrency`). Raise `limits.concurrency` in `config/application.yaml` (up to `64`) when fanning out across 5 or more branches simultaneously.
- **Parallel region boundaries (`WF-FLOW-002`):** External edges must **not** enter a `flow.Parallel` `Join` node or branch node directly — route any bypass path to converge at a node **downstream** of `Join`. Chaining two sequential parallel regions directly (using the `Join` node of the first `flow.Parallel` as the `Fork` node of a second `flow.Parallel`) is supported cleanly.
- In `L2` mode, each branch's result is saved individually — if `SearchCode` finishes and the process crashes while `SearchDocs` is running, recovery does not re-run `SearchCode`.

### 3.5 Fan-Out Over Lists with `flow.Collection`

To process a bounded slice of items in parallel, pass `[State, Item]` type parameters to `flow.Collection[State, Item]` and connect `SelectItems` and `MergeItems` in `flow.Edges`:

```go
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Uses(scanhost.V1),
	flow.Edges(
		flow.StartAt(SelectHosts),
		flow.Edge(MergeHostFindings, flow.Finish(PresentFindings)),
	),
	flow.Collection[State, HostTarget]("scan_hosts", SelectHosts, HostKey, ScanHost).
		Max(64).
		Join(MergeHostFindings),
)

func SelectHosts(_ flow.NodeContext, st State) ([]HostTarget, error) { return st.Hosts, nil }
func HostKey(h HostTarget) string                                    { return h.HostID }
func ScanHost(ctx flow.ItemContext[HostTarget], st State) (State, error) {
	// Access item via ctx.Item(), ctx.Key(), ctx.Index()
	return st, nil
}
func MergeHostFindings(_ flow.NodeContext, br flow.Branches[State]) (State, error) {
	return br.Base(), nil
}
```

- `SelectItems` extracts the slice from `State`; `ItemKey` returns a stable, unique non-empty string key per item so checkpoints and events stay deterministic across retries.
- `.Max(N)` enforces a finite upper bound (up to `256`) on the collection size.
- **Fail-closed by default:** Like `flow.Parallel`, only `succeeded` item outcomes enter `Join` by default — if any item fails, the collection terminates with the worst item outcome rather than silently continuing. Pass `.OnBranchOutcomes("succeeded", "failed")` on `flow.Collection(...)` when your join handler explicitly inspects `br.Status()` and `br.Failure()` for partial-failure recovery. Add `.IndependentEffects()` when item handlers invoke mutating tools on disjoint scopes.

### 3.6 Bounded Cycles with `flow.Loop`

Every cycle in `flow.Edges` passes through a declared `flow.Loop` header (an ordinary node, `flow.Router`, or `flow.Call` node — never `flow.Finish`) with a finite `MaxVisits` bound (`1..256`):

```go
var Graph = flow.Task[Input, State, Output](
	flow.Edges(
		flow.StartAt(EvaluateDraft),
		flow.Edge(EvaluateDraft, flow.Router(DecideNext)),
		flow.Edge(DecideNext, flow.Finish(PresentFinal)).Route("pass"),
		flow.Edge(DecideNext, RefineDraft).Default(),
		flow.Edge(RefineDraft, EvaluateDraft),
	),
	flow.Loop("refine_answer").Header(EvaluateDraft).MaxVisits(5),
)
```

If a feedback arrow loops back to `EvaluateDraft` without a `flow.Loop` declaration, `wayfoundry compile` rejects the graph statically (`WF-FLOW-006`). Exceeding `MaxVisits` at runtime terminates the run cleanly with `budget_exhausted` (`LOOP_MAX_VISITS_EXCEEDED`, exit code `6`); route to a `Finish` node in `DecideNext` when you want a graceful best-effort exit on the final iteration.

- **Nested loops:** Loop visit counters are keyed per `(graph_instance_id, loop_id)` — an inner loop's visit count is **cumulative across all outer loop iterations** within the same graph instance (not reset each time the outer loop re-enters it). Size inner `MaxVisits` for total visits across the instance, or extract the inner loop into a child graph (`flow.Call`) if you want a fresh per-invocation counter.
- **Loop header placement:** Place `Header(...)` on the cycle entry node (for example, `EvaluateDraft` or the router itself), and remember the initial entry counts as visit `1` — `MaxVisits(5)` allows 5 total visits (1 initial + 4 back-edge re-entries).
- **No recursive `flow.Call`:** Graph-to-graph `flow.Call` dependencies must form a strict DAG; self-recursive or mutually recursive child-graph calls are rejected at compile time (`WF-FLOW-006`). Use a bounded `flow.Loop` for iteration.

### 3.7 Explicit Human Approval Gates with `flow.Approve`

In addition to automatic policy-driven tool approvals, you can insert an explicit workflow-level human pause node with `flow.Approve(RequestReview)` whenever a business process requires sign-off before continuing.

### 3.8 Tightening Limits with `flow.Limits`

Omitted limits inherit your application defaults (15m wall clock, 256 transitions, 32 model calls, 64 tool calls, 32 retries, concurrency 4). To tighten limits for a specific graph:

```go
flow.Limits(flow.LimitSet{
	WallClockMS: 120_000, // 2 minutes in milliseconds
	Transitions: 32,
	ModelCalls:  4,
	ToolCalls:   8,
	Retries:     4,
	Concurrency: 2,
})
```

A graph can only tighten limits relative to application configuration and its parent graph's remaining budget. For per-tool network timeouts and run-wide retry budgets, see [Configuring Wayfoundry Applications](configuration.md#73-configuring-tool-adapters-adapters) (`adapters.<key>.timeout`, `limits.retries`) and [Tool Authoring Guide](tool-authoring.md) (`tool.Retryable()`, `tool.NeverAutoRetry()`). Tool retry backoff timing (~4x jittered exponential starting ~250ms) is runtime-managed and can be overridden in Go tests via `runtime.OpenOptions.RetrySleepFn`.

---

## 4. Calling AI Models with Prompt Templates

When a step invokes an AI model, declare the logical profile name in `graph.go` (`flow.Models("evidence_ranker")`), create an adjacent prompt template file named `prompt_<lower_snake_step>.md.tmpl`, and call `model.Structured[View, Response]` once inside the step:

```go
// RankEvidence ranks gathered search snippets using the declared model profile.
func RankEvidence(ctx flow.NodeContext, state State) (State, error) {
	view := RankView{
		Title:    state.Title,
		Snippets: state.Snippets,
	}
	resp, err := model.Structured[RankView, RankResponse](ctx, "evidence_ranker", view)
	if err != nil {
		return state, err
	}
	state.RankedEvidence = resp.Items
	return state, nil
}
```

And the paired template `prompt_rank_evidence.md.tmpl`:

```text
You are triaging an engineering bug report.

Issue title: {{ view.title }}

Rank the evidence items below by relevance and return JSON matching the schema.
{{#each view.snippets as item}}
- [{{ item.source }}] {{ item.excerpt }}
{{/each}}
```

What Wayfoundry checks for you automatically:

- **Compile-time template verification:** Every `{{ view.<field> }}` and `{{#each view.<slice> as item}}` reference in `prompt_<step>.md.tmpl` is statically validated against the JSON field names of `RankView`. Plain string fields render as clean text (not wrapped in extra JSON quotes). Note that `{{#each view.<slice> as item}}` requires a **struct slice** (`{{ item.<field> }}`) and rejects scalar `{{ item }}` interpolation (`WF-FILE-017`). Unused `prompt_*.md.tmpl` files inside a graph directory trigger a compiler warning (`WF-FILE-016`, promoted to an error under `--release`).
- **Prompt digest pinning:** Changing a prompt template updates `definition_digest` so runs always record the exact prompt version used.
- **Strict JSON response validation:** The model's response is validated against `RankResponse` before your step receives it, and model token/usage telemetry is recorded in `model.completed` events.

---

## 5. Run-Owned Artifacts, Replay-Safe Time, and Randomness

### 5.1 Storing Large Payloads as Artifacts

Serialized graph `State` has a `1 MiB` ceiling so checkpoints stay fast. Store large JSON reports, documents, or binary blobs as **run-owned artifacts** using the `artifact` package:

```go
import "github.com/dustinnoe/wayfoundry/wayfoundry/artifact"

// In contract.go, declare the artifact reference as an optional pointer so State is valid before commit:
//   SummaryRef *artifact.Ref `json:"summary_ref,omitempty"`

ref, err := artifact.CommitJSON(ctx, "issue_triage_summary", artifact.Confidential, summaryPayload)
if err != nil {
	return state, err
}
state.SummaryRef = &ref

// In a subsequent regular step (not flow.Finish), read and verify the committed artifact:
loaded, err := artifact.ReadJSON[SummaryPayload](ctx, *state.SummaryRef)
if err != nil {
	return state, err
}
```

Four sensitivity classifications are supported: `artifact.Public`, `artifact.Internal`, `artifact.Confidential`, and `artifact.Restricted` (downloading `Restricted` bytes via CLI requires an authorized `--principal` and `--principal-class`). The `logicalRole` parameter must be `lower_snake_case` matching `^[a-z][a-z0-9_]{0,63}$`. Use `ref.ArtifactID()`, `ref.Digest()`, `ref.Version()`, `ref.LogicalRole()`, and `ref.SizeBytes()` to inspect a committed `artifact.Ref` in Go.

`artifact.CommitJSON` and `artifact.CommitBytes` write, flush, hash (SHA-256), and commit the complete file *before* returning a lightweight `artifact.Ref` to store in `State`. `artifact.ReadJSON[T]` and `artifact.ReadBytes(ctx, ref, maxBytes)` re-verify both the SHA-256 digest and byte size on every read. Artifact reads and commits are only permitted in ordinary step nodes — `flow.Finish`, `flow.Router`, `flow.Join`, and `flow.Init` handlers are pure (`WF-AUTHOR-017`).

### 5.2 Replay-Safe Time and Randomness

Never call `time.Now()` or `math/rand` directly inside graph handlers — doing so would produce different values during replay or deterministic testing. Instead, use `flow.NodeContext`:

```go
now, err := ctx.Now("greeted_at")
if err != nil {
	return state, err
}
n, err := ctx.RandomUint64("sample_bucket", 100)
```

By default, each new run seeds `ctx.RandomUint64` from fresh cryptographic entropy (`crypto/rand`) so distinct runs draw independent values; pass `--random-seed N` (or `runtime.OpenOptions{RandomSeed: N, HasRandomSeed: true}`) whenever you want reproducible draws across separate runs. Wayfoundry records each value under your logical key in a `node.value_recorded` event so replays and `--fixed-clock` runs observe the exact same timestamp and random draw every time. Similarly, `time.Sleep`, `time.After`, and external network/file I/O are forbidden inside graph packages (`WF-AUTHOR-060`) — put any bounded I/O or waiting inside an explicit `tool.Read` / `tool.Write` tool implementation.

---

## 6. Common Compile-Time and Runtime Errors

| Mistake | When It Is Caught | Fix |
| --- | --- | --- |
| Building edges inside a `for` loop or helper variable | Compile time (`WF-COMPILER-004`) | Write topology statically inside `flow.Chain` or `flow.Edges`. |
| Omitting `.Default()` on a `flow.Router` | Compile time (`WF-DSL-007`) | Add one `.Default()` fallback edge from the router node. |
| Creating a cycle without `flow.Loop(...).Header(Node).MaxVisits(N)` | Compile time (`WF-FLOW-006`) | Declare a bounded `flow.Loop` naming the cycle header node. |
| Calling `tool.Call` or `model.Structured` without declaring `flow.Uses` / `flow.Models` | Compile time (`WF-COMPILER-003`) | Declare the binding in `flow.Uses(...)` or profile in `flow.Models(...)`. |
| Referencing a typo `{{ view.titl }}` in `prompt_<step>.md.tmpl` | Compile time (`WF-FILE-018`) | Fix the field name to match the JSON tag on your `View` struct. |
| Exceeding `1 MiB` of serialized `State` | Runtime checkpoint boundary | Move large payloads to `artifact.CommitJSON` / `artifact.CommitBytes` and keep only `artifact.Ref` in `State`. |

---

## 7. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-GRAPH-*`, `WF-DSL-*`, `WF-CONTRACT-*`, `WF-STATE-*`, `WF-MODEL-*`, `WF-LIMIT-*`), [Explicit Graph Execution](../reference/specification/GRAPH_EXECUTION.md) (`WF-FLOW-*`), and [Authoring API](../reference/specification/AUTHORING_API.md) (`WF-AUTHOR-*`).
- **Requirement evidence:** [Graph Authoring Guide requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-graph-authoring) in the Requirement Evidence Catalog.
- **Continue reading:** Learn how to build safe, crash-recoverable external integrations in the [Tool Authoring Guide](tool-authoring.md), or see a full multi-graph workflow in [End-to-End Issue Triage](../examples/issue-triage/README.md).
