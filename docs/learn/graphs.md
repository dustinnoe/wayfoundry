---
title: Graphs, Nodes, and Flow
summary: The three graph categories, their strict capability boundaries, and the unified explicit Go vocabulary for describing workflow topology.
status: validated
audience: workflow authors and application reviewers
normative: false
requirements: ["WF-GRAPH-004", "WF-CATEGORY-001", "WF-CATEGORY-002", "WF-CATEGORY-003", "WF-DSL-003", "WF-CONTRACT-007", "WF-CONTRACT-008", "WF-STATE-005", "WF-AUTHOR-052"]
---

# Graphs, Nodes, and Flow

<div class="wf-prologue" markdown="1">

This guide explains how Wayfoundry models workflows as explicit, statically checkable graphs — and how splitting graphs into three categories makes complex applications safe and easy to audit.

After reading this guide, you will know:

- The three graph categories (`Orchestrator`, `ContextGraph`, and `Task`) and what each is allowed to call.
- How `Input`, private `State`, and `Output` flow through a graph.
- Every building block in Wayfoundry's unified `flow` vocabulary (`Chain`, `Edges`, `Router`, `Parallel`, `Collection`, `Loop`, `Call`, `Approve`, and `Finish`).
- What the compiler checks before a graph can ever run, and what can fail at compile time or runtime.

</div>

!!! info "Explanatory, non-normative"
    This guide explains graph concepts in plain English. Official normative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-GRAPH-*`, `WF-CATEGORY-*`, `WF-DSL-*`) and [Explicit Graph Execution](../reference/specification/GRAPH_EXECUTION.md) (`WF-FLOW-*`).

---

## 1. What Is a Graph?

A **graph** is a standalone workflow unit that you can compile, inspect, test, and run. Every graph has three typed Go structs defined in `contract.go`:

1. **`Input`** — the validated data a caller hands in to start the graph.
2. **`State`** — the graph's private working scratchpad, passed from step to step as the workflow runs.
3. **`Output`** — the validated public result returned when the graph completes via `flow.Finish(...)`.

Inside a graph, work is broken into **nodes** (steps) connected by **edges** (arrows). Each node is a plain Go function, an AI model call, a child graph call, or an approval gate.

!!! note "Private State Stays Private"
    A child graph's `State` never leaks into its parent graph or into public run summaries. Only a child graph's validated `Output` crosses back to the parent through an optional `.Reduce(...)` function.

---

## 2. The Three Graph Categories

Think of Wayfoundry's three graph categories like distinct roles on an engineering team. Every graph belongs to exactly one category, determined by both its directory under `app/` and its `flow.*` constructor in `graph.go`:

| Category | Directory & Constructor | Role | Allowed Child Graphs | Allowed Tools |
| --- | --- | --- | --- | --- |
| **Orchestrator** | `app/orchestrators/<name>/v1/`<br>`flow.Orchestrator` | **The Coordinator.** Sequences bigger jobs, branches on results, and coordinates child graphs. | Context Graphs and Task Graphs | **None directly.** Keeps external side effects isolated inside Tasks and Contexts. |
| **Context Graph** | `app/contexts/<name>/v1/`<br>`flow.ContextGraph` | **The Researcher.** Gathers, searches, cleans, and ranks information. | Other Context Graphs | **`pure` and `read` tools only.** Never mutates external systems. |
| **Task Graph** | `app/tasks/<name>/v1/`<br>`flow.Task` | **The Worker.** Performs one bounded unit of real-world work (such as opening a ticket or updating records). | Context Graphs | **Any declared tool** (`pure`, `read`, `write`, `communicate`, `destroy`) allowed by policy. |

### 2.1 Why Split Graphs into Three Categories?

Splitting responsibilities gives reviewers and operators instant, compiler-enforced confidence:

- Open `app/contexts/` and you know **by construction** that nothing inside can delete records, send emails, or charge a credit card — even if an AI model produces unexpected output.
- Open `app/orchestrators/` and you see high-level coordination without low-level HTTP or SDK clutter.
- Open `app/tasks/` and you immediately locate every place in your application capable of changing the outside world.

!!! tip "One Language for All Three Categories"
    Even though the three categories have different permission boundaries, **they all use the exact same `flow` Go syntax**. Learn how to write one graph, and you already know how to write Orchestrators, Context Graphs, and Task Graphs.

### 2.2 Child Graphs and Budget Inheritance

When a parent graph calls a child graph (for example, an Orchestrator calling a Context Graph or Task Graph):

- The parent references the child through its **generated typed binding** (e.g., `evidencesearch.V1`), never a dynamic string ID read from user input.
- The child inherits the parent's **remaining resource envelope** (wall-clock deadline, transitions, model calls, tool calls, retries). A child can tighten its own limits with `flow.Limits(...)`, but it can never regain budget the parent has already spent.
- If a child ends in a failure or uncertain outcome (`failed`, `partially_completed`, `outcome_unknown`), that typed outcome surfaces cleanly at the call boundary — the parent cannot silently treat a failed child as a success.

---

## 3. Where Graph Files Live

Every graph lives in a versioned package directory with a **three-file default** (plus tests and optional prompt templates):

```text
app/tasks/resolve_issue/v1/
  contract.go                # Input, State, and Output structs
  graph.go                   # var Graph = flow.Task[Input, State, Output](...)
  nodes.go                   # Step functions (optional split: node_<step>.go)
  prompt_<step>.md.tmpl      # Optional: only when a step calls an AI model
  graph_test.go              # Unit tests for this graph (required in --release mode)
