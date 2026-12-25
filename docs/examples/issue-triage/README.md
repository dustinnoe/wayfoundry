---
title: End-to-End Issue Triage
summary: Complete multi-graph Wayfoundry tutorial combining an Orchestrator, Context Graph, Task Graph, parallel read tools, Ollama LLM ranking, governed writes, L2 human approval, and run-owned artifacts.
status: explained
audience: newcomers and application authors
normative: false
---

# Tutorial 3: End-to-End Issue Triage

<div class="wf-prologue" markdown="1">

This flagship tutorial walks through a complete, realistic multi-graph Wayfoundry application: **Issue Triage**. It brings together every core concept in the framework — three graph categories, three governed tools, parallel fan-out, structured LLM ranking, policy-gated writes, durable `L2` human approval pause and resume, and content-addressed artifacts.

After following this tutorial, you will know:

- How an **Orchestrator**, a **Context Graph**, and a **Task Graph** divide responsibilities cleanly across `app/`.
- How generated typed bindings in `internal/wayfoundrygen/bindings/` connect graphs and tools safely.
- How a run executes parallel reads + LLM ranking, then pauses durably in `waiting_approval` before mutating external state.
- How an independent `approver` principal inspects, approves, and resumes the run from its `L2` SQLite checkpoint without re-running completed work.

</div>

!!! info "Explanatory, non-normative"
    This runnable tutorial demonstrates a full end-to-end Wayfoundry application. You can also explore its recorded run trace visually in the [Interactive Run Viewer](../../operate/run-viewer.md).

---

## 1. Architecture & Files at a Glance

This application coordinates **three graphs** and **three tools** — with no hand-written `main.go` (only the compiler-generated `internal/wayfoundrygen/` artifacts are committed per `WF-CONFORMANCE-007`):

| File / Folder | Who Creates It? | Role |
| --- | --- | --- |
| `go.mod`, `input.json` | <span class="wf-badge wf-badge--author">Author</span> | Go module file and sample incoming bug report payload. |
| `config/application.yaml` | <span class="wf-badge wf-badge--author">Author</span> | `L2` runtime configuration (`application_id: acme`), limits, and `model_providers.ollama` endpoint. |
| `config/models.yaml` | <span class="wf-badge wf-badge--author">Author</span> | Declares logical profile `evidence_ranker` mapped to Ollama. |
| `config/policies.yaml` | <span class="wf-badge wf-badge--author">Author</span> | Fail-closed grants for `operator` and `approver`, plus `self_approval: false` human review rule for `issues/create`. |
| `app/orchestrators/issue_triage/v1/` | <span class="wf-badge wf-badge--author">Author</span> | **Orchestrator** (`acme/orchestrator/issue-triage/v1`): calls `evidence-search`, routes on the result, calls `resolve-issue`, commits a confidential summary artifact, and finishes. |
| `app/contexts/evidence_search/v1/` | <span class="wf-badge wf-badge--author">Author</span> | **Context Graph** (`acme/context/evidence-search/v1`): runs `search/code` and `search/docs` in `flow.Parallel`, merges results, and ranks evidence with Ollama (`prompt_rank_evidence.md.tmpl`). |
| `app/tasks/resolve_issue/v1/` | <span class="wf-badge wf-badge--author">Author</span> | **Task Graph** (`acme/task/resolve-issue/v1`): validates inputs and invokes the governed `write` tool `issues/create`. |
| `app/tools/search/{code,docs}/v1/` | <span class="wf-badge wf-badge--author">Author</span> | Two `read` tools (`acme/tool/search/code/v1`, `acme/tool/search/docs/v1`). |
| `app/tools/issues/create/v1/` | <span class="wf-badge wf-badge--author">Author</span> | One `write` tool (`acme/tool/issues/create/v1`) protected by human approval. |
| `internal/wayfoundrygen/` | <span class="wf-badge wf-badge--generated">wayfoundry compile</span> | **Auto-created in Step 1.** Manifest, contracts, registry, source map, and typed bindings for all 3 graphs and 3 tools. |
| `var/wayfoundry/` | <span class="wf-badge wf-badge--runtime">Runtime (L2)</span> | **Auto-created in Step 2.** SQLite WAL database (`runtime.db`) holding checkpoints, events, and pending approvals, plus staged artifacts (`artifacts/`). |

