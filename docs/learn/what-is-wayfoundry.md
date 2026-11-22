---
title: What is Wayfoundry?
summary: A plain-language introduction to the Go runtime for convention-driven workflow graphs.
status: validated
audience: newcomers, workflow authors, and reviewers
normative: false
requirements: ["WF-CORE-001", "WF-GRAPH-001", "WF-MANIFEST-001", "WF-SECURITY-007"]
---

# What is Wayfoundry?

> **Explanatory, non-normative.** If this page and the specification differ, the specification wins.
>
> Wayfoundry is a proposed, unimplemented design. This page explains the specification; it does not describe a released runtime or replace the governing [runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-CORE-*`, `WF-GRAPH-*`) and [manifest and inspection specification](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-MANIFEST-*`).

## What is it?

Wayfoundry is an opinionated Go runtime and application shape for building workflow graphs. A workflow can combine deterministic Go code, model calls, subgraphs, human approvals, and tools that interact with external systems.

Authors write ordinary Go in a predictable directory tree and describe topology with a small domain-specific language (DSL). Wayfoundry compiles those declarations into a **manifest**: a stable, inspectable description of graphs, nodes, edges, contracts, tools, effects, and source locations. At run time it emits **events** that record what happened. A viewer can place those events over the manifest to show both the designed route and the route a run actually took.

## Why does it exist?

Workflow engines often make authors repeat the same fact in code, registration tables, configuration, and visualization files. They can also hide effect boundaries inside arbitrary code. Wayfoundry uses conventions so that names and locations carry routine meaning, while contracts and effect declarations keep important boundaries explicit.

The goal is not merely fewer characters. It is a workflow that a person or machine can find, read, validate, inspect, visualize, and operate in the same way across applications.

### Who uses it?

- **Workflow authors** define graphs, nodes, contracts, and tools.
- **Application reviewers** inspect the compiled topology and capability boundaries.
- **Operators** start, pause, resume, cancel, and diagnose runs.
- **Visualization and automation tools** consume manifests and events instead of guessing from logs.
- **Runtime implementers** build the Go packages, compiler, scheduler, persistence, and command-line interface (CLI) described by the specification.

### When do you use it?

Wayfoundry fits work with explicit stages, branching, parallelism, tools, approval gates, or recovery needs. It is especially useful when a team needs to explain how work reached an outcome or to constrain tools classified as `pure`, `read`, `write`, `communicate`, or `destroy`.

A direct Go function remains the better choice for a small, local calculation with no workflow lifecycle. Pure calculations can also live in `app/core` and be called by a graph without becoming tools.

### Where does it live?

A Wayfoundry application places workflow code under `app/`, environment configuration under `config/`, and generated registration data under `internal/wayfoundrygen/`. Graph category and version are visible in paths such as:

```text
app/tasks/triage_issue/v1/
app/contexts/load_issue/v1/
app/orchestrators/issue_triage/v1/
app/tools/github/update_labels/v1/
```

See [Application layout](../build/application-layout.md) for the complete map.

### How does it work?

1. The compiler discovers conventional graph and tool packages.
2. It validates names, contracts, topology, category restrictions, tool effects, and references.
3. It emits generated registration code and a canonical manifest.
4. The runtime starts a run from a graph input and trusted execution context.
5. The scheduler executes ready nodes, applies limits, and records events.
6. Tool calls pass through contract, policy, scope, authorization, approval, and outcome handling.
7. Persistence records safe progress according to the selected L1 (process-local) or L2 (restart-recoverable) durability profile.
8. Inspection tools combine the static manifest with run events for history and live status.

## What do I write or configure?

Authors write typed contracts, a restricted `flow` declaration in `graph.go`, one named handler per node file, and small tool declarations for domain capabilities. They select model, runtime, policy, and environment behavior in the conventional configuration files. The compiler generates registration and manifest artifacts; authors do not duplicate topology for a viewer.

## What does Wayfoundry guarantee?