```

For the full explanation of every directory, generated file, and naming rule, see the [Application Layout](../build/application-layout.md) guide.

---

## 4. The Unified `flow` Vocabulary

Wayfoundry keeps topology small, readable, and statically analyzable with one compact set of primitives:

### 4.1 Straight-Line Graphs: `flow.Chain`

When steps run one after another with no branches, `flow.Chain` expresses the entire graph in a single call:

```go
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Chain(
		LoadInput,
		CleanText,
		flow.Finish(PresentResult),
	),
)
```

Wayfoundry discovers every node directly from the arguments — you never list steps twice in a separate registration block.

### 4.2 Branching Graphs: `flow.Edges` and `flow.Router`

When a workflow branches, use `flow.Edges(...)` with `flow.StartAt`, `flow.Edge`, and `flow.Router`:

```go
var Graph = flow.Orchestrator[Input, State, Output](
	flow.Edges(
		flow.StartAt(flow.Call(GatherEvidence, evidencesearch.V1).Reduce(MergeEvidence)),
		flow.Edge(GatherEvidence, flow.Router(DecideResolution)),
		flow.Edge(DecideResolution, flow.Call(ResolveIssue, resolveissue.V1).Reduce(MergeResolution)).Route("create_issue"),
		flow.Edge(DecideResolution, SkipResolution).Default(),
		flow.Edge(ResolveIssue, flow.Finish(Summarize)),
		flow.Edge(SkipResolution, Summarize),
	),
)
```

Every `flow.Router` is a plain Go function returning a typed `flow.Route` (`func(flow.NodeContext, State) (flow.Route, error)`), and the compiler requires a `.Default()` fallback edge so no run can ever get stranded on an unhandled route.

### 4.3 Calling Child Graphs: `flow.Call(...).Reduce(...)`

To invoke another graph, place `flow.Call(BuildInput, child.V1).Reduce(MergeOutput)` **inline** inside `flow.Chain` or `flow.Edges` (subsequent edges reference the mapper function name `BuildInput`, never a package-level `var`):

```go
flow.Edge(Prepare, flow.Call(GatherEvidence, evidencesearch.V1).Reduce(MergeEvidence))
flow.Edge(GatherEvidence, flow.Finish(Summarize))
```

Note that `flow.Call` graph-to-graph dependencies must be **acyclic** — recursive or mutually recursive child-graph calls are rejected at compile time (`WF-FLOW-006`). Use a bounded `flow.Loop` for iterative refinement instead.

### 4.4 Parallel Execution: `flow.Parallel`

To run multiple branches concurrently (such as searching code and searching docs at the same time), use `flow.Parallel`:

```go
flow.Parallel("search_sources", PrepareSearch, SearchCode, SearchDocs).
	Join(MergeSearchResults)
