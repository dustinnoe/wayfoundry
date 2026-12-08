---
title: Wayfoundry Guides
summary: Accessible, step-by-step guides and tutorials for building durable, inspectable Go workflows with Wayfoundry.
status: explained
audience: newcomer
normative: false
requirements: []
---

# Wayfoundry Guides (`0.1.0-draft`)

<div class="wf-prologue" markdown="1">

These guides are designed to make you immediately productive with **Wayfoundry** — a convention-first Go framework for building workflow graphs that are easy to read, safe to pause and resume, and effortless to inspect.

Whether you are creating your very first graph, integrating an AI model or external API, or operating approval gates and crash recovery in production, every guide walks you through the concepts, files, commands, and edge cases step by step.

</div>

!!! info "Explanatory, non-normative"
    The guides below explain Wayfoundry in plain English. The [Wayfoundry Runtime Specification](reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) is the authoritative rulebook; if a guide and the specification ever disagree, the specification wins.

---

## Start Here

New to Wayfoundry? Read these four guides in order to build your first runnable app and learn the mental model behind every directory, graph, and run.

<div class="wf-guide-grid" markdown="1">

<div class="wf-guide-card" markdown="1">
### [Getting Started with Wayfoundry](learn/getting-started.md)
Everything you need to know to install the CLI, scaffold a new application with `wayfoundry new`, understand every created and generated directory, compile your first graph, and run it deterministically.
</div>

<div class="wf-guide-card" markdown="1">
### [Wayfoundry Basics & Philosophy](learn/what-is-wayfoundry.md)
Why Wayfoundry exists, how it translates Ruby on Rails' Convention over Configuration into typed static Go, and the four mental models: Graph, Manifest, Event Log, and Run Projection.
</div>

<div class="wf-guide-card" markdown="1">
### [Graphs, Nodes, and Flow](learn/graphs.md)
Understand the three graph categories (Orchestrators, Context Graphs, and Task Graphs), their strict capability boundaries, and the single unified Go vocabulary used across all three.
</div>

<div class="wf-guide-card" markdown="1">
### [The Life of a Run](learn/lifecycle.md)
Trace a workflow from Go source files through static compilation, `definition_digest` pinning, deterministic scheduling, tool authorization, checkpoints, and the five honest terminal outcomes.
</div>

</div>

---

## Building Applications

Practical, comprehensive guides covering every file you write, every file Wayfoundry generates for you, and every command you run during day-to-day development.

<div class="wf-guide-grid" markdown="1">

<div class="wf-guide-card" markdown="1">
### [Application Layout](build/application-layout.md)
A complete, directory-by-directory tour of a Wayfoundry project: what `wayfoundry new` creates, what you write in `app/` and `config/`, how `internal/wayfoundrygen/` is automatically generated during development, and what the runtime stores in `var/wayfoundry/`.
</div>

<div class="wf-guide-card" markdown="1">
### [Your First Graph](build/first-graph.md)
Build a complete, runnable Context Graph (`normalize_title`) from scratch — defining `Input`, `State`, and `Output`, connecting steps with `flow.Chain`, compiling, visualizing with Mermaid, and testing.
</div>

<div class="wf-guide-card" markdown="1">
### [Your First Tool](build/first-tool.md)
Wrap an external service behind a typed, permission-checked `read` tool (`github/get_issue/v1`) with an `Adapter` interface, normalized resource scopes, and honest outcomes.
</div>

<div class="wf-guide-card" markdown="1">
### [Graph Authoring Guide](build/graph-authoring.md)
Master the full `flow` DSL: branching routers, isolated parallel branches, fan-out collections, bounded loops, child graph calls with reducers, structured LLM calls with prompt templates, artifacts, and replay-safe time and randomness.
</div>

<div class="wf-guide-card" markdown="1">
### [Tool Authoring Guide](build/tool-authoring.md)
Design safe tools for all five effect classes (`pure`, `read`, `write`, `communicate`, `destroy`), narrow scopes, crash-recovery rules (`Idempotency`, `Reconcile`, `NeverAutoRetry`), approval previews, and structured failures.
</div>

<div class="wf-guide-card" markdown="1">
### [Configuring Wayfoundry Applications](build/configuration.md)
Configure `application.yaml`, `models.yaml`, `policies.yaml`, and per-environment overlays; choose between `L1` (in-memory) and `L2` (SQLite + local files); manage `secret://` references and configuration precedence.
</div>

<div class="wf-guide-card" markdown="1">
### [The Wayfoundry CLI & Inspection](build/inspection.md)
A complete reference to every `wayfoundry` command, stable exit codes (`0`–`6`), machine-readable JSON output, static manifest inspection, and tracing causal run histories.
</div>