For a valid build, the manifest is a canonical, source-linked expansion of the authored application. The runtime executes that generated definition, validates public boundaries, enforces graph-category and tool restrictions, applies finite limits, and records correlated history. A deployment’s process-loss guarantee is only L1 or L2 as declared and tested.

Those architecture checks protect conventional, trusted application code from accidental boundary violations. They are not a sandbox for code written by a hostile author. A deployment that accepts untrusted Go code needs a separate process, container, or stronger isolation boundary outside Wayfoundry.

## What can fail?

Source can fail compilation, input or output can fail validation, policy can deny an effect, a dependency can fail, a budget can be exhausted, or a persisted run can be incompatible with current code. External effects can end in partial or unknown outcomes; Wayfoundry preserves those meanings rather than reporting false success. Analyzer checks also fail as a security control when a deployment mistakes them for hostile-code containment.

## Where is it specified?

- [Runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-GRAPH-*`, `WF-CATEGORY-*`, `WF-TOOL-*`, `WF-ERROR-*`, `WF-PROFILE-*`.
- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): `WF-CONVENTION-*`, `WF-COMPILER-*`.
- [Manifest, events, and inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): `WF-MANIFEST-*`, `WF-EVENT-*`, `WF-INSPECT-*`.
- [Persistence and recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): persistence, effect, approval, and recovery requirements.

### Terms used here

| Term | Meaning |
| --- | --- |
| Graph | An independently invocable workflow component with a public contract and capability boundary. |
| Node | A named step inside a graph. A node can run Go code, call a model or tool, or invoke a child graph. |
| Tool | A contracted adapter to a specialized or external capability, with declared effects and scope. |
| Manifest | The compiled, versioned description of application topology and metadata. |
| Event | An immutable record of something that occurred during execution. |
| Run | One execution of a selected graph with a stable identity. |
| DSL | The small set of Go declarations used to describe graph topology. |

Continue with [Graphs](graphs.md), then build [Your first graph](../build/first-graph.md).

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-CORE-001 — Every compiled application pins both the declared

<span id="explanation-wf-core-001"></span>
**Plain-language explanation.** Every compiled application pins both the declared core architecture version and its exact source commit. The pair identifies the precise harness obligations behind the runtime profile. This explains [WF-CORE-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-001).

<span id="example-wf-core-001"></span>
**Worked example.** The issue-triage manifest records core version 1.0.0 and commit 66aeb8342ca2aa459479de80969793dfd946c2e0. A different commit cannot reuse that compatibility record.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-CORE-002 — The pinned core architecture wins when profile

<span id="explanation-wf-core-002"></span>
**Plain-language explanation.** The pinned core architecture wins when profile text conflicts, unless Wayfoundry explicitly records a narrower variation. A hidden divergence is a conformance failure rather than an implementation choice. This explains [WF-CORE-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-002).

<span id="example-wf-core-002"></span>
**Worked example.** If an adapter behavior contradicts a core requirement and no Wayfoundry narrowing names that difference, the core rule governs the implementation and its tests.

**Concrete evidence.** [artifact](../reference/specification/CORE_COMPATIBILITY_MATRIX.md), planned fixture `docs/reference/conformance/cases/foundation/unrecorded-core-variation.json` (implementation gate).

#### WF-CORE-003 — Compilation produces a traceability report for every

<span id="explanation-wf-core-003"></span>
**Plain-language explanation.** Compilation produces a traceability report for every normative core obligation. Each row names the Wayfoundry requirement, scenario or test, and any explicit narrowing or unclaimed option. This explains [WF-CORE-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-003).

<span id="example-wf-core-003"></span>
**Worked example.** The core recovery obligation maps to Wayfoundry recovery requirements and named failure scenarios rather than a broad statement that persistence is supported.

**Concrete evidence.** [artifact](../reference/specification/CORE_COMPATIBILITY_MATRIX.md), planned fixture `docs/reference/conformance/cases/foundation/core-traceability-report.json` (implementation gate).

#### WF-SPEC-001 — A Wayfoundry 0 1 conformance claim covers

<span id="explanation-wf-spec-001"></span>
**Plain-language explanation.** A Wayfoundry 0.1 conformance claim covers the complete normative profile, not a hand-picked subset. Only a requirement explicitly tied to an unclaimed optional capability can be excluded. This explains [WF-SPEC-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-001).

<span id="example-wf-spec-001"></span>
**Worked example.** A runtime claiming L2 evaluates every applicable runtime, authoring, persistence, inspection, and schema requirement. It cannot omit recovery tests merely because its happy-path graph execution works.

**Concrete evidence.** [artifact](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), planned fixture `docs/reference/conformance/cases/foundation/conformance-obligation-inventory.json` (implementation gate).

#### WF-SPEC-002 — Only the normative specification creates public guarantees

<span id="explanation-wf-spec-002"></span>
**Plain-language explanation.** Only the normative specification creates public guarantees. Examples and teaching pages illustrate the design, but an implementation cannot turn their incidental behavior into a compatibility promise. This explains [WF-SPEC-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-002).

<span id="example-wf-spec-002"></span>
**Worked example.** The issue-triage example uses one model profile, yet that choice does not promise every application a profile with the same name. The normative model rules remain authoritative.

**Concrete evidence.** [artifact](../examples/issue-triage/index.md), [artifact](../reference/DOCUMENTATION_STANDARD.md).

#### WF-SPEC-003 — The draft runtime and generated schemas share

<span id="explanation-wf-spec-003"></span>
**Plain-language explanation.** The draft runtime and generated schemas share one explicit version, and every manifest and persisted run records it. Readers can reject or migrate data without guessing which rules created it. This explains [WF-SPEC-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-003).

<span id="example-wf-spec-003"></span>
**Worked example.** The golden manifest records runtime specification version 0.1.0-draft, and an accepted durable run stores the same value in its run record. Omitting it makes that run record incompatible.

<span id="evidence-vector-wf-spec-003-2"></span>
**Proposed evidence vector.**

```text
accept an L2 run under WAYFOUNDRY-RUNTIME 0.1.0-draft -> persisted run record contains runtime_spec_version=0.1.0-draft
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), [proposed input output](what-is-wayfoundry.md#evidence-vector-wf-spec-003-2).

#### WF-SPEC-004 — Extensions live in an explicitly permitted namespace

<span id="explanation-wf-spec-004"></span>
**Plain-language explanation.** Extensions live in an explicitly permitted namespace or a separately versioned capability. Closed records remain closed, and readers ignore extension data only where the containing schema says that is safe. This explains [WF-SPEC-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-004).

<span id="example-wf-spec-004"></span>
**Worked example.** Adding acme.example metadata inside a declared extension location can be compatible. Adding acme_retry directly to a closed tool record fails schema validation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/extension-location.json` (implementation gate).

#### WF-SPEC-005 — An extension can add behavior but cannot

<span id="explanation-wf-spec-005"></span>
**Plain-language explanation.** An extension can add behavior but cannot relax the safety and compatibility floor while keeping a Wayfoundry 0.1 label. Category rules, policy checks, redaction, finite budgets, recorded operation intent, and compatibility remain intact. This explains [WF-SPEC-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-005).

<span id="example-wf-spec-005"></span>
**Worked example.** A vendor capability may add a viewer panel, but it cannot let Context Graphs write or let effects start before intent persistence.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/extension-safety-floor.json` (implementation gate).

#### WF-SPEC-006 — Every machine-readable place that names this profile

<span id="explanation-wf-spec-006"></span>
**Plain-language explanation.** Every machine-readable place that names this profile uses one exact header. Marketing names, repository tags, and package versions cannot substitute for the runtime identity used in compatibility decisions. This explains [WF-SPEC-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-006).

<span id="example-wf-spec-006"></span>
**Worked example.** A capability response and conformance report both state WAYFOUNDRY-RUNTIME 0.1.0-draft. A response containing only Wayfoundry v0.1 is incomplete.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/profile-header.json` (implementation gate).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