```

- Each branch receives an **isolated copy of `State`**, preventing data races.
- The compiler automatically creates the fork and join edges — you do not repeat them inside `flow.Edges`.
- Results always arrive at `MergeSearchResults` in the deterministic order you listed the branches, regardless of which branch finished first.
- If parallel branches invoke effectful tools, their resource scopes have to be provably disjoint.

### 4.5 Fan-Out Over Lists: `flow.Collection`

To run the same bounded sub-workflow across a slice of items in `State`, pass `[State, Item]` type parameters to `flow.Collection[State, Item]`:

```go
flow.Collection[State, TriageItem]("triage_items", SelectItems, ItemKey, HandleItem).
	Max(256).
	Join(MergeItems)
```

Each item gets a stable key from `ItemKey` so checkpoints and event traces stay deterministic across retries and restarts. When writing AI prompt templates (`prompt_<step>.md.tmpl`), note that `{{#each view.<slice> as item}}` iterates over **struct slices** (`{{ item.<field> }}`) rather than scalar slices (`WF-FILE-017`).

### 4.6 Bounded Cycles: `flow.Loop`

Wayfoundry allows iterative refinement loops, but **never infinite loops**. Every cycle in a graph has to pass through a declared `flow.Loop` header with an explicit `MaxVisits` cap:

```go
flow.Loop("refine_draft").Header(CheckQuality).MaxVisits(5)
```

If the graph visits `CheckQuality` more than 5 times, the runtime halts cleanly with a budget limit failure rather than spinning forever.

### 4.7 Human Checkpoints and Termination: `flow.Approve` and `flow.Finish`

- `flow.Approve(BuildApprovalRequest)` inserts an explicit human approval gate in a graph (in addition to automatic policy-driven tool approvals).
- `flow.Finish(PresentOutput)` marks a terminal node that projects private `State` into the graph's validated public `Output`. Every path in a valid graph can reach a terminal outcome.

---

## 5. Compile-Time Guarantees vs. Runtime Failures

### 5.1 Caught at Compile Time (`wayfoundry compile` / `wayfoundry check`)

Before a single line of your handler code runs, the compiler rejects:

- A category mismatch between folder and constructor (e.g., `flow.Task` inside `app/contexts/`).
- A category capability violation (e.g., an Orchestrator calling a tool directly, or a Context Graph declaring a `write` tool, or a Task calling another Task directly).
- Dynamic topology construction (building graphs inside loops, using reflection, or selecting child graphs from runtime strings).
- Unreachable nodes, dangling edges, missing `flow.StartAt`, or a `flow.Router` without `.Default()`.
- Unjoined `flow.Parallel` branches or cycles without a bounded `flow.Loop`.
- A step calling a tool or AI model profile that was not declared in `flow.Uses(...)` or `flow.Models(...)`.

### 5.2 Caught at Runtime

Even with a cleanly compiled graph, a run can still fail gracefully at runtime when:

- Caller `Input` or final `Output` violates contract validation tags.
- A step handler returns an error or exceeds a resource limit (`wall_clock`, `transitions`, `model_calls`, `tool_calls`, `retries`).
- Policy denies a tool call or a human reviewer rejects an approval.
- A child graph or external tool fails or ends in `outcome_unknown`.

---

## 6. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-GRAPH-*`, `WF-CATEGORY-*`, `WF-DSL-*`, `WF-CONTRACT-*`, `WF-STATE-*`), [Explicit Graph Execution](../reference/specification/GRAPH_EXECUTION.md) (`WF-FLOW-*`), and [Authoring API](../reference/specification/AUTHORING_API.md).
- **Requirement evidence:** [Graphs, Nodes, and Flow requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-graphs) in the Requirement Evidence Catalog.
- **Continue reading:** [The Life of a Run](lifecycle.md) traces what happens from `wayfoundry compile` through checkpoints, approvals, and final outcomes — or jump straight into hands-on code with [Your First Graph](../build/first-graph.md).