<div class="wf-guide-card" markdown="1">
### [Runtime API Guide](build/runtime-api.md)
Embed or serve Wayfoundry through its eight transport-neutral operations (`StartRun`, `GetRun`, `CancelRun`, `ListReadyApprovals`, `DecideApproval`, `ResumeRun`, `InspectRun`, `StreamEvents`), with idempotency keys and resumable event cursors.
</div>

<div class="wf-guide-card" markdown="1">
### [Testing & Conformance](build/conformance.md)
Understand `L1` and `L2` conformance proofs, release gating with `wayfoundry check --release`, negative testing, fault injection at durable boundaries, and build/config provenance.
</div>

</div>

---

## Running & Operating

Guides for security reviewers, operators, and anyone running durable, human-in-the-loop workflows in real environments.

<div class="wf-guide-grid" markdown="1">

<div class="wf-guide-card" markdown="1">
### [Effects, Policies, and Approvals](operate/effects-and-approvals.md)
How Wayfoundry enforces fail-closed authorization, seals human approvals with cryptographic `binding_digest` hashes, redacts secrets from previews, and handles approval workflows from the CLI.
</div>

<div class="wf-guide-card" markdown="1">
### [Persistence, Checkpoints, and Recovery](operate/recovery.md)
How `L2` SQLite WAL checkpoints, staged artifacts, owner epochs, and crash-mid-tool-call recovery let runs pause for hours or survive restarts without duplicating real-world side effects.
</div>

<div class="wf-guide-card" markdown="1">
### [Observability, Artifacts, and Visualization](operate/observability-and-visualization.md)
How the compiled manifest, append-only event journal, causal links, content-addressed `ArtifactRef` records, and run projections power dashboards and post-incident debugging.
</div>

<div class="wf-guide-card" markdown="1">
### [Interactive Run Viewer (WayFoundry-UI)](operate/run-viewer.md)
Launch the standalone `wayfoundry-ui` inspection interface to explore graphs and recorded runs offline, and see how it independently verifies projections directly from the raw event log.
</div>

</div>

---

## Hands-On Tutorials & Runnable Examples

Every example in `docs/examples/` is a real, self-contained Wayfoundry project you can compile, check, test, and run right from this repository.

<div class="wf-guide-grid" markdown="1">

<div class="wf-guide-card" markdown="1">
### [Tutorial 1: Deterministic Hello World](examples/hello-world/README.md)
A minimal Task Graph with zero external dependencies that demonstrates `flow.Chain`, replay-safe timestamps via `ctx.Now`, static compilation, and byte-identical deterministic runs.
</div>

<div class="wf-guide-card" markdown="1">
### [Tutorial 2: Minimal LLM Call (Ollama)](examples/llm-call/README.md)
A Context Graph that renders a validated prompt template, invokes an Ollama model via `model.Structured`, enforces a typed JSON response contract, and records model telemetry.
</div>

<div class="wf-guide-card" markdown="1">
### [Tutorial 3: End-to-End Issue Triage](examples/issue-triage/README.md)
The complete multi-graph flagship application combining an Orchestrator, Context Graph, Task Graph, parallel read tools, Ollama LLM ranking, governed writes, `L2` human approval pause/resume, and run-owned artifacts.
</div>

</div>

---

## Specification, Schemas, and Design Decisions

Need exact normative rules, JSON schemas, or architectural history?

- **Normative Specifications:** [Runtime Specification](reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) · [Explicit Graph Execution](reference/specification/GRAPH_EXECUTION.md) · [Authoring API](reference/specification/AUTHORING_API.md) · [Application Conventions](reference/specification/APPLICATION_CONVENTIONS.md) · [Manifest, Events, and Inspection](reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) · [Persistence and Recovery](reference/specification/PERSISTENCE_AND_RECOVERY.md) · [Core Compatibility Matrix](reference/specification/CORE_COMPATIBILITY_MATRIX.md)
- **Machine-Readable Reference:** [JSON Schemas](reference/schemas/index.md) · [Glossary](reference/GLOSSARY.md) · [Requirement Coverage Matrix](reference/conformance/COVERAGE_MATRIX.md) · [Requirement Evidence Catalog](reference/conformance/REQUIREMENT_EVIDENCE.md) · [Requirement Assertions](reference/conformance/REQUIREMENT_CASES.md)
- **Architecture Decision Records:** [Rails Lessons for Wayfoundry](decisions/0001-rails-lessons-for-wayfoundry.md) · [Documentation Tooling](decisions/0002-documentation-tooling.md) · [Unified Explicit Graphs](decisions/0003-explicit-graphs-and-controls.md)
