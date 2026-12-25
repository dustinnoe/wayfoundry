---
title: Your First Graph
summary: Step-by-step tutorial to scaffold, author, compile, visualize, test, and run your first Wayfoundry Context Graph.
status: validated
audience: first-time Go workflow author
normative: false
requirements: ["WF-GRAPH-001", "WF-DSL-001", "WF-CONTRACT-006", "WF-CONVENTION-004", "WF-CLI-001", "WF-AUTHOR-004", "WF-AUTHOR-015"]
---

# Your First Graph

<div class="wf-prologue" markdown="1">

In this hands-on tutorial, you will build a small, self-contained **Context Graph** called `normalize_title`. It accepts a messy title string with extra whitespace, cleans it up in plain Go, and returns the tidy title — with zero AI models or external services required.

After reading this guide, you will know:

- How to scaffold a new graph package with `wayfoundry generate graph`.
- How `contract.go`, `graph.go`, `nodes.go`, and `graph_test.go` work together.
- Why embedding `Input` inside `State` removes boilerplate setup code.
- How `wayfoundry compile` creates `internal/wayfoundrygen/`, and how to inspect, visualize, run, and test your graph.
- What happens when inputs, folders, or generated files are wrong.

</div>

!!! info "Explanatory, non-normative"
    This tutorial walks through building a small graph. For exact rules, see the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [Explicit Graph Execution](../reference/specification/GRAPH_EXECUTION.md), and [Authoring API](../reference/specification/AUTHORING_API.md).

---

## 1. Why Start with a Pure Go Graph?

You do not need AI models or external APIs to benefit from Wayfoundry. Even a two-step Go graph automatically gets:

- Strict JSON Schema validation of `Input` and `Output` at the boundary.
- A compiled `manifest.gen.json` and Mermaid flowchart pointing back to exact Go line numbers.
- Stable node IDs, deterministic execution, and a complete append-only event log.
- All of that from just **three short Go files** (`contract.go`, `graph.go`, `nodes.go`) plus `graph_test.go`.

We choose a **Context Graph** (`app/contexts/`) here because cleaning a title is a pure read/transform job that never mutates external systems.

---

## 2. Step 1: Scaffold the Graph Package

Inside an existing Wayfoundry project (created with `wayfoundry new acme ./my-workflow`), run the graph generator:

=== "Bash"

    ```bash
    wayfoundry generate graph context normalize_title --major 1
    ```

=== "PowerShell"

    ```powershell
    wayfoundry generate graph context normalize_title --major 1
    ```

!!! tip "Preview Before Writing"
    Add `--pretend` to any `wayfoundry generate` command to print the exact JSON file plan before touching disk.

The generator creates `app/contexts/normalize_title/v1/` with four starter files:

```text
app/contexts/normalize_title/v1/
├── contract.go      # Input, State, and Output structs
├── graph.go         # var Graph = flow.ContextGraph[...](...)
├── nodes.go         # Step handler functions
└── graph_test.go    # Starter unit test
```

Notice that Wayfoundry automatically derives the graph's durable ID from your `application_id` (`acme`), the folder category (`contexts` → `context`), the folder name (`normalize_title` → `normalize-title`), and the major version (`v1`):

```text
acme/context/normalize-title/v1
```

---

## 3. Step 2: Define Your Contracts (`contract.go`)

Think of `contract.go` as the three forms your workflow uses:

- **`Input`** — what callers hand in when starting a run.
- **`State`** — the private working notebook passed from step to step.
- **`Output`** — the public result returned when the graph reaches `flow.Finish(...)`.

Replace `app/contexts/normalize_title/v1/contract.go` with:

```go
package normalizetitle

type Input struct {
	Title string `json:"title" validate:"required,max=200"`
}

type State struct {
	Input
	Normalized string `json:"normalized" validate:"max=200"`
}

type Output struct {
	Title string `json:"title" validate:"required,max=200"`
}
```

Two helpful Wayfoundry conventions are working for you here:

1. **Embedded `Input`:** Because `State` embeds `Input`, Wayfoundry automatically copies the validated `Input` into `State` at startup — you do not need to write an initialization function.
2. **Safe default bounds:** Every string field in a contract automatically gets a default maximum length (`4096` characters) unless you specify a tighter `validate:"max=..."` tag like `max=200` above.

---

## 4. Step 3: Connect Your Steps (`graph.go`)

When steps run sequentially in a straight line with no branches, `flow.Chain(...)` declares the entire graph in one clean expression.

Replace `app/contexts/normalize_title/v1/graph.go` with:

```go
package normalizetitle

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

// Cleans up extra spaces in a title using plain Go.
// Trims leading and trailing spaces and collapses internal whitespace runs to a single space.
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Chain(
		NormalizeTitle,
		flow.Finish(PresentResult),
	),
)
```

Notice two important details:

- **The doc comment above `var Graph` is meaningful:** Its first sentence becomes the graph's short purpose in the manifest, and additional sentences describe its observable behavior. Editing ordinary formatting or plain comments inside handlers never changes your workflow's `definition_digest`.
- **No duplicate node list:** Wayfoundry discovers `NormalizeTitle` and `PresentResult` directly from `flow.Chain(...)`. You never declare nodes twice.

---

## 5. Step 4: Write the Step Functions (`nodes.go`)

All step handlers live together in `nodes.go` by default. (If a single step grows large later, you can move it to `node_normalize_title.go` without changing `graph.go`.)

Replace `app/contexts/normalize_title/v1/nodes.go` with:

```go
package normalizetitle

import (
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// NormalizeTitle trims outer whitespace and collapses internal runs to single spaces.
func NormalizeTitle(_ flow.NodeContext, state State) (State, error) {
	state.Normalized = strings.Join(strings.Fields(state.Title), " ")
	return state, nil
}

// PresentResult projects private State into the validated public Output contract.
func PresentResult(_ flow.NodeContext, state State) (Output, error) {
	return Output{Title: state.Normalized}, nil
}
```

Every regular step takes `(ctx flow.NodeContext, state State)` and returns `(State, error)`. The final step inside `flow.Finish(...)` takes `(ctx flow.NodeContext, state State)` and returns `(Output, error)`.

---

## 6. Step 5: Write a Unit Test (`graph_test.go`)

Update `app/contexts/normalize_title/v1/graph_test.go` to test your handlers directly with ordinary Go testing:

```go
package normalizetitle

import "testing"

func TestNormalizeTitle(t *testing.T) {
	st, err := NormalizeTitle(nil, State{Input: Input{Title: "   Wayfoundry   Guides  "}})
	if err != nil {
		t.Fatalf("NormalizeTitle failed: %v", err)
	}
	out, err := PresentResult(nil, st)
	if err != nil {
		t.Fatalf("PresentResult failed: %v", err)
	}
	if out.Title != "Wayfoundry Guides" {
		t.Fatalf("expected %q, got %q", "Wayfoundry Guides", out.Title)
	}
}
```

Run your test with:

=== "Bash"

    ```bash
    go test -v ./app/contexts/normalize_title/v1
    ```

=== "PowerShell"

    ```powershell
    go test -v ./app/contexts/normalize_title/v1
    ```

!!! tip "Unit-Testing Nodes That Use Clock, Randomness, Artifacts, Tools, or Models (`flowtest`)"
    For handlers that call `ctx.Now`, `ctx.RandomUint64`, `artifact.CommitJSON`/`ReadJSON`, `tool.Call`, or `model.Structured`, use the public `github.com/dustinnoe/wayfoundry/wayfoundry/flowtest` package (`flowtest.NewNodeContext(flowtest.WithFixedClock(...), flowtest.WithRandomSeed(...), flowtest.WithToolStub(...), flowtest.WithModelStub(...))` and `flowtest.NewItemContext(...)`) to test them deterministically in ordinary `go test ./...` without spinning up a full runtime.

