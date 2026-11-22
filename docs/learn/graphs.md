---
title: Graphs, nodes, and flow
summary: The three graph categories, their boundaries, and the small language used to describe topology.
status: validated
audience: workflow authors and application reviewers
normative: false
requirements: ["WF-GRAPH-004", "WF-CATEGORY-001", "WF-CATEGORY-002", "WF-CATEGORY-003", "WF-DSL-003", "WF-CONTRACT-007", "WF-CONTRACT-008", "WF-STATE-005", "WF-AUTHOR-052"]
---

# Graphs, nodes, and flow

> **Explanatory, non-normative.** If this page and the specification differ, the specification wins.
>
> Wayfoundry is a proposed, unimplemented design. Governing rules: [runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), especially `WF-GRAPH-*`, `WF-CATEGORY-*`, `WF-DSL-*`, `WF-CONTRACT-*`, and `WF-STATE-*`.

## What is it?

A **graph** is an independently invocable workflow component with a public input/output contract and a capability boundary. Its implementation has named **nodes** connected by declared flow. It can be visually rendered as boxes and edges, but its essential meaning is the contract and execution behavior, not the picture.

Wayfoundry has three graph categories:

| Category | Job | Domain capability shape |
| --- | --- | --- |
| Orchestrator | Coordinate child graphs and decide workflow-level routing. | Calls Context or Task Graphs; never calls domain tools directly. |
| Context Graph | Acquire and transform information for a caller. | Calls only Context Graphs and uses only pure/read capabilities; never calls a Task or Orchestrator. |
| Task Graph | Complete one bounded objective. | Calls Context Graphs and explicitly authorized tools; never calls a Task or Orchestrator in version 1. |

A node is not a fourth category. It inherits the category restrictions of the graph containing it.

## Why does it exist?

The split makes responsibility visible. A reviewer can tell whether code decides, informs, or causes domain change from its path and manifest entry. It also prevents an orchestration prompt or a read-oriented context workflow from quietly gaining write access.

### Who defines and invokes graphs?

Application authors define graphs. The runtime invokes an entry graph after validating its input. An orchestrator invokes child graphs through their public contracts. Callers receive declared output and do not reach into child-private state.

In version 1, Task-to-Task composition is deliberately indirect: an Orchestrator calls each Task and passes only validated public output into the next Task's input. This keeps task sequencing and cross-task failure handling visible at the coordination layer.

### When do you choose each category?

- Choose an **Orchestrator** when the unit’s primary purpose is coordinating multiple child graphs, branches, or fan-out/fan-in.
- Choose a **Context Graph** when the result is information and the unit has no reason to mutate a domain system.
- Choose a **Task Graph** when the unit has a bounded deliverable or authorized domain effect.
- Choose a plain function in `app/core` when the work is pure calculation and needs no graph lifecycle.

### Where does graph code live?

Category, identity, and major contract version are visible in the path:

```text
app/orchestrators/<name>/v1/
app/tasks/<name>/v1/
app/contexts/<name>/v1/
```

Each package has a canonical `graph.go`, `contract.go`, `node_<name>.go` files, optional prompt templates, and tests. See [Application layout](../build/application-layout.md).

### How is flow expressed?

The Go domain-specific language (DSL) uses a small set of constructs with stable visual meaning:

- `flow.Seq` places steps in order.
- `flow.Init` is required first only when Wayfoundry cannot safely generate the public `Input` to private `State` mapping.
- `flow.Par(...).Join(...)` fans out and identifies the join.
- `flow.Switch(...).Case(...).Default(...)` declares exclusive routing.
- `flow.ForEach(...).Key(...).Join(...)` declares bounded fan-out with deterministic identity and a join.
- `flow.Repeat(...).Max(...)` declares bounded iteration.
- Direct handler references declare local nodes; `flow.Call` declares an explicit child-graph call boundary.
- `flow.Approve` creates a wait before protected work.
- `flow.Finish` declares a terminal result.
- `flow.Uses` and `flow.Models` make dependencies inspectable.

