---
title: Explicit graph execution
status: alpha
audience: runtime implementer
normative: true
requirements: ["WF-FLOW-001", "WF-FLOW-002", "WF-FLOW-003", "WF-FLOW-004", "WF-FLOW-005", "WF-FLOW-006"]
---

# Explicit graph execution

This document is part of `WAYFOUNDRY-RUNTIME 0.1.0-alpha`, a proposed, unimplemented runtime. All three graph categories (`Orchestrator`, `Task`, and `ContextGraph`) share one unified, explicit graph model. The pinned core architecture and category capability boundaries remain controlling.

## 1. One unified graph model

- <a id="wf-flow-001"></a> **WF-FLOW-001:** Every graph category MUST declare explicit connectivity with `flow.Edges(...)` or the linear `flow.Chain(...)` shorthand. Work nodes referenced in `flow.Edges`, `flow.Chain`, `flow.Parallel`, or `flow.Collection` are inferred automatically; an optional `flow.Nodes(...)` block MAY declare nodes separately when convenient, and its order MUST NOT imply sequencing. Constructor options (`Uses`, `Models`, `Limits`, `Init`) and region declarations (`Parallel`, `Collection`, `Loop`) MAY appear in any order, but duplicate blocks are invalid. The canonical manifest consists of `initialization`, `nodes`, `edges`, `parallel_groups`, `collections`, and `loops`. Recursive `topology` trees MUST be rejected.

For linear workflows, `flow.Chain` expresses entry, nodes, and sequential edges in one declaration:

```go
var Graph = flow.Task[Input, State, Output](
    flow.Chain(Prepare, Execute, flow.Finish(Present)),
)
```

For branching, parallel, or cyclic workflows, `flow.Edges` expresses connectivity directly alongside region declarations:

```go
var Graph = flow.Task[Input, State, Output](
    flow.Edges(
        flow.StartAt(LoadIssue),
        flow.Edge(LoadIssue, flow.Router(Classify)),
        flow.Edge(Classify, ApplyLabels).Route("apply"),
        flow.Edge(Classify, RequestReview).Default(),
        flow.Edge(ApplyLabels, flow.Finish(Present)),
        flow.Edge(RequestReview, Present),
    ),
)
```

Initialization is generated automatically when `State` embeds `Input` or satisfies the field proof in `WF-AUTHOR-059`; otherwise an explicit `flow.Init(handler)` runs before the entry node. `Edges` contains exactly one `StartAt` and direct `Edge` declarations. An ordinary edge defaults to `succeeded`; `OnOutcome` chooses one outcome and `OnOutcomes` expands the listed outcomes in canonical order. `Route(key)` and `Default()` select router edges. Only explicit region declarations permit fan-out. No terminal `Finish` node has outgoing edges.

- <a id="wf-flow-002"></a> **WF-FLOW-002:** The compiler and manifest loader MUST validate unique identities, category-compatible references, one entry, reachability, exhaustive routing, explicit terminal outcomes, region boundaries, and bounded cycles. Node IDs derive from exported Go handler symbols. Edge IDs use source declaration order for duplicate endpoint suffixes.

## 2. Unified deterministic routing

- <a id="wf-flow-003"></a> **WF-FLOW-003:** All three graph categories—Orchestrators, Tasks, and Context Graphs—MUST express conditional branching with `flow.Router(handler)`. A router handler has signature `func(flow.NodeContext, State) (flow.Route, error)`, MUST be deterministic and effect-free (no tool, model, child, artifact, clock, or randomness calls), and MUST declare unique literal `.Route(key)` edges plus exactly one `.Default()` edge. A matching key selects its edge; an unmatched or empty route selects `.Default()`; a router error fails the graph. Model-assisted decisions run as a normal model node or Context Graph before a deterministic router reads the validated result from `State`.

```go
flow.Edge(Diagnose, flow.Router(DecideNext)),
flow.Edge(DecideNext, flow.Finish(Verified)).Route("accept"),
flow.Edge(DecideNext, RevisePlugin).Route("revise_plugin"),
flow.Edge(DecideNext, flow.Finish(NeedsReview)).Default(),
```

## 3. Child calls and optional state reduction

- <a id="wf-flow-004"></a> **WF-FLOW-004:** A child graph call uses `flow.Call(mapper, child.V1)` and MAY attach `.Reduce(reducer)`. The deterministic mapper has signature `func(State) (ChildInput, error)` and receives only parent `State`. When `.Reduce(reducer)` is attached, `reducer` has signature `func(flow.NodeContext, State, ChildOutput) (State, error)`, MUST be deterministic and effect-free, and runs only when the child completes as `succeeded`. When `.Reduce` is omitted, a succeeded child completes without modifying parent `State`. Explicit `empty` or `failed` outcome edges MAY route non-success outcomes without fabricating output; otherwise non-success outcomes propagate. `partially_completed` and `outcome_unknown` retain their sealed certainty and MUST NOT be converted into success or ordinary failure.

Child-private state, checkpoints, attempts, and intermediate values never cross the parent/child contract boundary.

## 4. Unified parallel and collection regions

- <a id="wf-flow-005"></a> **WF-FLOW-005:** All three graph categories express concurrent fan-out with `flow.Parallel(name, fork, branches...).Join(join)` or `flow.Collection(name, selectFn, keyFn, itemFn).Max(n).Join(join)`. Each branch or item receives an isolated copy of base `State`, executes within shared run limits, and settles before the deterministic `join` handler receives results in declaration or selector order via `flow.Branches[State]`. `flow.Parallel` is the single declaration for its fork-to-branch and branch-to-join edges; authors MUST NOT be forced to repeat those edges in `flow.Edges` (explicit outcome overrides remain optional). Effectful concurrent regions MUST declare `IndependentEffects()` and pass runtime disjoint-scope proof before concurrent mutation begins.

```go
var Graph = flow.ContextGraph[Input, State, Output](
    flow.Uses(searchcode.V1, searchdocs.V1),
    flow.Models("evidence_ranker"),
    flow.Edges(
        flow.StartAt(BuildQuery),
        flow.Edge(MergeEvidence, RankEvidence),
        flow.Edge(RankEvidence, flow.Finish(ProjectEvidence)),
    ),
    flow.Parallel("searches", BuildQuery, SearchCode, SearchDocs).
        OnBranchOutcomes("succeeded", "failed").
        Join(MergeEvidence),
)
```

For `Collection`, every item key MUST be evaluated and verified nonempty and unique before any item starts; an empty collection proceeds directly to its join.

## 5. Bounded cycles

- <a id="wf-flow-006"></a> **WF-FLOW-006:** Every reachable cycle MUST intersect a declared `flow.Loop(name).Header(node).MaxVisits(n)` with `1 <= n <= 256`. A visit counts admission of the header's logical invocation, including its first visit; retries do not create new visits. Counters are graph-instance-wide, never reset by another loop, and persisted before dispatch. The compiler and manifest loader MUST reject any graph that remains cyclic after declared bounded headers are removed. Attempting another admission beyond `MaxVisits` fails with `budget_exhausted`; lower inherited transition or wall-clock budgets stop execution sooner.