---

## 7. Step 6: Compile, Check, Visualize, and Run

Now resolve Go module dependencies and compile your application so Wayfoundry validates the graph statically and generates `internal/wayfoundrygen/`:

=== "Bash"

    ```bash
    go mod tidy
    wayfoundry compile
    wayfoundry check --release
    ```

=== "PowerShell"

    ```powershell
    go mod tidy
    wayfoundry compile
    wayfoundry check --release
    ```

!!! note "What `wayfoundry compile` Just Created"
    You did not have to create `internal/wayfoundrygen/` yourself. Running `wayfoundry compile` automatically created `manifest.gen.json`, `registry.gen.go`, `contracts.gen.go`, `source_map.gen.json`, and the typed binding `internal/wayfoundrygen/bindings/contexts/normalize_title/v1/binding.gen.go`.

Render the compiled graph as a Mermaid diagram:

=== "Bash"

    ```bash
    wayfoundry graph acme/context/normalize-title/v1 --format mermaid
    ```

=== "PowerShell"

    ```powershell
    wayfoundry graph acme/context/normalize-title/v1 --format mermaid
    ```

Now run it with a sample JSON payload:

=== "Bash"

    ```bash
    printf '%s\n' '{"title": "   Hello    Wayfoundry   "}' | wayfoundry run acme/context/normalize-title/v1 --input - --wait
    ```

=== "PowerShell"

    ```powershell
    '{"title": "   Hello    Wayfoundry   "}' | wayfoundry run acme/context/normalize-title/v1 --input - --wait
    ```

You will receive a structured JSON response containing `"status": "succeeded"` and `"output": {"title": "Hello Wayfoundry"}`, along with the `run_id` you can pass to `wayfoundry inspect <RUN_ID>` and `wayfoundry events <RUN_ID>`.

---

## 8. What Wayfoundry Guarantees — and What Can Fail

### 8.1 Guarantees

- The compiler verifies that `flow.ContextGraph` matches `app/contexts/`, every path terminates at `flow.Finish`, and all contract types are valid — without executing your handler code.
- At run time, Wayfoundry validates `Input` before `NormalizeTitle` runs, validates `Output` after `PresentResult` returns, and records every node start, completion, and edge traversal in the event log.

### 8.2 Common Failure Cases

| What Went Wrong | When It Fails | How Wayfoundry Responds |
| --- | --- | --- |
| Putting `flow.Task` inside `app/contexts/` | Compile time (`wayfoundry compile`) | Stops with a category-mismatch diagnostic (`WF-FILE-002`). |
| Sending `{"title": ""}` or a 300-char title | Run acceptance (`wayfoundry run`) | Rejects before step 1 with `INPUT_CONTRACT_VIOLATION` (exit code `2`). |
| Returning `Output{Title: ""}` from `PresentResult` | Runtime finish boundary | Fails the run cleanly because `Output.Title` is `validate:"required"`. |
| Editing `nodes.go` or `graph.go` without recompiling | Check / startup (`wayfoundry check` / `wayfoundry run`) | Reports stale files in `internal/wayfoundrygen/` (exit code `4`). |
| Exceeding a wall-clock or transition limit | Runtime scheduler | Halts cleanly with a structured `budget_exhausted` failure. |

---

## 9. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-GRAPH-*`, `WF-DSL-*`, `WF-CONTRACT-*`, `WF-CLI-*`), [Explicit Graph Execution](../reference/specification/GRAPH_EXECUTION.md) (`WF-FLOW-*`), [Authoring API](../reference/specification/AUTHORING_API.md), and [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md).
- **See a complete runnable version:** Try [Deterministic Hello World](../examples/hello-world/README.md) directly inside this repository.
- **Continue reading:** Connect your workflows safely to an outside service in [Your First Tool](first-tool.md), or explore branching, parallelism, and AI calls in the [Graph Authoring Guide](graph-authoring.md).