These declarations expand into manifest nodes and edges. Private state carries bounded continuation data between nodes. Public input and output cross validated contracts; a parent does not read a child’s scratch fields, message history, or retry counters.

Before the first node, Wayfoundry validates public `Input`. It can generate the initial private `State` only when equal JavaScript Object Notation (JSON) field names have identical schemas and every other state field accepts its zero value; otherwise the graph explicitly begins with `flow.Init(Initialize)`. Every successful path ends with `flow.Finish`, whose handler deliberately converts private `State` into public `Output`. Output is never guessed.

### A useful reading order

When reviewing a graph, read:

1. its path for category, identifier (ID), and version;
2. `contract.go` for public meaning;
3. `graph.go` for topology, tools, models, limits, and finish paths;
4. individual node files for local behavior;
5. compiled inspection output for the fully expanded result.

## What do I write or configure?

Write `Input`, `State`, and `Output` contracts; choose one category constructor; declare topology and dependencies in `graph.go`; implement each referenced handler in its matching node file; add prompt templates for model nodes; and define finite limits where defaults need narrowing. A model node makes one typed `model.Structured` call using a statically resolved profile listed by `flow.Models`. Configuration resolves that profile and policy but does not create hidden topology.

## What does Wayfoundry guarantee?

The compiler derives a complete topology without executing handlers and rejects ambiguous routes, unjoined branches, implicit cycles, undeclared bindings, or incompatible category capabilities. The runtime executes only the matching generated registry/manifest and keeps child-private state behind public contracts.

## What can fail?

A graph can be structurally invalid, violate its category, contain an unsupported contract, return an invalid state/output, exhaust limits, or receive a typed child/tool/model failure. Parallel joins can fail if the application does not explicitly resolve conflicting branch fields. A historical run can become non-resumable after an incompatible identity or contract change.

## Where is it specified?

