---
title: Deterministic Hello World
summary: A minimal, runnable deterministic Wayfoundry Task Graph demonstrating flow.Chain, replay-safe timestamps, static compilation, and byte-identical runs.
status: explained
audience: newcomers and application authors
normative: false
---

# Tutorial 1: Deterministic Hello World

<div class="wf-prologue" markdown="1">

This hands-on tutorial walks through the smallest runnable Wayfoundry application in this repository: a deterministic **Task Graph** (`hello/task/greet/v1`) that cleans up a name, builds a greeting, and records a replay-safe timestamp — with zero AI models, zero external APIs, and zero hand-written `main.go`.

After following this tutorial, you will know:

- The exact minimal set of files a Wayfoundry author writes by hand.
- How `wayfoundry compile` automatically generates `internal/wayfoundrygen/` during development.
- How `ctx.Now("greeted_at")` and `--fixed-clock` produce byte-identical IDs, outputs, and event logs across every run.
- How to pipe custom JSON input via stdin, inspect the full 19-event canonical stream, and run Go unit tests.

</div>

!!! info "Explanatory, non-normative"
    This runnable tutorial demonstrates deterministic graph authoring, static compilation, and CLI execution. See [Application Layout](../../build/application-layout.md) and [Your First Graph](../../build/first-graph.md) for companion guides.

---

## 1. Project Files at a Glance

Notice how small this project is. Every file you see before compiling was written by the graph author — there is no `main.go` and no hand-written wiring:

| File / Folder | Who Creates It? | Purpose |
| --- | --- | --- |
| `go.mod` | <span class="wf-badge wf-badge--author">Author</span> | Minimal Go module referencing the local `wayfoundry` repository. |
| `config/application.yaml` | <span class="wf-badge wf-badge--author">Author</span> | Sets `application_id: hello`, `durability: L1` (in-memory), and tight finite limits (`model_calls: 0`, `tool_calls: 0`). |
| `input.json` | <span class="wf-badge wf-badge--author">Author</span> | Sample JSON input (`{"name": "  World  "}`). |
| `app/tasks/greet/v1/contract.go` | <span class="wf-badge wf-badge--author">Author</span> | Defines `Input`, `State` (embedding `Input`), and `Output`. |
| `app/tasks/greet/v1/graph.go` | <span class="wf-badge wf-badge--author">Author</span> | Declares `flow.Task` + `flow.Chain(NormalizeName, BuildGreeting, flow.Finish(PresentGreeting))`. |
| `app/tasks/greet/v1/nodes.go` | <span class="wf-badge wf-badge--author">Author</span> | Implements `NormalizeName`, `BuildGreeting` (using `ctx.Now`), and `PresentGreeting`. |
| `app/tasks/greet/v1/graph_test.go` | <span class="wf-badge wf-badge--author">Author</span> | Unit tests exercising the pure Go step handlers directly. |
| `internal/wayfoundrygen/` | <span class="wf-badge wf-badge--generated">wayfoundry compile</span> | **Auto-created in Step 1 below.** Holds `manifest.gen.json`, `registry.gen.go`, `contracts.gen.go`, `source_map.gen.json`, and `bindings/`. Never edit by hand. |

---

## 2. How the Graph Flows

```mermaid
flowchart TD
    subgraph n_hello_task_greet_v1["hello/task/greet/v1 (task)"]
        n_hello_task_greet_v1__normalize_name["normalize_name [deterministic]"]
        n_hello_task_greet_v1__build_greeting["build_greeting [deterministic]"]
        n_hello_task_greet_v1__present_greeting(("present_greeting [finish]"))
        n_hello_task_greet_v1__normalize_name -->|"succeeded"| n_hello_task_greet_v1__build_greeting
        n_hello_task_greet_v1__build_greeting -->|"succeeded"| n_hello_task_greet_v1__present_greeting
    end
```

*Figure: Three linear steps declared in `app/tasks/greet/v1/graph.go` using `flow.Chain`.*

Look at how concise `app/tasks/greet/v1/graph.go` is:

```go
package greet

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

// Normalizes a name and formats a deterministic greeting with a recorded timestamp.
var Graph = flow.Task[Input, State, Output](
	flow.Chain(
		NormalizeName,
		BuildGreeting,
		flow.Finish(PresentGreeting),
	),
)
```

And in `nodes.go`, `BuildGreeting` reads the clock through `ctx.Now("greeted_at")` instead of `time.Now()` so the timestamp is recorded in the event journal and replays identically:

```go
func BuildGreeting(ctx flow.NodeContext, state State) (State, error) {
	now, err := ctx.Now("greeted_at")
	if err != nil {
		return state, err
	}
	state.Greeting = fmt.Sprintf("Hello, %s!", state.NormalizedName)
	state.GreetedAt = now.UTC().Format(time.RFC3339)
	return state, nil
}
```

---

## 3. Prerequisites

- Go 1.26 or newer (matching the repository `go.mod`).
- A built `wayfoundry` CLI binary at the repository root:

=== "Bash"

    ```bash
    go -C wayfoundry build -o ../wayfoundry ./cmd/wayfoundry
    ```

=== "PowerShell"

    ```powershell
    go -C wayfoundry build -o ../wayfoundry.exe ./cmd/wayfoundry
    ```

---

## 4. Step 1: Compile, Check, and Draw the Graph

