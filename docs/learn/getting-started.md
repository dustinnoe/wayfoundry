---
title: Getting Started with Wayfoundry
summary: Everything you need to build, compile, visualize, test, and run your first Wayfoundry workflow application from scratch.
status: validated
audience: newcomers and first-time Go workflow authors
normative: false
requirements: ["WF-CLI-001", "WF-CONVENTION-001", "WF-GENERATOR-009", "WF-COMPILER-001", "WF-GRAPH-001"]
---

# Getting Started with Wayfoundry

<div class="wf-prologue" markdown="1">

This guide covers getting up and running with Wayfoundry from zero to a compiled, visualized, tested, and runnable Go workflow application.

After reading this guide, you will know:

- How to build and verify the `wayfoundry` command-line interface (CLI).
- How to scaffold a new Wayfoundry application with `wayfoundry new`, and exactly what each created directory and file is for.
- Which directories you write by hand, which ones Wayfoundry generates automatically during development (`internal/wayfoundrygen/`), and which ones appear at runtime (`var/wayfoundry/`).
- How to generate a graph package, connect steps in `graph.go`, compile it, visualize it as a Mermaid flowchart, and run it deterministically.
- How to test your graph and verify release readiness with `wayfoundry check --release`.

</div>

!!! info "Explanatory, non-normative"
    This tutorial teaches Wayfoundry step by step. For exact normative rules, see the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) and [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md).

---

## 1. Guide Assumptions

This guide is designed for beginners who want to build a Wayfoundry application from scratch. You do not need any prior experience with Wayfoundry or workflow engines.

To get the most out of this guide, it helps to have:

- **Basic familiarity with Go:** structs, packages, functions, and running `go test`.
- **A terminal:** every command block below provides linked **Bash** and **PowerShell** tabs — select your shell once and every example across the guides updates automatically. Commands assume `wayfoundry` is on your `PATH` (if you built locally into the current directory, use `./wayfoundry` in Bash or `.\wayfoundry.exe` in PowerShell).

---

## 2. What is Wayfoundry?

Wayfoundry is a Go framework for building **workflow graphs** — multi-step programs made of ordinary Go functions, optional AI model calls, permission-checked external tools, and human approval pauses.

Wayfoundry is designed around two guiding principles borrowed from Ruby on Rails and adapted for statically typed Go:

- **Convention over Configuration:** Every folder and filename carries clear meaning. Putting a graph inside `app/tasks/greet/v1/` automatically gives it the category `task`, the name `greet`, and major version `v1`. You never maintain a second registration list or separate flowchart file.
- **Don't Repeat Yourself (DRY) with Static Compilation:** You write your workflow once in plain Go. When you run `wayfoundry compile`, Wayfoundry reads your Go code statically (without executing it), checks every arrow, contract, loop bound, and permission, and automatically generates plain Go wiring and a JavaScript Object Notation (JSON) **manifest** inside `internal/wayfoundrygen/`.

---

## 3. Building the `wayfoundry` CLI

### 3.1 Prerequisites

Check that you have Go installed (this repository targets Go 1.26+; the specification baseline is Go 1.24+):

=== "Bash"

    ```bash
    go version
    ```

=== "PowerShell"

    ```powershell
    go version
    ```

### 3.2 Install or Build the CLI Binary

