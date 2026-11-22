---
title: Your first graph
summary: Create, read, check, inspect, and run the smallest useful Wayfoundry graph package.
status: validated
audience: first-time Go workflow author
normative: false
requirements: ["WF-GRAPH-001", "WF-DSL-001", "WF-CONTRACT-006", "WF-CONVENTION-004", "WF-CLI-001", "WF-AUTHOR-004", "WF-AUTHOR-015"]
---

# Your first graph

> **Explanatory, non-normative.** The authoring interface and commands shown are the specified, proposed design. No Wayfoundry runtime implementation exists yet, so the snippets are not presently executable.

## What is it?

You will build a small Context Graph named `normalize_title`. It accepts a title, normalizes whitespace through deterministic Go, and returns the result. It has no model and no tool, which keeps the first lesson focused on contract, state, topology, compilation, and inspection.

## Why does it exist?

A graph becomes useful because Wayfoundry can find it, validate its boundary, expand its topology, assign stable identity, and explain it—not because it calls a model. Starting without external input/output (I/O) also makes the distinction between a graph node and a tool clear.

## What do I write or configure?

### 1. Generate the package

The proposed command-line interface (CLI) command is:

```shell
wayfoundry generate graph context normalize_title --major 1
```

This creates the conventional package under `app/contexts/normalize_title/v1/`, including contract, graph, node, and test files. The important result is the convention, not the generator; the same package can be reviewed as ordinary Go.

### 2. Define the data shapes

The specified application programming interface (API) uses typed input, state, and output. A minimal `contract.go` has this shape:

```go
// Specified/proposed API; the runtime is not implemented yet.
type Input struct {
    Title string `json:"title" validate:"required,max=200"`
}

type State struct {
    Title      string `json:"title" validate:"required,max=200"`
    Normalized string `json:"normalized" validate:"max=200"`
}

type Output struct {
    Title string `json:"title" validate:"required,max=200"`
}
```

The public input/output carry JavaScript Object Notation (JSON) semantics. `State` is private continuation data; a caller does not depend on it.

### 3. Declare the topology

In `graph.go`, the graph is a short declaration:

```go
// Specified/proposed API; the runtime is not implemented yet.
// Graph: Normalize one title. Return the whitespace-normalized title without external input or effects.
var Graph = flow.ContextGraph[Input, State, Output](
    flow.Seq(NormalizeTitle, flow.Finish(PresentResult)),
)
```

The rigid `Graph:` comment supplies purpose and observable semantics without repeating them in constructor calls. The compiler derives the major version from the path, outcomes from reachable code, and fixed status meanings from the profile. Function names become inspectable node identities under the naming rules. `flow.Seq` makes their order visible, and `flow.Finish` marks the typed public result.

Here, initialization is generated safely: `Input.title` and `State.title` have the same JSON name and schema, while `State.normalized` accepts its empty zero value. Wayfoundry copies `title` and starts `normalized` empty before `NormalizeTitle`. If names, types, or requiredness did not permit that exact proof, the sequence would begin with an explicit `flow.Init(Initialize)` handler. Initialization never silently converts or drops data.

### 4. Implement one node at a time

Each node uses the canonical shape:

```go
// Specified/proposed API; the runtime is not implemented yet.
func NormalizeTitle(ctx flow.NodeContext, state State) (State, error) {
    state.Normalized = triage.NormalizeWhitespace(state.Title)
    return state, nil
}

func PresentResult(_ flow.NodeContext, state State) (Output, error) {
    return Output{Title: state.Normalized}, nil
}
```

`triage.NormalizeWhitespace` is a pure function under `app/core`; it does not need a tool. `PresentResult` is the explicit private `State` to public `Output` boundary. Wayfoundry validates that output before completing the graph; it never guesses the projection.

### 5. Check and inspect

The proposed workflow is:

```shell
wayfoundry compile
wayfoundry check
wayfoundry manifest
wayfoundry graph acme/context/normalize-title/v1 --format mermaid
```

Use the exact graph identifier (ID) emitted by `wayfoundry manifest`; do not guess it from this explanatory page. The graph view expands the sequence, contracts, category, and source locations.

### 6. Run it

Place public input in a file:

```json
{"title":"  A   small   title  "}
```

Then the proposed run command is:

```shell
wayfoundry run acme/context/normalize-title/v1 --input input.json
```

Inspect the returned run ID with `wayfoundry inspect RUN_ID` and view immutable history with `wayfoundry events RUN_ID`.

## What does Wayfoundry guarantee?

The compiler discovers the package from its conventional path, checks that its declaration and category agree, validates that the topology has a terminal public result, and emits one canonical manifest entry with source locations. The runtime validates input and output at their boundaries and records node attempts as events. As a Context Graph, it cannot bind `write`, `communicate`, or `destroy` tools.

## What can fail?

- The path, declared category, ID, or version can disagree.
- Input can fail contract validation before the first node.
- A node can return a typed error or exceed a configured limit.
- The topology can be invalid or fail to produce every required output.
- Output can fail validation before it reaches the caller.
- A generated manifest can be stale until `wayfoundry compile` regenerates it; `wayfoundry check` reports that drift without writing files.
- Because the runtime is not implemented, current commands and imports exist only as specification fixtures.

## Where is it specified?

- [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-GRAPH-*`, `WF-DSL-*`, `WF-CONTRACT-*`, `WF-CLI-*`.
- [Authoring API](../reference/specification/AUTHORING_API.md): exact proposed constructors, semantic-comment convention, outcome derivation, handler signatures, and finish behavior.
- [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md): `WF-CONVENTION-*`, `WF-NAME-*`, `WF-FILE-*`, `WF-GENERATOR-*`.
- [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): manifest identity, source links, and events.

### Terms used here

| Term | Meaning |
| --- | --- |
| Entry graph | The graph selected by a caller to start a run. |
| Node context | Trusted runtime-provided cancellation, identity, and scoped services for a node attempt. |
| Pure function | Deterministic code with no I/O or ambient mutable dependency. |
| Boundary validation | Checking public values as they enter or leave a graph or tool. |
| Source location | The authored file/position recorded for an inspectable manifest element. |

Next, add an external capability in [Your first tool](first-tool.md).