- [Runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-GRAPH-*`, `WF-DSL-*`, `WF-CONTRACT-*`, `WF-STATE-*`, `WF-CATEGORY-*`.
- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): graph package, node, prompt, and compiler rules.
- [Manifest, events, and inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): compiled topology representation.

### Terms used here

| Term | Meaning |
| --- | --- |
| Topology | The declared nodes, edges, branches, joins, loops, and terminal paths of a graph. |
| Contract | A versioned description and schema for public input, output, and failure meaning. |
| Private state | Bounded execution data owned by one graph and not exposed as a child’s public output. |
| Child graph | A graph invoked through its contract by another graph. |
| Join | The declared point where parallel or fan-out work is combined. |
| Terminal path | A route ending in a declared finish outcome. |

Next: [Your first graph](../build/first-graph.md) or the deeper [Graph authoring guide](../build/graph-authoring.md).

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-CATEGORY-001 — An orchestrator coordinates child graphs and decisions

<span id="explanation-wf-category-001"></span>
**Plain-language explanation.** An orchestrator coordinates child graphs and decisions but has no direct tool capability, keeping effects inside bounded task or context definitions. This explains [WF-CATEGORY-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-001).

<span id="example-wf-category-001"></span>
**Worked example.** Add tool.Call(createIssue.Tool) to the issue-triage orchestrator; category checking reports the direct tool edge and removes no restriction based on flow.Uses.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/category/orchestrator-tool/node_create.go` (implementation gate).

#### WF-CATEGORY-002 — A context graph gathers or transforms information

<span id="explanation-wf-category-002"></span>
**Plain-language explanation.** A context graph gathers or transforms information: it can call context children and use pure or read tools, but it cannot call tasks or orchestrators or bind mutating effects. This explains [WF-CATEGORY-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-002).

<span id="example-wf-category-002"></span>
**Worked example.** Change evidence-search to call resolve-issue and bind issues/create; compilation reports both the task child and write effect as category violations.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/category/context-write-and-task/graph.go` (implementation gate).

#### WF-CATEGORY-003 — A task performs one bounded unit of

<span id="explanation-wf-category-003"></span>
**Plain-language explanation.** A task performs one bounded unit of work and can use declared tools or context children; task-to-task and task-to-orchestrator composition are routed through an orchestrator in this version. This explains [WF-CATEGORY-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-003).

<span id="example-wf-category-003"></span>
**Worked example.** A task fixture that calls evidence-search and its declared issues/create tool passes; adding a direct call to another task is rejected and must instead be coordinated by an orchestrator.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/category/task-calls-context-and-tool/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/category/task-calls-task/graph.go` (implementation gate).

#### WF-CATEGORY-004 — Child calls use a generated exact-major reference

<span id="explanation-wf-category-004"></span>
**Plain-language explanation.** Child calls use a generated exact-major reference and typed mapper and merger, so runtime data cannot choose an arbitrary definition. This explains [WF-CATEGORY-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-004).

<span id="example-wf-category-004"></span>
**Worked example.** Replace evidenceSearch.V1 with a string graph ID read from input; checking rejects both dynamic selection and the missing typed contract mapping.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/category/dynamic-child-id/graph.go` (implementation gate).

#### WF-CATEGORY-005 — A child shares the parent's remaining resource

<span id="explanation-wf-category-005"></span>
**Plain-language explanation.** A child shares the parent's remaining resource envelope and can tighten it, but cannot regain time, calls, transitions, or other budget the parent no longer has. This explains [WF-CATEGORY-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-005).

<span id="example-wf-category-005"></span>
**Worked example.** Call a child with ten model calls requested when the parent has three remaining; the child resolves to at most three rather than ten.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/category/child-budget-narrowing/expected.json` (implementation gate).

#### WF-CATEGORY-006 — A child terminal failure remains a typed

<span id="explanation-wf-category-006"></span>
**Plain-language explanation.** A child terminal failure remains a typed outcome at the call boundary; the parent either handles or propagates it and cannot silently report success. This explains [WF-CATEGORY-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-006).

<span id="example-wf-category-006"></span>
**Worked example.** Make resolve-issue fail validation; the orchestrator call node records failed and its success merge does not run. The recorded result makes the WF-CATEGORY-006 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/category/child-failure/expected-events.json` (implementation gate).

#### WF-GRAPH-001 — A graph declaration is inspectable data compilation

<span id="explanation-wf-graph-001"></span>
**Plain-language explanation.** A graph declaration is inspectable data: compilation can recover every node, edge, binding, contract, and source location without running application behavior or contacting an external system. This explains [WF-GRAPH-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-001).

<span id="example-wf-graph-001"></span>
**Worked example.** Compile the issue-triage source with handlers replaced by functions that panic if called; compilation still emits the same canonical manifest and the panic markers remain untouched.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/graph/no-execution-during-compile/expected-trace.json` (implementation gate).

#### WF-GRAPH-002 — Compilation stops when any execution-relevant fact depends

<span id="explanation-wf-graph-002"></span>
**Plain-language explanation.** Compilation stops when any execution-relevant fact depends on runtime computation, because an incomplete static model could not support reliable validation or visualization. This explains [WF-GRAPH-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-002).

<span id="example-wf-graph-002"></span>
**Worked example.** Choose a branch from os.Getenv and place the resulting builder in Graph; wayfoundry check reports the dynamic topology and emits no definition.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/graph/dynamic-topology/app/tasks/sample/v1/graph.go` (implementation gate).

#### WF-GRAPH-003 — Production execution begins from the generated registry

<span id="explanation-wf-graph-003"></span>
**Plain-language explanation.** Production execution begins from the generated registry and its matching manifest, never from package scanning or late registration, and a digest mismatch prevents work from starting. This explains [WF-GRAPH-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-003).

<span id="example-wf-graph-003"></span>
**Worked example.** Alter one edge in the issue-triage manifest without regenerating registry.gen.go; bootstrap compares definition digests and refuses the first run.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/graph/registry-manifest-mismatch/expected.json` (implementation gate).

#### WF-GRAPH-004 — Every graph has one and only one

<span id="explanation-wf-graph-004"></span>
**Plain-language explanation.** Every graph has one and only one capability category, making its allowed children and effects decidable before execution. This keeps the WF-GRAPH-004 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-GRAPH-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-004).