Install directly via Go (or download a pre-compiled binary from [GitHub Releases](https://github.com/dustinnoe/wayfoundry/releases)):

=== "Bash"

    ```bash
    go install github.com/dustinnoe/wayfoundry/wayfoundry/cmd/wayfoundry@v0.1.0-beta.1
    ```

=== "PowerShell"

    ```powershell
    go install github.com/dustinnoe/wayfoundry/wayfoundry/cmd/wayfoundry@v0.1.0-beta.1
    ```

Or, from a local clone of the monorepo, build from `wayfoundry/`:

=== "Bash"

    ```bash
    go -C wayfoundry build -o ../wayfoundry ./cmd/wayfoundry
    ```

=== "PowerShell"

    ```powershell
    go -C wayfoundry build -o ../wayfoundry.exe ./cmd/wayfoundry
    ```

Verify that the CLI works by checking its version metadata:

=== "Bash"

    ```bash
    wayfoundry version
    ```

=== "PowerShell"

    ```powershell
    wayfoundry version
    ```

You will see JSON output listing the Wayfoundry profile identity, runtime specification version (`0.1.0-alpha`), pinned core architecture version and commit, and your Go version.

!!! tip "Explore Built-In Help Anytime"
    Every command documents itself. Run `wayfoundry --help` to see all subcommands and exit codes, or `wayfoundry run --help` for the exact flags of any specific command.

---

## 4. Creating a New Wayfoundry Application

Wayfoundry includes a generator that creates the starter skeleton of a new application for you. Before writing files to disk, you can preview any generator command with `--pretend`:

=== "Bash"

    ```bash
    wayfoundry new acme ./my-workflow --module example.com/my-workflow --pretend
    ```

=== "PowerShell"

    ```powershell
    wayfoundry new acme ./my-workflow --module example.com/my-workflow --pretend
    ```

The `--pretend` flag prints a JSON plan of every file that *would* be created without touching disk. When you are ready to create the app, run the same command without `--pretend`:

=== "Bash"

    ```bash
    wayfoundry new acme ./my-workflow --module example.com/my-workflow
    ```

=== "PowerShell"

    ```powershell
    wayfoundry new acme ./my-workflow --module example.com/my-workflow
    ```

Here:

- `acme` is your **application ID** (`application_id`). It prefixes every compiled graph and tool identity (for example, `acme/task/greet/v1`) and must be `lower_snake_case` (max 63 characters).
- `./my-workflow` is the directory where the new application will be created.
- `--module example.com/my-workflow` sets the Go module path in `go.mod` (when omitted, defaults to `example.com/<APP_ID>`). Because Wayfoundry derives runtime IDs from `application_id` rather than your Go module path, you can rename or move your Go module without breaking workflow identities.

### 4.1 What `wayfoundry new` Creates (and What Appears Later)

A common question when reading documentation for any framework is: *"Which folders did the CLI create for me, which ones do I create myself, and which ones appear automatically later?"*

Right after running `wayfoundry new`, your directory is intentionally tiny — just three files:

| File / Folder | Who Creates It? | Edit by Hand? | Commit to Git? | Purpose |
| --- | --- | --- | --- | --- |
| `go.mod` | <span class="wf-badge wf-badge--scaffold">wayfoundry new</span> | Yes (dependencies) | Yes | Standard Go module file pointing at `github.com/dustinnoe/wayfoundry/wayfoundry`. |
| `config/application.yaml` | <span class="wf-badge wf-badge--scaffold">wayfoundry new</span> | Yes | Yes | The only required config file: sets `application_id`, spec version, durability (`L1`, `L2`, or `L3`), and optional limits, adapters, or providers. |
| `cmd/acme/main.go` | <span class="wf-badge wf-badge--scaffold">wayfoundry new</span> | Yes (when shipping a service) | Yes | Starter entrypoint (imports `wayfoundry/runtime` so `go mod tidy` keeps `wayfoundry run` dependencies in `go.sum`). |

As you develop and run your application, three more top-level folders come into play — and you do **not** have to create two of them by hand:

| File / Folder | Who Creates It? | Edit by Hand? | Commit to Git? | Purpose |
| --- | --- | --- | --- | --- |
| `app/` | <span class="wf-badge wf-badge--scaffold">wayfoundry generate</span> / You | **Yes** — your core code | Yes | Holds your graphs (`orchestrators/`, `contexts/`, `tasks/`), external `tools/`, and pure Go helpers (`core/`). |
| `internal/wayfoundrygen/` | <span class="wf-badge wf-badge--generated">wayfoundry compile</span> | **No** — auto-generated | **Yes** | Automatically created and atomically refreshed every time you run `wayfoundry compile`. Holds the environment-agnostic compiled manifest, contract schemas, typed bindings, and Go registry. |
| `var/wayfoundry/` | <span class="wf-badge wf-badge--runtime">Runtime (L2)</span> | **No** — runtime state | **No** (`.gitignore`) | Automatically created when an `L2` run executes: stores SQLite `runtime.db`, local `artifacts/`, and `_quarantine/` backups from `wayfoundry destroy`. |

!!! note "Resolve Go Dependencies Before Your First Compile"
    After running `wayfoundry new` and `wayfoundry generate graph`, run `go mod tidy` inside `./my-workflow` once so Go populates `go.sum` before offline `wayfoundry compile`. If you are testing against a local clone of the monorepo, add `replace github.com/dustinnoe/wayfoundry/wayfoundry => /path/to/repo/wayfoundry` to `go.mod` first.

---

## 5. Generating Your First Graph

Let's scaffold a **Task Graph** named `greet` inside your app. Run:

=== "Bash"

    ```bash
    wayfoundry generate graph task greet --major 1 --repo ./my-workflow
    ```

=== "PowerShell"

    ```powershell
    wayfoundry generate graph task greet --major 1 --repo ./my-workflow
    ```

Wayfoundry creates `app/tasks/greet/v1/` with four files:

| File | Purpose |
| --- | --- |
| `contract.go` | Defines `Input` (what callers pass in), `State` (the private notebook passed between steps), and `Output` (the final validated answer). |
| `graph.go` | Declares `var Graph` — the static flowchart connecting your step functions. |
| `nodes.go` | Contains your ordinary Go step functions (`Prepare` and `Present`). |
| `graph_test.go` | Starter Go unit test exercising your step functions directly. |

Notice how the directory path `app/tasks/greet/v1/` already tells both your teammates and the Wayfoundry compiler everything about this graph's durable identity:

- Category: `task` (from `app/tasks/`)
- Name: `greet` (converted to kebab-case if it contains underscores, e.g., `issue_triage` → `issue-triage`)
- Major version: `v1`
- Full compiled graph ID: **`acme/task/greet/v1`**

### 5.1 Inspecting the Three Core Files

Open `app/tasks/greet/v1/contract.go`:

```go
package greet

type Input struct {
	Message string `json:"message" validate:"required"`
}

type State struct {
	Input
	Result string `json:"result"`
}

type Output struct {
	Result string `json:"result"`
}
```

Look closely at `type State struct`: it embeds `Input`. When `State` embeds `Input`, Wayfoundry automatically copies the validated `Input` into `State` at the start of every run — you do not need to write a boilerplate initializer function. Also, plain `string` fields automatically inherit a safe default maximum length (`4096` characters) unless you tighten them with a `validate:"max=..."` tag.

Now open `app/tasks/greet/v1/graph.go`:

```go
package greet

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

// Greet runs one bounded step and projects a typed result.
var Graph = flow.Task[Input, State, Output](
	flow.Chain(Prepare, flow.Finish(Present)),
)
```

For linear workflows with no branches, `flow.Chain(...)` connects every step in order from left to right and terminates at `flow.Finish(Present)`. Notice that you do not have to list `Prepare` and `Present` twice — the compiler discovers every node directly from `flow.Chain`.

Now open `app/tasks/greet/v1/nodes.go`:

```go
package greet

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

// Prepare transforms validated input into next state.
func Prepare(_ flow.NodeContext, state State) (State, error) {
	state.Result = state.Message
	return state, nil
}

// Present projects state to public Output.
func Present(_ flow.NodeContext, state State) (Output, error) {
	return Output{Result: state.Result}, nil
}
```

Every regular step receives a `flow.NodeContext` and the current `State`, and returns the updated `State` (or an error). The final `flow.Finish` step projects private `State` into the public `Output` struct.

---

## 6. Compiling and Visualizing Your Graph

First resolve Go module dependencies once inside `./my-workflow`, then run the static compiler:

=== "Bash"

    ```bash
    go -C ./my-workflow mod tidy
    wayfoundry compile --repo ./my-workflow
    ```

=== "PowerShell"

    ```powershell
    go -C ./my-workflow mod tidy
    wayfoundry compile --repo ./my-workflow
    ```

What just happened?

1. Wayfoundry scanned `app/` and `config/application.yaml` **statically** — it parsed Go syntax and types without executing any of your handler code.
2. It verified that `flow.Task` matches `app/tasks/`, every step reaches `flow.Finish`, and every contract struct uses valid, serializable types.
3. It computed a canonical SHA-256 fingerprint (`definition_digest`) of your workflow semantics.
4. It **automatically created `internal/wayfoundrygen/`** containing:
   - `manifest.gen.json` — the complete machine-readable map of every graph, step, arrow, contract, and source file/line number.
   - `registry.gen.go` — the generated Go startup registry wiring your compiled graphs.
   - `contracts.gen.go` — generated schema helpers for your contracts.
   - `source_map.gen.json` — exact Go file and line pointers for every declared symbol.
   - `bindings/tasks/greet/v1/binding.gen.go` — the typed Go handle (`greet.V1`) other graphs import when calling this graph.

You will see JSON output summarizing the build:

```json
{
  "profile_identity": "WAYFOUNDRY-RUNTIME 0.1.0-alpha",
  "definition_digest": "sha256:...",
  "configuration_digest": "sha256:...",
  "graphs": 1,
  "tools": 0,
  "contracts": 3,
  "generated_files": 5
}
```

### 6.1 Render Your Graph as a Diagram

Because the compiler already built `manifest.gen.json`, you can render a visual flowchart immediately — no external diagramming tool required:

=== "Bash"

    ```bash
    wayfoundry graph acme/task/greet/v1 --repo ./my-workflow --format mermaid
    ```

=== "PowerShell"

    ```powershell
    wayfoundry graph acme/task/greet/v1 --repo ./my-workflow --format mermaid
    ```

You can also switch `--format` to `dot` (Graphviz) or `json`.

---

## 7. Running and Inspecting Your Graph

Let's run `acme/task/greet/v1` with a JSON payload (`--input-json` in Bash, or piped via `--input -` in PowerShell; you can also pass `--input path/to/input.json`) and `--wait` so the CLI waits until the run finishes:

=== "Bash"

    ```bash
    wayfoundry run acme/task/greet/v1 \
      --repo ./my-workflow \
      --input-json '{"message": "Hello, Wayfoundry!"}' \
      --wait
    ```

=== "PowerShell"

    ```powershell
    '{"message": "Hello, Wayfoundry!"}' | wayfoundry run acme/task/greet/v1 `
      --repo ./my-workflow `
      --input - `
      --wait
    ```

!!! tip "Passing Inline `--input-json` in PowerShell"
    Piping JSON to `--input -` works identically across every PowerShell version. If you prefer `--input-json` directly on **Windows PowerShell 5.1** or **PowerShell `<7.3`** (which strip unescaped quotes before invoking native executables), escape inner quotes as `--input-json '{\"message\": \"Hello, Wayfoundry!\"}'`; on **PowerShell 7.3+**, pass `--input-json '{"message": "Hello, Wayfoundry!"}'` without backslashes.

Because `wayfoundry new` defaults to **`L2` durability**, Wayfoundry automatically creates `var/wayfoundry/runtime.db` (SQLite in Write-Ahead Logging mode) and `var/wayfoundry/artifacts/`, records every lifecycle event, and prints a JSON summary containing the `run_id`, `status` (`"succeeded"`), `output`, and `event_count`.

### 7.1 Inspecting the Persisted Run

Copy the `run_id` from the output and inspect the persisted run at any time afterward:

=== "Bash"

    ```bash
    wayfoundry inspect <RUN_ID> --repo ./my-workflow --format table
    wayfoundry events <RUN_ID> --repo ./my-workflow
    ```

=== "PowerShell"

    ```powershell
    wayfoundry inspect <RUN_ID> --repo ./my-workflow --format table
    wayfoundry events <RUN_ID> --repo ./my-workflow
    ```

- `wayfoundry inspect` reconstructs the current run projection (status, visited nodes, traversed edges, last sequence number) directly from the SQLite event log. Pass `--checkpoints` to also inspect persisted checkpoints.
- `wayfoundry events` prints every immutable, gap-free event recorded during the run (`run.created`, `node.started`, `node.completed`, `edge.traversed`, `run.completed`, and more).

### 7.2 Writing and Retrieving Output Artifacts

When a step produces a report or payload larger than inline `State`, commit it as a SHA-256-verified run-owned artifact inside an ordinary step node (`nodes.go`) using a `lower_snake_case` `logicalRole` (`^[a-z][a-z0-9_]{0,63}$`):

```go
ref, err := artifact.CommitJSON(ctx, "greeting_report", artifact.Internal, report)
if err != nil {
	return state, err
}
state.ReportRef = &ref // *artifact.Ref in contract.go with json:"report_ref,omitempty"
```

After the run finishes, list and retrieve the verified bytes from the CLI:

=== "Bash"

    ```bash
    wayfoundry artifacts list --run <RUN_ID> --repo ./my-workflow --format table
    wayfoundry artifacts get <ARTIFACT_ID> --repo ./my-workflow --out ./report.json
    ```

=== "PowerShell"

    ```powershell
    wayfoundry artifacts list --run <RUN_ID> --repo ./my-workflow --format table
    wayfoundry artifacts get <ARTIFACT_ID> --repo ./my-workflow --out ./report.json
    ```

!!! tip "Try the Bundled Examples Right Now"
    If you want to run working projects immediately without setting up a separate directory, try the three self-contained tutorials already in this repository:
    - [Deterministic Hello World](../examples/hello-world/README.md) (pure Go, deterministic clock, zero external services)
    - [Minimal LLM Call](../examples/llm-call/README.md) (structured prompt + Ollama model server)
    - [End-to-End Issue Triage](../examples/issue-triage/README.md) (Orchestrator + Context + Task + parallel tools + human approval)

---

## 8. Testing and Checking Release Readiness

### 8.1 Run Your Go Unit Tests

Your scaffolded `graph_test.go` runs with ordinary `go test`:

=== "Bash"

    ```bash
    go -C ./my-workflow test -v ./...
    ```

=== "PowerShell"

    ```powershell
    go -C ./my-workflow test -v ./...
    ```

### 8.2 Verify Everything with `wayfoundry check`

Before committing or shipping changes, run:

=== "Bash"

    ```bash
    wayfoundry check --repo ./my-workflow --release
    ```

=== "PowerShell"

    ```powershell
    wayfoundry check --repo ./my-workflow --release
    ```

`wayfoundry check` recompiles your app in memory and compares every generated file byte-for-byte against `internal/wayfoundrygen/`. If you edited `graph.go`, `contract.go`, or `config/application.yaml` and forgot to re-run `wayfoundry compile`, `wayfoundry check` stops immediately with exit code `4` and lists the exact stale files.

With `--release`, Wayfoundry also enforces release gates — such as requiring tests (`graph_test.go` / `tool_test.go`) and rejecting placeholder scopes.

---

## 9. Common Beginner Pitfalls

- **Forgetting to run `wayfoundry compile` after editing code or YAML:** If `wayfoundry check` or `wayfoundry run` reports stale generated files (`WF-GENERATOR-006`), simply run `wayfoundry compile`.
- **Hand-editing files inside `internal/wayfoundrygen/`:** Any manual edit inside `internal/wayfoundrygen/` will be overwritten on the next compile and rejected by `wayfoundry check`. Always edit source files in `app/` or `config/` instead.
- **Putting a graph in the wrong category directory:** Writing `flow.ContextGraph` inside `app/tasks/` fails compilation immediately (`WF-FILE-002`). Match the folder to the constructor (`orchestrators/` → `flow.Orchestrator`, `contexts/` → `flow.ContextGraph`, `tasks/` → `flow.Task`).
- **Passing invalid input:** If you send `{}` to `acme/task/greet/v1`, Wayfoundry rejects the run at the acceptance boundary before step 1 ever executes because `Message` has `validate:"required"`.

---

## 10. What's Next?

Now that you have built and run your first Wayfoundry workflow, continue through the guides in this order:

1. Read [Application Layout](../build/application-layout.md) for a complete, file-by-file breakdown of every directory in a Wayfoundry project.
2. Read [Wayfoundry Basics & Philosophy](what-is-wayfoundry.md) and [Graphs, Nodes, and Flow](graphs.md) to master the three graph categories and unified `flow` vocabulary.
3. Follow [Your First Graph](../build/first-graph.md) and [Your First Tool](../build/first-tool.md) to connect your workflows to external systems safely.
4. Explore [End-to-End Issue Triage](../examples/issue-triage/README.md) and the [Interactive Run Viewer](../operate/run-viewer.md) to see parallel tools, AI models, and human approvals working together.
