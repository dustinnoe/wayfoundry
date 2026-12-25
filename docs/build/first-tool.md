---
title: Your First Tool
summary: Step-by-step tutorial to scaffold, build, wire, and call a typed, scope-checked read tool in Wayfoundry.
status: validated
audience: first-time Wayfoundry tool author
normative: false
requirements: ["WF-TOOL-001", "WF-TOOL-004", "WF-SECURITY-001", "WF-CONVENTION-005", "WF-CLI-001", "WF-AUTHOR-032", "WF-AUTHOR-035", "WF-AUTHOR-038", "WF-AUTHOR-069", "WF-AUTHOR-070", "WF-AUTHOR-071"]
---

# Your First Tool

<div class="wf-prologue" markdown="1">

In this tutorial, you will build a typed, permission-checked **`read` tool** at `app/tools/github/get_issue/v1/` (compiled ID: `acme/tool/github/get-issue/v1`). Given a repository name and issue number, it fetches a clean summary of that GitHub issue through a clean adapter boundary.

After reading this guide, you will know:

- Why external API calls belong in a Wayfoundry tool instead of inside a raw step function.
- How to scaffold a tool package with `wayfoundry generate tool`.
- How `contract.go`, `tool.go`, the `Adapter` interface, and `internal/adapters/` fit together.
- How to compile the tool so Wayfoundry generates its typed binding, and how to invoke it safely from a graph with `flow.Uses(...)` and `tool.Call(...)`.

</div>

!!! info "Explanatory, non-normative"
    This tutorial teaches tool creation step by step. Authoritative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-TOOL-*`, `WF-SECURITY-*`), [Authoring API](../reference/specification/AUTHORING_API.md) (`WF-AUTHOR-032`–`044`), and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-EFFECT-*`).

---

## 1. Why Wrap External Calls in a Tool?

Fetching a GitHub issue touches an outside network service. If a graph step simply imported a GitHub HTTP client and called it directly:

- Reviewers could not see in the manifest which external repositories the graph touches.
- Wayfoundry could not verify whether the action only reads data or mutates it.
- Policy rules could not block unauthorized repositories or ask for human approval.
- Credentials could accidentally leak into inputs, state, prompts, or event logs.

Wrapping external calls behind a **tool** makes contract validation, scope normalization, policy checks, secret isolation, and event logging completely automatic.

!!! tip "When You Do NOT Need a Tool"
    Do not create a tool for pure string formatting, math, or domain calculations that make no external calls. Place ordinary pure Go helpers in `app/core/<domain>/` and call them directly from your step functions.

---

## 2. Step 1: Scaffold the Tool Package

Use `wayfoundry generate tool` with the namespace (`github`), tool name (`get_issue`), effect class (`--effect read`), and major version (`--major 1`):

=== "Bash"

    ```bash
    wayfoundry generate tool github get_issue --effect read --major 1
    ```

=== "PowerShell"

    ```powershell
    wayfoundry generate tool github get_issue --effect read --major 1
    ```

This creates `app/tools/github/get_issue/v1/` with three starter files:

```text
app/tools/github/get_issue/v1/
├── contract.go     # Tool Input and Output structs
├── tool.go         # Adapter interface, var Tool, and Run function
└── tool_test.go    # Unit tests for this tool
```

Its compiled identity is derived automatically from `application_id` (`acme`), the namespace (`github`), the kebab-case tool name (`get-issue`), and the version (`v1`): **`acme/tool/github/get-issue/v1`**.

---

## 3. Step 2: Define Narrow Contracts (`contract.go`)

Keep tool inputs narrow and specific — ask for a repository and issue number, never an arbitrary URL or raw shell command.

Replace `app/tools/github/get_issue/v1/contract.go` with:

```go
package getissue

type Label struct {
	Name string `json:"name" validate:"required,max=128"`
}

type Input struct {
	Repository string `json:"repository" validate:"required,resource_name"`
	Number     int    `json:"number" validate:"gte=1"`
}

type Output struct {
	Number int     `json:"number" validate:"gte=1"`
	Title  string  `json:"title" validate:"max=500"`
	Body   string  `json:"body" validate:"max=65536"`
	Labels []Label `json:"labels" validate:"max=100"`
}
```

Notice the `resource_name` tag on `Repository`: it enforces clean, normalized resource identifiers (such as `acme/wayfoundry`) and rejects path-traversal segments (`../`) or malformed percent-encoding before the tool ever runs. Supported `validate:` directives are a closed set (`required`, `min=N`, `max=N` up to `65536` for strings / `256` for slices & maps, `gte=N`/`lte=N` for numbers, `resource_name`); every non-pointer field (including `bool`) is a required JSON property key in the compiled schema (use `*bool` with `json:"...,omitempty"` for optional booleans).

---

## 4. Step 3: Declare the Tool and Its `Adapter` Interface (`tool.go`)

An effectful tool has two parts inside `tool.go` (or you can place `Adapter` in an optional `adapter.go` file):

1. **`type Adapter interface`** — the clean plug where your real GitHub SDK client connects at startup (and where a fake adapter plugs in during unit tests).
2. **`var Tool` and `func Run`** — declares the effect (`tool.Read`), the parameterized resource scope (`tool.Scope(...)`), and how adapter results map to Wayfoundry's closed outcomes (`tool.OK`, `tool.Empty`, `tool.Fail`).

Replace `app/tools/github/get_issue/v1/tool.go` with:

```go
package getissue

import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"

type Adapter interface {
	GetIssue(tool.Context, Input) (Output, bool, *tool.AdapterError)
}

// Fetches one GitHub issue by repository and number without changing anything.
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("github:repository/{repository}/issues/{number}"),
)

func Run(ctx tool.Context, input Input) tool.Outcome[Output] {
	out, found, problem := tool.Adapter[Adapter](ctx).GetIssue(ctx, input)
	if problem != nil {
		return tool.Fail[Output](problem.Failure())
	}
	if !found {
		return tool.Empty[Output]()
	}
	return tool.OK(out)
}
```