---

## 2. Orchestrator Flow

```mermaid
flowchart TD
    subgraph n_acme_orchestrator_issue_triage_v1["acme/orchestrator/issue-triage/v1 (orchestrator)"]
        n_acme_orchestrator_issue_triage_v1__receive_issue["receive_issue [init]"]
        n_acme_orchestrator_issue_triage_v1__gather_evidence["gather_evidence [subgraph] -> acme/context/evidence-search/v1"]
        n_acme_orchestrator_issue_triage_v1__decide_resolution{"decide_resolution [router]"}
        n_acme_orchestrator_issue_triage_v1__resolve_issue["resolve_issue [subgraph] -> acme/task/resolve-issue/v1"]
        n_acme_orchestrator_issue_triage_v1__skip_resolution["skip_resolution [deterministic]"]
        n_acme_orchestrator_issue_triage_v1__commit_summary["commit_summary [artifact]"]
        n_acme_orchestrator_issue_triage_v1__summarize(("summarize [finish]"))
        n_acme_orchestrator_issue_triage_v1__receive_issue -->|"succeeded"| n_acme_orchestrator_issue_triage_v1__gather_evidence
        n_acme_orchestrator_issue_triage_v1__gather_evidence -->|"succeeded"| n_acme_orchestrator_issue_triage_v1__decide_resolution
        n_acme_orchestrator_issue_triage_v1__decide_resolution -->|"route:create_issue"| n_acme_orchestrator_issue_triage_v1__resolve_issue
        n_acme_orchestrator_issue_triage_v1__decide_resolution -->|"default"| n_acme_orchestrator_issue_triage_v1__skip_resolution
        n_acme_orchestrator_issue_triage_v1__resolve_issue -->|"succeeded"| n_acme_orchestrator_issue_triage_v1__commit_summary
        n_acme_orchestrator_issue_triage_v1__skip_resolution -->|"succeeded"| n_acme_orchestrator_issue_triage_v1__commit_summary
        n_acme_orchestrator_issue_triage_v1__commit_summary -->|"succeeded"| n_acme_orchestrator_issue_triage_v1__summarize
    end
```

*Figure: High-level flow of `acme/orchestrator/issue-triage/v1`. Read-only research stays inside `evidence-search`, while external mutation is isolated inside `resolve-issue`.*

---

## 3. Prerequisites