From the repository root, compile the example. This statically validates your Go files and **automatically creates `docs/examples/hello-world/internal/wayfoundrygen/`**:

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/hello-world
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe compile --repo docs/examples/hello-world
    ```

Verify that all release checks pass and render the compiled Mermaid diagram straight from `manifest.gen.json`:

=== "Bash"

    ```bash
    ./wayfoundry check --repo docs/examples/hello-world --release
    ./wayfoundry graph --repo docs/examples/hello-world --format mermaid hello/task/greet/v1
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe check --repo docs/examples/hello-world --release
    .\wayfoundry.exe graph --repo docs/examples/hello-world --format mermaid hello/task/greet/v1
    ```

---

## 5. Step 2: Run It Deterministically

Execute `hello/task/greet/v1` with `--fixed-clock` so the clock, UUIDv7 IDs, output, and canonical event log are byte-identical on every run:

=== "Bash"

    ```bash
    ./wayfoundry run hello/task/greet/v1 \
      --repo docs/examples/hello-world \
      --input input.json \
      --wait \
      --fixed-clock 2026-01-01T00:00:00Z \
      --acknowledge-l1-data-loss
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe run hello/task/greet/v1 `
      --repo docs/examples/hello-world `
      --input input.json `
      --wait `
      --fixed-clock 2026-01-01T00:00:00Z `
      --acknowledge-l1-data-loss
    ```

!!! note "Why `--acknowledge-l1-data-loss`? (and `--deterministic-ids` on L2/L3)"
    This example uses `durability: L1` (in-memory only) in `config/application.yaml`. Outside the `test` environment, Wayfoundry requires `--acknowledge-l1-data-loss` so nobody accidentally runs in-memory storage when they expected disk persistence. On `L1`, `--fixed-clock` automatically implies deterministic counter-based UUIDv7 IDs; on durable `L2`/`L3` stores, `--fixed-clock` keeps random UUIDv7 entropy by default so repeated runs do not collide, and you must also pass `--deterministic-ids` if you want fixed IDs.

Expected JSON output (identical on every run):

```json
{
  "graph_id": "hello/task/greet/v1",
  "definition_digest": "sha256:4d095fb22483d454065989e694397b60af223b809c4de965171797eff286609e",
  "workflow_id": "019b76da-a801-7001-8000-000000000001",
  "run_id": "019b76da-a802-7002-8000-000000000002",
  "status": "succeeded",
  "output": {
    "greeted_at": "2026-01-01T00:00:00Z",
    "greeting": "Hello, World!"
  },
  "event_count": 19
}
```

### 5.1 Pass Custom Input via Stdin

Use `--input -` to pipe any JSON payload:

=== "Bash"

    ```bash
    printf '%s\n' '{"name": "  Ada   Lovelace  "}' | ./wayfoundry run hello/task/greet/v1 \
      --repo docs/examples/hello-world \
      --input - \
      --wait \
      --fixed-clock 2026-01-01T00:00:00Z \
      --acknowledge-l1-data-loss
    ```

=== "PowerShell"

    ```powershell
    '{"name": "  Ada   Lovelace  "}' | .\wayfoundry.exe run hello/task/greet/v1 `
      --repo docs/examples/hello-world `
      --input - `
      --wait `
      --fixed-clock 2026-01-01T00:00:00Z `
      --acknowledge-l1-data-loss
    ```

### 5.2 Inspect the Full Canonical Event Stream

Add `--events` to print all 19 canonical events inline — including the `node.value_recorded` event captured from `ctx.Now("greeted_at")`:

=== "Bash"

    ```bash
    ./wayfoundry run hello/task/greet/v1 \
      --repo docs/examples/hello-world \
      --input input.json \
      --wait \
      --events \
      --fixed-clock 2026-01-01T00:00:00Z \
      --acknowledge-l1-data-loss
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe run hello/task/greet/v1 `
      --repo docs/examples/hello-world `
      --input input.json `
      --wait `
      --events `
      --fixed-clock 2026-01-01T00:00:00Z `
      --acknowledge-l1-data-loss
    ```

---

## 6. Step 3: Run the Graph Unit Tests

=== "Bash"

    ```bash
    go -C docs/examples/hello-world test -v ./...
    ```

=== "PowerShell"

    ```powershell
    go -C docs/examples/hello-world test -v ./...
    ```

---

## 7. Why Every Run Is 100% Deterministic

1. **Pure Go handlers:** `hello/task/greet/v1` declares zero tools and zero model profiles.
2. **Recorded clock access:** `BuildGreeting` calls `ctx.Now("greeted_at")` instead of `time.Now()`, recording a `node.value_recorded` event so replays observe the exact same timestamp.
3. **Deterministic runtime sources:** On `L1`, `--fixed-clock` wires `&runtime.FixedClock{Current: t}` and `runtime.NewDeterministicUUIDs(t)` for repeatable UUIDv7 IDs, timestamps, and event envelopes (on `L2`/`L3`, add `--deterministic-ids` to enable counter-based UUIDs, and add `--random-seed N` whenever a graph calls `ctx.RandomUint64`).
4. **Deterministic compilation:** `wayfoundry compile` emits byte-identical files in `internal/wayfoundrygen/` and a stable `definition_digest`.

Next, add a structured AI model call in [Tutorial 2: Minimal LLM Call (Ollama)](../llm-call/README.md).
