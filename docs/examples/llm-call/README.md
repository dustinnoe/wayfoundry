---
title: Minimal LLM Call (Ollama)
summary: A runnable Wayfoundry Context Graph that renders a validated prompt template, invokes an Ollama model via model.Structured, and enforces a typed JSON response contract.
status: explained
audience: newcomers and application authors
normative: false
---

# Tutorial 2: Minimal LLM Call (Ollama)

<div class="wf-prologue" markdown="1">

This tutorial builds a minimal, runnable **Context Graph** (`demo/context/ask-llm/v1`) that renders a prompt template (`prompt_ask_model.md.tmpl`), calls a declared Ollama model profile (`assistant`) via `model.Structured`, enforces a typed JSON response contract (`AnswerResponse`), and persists full run telemetry in `L2` SQLite storage.

After following this tutorial, you will know:

- How `config/application.yaml` and `config/models.yaml` separate provider connection details from logical model profiles.
- How `flow.Models("assistant")`, `model.Structured[PromptView, AnswerResponse]`, and `prompt_ask_model.md.tmpl` work together.
- How `wayfoundry compile` validates prompt templates and generates `internal/wayfoundrygen/` automatically.
- How to run the graph against Ollama and inspect persisted `L2` model telemetry events afterward.

</div>

!!! info "Explanatory, non-normative"
    This runnable tutorial illustrates structured LLM invocation with a Context Graph. See [Graph Authoring Guide](../../build/graph-authoring.md) and [Configuring Wayfoundry Applications](../../build/configuration.md) for deeper reference.

---

## 1. Project Files at a Glance

| File / Folder | Who Creates It? | Purpose |
| --- | --- | --- |
| `go.mod` | <span class="wf-badge wf-badge--author">Author</span> | Minimal Go module referencing the local `wayfoundry` repo. |
| `config/application.yaml` | <span class="wf-badge wf-badge--author">Author</span> | Sets `application_id: demo`, limits, and `model_providers.ollama` endpoint/timeout. Defaults to `L2` durability. |
| `config/models.yaml` | <span class="wf-badge wf-badge--author">Author</span> | Declares logical profile `assistant` mapped to `provider: ollama`, `model: ripple-preview:latest`, temperature, and token ceiling. |
| `input.json` | <span class="wf-badge wf-badge--author">Author</span> | Sample JSON question payload. |
| `app/contexts/ask_llm/v1/contract.go` | <span class="wf-badge wf-badge--author">Author</span> | Defines `Input`, `State` (embedding `Input`), and `Output`. |
| `app/contexts/ask_llm/v1/graph.go` | <span class="wf-badge wf-badge--author">Author</span> | Declares `flow.ContextGraph`, `flow.Models("assistant")`, and `flow.Chain`. |
| `app/contexts/ask_llm/v1/nodes.go` | <span class="wf-badge wf-badge--author">Author</span> | Implements `AskModel` (`model.Structured`) and `PresentAnswer`. |
| `app/contexts/ask_llm/v1/prompt_ask_model.md.tmpl` | <span class="wf-badge wf-badge--author">Author</span> | Prompt template bound to `PromptView` (`{{ view.question }}`). |
| `app/contexts/ask_llm/v1/graph_test.go` | <span class="wf-badge wf-badge--author">Author</span> | Unit test for the graph handlers. |
| `internal/wayfoundrygen/` | <span class="wf-badge wf-badge--generated">wayfoundry compile</span> | **Auto-created when compiling.** Generated manifest, contracts, registry, and typed bindings. |
| `var/wayfoundry/` | <span class="wf-badge wf-badge--runtime">Runtime (L2)</span> | **Auto-created on first run.** Local SQLite DB (`runtime.db`) and artifacts. |

---

## 2. How the Graph and Prompt Work Together

```mermaid
flowchart TD
    subgraph n_demo_context_ask_llm_v1["demo/context/ask-llm/v1 (context)"]
        n_demo_context_ask_llm_v1__ask_model["ask_model [model]"]
        n_demo_context_ask_llm_v1__present_answer(("present_answer [finish]"))
        n_demo_context_ask_llm_v1__ask_model -->|"succeeded"| n_demo_context_ask_llm_v1__present_answer
    end
```

*Figure: Two-step Context Graph where `ask_model` invokes the declared `assistant` model profile.*

In `app/contexts/ask_llm/v1/graph.go`, the graph explicitly declares every model profile it uses:

```go
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Models("assistant"),
	flow.Chain(
		AskModel,
		flow.Finish(PresentAnswer),
	),
)
```

In `nodes.go`, `AskModel` passes a typed `PromptView` and demands a contract-validated `AnswerResponse`:

```go
resp, err := model.Structured[PromptView, AnswerResponse](ctx, "assistant", PromptView{
	Question: state.Question,
})
```

And the paired prompt file `prompt_ask_model.md.tmpl` is verified at compile time against `PromptView`:

```text
Answer the following question concisely and directly.

Question: {{ view.question }}
```

---

## 3. Prerequisites

- Go 1.26 or newer and a built CLI binary (`go -C wayfoundry build -o ../wayfoundry ./cmd/wayfoundry` on Linux/macOS, or `go -C wayfoundry build -o ../wayfoundry.exe ./cmd/wayfoundry` on Windows).
- An Ollama server reachable at the endpoint in `config/application.yaml` (default: `http://localhost:11434` with `allow_insecure_connection: true` for non-production HTTP) hosting the model configured in `config/models.yaml` (default: `ripple-preview:latest`).

!!! tip "Switching to a Different Ollama Server or Model"
    Update `model_providers.ollama.endpoint` in `config/application.yaml` (for example, a remote host or custom port) and `profiles.assistant.model` in `config/models.yaml` to match an installed model (such as `gpt-oss:120b` or `qwen3.5:122b-a10b-q4_K_M`), then re-run `wayfoundry compile --repo docs/examples/llm-call`.

---

## 4. Step 1: Compile, Check, and Visualize

From the repository root, compile the graph so Wayfoundry validates `prompt_ask_model.md.tmpl`, contracts, and model config and generates `internal/wayfoundrygen/`:

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/llm-call
    ./wayfoundry check --repo docs/examples/llm-call --release
    ./wayfoundry graph --repo docs/examples/llm-call --format mermaid demo/context/ask-llm/v1
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe compile --repo docs/examples/llm-call
    .\wayfoundry.exe check --repo docs/examples/llm-call --release
    .\wayfoundry.exe graph --repo docs/examples/llm-call --format mermaid demo/context/ask-llm/v1
    ```

---

## 5. Step 2: Run It Against Ollama

Because all provider connection details live in `config/application.yaml`, running the graph takes only the graph ID, input file, and `--wait`:

=== "Bash"

    ```bash
    ./wayfoundry run demo/context/ask-llm/v1 --repo docs/examples/llm-call --input input.json --wait
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe run demo/context/ask-llm/v1 --repo docs/examples/llm-call --input input.json --wait
    ```

Example JSON output:

```json
{
  "graph_id": "demo/context/ask-llm/v1",
  "definition_digest": "sha256:55f0865d972721ba997afbb5fe7c11026bcaa1c1222ec21e946dd2334588114a",
  "workflow_id": "01a23dbf-7d47-7000-a769-e89776dafdb6",
  "run_id": "01a23dbf-7d47-7001-a16c-fa6f94fcbb7b",
  "status": "succeeded",
  "output": {
    "answer": "Determinism makes workflow execution reproducible and debuggable, so the same inputs always produce the same outputs."
  },
  "event_count": 17
}
```

### 5.1 Ask a Custom Question via Stdin

=== "Bash"

    ```bash
    printf '%s\n' '{"question": "Name one benefit of static workflow compilation."}' | ./wayfoundry run demo/context/ask-llm/v1 \
      --repo docs/examples/llm-call \
      --input - \
      --wait
    ```

=== "PowerShell"

    ```powershell
    '{"question": "Name one benefit of static workflow compilation."}' | .\wayfoundry.exe run demo/context/ask-llm/v1 `
      --repo docs/examples/llm-call `
      --input - `
      --wait
    ```

### 5.2 Inspect Model Telemetry Events

Print the full event log inline with `--events`, or inspect any persisted `L2` run afterward by its `run_id`:

=== "Bash"

    ```bash
    ./wayfoundry run demo/context/ask-llm/v1 --repo docs/examples/llm-call --input input.json --wait --events
    ./wayfoundry inspect <RUN_ID> --repo docs/examples/llm-call
    ./wayfoundry events <RUN_ID> --repo docs/examples/llm-call
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe run demo/context/ask-llm/v1 --repo docs/examples/llm-call --input input.json --wait --events
    .\wayfoundry.exe inspect <RUN_ID> --repo docs/examples/llm-call
    .\wayfoundry.exe events <RUN_ID> --repo docs/examples/llm-call
    ```

---

## 6. Step 3: Run the Unit Tests

=== "Bash"

    ```bash
    go -C docs/examples/llm-call test -v ./...
    ```

=== "PowerShell"

    ```powershell
    go -C docs/examples/llm-call test -v ./...
    ```

Next, see how Orchestrators, Context Graphs, Task Graphs, parallel tools, AI ranking, and durable human approvals work together in [Tutorial 3: End-to-End Issue Triage](../issue-triage/README.md).