- Go 1.26 or newer and the `wayfoundry` CLI installed from [GitHub Releases](https://github.com/dustinnoe/wayfoundry/releases) or via `go install github.com/dustinnoe/wayfoundry/wayfoundry/cmd/wayfoundry@v0.1.0-beta.1` (or built locally from this monorepo via `go -C wayfoundry build -o ../wayfoundry ./cmd/wayfoundry` on Linux/macOS or `go -C wayfoundry build -o ../wayfoundry.exe ./cmd/wayfoundry` on Windows).
- An Ollama server reachable at the endpoint in `config/application.yaml` (default: `http://localhost:11434`) hosting the model in `config/models.yaml` (default: `ripple-preview:latest`).

---

## 4. Step 1: Compile, Check, and Render the Graph

From the repository root, compile all three graphs, three tools, prompt template, and configuration files. This automatically creates `docs/examples/issue-triage/internal/wayfoundrygen/`:

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/issue-triage
    ./wayfoundry check --repo docs/examples/issue-triage --release
    ./wayfoundry graph --repo docs/examples/issue-triage --format mermaid acme/orchestrator/issue-triage/v1
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe compile --repo docs/examples/issue-triage
    .\wayfoundry.exe check --repo docs/examples/issue-triage --release
    .\wayfoundry.exe graph --repo docs/examples/issue-triage --format mermaid acme/orchestrator/issue-triage/v1
    ```

---

## 5. Step 2: Start a Triage Run (Pauses for Human Approval)

Start the orchestrator with `wayfoundry run`:

=== "Bash"

    ```bash
    ./wayfoundry run acme/orchestrator/issue-triage/v1 \
      --repo docs/examples/issue-triage \
      --input input.json \
      --wait
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe run acme/orchestrator/issue-triage/v1 `
      --repo docs/examples/issue-triage `
      --input input.json `
      --wait
    ```

Watch what happens automatically:

1. `receive_issue` initializes state from `input.json`.
2. `gather_evidence` invokes `acme/context/evidence-search/v1`, which runs `search/code` and `search/docs` **in parallel** and ranks the snippets via Ollama.
3. `decide_resolution` routes to `resolve_issue` (`acme/task/resolve-issue/v1`).
4. Before `issues/create` (`write` effect) can mutate anything, `config/policies.yaml` pauses the run durably in `var/wayfoundry/runtime.db` and returns `"status": "waiting_approval"` along with the `pending_approvals` record (`approval_id` and `run_id`).

List or inspect pending approvals at any time — note the cryptographic `binding_digest`, `tool_definition_digest`, proposed preview, and scoped target (`issues:acme/wayfoundry`) that bind the human decision to this exact proposed write:

=== "Bash"

    ```bash
    ./wayfoundry approvals list --repo docs/examples/issue-triage
    ./wayfoundry approvals show <APPROVAL_ID> --repo docs/examples/issue-triage
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe approvals list --repo docs/examples/issue-triage
    .\wayfoundry.exe approvals show <APPROVAL_ID> --repo docs/examples/issue-triage
    ```

Any attempt to alter the tool arguments or graph definition after approval fails closed (`APPROVAL_BINDING_MISMATCH` / `INCOMPATIBLE_DEFINITION`) before the write tool can execute.

---

## 6. Step 3: Approve as an Independent Reviewer and Resume

Because `config/policies.yaml` sets `self_approval: false`, the requesting `operator` cannot approve their own write. Approve the sealed operation as an `approver` principal and pass `--resume` so Wayfoundry picks up right from the persisted `L2` checkpoint — **without re-running `search/code`, `search/docs`, or the LLM**:

=== "Bash"

    ```bash
    ./wayfoundry approvals approve <APPROVAL_ID> \
      --repo docs/examples/issue-triage \
      --principal user:reviewer \
      --principal-class approver \
      --reason "Verified evidence; safe to open issue" \
      --resume
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe approvals approve <APPROVAL_ID> `
      --repo docs/examples/issue-triage `
      --principal user:reviewer `
      --principal-class approver `
      --reason "Verified evidence; safe to open issue" `
      --resume
    ```

Example completed output:

```json
{
  "run": {
    "graph_id": "acme/orchestrator/issue-triage/v1",
    "status": "succeeded",
    "output": {
      "issue_id": "ISSUE-c7a8e602",
      "summary_artifact": {
        "logical_role": "issue_triage_summary",
        "media_type": "application/json",
        "sensitivity_classification": "confidential",
        "version": 1
      }
    },
    "event_count": 111
  }
}
```

Inspect the persisted run projection and full 111-event journal afterward, or export a self-contained offline execution bundle for independent review in `wayfoundry-ui` (Scenario C):

=== "Bash"

    ```bash
    ./wayfoundry inspect <RUN_ID> --repo docs/examples/issue-triage --format table
    ./wayfoundry events <RUN_ID> --repo docs/examples/issue-triage
    ./wayfoundry export <RUN_ID> --repo docs/examples/issue-triage --out ./issue-triage-bundle.zip
    ./wayfoundry-ui/wayfoundry-ui serve --bundle ./issue-triage-bundle.zip
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe inspect <RUN_ID> --repo docs/examples/issue-triage --format table
    .\wayfoundry.exe events <RUN_ID> --repo docs/examples/issue-triage
    .\wayfoundry.exe export <RUN_ID> --repo docs/examples/issue-triage --out .\issue-triage-bundle.zip
    .\wayfoundry-ui\wayfoundry-ui.exe serve --bundle .\issue-triage-bundle.zip
    ```

---

## 7. Step 4: Run All Unit Tests

=== "Bash"

    ```bash
    go -C docs/examples/issue-triage test -v ./...
    ```

=== "PowerShell"

    ```powershell
    go -C docs/examples/issue-triage test -v ./...
    ```

To inspect this exact workflow visually in your browser, open the [Interactive Run Viewer](../../operate/run-viewer.md).