<span id="example-wf-graph-004"></span>
**Worked example.** Place flow.Task in app/contexts/sample/v1; the constructor and path disagree, so compilation reports the category conflict instead of treating the graph as both context and task.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/graph/category-conflict/app/contexts/sample/v1/graph.go` (implementation gate).

#### WF-GRAPH-005 — A graph starts at one known node

<span id="explanation-wf-graph-005"></span>
**Plain-language explanation.** A graph starts at one known node and every possible route either reaches a terminal or is bounded by an explicit finite limit. This explains [WF-GRAPH-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-005).

<span id="example-wf-graph-005"></span>
**Worked example.** Create a switch with two independent entries and a repeat path with no maximum; checking reports both the entry ambiguity and unbounded path.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/graph/entry-and-bound/invalid-graph.go` (implementation gate).

#### WF-GRAPH-006 — Structural mistakes that would make execution or

<span id="explanation-wf-graph-006"></span>
**Plain-language explanation.** Structural mistakes that would make execution or inspection ambiguous are compile-time errors, including unreachable work, reused identities, missing declarations, ambiguous routing, unjoined fan-out, and hidden cycles. This explains [WF-GRAPH-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-006).

<span id="example-wf-graph-006"></span>
**Worked example.** Add an unreachable CreateIssue node and remove MergeEvidence from a parallel declaration; the compiler reports both facts before generating the registry.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/graph/structural-errors/app/contexts/evidence_search/v1/graph.go` (implementation gate).

#### WF-GRAPH-007 — A graph's canonical identity comes from application

<span id="explanation-wf-graph-007"></span>
**Plain-language explanation.** A graph's canonical identity comes from application, category, name, and major directories; source code cannot supply a competing identifier. This explains [WF-GRAPH-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-007).

<span id="example-wf-graph-007"></span>
**Worked example.** Compile app/tasks/resolve_issue/v1 in the acme application and observe acme/task/resolve-issue/v1; adding an ID option to Graph is rejected rather than overriding that path-derived value.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/graph/id-override/app/tasks/resolve_issue/v1/graph.go` (implementation gate).

#### WF-GRAPH-008 — Breaking contract state effect or observable behavior

<span id="explanation-wf-graph-008"></span>
**Plain-language explanation.** Breaking contract, state, effect, or observable behavior changes create a new major identity, while a compatible addition can stay in the same major and changes the definition digest. This explains [WF-GRAPH-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-008).

<span id="example-wf-graph-008"></span>
**Worked example.** Add an optional output field under v1 and compare manifests to see a new digest; then make a required input incompatible under v1 and observe a compatibility error directing the author to v2.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/graph/versioning/compatible-v1/manifest.json` (implementation gate), planned fixture `docs/reference/conformance/cases/graph/versioning/breaking-v1/expected.json` (implementation gate).

#### WF-GRAPH-009 — A persisted run carries the exact specification

<span id="explanation-wf-graph-009"></span>
**Plain-language explanation.** A persisted run carries the exact specification, core source, build, definition, contract, and resolved configuration identities that gave it meaning; resume checks every one. This explains [WF-GRAPH-009](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-009).

<span id="example-wf-graph-009"></span>
**Worked example.** Change only the prompt or resolved environment configuration after saving the issue-triage checkpoint; resume reports the mismatched digest and does not execute a node.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/resume-record.json), planned fixture `docs/reference/conformance/cases/graph/pinned-run-mismatch/expected.json` (implementation gate).

#### WF-GRAPH-010 — Human-facing labels can evolve but durable control

<span id="explanation-wf-graph-010"></span>
**Plain-language explanation.** Human-facing labels can evolve, but durable control decisions use canonical identities, so wording changes cannot alter joins, recovery, authorization, or event linkage. This explains [WF-GRAPH-010](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-010).

<span id="example-wf-graph-010"></span>
**Worked example.** Rename a node display label from Merge evidence to Combine findings while keeping its path and symbol; both compiled definitions retain the same node ID, and their joins, policy keys, and events refer to that ID rather than either label.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/graph/display-label-change/expected.json` (implementation gate).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