Look closely at `tool.Scope("github:repository/{repository}/issues/{number}")`:

- At compile time, Wayfoundry records the scope template in `manifest.gen.json` and checks that `{repository}` and `{number}` exist in `Input`.
- At run time, before `Run` is called, Wayfoundry substitutes the validated values (for example, `github:repository/acme/wayfoundry/issues/42`), normalizes the scope, and evaluates it against `config/policies.yaml`.

!!! tip "Sharing External-System Capabilities Across Multiple Tools (`app/targets/`)"
    When you build several tools against the same external service (especially mutating `tool.Write`, `tool.Communicate`, or `tool.Destroy` tools), declare the service's consistency model and idempotency support once in `app/targets/<name>/target.go` (`wayfoundry generate target github --consistency strong`) and attach `tool.Target(github.Target, ...)` to each tool — overriding individual fields only when a specific endpoint behaves differently. See Section 4.4 of the [Tool Authoring Guide](tool-authoring.md).

---

## 5. Step 4: Compile to Generate the Typed Binding

Run `wayfoundry compile`:

=== "Bash"

    ```bash
    wayfoundry compile
    ```

=== "PowerShell"

    ```powershell
    wayfoundry compile
    ```

Wayfoundry validates your tool and **automatically generates** `internal/wayfoundrygen/bindings/tools/github/get_issue/v1/binding.gen.go`, exporting the typed `getissue.V1` reference.

!!! note "Why Graphs Import the Generated Binding"
    Graphs never import `app/tools/github/get_issue/v1` directly — they import `internal/wayfoundrygen/bindings/tools/github/get_issue/v1`. This lets the compiler guarantee that every tool call goes through Wayfoundry's runtime security gate.

---

## 6. Step 5: Wire the Concrete Adapter and Call the Tool from a Graph

### 6.1 Implement the Real Client in `internal/adapters/`

When returning errors from an `Adapter` implementation, wrap failures with `tool.NewAdapterError(tool.CompletionNotPerformed, tool.NewFailure("UPSTREAM_ERROR", tool.FailureDependency, err.Error(), tool.Retryable(true)))` (or `tool.CompletionUnknown` when an external mutation may have succeeded) and always respect `ctx.Cancellation()`.

!!! note "Using `wayfoundry run` vs. Your Compiled Application Binary"
    Because `wayfoundry run` cannot auto-wire custom Go `Adapter` implementations, adding `type Adapter interface` to any tool means you execute graphs via your compiled application binary (`cmd/<app>/main.go` calling `wayfoundrygen.Registry(adapters, providers)` + `runtime.Open(...)`). `wayfoundry inspect`, `events`, `export`, `graph`, `cancel`, and `approvals approve/reject` (without `--resume`) continue to work directly against the `L2`/`L3` store.

Put your concrete GitHub HTTP client and credential lookup in `internal/adapters/github/get_issue/v1/adapter.go` (implementing `getissue.Adapter`). At startup in `cmd/<service>/main.go`, pass your concrete adapters straight into `wayfoundrygen.Registry(adapters, providers)`. Credentials stay inside the adapter and never enter graph `Input`, `State`, prompts, or events.

### 6.2 Declare and Call the Tool Inside a Context or Task Graph

In your graph's `graph.go`, declare the tool with `flow.Uses(...)`:

```go
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Uses(getissue.V1),
	flow.Chain(LoadIssue, flow.Finish(PresentIssue)),
)
```

Then invoke it inside `nodes.go` via `tool.Call`:

```go
func LoadIssue(ctx flow.NodeContext, state State) (State, error) {
	result := tool.Call(ctx, getissue.V1, getissue.Input{
		Repository: state.Repository,
		Number:     state.Number,
	})
	if result.Status() != tool.StatusOK {
		return state, result.Err()
	}
	output, _ := result.Output()
	state.Issue = &output
	return state, nil
}
```

---

## 7. What Wayfoundry Guarantees — and What Can Fail

### 7.1 Guarantees

- The manifest records the tool's exact `read` effect, resource scope template, and contracts.
- Only Context Graphs and Task Graphs that explicitly declare `flow.Uses(getissue.V1)` can invoke it (Orchestrators cannot call tools directly).
- Wayfoundry validates `Input`, authorizes the normalized scope against policy, validates `Output`, records every attempt in the event log, and keeps credentials out of all logs and checkpoints.

### 7.2 Failure Cases

- **Missing declaration or wrong category:** Calling `getissue.V1` without `flow.Uses(getissue.V1)` or from an Orchestrator fails compilation.
- **Policy denial:** Requesting a repository outside allowed scopes in `config/policies.yaml` stops before `Run` executes.
- **Not found vs. failure:** A missing issue cleanly returns `tool.Empty[Output]()` (not an error), while a GitHub outage or rate limit returns `tool.Fail[Output](...)` with a structured retryable failure (up to 2 automatic retries for `read` tools).
- **Missing adapter at startup:** Forgetting to bind `getissue.Adapter` in `wayfoundrygen.Registry(...)` fails startup cleanly.

---

## 8. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-TOOL-*`, `WF-SECURITY-*`), [Authoring API](../reference/specification/AUTHORING_API.md), [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-EFFECT-*`), and [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md).
- **Continue reading:** Master write/communicate/destroy tools, idempotency, reconciliation, and approval previews in the [Tool Authoring Guide](tool-authoring.md), or explore all `flow` primitives in the [Graph Authoring Guide](graph-authoring.md).
