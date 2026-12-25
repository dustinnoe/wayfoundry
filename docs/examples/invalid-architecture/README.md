---
title: Rejecting Invalid Architecture at Compile Time
summary: Proof-point Scenario D demonstrating how the Wayfoundry compiler catches effect-boundary violations across ContextGraphs and Orchestrators before any agent code runs.
status: explained
audience: workflow authors and reviewers
normative: false
---

# Proof Point D: Rejecting Invalid Architecture at Compile Time

<div class="wf-prologue" markdown="1">

Wayfoundry's three graph categories — **Orchestrator**, **ContextGraph**, and **Task** — are enforceable architectural boundaries, not naming conventions. When a workflow tries to smuggle an external write into a read-only research graph or bind a tool directly inside an orchestrator, `wayfoundry compile` rejects the build offline before a single node executes.

This intentionally invalid mini-application (**Scenario D**) demonstrates two classic boundary violations side by side:

1. **`WF-CATEGORY-002`**: `app/contexts/bad_research/v1/graph.go` declares a `ContextGraph` that binds a `Write` tool (`guarddemo/tool/records/mutate/v1`).
2. **`WF-CATEGORY-001`**: `app/orchestrators/bad_coordinator/v1/graph.go` declares an `Orchestrator` that binds a tool directly instead of delegating to a `Task` or `ContextGraph`.

</div>

!!! info "Explanatory, non-normative"
    This example demonstrates compile-time architectural boundary diagnostics in plain English. Official normative category rules live in [Graph Execution](../../reference/specification/GRAPH_EXECUTION.md) (`WF-CATEGORY-001`–`003`).

---

## 1. Run the Compiler and Inspect the Diagnostics

From the repository root, run `wayfoundry compile` against this example:

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/invalid-architecture
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe compile --repo docs/examples/invalid-architecture
    ```

The compiler collects **all** violations in a single pass, exits with stable validation exit code **`2`**, and explains the exact source file/line, prohibited capability, violated rule, and corrective action:

```text
app/contexts/bad_research/v1/graph.go:12:12 [WF-CATEGORY-002] (guarddemo/context/bad-research/v1): context graph guarddemo/context/bad-research/v1 cannot bind write effect via guarddemo/tool/records/mutate/v1
  hint: ContextGraphs are read-only and may only bind pure or read tools. Move guarddemo/tool/records/mutate/v1 (effects: [write]) into a Task under app/tasks/ and coordinate it from an Orchestrator.
app/orchestrators/bad_coordinator/v1/graph.go:12:12 [WF-CATEGORY-001] (guarddemo/orchestrator/bad-coordinator/v1): orchestrator guarddemo/orchestrator/bad-coordinator/v1 must not declare tool guarddemo/tool/records/mutate/v1
  hint: Orchestrators coordinate subgraphs and cannot bind tools directly. Remove guarddemo/tool/records/mutate/v1 from flow.Uses(...) and move the tool call into a Task (or ContextGraph if pure/read), then invoke it via flow.Call(...).
```

---

## 2. How to Fix the Architecture

To satisfy Wayfoundry's effect boundaries:

1. **Isolate mutations in a `Task` graph** under `app/tasks/` (for example, `app/tasks/update_record/v1/`) that declares `flow.Uses(mutatetool.V1)`.
2. **Keep `ContextGraph` read-only** — bind only `pure` or `read` tools under `app/contexts/`.
3. **Keep `Orchestrator` purely coordinating** — invoke the `ContextGraph` and `Task` via `flow.Call(...)` rather than binding tools directly.

For a complete passing example that follows this exact separation, see [End-to-End Issue Triage](../issue-triage/README.md).
