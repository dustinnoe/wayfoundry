---
title: Wayfoundry Basics & Philosophy
summary: A plain-language introduction to Wayfoundry's philosophy, architecture, and four core mental models.
status: validated
audience: newcomers, workflow authors, and reviewers
normative: false
requirements: ["WF-CORE-001", "WF-GRAPH-001", "WF-MANIFEST-001", "WF-SECURITY-007"]
---

# Wayfoundry Basics & Philosophy

<div class="wf-prologue" markdown="1">

This guide introduces the core ideas behind Wayfoundry — why it exists, how it translates Ruby on Rails' developer ergonomics into statically checked Go, and how its pieces fit together.

After reading this guide, you will know:

- What problem Wayfoundry solves and when to use it (versus plain Go functions).
- The four core mental models: **Graph**, **Manifest**, **Event Log**, and **Run Projection**.
- How Wayfoundry applies Convention over Configuration without runtime magic.
- Who interacts with a Wayfoundry application and what safety boundaries it does — and does not — provide.

</div>

!!! info "Explanatory, non-normative"
    This guide introduces Wayfoundry in plain English. Official normative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-CORE-*`, `WF-SPEC-*`, `WF-GRAPH-*`) and [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-MANIFEST-*`).

---

## 1. What Problem Does Wayfoundry Solve?

Most workflow tools force you into an uncomfortable tradeoff:

- **Code-first libraries** let you write short programs quickly, but your control flow, external API calls, and permissions stay buried inside imperative code. Nobody can tell what a workflow is allowed to do without reading every line, and diagrams quickly drift out of date.
- **Configuration-first workflow engines** (giant YAML or JSON files) make flowcharts easy to draw, but force you to repeat step names, schemas, and wiring in three or four places while fighting fragile string-based glue code.

Wayfoundry avoids that tradeoff by giving your **folder names**, **file names**, and a **tiny Go DSL** clear, statically checked meaning. You write each workflow once in ordinary Go, and the Wayfoundry compiler produces the wiring, JSON schemas, and visual map automatically.

---

## 2. The Wayfoundry Philosophy

Wayfoundry draws directly from the [Ruby on Rails philosophy](../decisions/0001-rails-lessons-for-wayfoundry.md), translated carefully for typed Go and durable execution:

1. **Convention over Configuration:** Instead of registering every workflow and tool by hand in a central list, you place files in predictable folders under `app/`. Putting a graph in `app/contexts/evidence_search/v1/` automatically tells both teammates and the compiler its category (`context`), its name (`evidence-search`), and its major version (`v1`).
2. **Don't Repeat Yourself (DRY):** Your Go source files are the single source of truth. You do not draw a separate flowchart or maintain duplicate JSON Schema files — `wayfoundry compile` derives the manifest, schemas, and typed Go bindings directly from your code.
3. **Omakase Defaults:** Out of the box, Wayfoundry supplies sensible, cohesive defaults for step limits, retries, local persistence (`L2` SQLite + local disk), contract string/slice bounds, and read-only inspection. You override defaults only when you have a specific reason to tighten them.
4. **Static Guarantees, Zero Runtime Magic:** Unlike Ruby's dynamic autoloading and metaprogramming, Wayfoundry never uses reflection or hidden `init()` registration. Everything is checked statically at compile time and written out as plain, reviewable Go code inside `internal/wayfoundrygen/`.

---

## 3. Four Mental Models to Keep in Mind

Almost every feature in Wayfoundry maps cleanly onto four distinct concepts:

```mermaid
flowchart LR
    A[Go Graph Code in app/] --> B[wayfoundry compile]
    B --> C[Manifest Map in internal/wayfoundrygen/]
    C --> D[Wayfoundry Runtime]
    D --> E[Append-Only Event Log]
    C --> F[CLI & Run Viewer]
    E --> F
```

*Figure: Your Go files compile statically into a manifest map. While a run executes, the runtime records an append-only event log. Inspection commands and visual viewers combine the map and the event log so everyone sees the exact same truth.*

| Concept | What Question It Answers | Where It Lives |
| --- | --- | --- |
| **Graph** | *What steps and business logic did I write?* | Hand-authored Go files in `app/` (`contract.go`, `graph.go`, `nodes.go`). |
| **Manifest** | *What is this application allowed to do?* | Auto-generated JSON map in `internal/wayfoundrygen/manifest.gen.json`. |
| **Event Log** | *What actually happened during run X?* | Append-only journal (in memory for `L1`, or SQLite in `var/wayfoundry/runtime.db` for `L2`). |
| **Run Projection** | *What is the status of run X right now?* | Reconstructed on demand from the event log by `wayfoundry inspect` or the Run Viewer. |

Keeping *what can happen* (the manifest) separate from *what did happen* (the event log) means diagrams, live status dashboards, audit trails, and crash recovery never disagree.

---

## 4. When to Use Wayfoundry (and When Not To)

**Use Wayfoundry** when a workflow has:

- Multiple steps with explicit branching, parallel fan-out, or bounded refinement loops.
- Calls to AI models (structured prompts with strict JSON response contracts).
- External side effects (creating tickets, updating databases, sending notifications) that need clear permissions, previews, and human approval gates.
- A requirement to pause for hours or survive process restarts without repeating completed steps or duplicating external writes.
- Reviewers or operators who need to inspect exact run histories and source-linked diagrams.

**Write plain Go instead** when you just need a quick calculation, parser, or string helper. Wayfoundry explicitly provides `app/core/<domain>/` for ordinary, pure Go helper packages — call them directly from your step functions without wrapping them as graphs or tools.

---

## 5. Who Interacts with a Wayfoundry Application?

Wayfoundry separates responsibilities cleanly across five roles:

- **Workflow and tool authors** write graphs in `app/orchestrators/`, `app/contexts/`, and `app/tasks/`, guarded external wrappers in `app/tools/`, pure domain helpers in `app/core/`, and configuration in `config/`.
- **Security and code reviewers** inspect `manifest.gen.json` and `config/policies.yaml` to verify exactly which tools, effects, scopes, and models each graph can reach — without guessing from imperative code.
- **Operators and approvers** start runs, review safe approval previews for sensitive actions, approve or reject paused runs, cancel stuck runs, and inspect historical traces.
- **Visualization and tooling builders** consume the canonical manifest and event schemas rather than scraping unstructured text logs.
- **Runtime and adapter implementers** build concrete external adapters in `internal/adapters/` and verify conformance against the specification.

---

## 6. How Wayfoundry Works, End to End

Every workflow moves through eight predictable stages:

1. **Discover:** `wayfoundry compile` scans `app/` and derives every graph and tool identity from its folder path.
2. **Validate statically:** The compiler checks contracts, arrows, router defaults, parallel joins, loop visit limits, tool declarations, and graph category rules — without executing your handlers.
3. **Generate:** The compiler atomically writes `internal/wayfoundrygen/` (Go registry, contract schemas, typed bindings, source map, and `manifest.gen.json`).
4. **Accept a run:** When you start a run, Wayfoundry validates `Input`, caller permissions, limits, and build fingerprints before creating a run ID.
5. **Execute deterministically:** Steps execute one at a time unless you explicitly declared `flow.Parallel` or `flow.Collection`.
6. **Guard external tools:** Every tool call — whether triggered by Go code or an AI model — passes through input validation, scope normalization, policy authorization, and (when required) human approval.
7. **Checkpoint progress:** In **`L1`** mode, runs live in memory for fast tests and ephemeral jobs. In **`L2`** mode, Wayfoundry commits checkpoints, events, approvals, and artifacts to local SQLite and disk files (`var/wayfoundry/`) so runs survive pauses and restarts.
8. **Inspect:** CLI commands (`wayfoundry inspect`, `wayfoundry events`, `wayfoundry graph`) and the web [Interactive Run Viewer](../operate/run-viewer.md) combine the manifest and event journal into a clear picture.

---

## 7. Security Boundaries and Failure Modes

### 7.1 Trusted-Developer Safety, Not an Untrusted Sandbox

!!! warning "Not a Sandbox for Hostile Code"
    Wayfoundry's static compiler checks protect trusted engineering teams from accidental mistakes — such as calling a write tool from a read-only Context Graph or forgetting a loop bound. They are **not** an isolation sandbox for executing untrusted or malicious Go code. If you need to execute untrusted code, isolate it in a container or virtual machine outside Wayfoundry.

### 7.2 What Can Fail?

Wayfoundry fails fast and honestly at every layer:

- **Compile time:** Misplaced folders, broken arrows, unbounded loops, missing router defaults, or category violations stop compilation before any binary runs.
- **Run acceptance:** Invalid `Input`, missing permissions, or incompatible generated files reject the run before step 1 starts.
- **Runtime:** A step can return an error, a policy can deny a tool, a human reviewer can reject an approval, or a run can exhaust its wall-clock or transition budget.
- **Uncertain external effects:** If an external API crashes mid-write and Wayfoundry cannot prove whether the remote change occurred, it reports **`outcome_unknown`** rather than falsely reporting success or blindly retrying.

---

## 8. Key Terms Used Across the Guides

| Term | Plain Meaning |
| --- | --- |
| **Graph** | A self-contained workflow with typed `Input`, private `State`, and validated `Output`. |
| **Node** | One step inside a graph (pure Go function, AI model call, tool call, approval gate, or child graph call). |
| **Tool** | A permission-checked, contract-validated doorway to an external service or side effect. |
| **Manifest** | The compiled JSON blueprint listing every graph, step, arrow, contract, tool, effect, and source location. |
| **Event** | One immutable entry in a run's append-only history log. |
| **Run** | One concrete execution of a graph, identified by a unique UUIDv7 `run_id`. |
| **Definition digest** | A SHA-256 fingerprint of your compiled workflow semantics so saved runs detect incompatible code changes. |
| **DSL** | The small set of Go helpers (`flow.Chain`, `flow.Edges`, `flow.Router`, `flow.Parallel`, `flow.Loop`, etc.) used to declare a graph. |

---

## 9. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-CORE-*`, `WF-SPEC-*`, `WF-GRAPH-*`), [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md), and [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md).
- **Requirement evidence:** [Wayfoundry Basics & Philosophy requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-what-is-wayfoundry) in the Requirement Evidence Catalog.
- **Design rationale:** [Rails Lessons Translated for Wayfoundry](../decisions/0001-rails-lessons-for-wayfoundry.md).
- **Continue reading:** [Graphs, Nodes, and Flow](graphs.md) explains the three graph categories and how steps connect.
