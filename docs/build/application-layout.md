---
title: Application Layout
summary: A complete, directory-by-directory tour of a Wayfoundry application — who creates each folder, when it appears, whether you edit it, and whether you commit it to Git.
status: validated
audience: application authors, code reviewers, and tooling authors
normative: false
requirements: ["WF-CONVENTION-001", "WF-CONVENTION-007", "WF-NAME-002", "WF-FILE-001", "WF-FILE-005", "WF-COMPILER-001", "WF-GENERATOR-002", "WF-GENERATOR-007", "WF-AUTHOR-069"]
---

# Application Layout

<div class="wf-prologue" markdown="1">

This guide is a complete, file-by-file tour of every directory in a Wayfoundry application. Just like Ruby on Rails, Wayfoundry treats its folder structure as part of the framework's language so both teammates and tools know where every piece of your application belongs.

After reading this guide, you will know:

- What every directory and file in a Wayfoundry repository does.
- Which folders are created by `wayfoundry new` or `wayfoundry generate`, which ones you write yourself, which ones `wayfoundry compile` creates automatically during development, and which ones the runtime creates when executing workflows.
- Whether you should hand-edit or commit each directory to Git.
- How directory paths and filenames automatically turn into durable graph and tool IDs.
- Which cross-directory import rules the compiler enforces — and what fails when a file is misplaced or stale.

</div>

!!! info "Explanatory, non-normative"
    This guide explains Wayfoundry's application tree in plain English. Official normative rules live in [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md) (`WF-CONVENTION-*`, `WF-NAME-*`, `WF-FILE-*`, `WF-COMPILER-*`, `WF-GENERATOR-*`), [Authoring API](../reference/specification/AUTHORING_API.md), and the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md).

---

## 1. The Complete Application Tree at a Glance

When a full Wayfoundry application has been scaffolded, compiled, and executed locally, its repository tree looks like this:

```text
my-app/
├── go.mod
├── go.sum
├── app/                                      # YOUR WORKFLOWS, TOOLS, AND DOMAIN LOGIC
│   ├── orchestrators/<name>/v1/
│   │   ├── contract.go                       # Input, State, and Output structs
│   │   ├── graph.go                          # Static topology (flow.Orchestrator)
│   │   ├── nodes.go                          # Step functions (optional split: node_<step>.go)
│   │   ├── prompt_<step>.md.tmpl             # Optional: only for steps that call an AI model
│   │   └── graph_test.go                     # Unit tests (required for --release)
│   ├── contexts/<name>/v1/
│   │   └── ...                               # Same layout, using flow.ContextGraph
│   ├── tasks/<name>/v1/
│   │   └── ...                               # Same layout, using flow.Task
│   ├── targets/<name>/                       # Optional: reusable external-system target profiles
│   │   └── target.go                         # var Target = tool.DefineTarget(...)
│   ├── tools/<namespace>/<name>/v1/
│   │   ├── contract.go                       # Tool Input and Output structs
│   │   ├── tool.go                           # Adapter interface, var Tool, and Run function
│   │   ├── adapter.go                        # Optional split for the Adapter interface
│   │   └── tool_test.go                      # Tool tests (required for --release)
│   └── core/<domain>/                        # Optional: pure, deterministic Go helper packages
├── config/                                   # APPLICATION & ENVIRONMENT SETTINGS
│   ├── application.yaml                      # Required: app ID, spec version, durability, limits
│   ├── models.yaml                           # Optional: only if graphs declare flow.Models(...)
│   ├── policies.yaml                         # Optional in dev/test; required in production
│   └── environments/
│       └── <env>.yaml                        # Optional per-environment overrides
├── internal/                                 # GENERATED WIRING + OPTIONAL PRIVATE ADAPTERS
│   ├── wayfoundrygen/                        # AUTO-CREATED by `wayfoundry compile` (DO NOT EDIT)
│   │   ├── registry.gen.go
│   │   ├── contracts.gen.go
│   │   ├── manifest.gen.json
│   │   ├── source_map.gen.json
│   │   └── bindings/
│   │       ├── orchestrators/<name>/v1/binding.gen.go
│   │       ├── contexts/<name>/v1/binding.gen.go
│   │       ├── tasks/<name>/v1/binding.gen.go
│   │       └── tools/<namespace>/<name>/v1/binding.gen.go
│   ├── adapters/                             # Optional (hand-written): concrete SDK/API clients
│   └── modelproviders/                       # Optional (hand-written): custom AI provider clients
├── cmd/<service>/main.go                     # Optional service entrypoint (created by `wayfoundry new`)
├── testdata/wayfoundry/                      # Optional: test fixtures and golden snapshots
│   ├── fixtures/
│   └── golden/
└── var/wayfoundry/                           # AUTO-CREATED AT RUNTIME (DO NOT COMMIT)
    ├── runtime.db                            # L2 SQLite database (WAL mode)
    ├── artifacts/                            # L2 run-owned content-addressed artifacts
    └── quarantine/                           # Recoverable backups from `wayfoundry destroy`
```

---

## 2. Quick Reference: Who Creates What?

You do **not** create all of those directories yourself. This table tells you at a glance where every folder comes from, whether you edit it, and whether it belongs in version control:

| File / Folder | Who Creates It? | When Is It Created? | Edit by Hand? | Commit to Git? | Purpose |
| --- | --- | --- | --- | --- | --- |
| `go.mod`, `go.sum` | <span class="wf-badge wf-badge--scaffold">wayfoundry new</span> / `go mod` | App setup | Yes | **Yes** | Standard Go module definition and locked dependency checksums. |
| `app/` | <span class="wf-badge wf-badge--scaffold">wayfoundry generate</span> / <span class="wf-badge wf-badge--author">You</span> | Development | **Yes** | **Yes** | The heart of your app: graphs, tools, prompt templates, tests, and pure domain helpers. |
| `config/application.yaml` | <span class="wf-badge wf-badge--scaffold">wayfoundry new</span> | App setup | **Yes** | **Yes** | Required root configuration (`application_id`, `durability`, limits, provider endpoints). |
| `config/models.yaml`, `policies.yaml`, `environments/` | <span class="wf-badge wf-badge--author">You</span> (optional) | When needed | **Yes** | **Yes** | Optional AI model profiles, authorization/approval policies, and environment overlays. |
| `internal/wayfoundrygen/` | <span class="wf-badge wf-badge--generated">wayfoundry compile</span> | Compile / dev time | **No!** | **Yes** | Auto-generated registry, manifest, contract schemas, source map, and typed Go bindings. |
| `internal/adapters/` | <span class="wf-badge wf-badge--author">You</span> (optional) | When wiring external tools | **Yes** | **Yes** | Concrete implementations of tool `Adapter` interfaces (HTTP clients, database drivers, SDKs). |
| `internal/modelproviders/` | <span class="wf-badge wf-badge--author">You</span> (optional) | Custom LLM providers only | **Yes** | **Yes** | Custom AI provider adapters if you go beyond built-in drivers (like Ollama). |
| `cmd/<service>/main.go` | <span class="wf-badge wf-badge--scaffold">wayfoundry new</span> | App setup | **Yes** | **Yes** | Entrypoint for compiling and deploying your own Go service binary. Not required just to run via `wayfoundry run`. |
| `testdata/wayfoundry/` | <span class="wf-badge wf-badge--author">You</span> / `--update-golden` | Testing | Rarely | **Yes** | Test fixtures and reviewed golden manifest/diagram snapshots. |
| `var/wayfoundry/` | <span class="wf-badge wf-badge--runtime">Runtime</span> / `destroy` | Run time (`L2`) | **No!** | **No** (`.gitignore`) | Local SQLite database, staged run artifacts, and quarantined definitions. |

!!! note "Start Minimal — Add Folders Only When You Need Them"
    A brand-new or simple Wayfoundry project does not need `internal/adapters/`, `internal/modelproviders/`, `config/models.yaml`, `config/policies.yaml`, `testdata/`, or even `cmd/`. Look at [Deterministic Hello World](../examples/hello-world/README.md): the author only wrote `go.mod`, `config/application.yaml`, and one graph folder under `app/tasks/greet/v1/`. Everything else is created automatically when you compile or run!

---

## 3. Inside `app/` — Where You Spend 90% of Your Time

`app/` is the **semantic source tree** of your Wayfoundry application. Every subdirectory under `app/` has a fixed meaning that the compiler recognizes statically. You never register graphs or tools in a separate central list — placing a package in the right folder under `app/` *is* its registration.

### 3.1 Graph Packages: `app/orchestrators/`, `app/contexts/`, and `app/tasks/`

Every workflow graph lives in a versioned directory matching its category:

- `app/orchestrators/<snake_name>/v<major>/` — **Orchestrators** (`flow.Orchestrator`). Coordinate child Context Graphs and Task Graphs; cannot call tools directly.
- `app/contexts/<snake_name>/v<major>/` — **Context Graphs** (`flow.ContextGraph`). Read, search, and prepare information; can call other Context Graphs and `pure`/`read` tools only.
- `app/tasks/<snake_name>/v<major>/` — **Task Graphs** (`flow.Task`). Perform one bounded unit of real-world work; can call Context Graphs and any declared tool allowed by policy.

To create a new graph package with all starter files already wired up, run:

=== "Bash"

    ```bash
    wayfoundry generate graph task resolve_issue --major 1
    ```

=== "PowerShell"

    ```powershell
    wayfoundry generate graph task resolve_issue --major 1
    ```

Inside each graph directory, every file has one clear job:

| File | Required? | Purpose |
| --- | --- | --- |
| `contract.go` | **Required** | Declares your graph's `Input`, `State`, and `Output` Go structs (plus any supporting contract types). Embed `Input` inside `State` to skip writing an initializer. |
| `graph.go` | **Required** | Reserved strictly for `var Graph = flow.<Category>[Input, State, Output](...)` and static helper constants/declarations. No handler bodies, mutable globals, or `init()` functions belong here. |
| `nodes.go` | **Required** (unless split into `node_*.go`) | Holds all your step functions (`func Step(ctx flow.NodeContext, state State) (State, error)`), router functions, joiners, and finish projections. |
| `node_<step>.go` | Optional | When a step grows large, move it out of `nodes.go` into its own file named `node_<lower_snake>.go` without changing anything in `graph.go`. |
| `prompt_<step>.md.tmpl` | Required only for AI model steps | Prompt template file paired with a step that calls `model.Structured[...]`. Every `{{ view.<field> }}` placeholder is checked against your `View` struct at compile time. |
| `graph_test.go` | Optional in dev; **required for `--release`** | Standard Go tests exercising your routing branches, terminal outcomes, and limits. |

### 3.2 Tool Packages: `app/tools/<namespace>/<name>/v<major>/`

Every external capability (talking to GitHub, querying a database, sending a notification) lives under `app/tools/` grouped by a logical **namespace** and **tool name**:

=== "Bash"

    ```bash
    wayfoundry generate tool github get_issue --effect read --major 1
    ```

=== "PowerShell"

    ```powershell
    wayfoundry generate tool github get_issue --effect read --major 1
    ```

This creates `app/tools/github/get_issue/v1/` with:

| File | Required? | Purpose |
| --- | --- | --- |
| `contract.go` | **Required** | Defines the tool's narrow `Input` and `Output` structs. |
| `tool.go` | **Required** | Declares `var Tool = tool.<Effect>[Input, Output](...)`, the `Run` handler, optional preview/reconcile functions, and (for effectful tools) the `Adapter` interface. |
| `adapter.go` | Optional | Lets you split the `Adapter` interface out of `tool.go` if you prefer a dedicated file. Pure tools (`tool.Pure`) have no `Adapter` interface. |
| `tool_test.go` | Optional in dev; **required for `--release`** | Tests covering input/output contracts, normalized scopes, outcomes (`OK`, `Empty`, `Fail`, `Unknown`), redaction, and previews. |

!!! tip "Keep Real SDK Clients Out of `app/tools/`"
    Notice the clean separation: `app/tools/` defines the **contract, rules, and `Adapter` interface** (with no credentials or third-party HTTP setup). Your concrete SDK implementation lives in `internal/adapters/`, so tests can swap in a fake adapter in one line.

### 3.3 Shared External-System Targets: `app/targets/<name>/`

When several tools talk to the same external system (such as Stripe, GitHub, or an internal ledger), declare that system's baseline consistency and idempotency capabilities **once** under `app/targets/<name>/target.go`:

=== "Bash"

    ```bash
    wayfoundry generate target stripe --consistency strong --idempotency
    ```

=== "PowerShell"

    ```powershell
    wayfoundry generate target stripe --consistency strong --idempotency
    ```

Individual tools import that target profile and pass it to `tool.Target(stripe.Target, ...)`, inheriting the shared guarantees and overriding only fields that differ for a specific endpoint (for example, overriding one endpoint to `tool.EventualConsistency(...)` or `tool.NoIdempotencyKeys()`). Because `app/targets/` is optional, small applications can also declare `tool.Target(...)` inline on a single tool.

### 3.4 Pure Domain Helpers: `app/core/<domain>/`

`app/core/` is an optional home for ordinary, **deterministic Go helper packages** — string normalization, scoring formulas, parsers, domain calculations — that you want to share across multiple graphs or tools.

Because `app/core/` is pure business logic, the compiler enforces strict hygiene: packages in `app/core/` cannot import workflow runtimes, `internal/wayfoundrygen`, persistence, AI providers, `os.Getenv`, `time.Now()`, or mutable globals. All inputs are passed in explicitly as function arguments.

---

## 4. Inside `config/` — Settings, Models, and Policies

The `config/` directory separates environment-specific deployment choices from your Go workflow code.

| File | Required? | Who Creates It? | Purpose |
| --- | --- | --- | --- |
| `config/application.yaml` | **Required** | `wayfoundry new` | Sets `schema_version`, `application_id`, `runtime_spec_version`, `durability` (`L1` or `L2`), optional `limits`, `storage`, `adapters`, and `model_providers`. |
| `config/models.yaml` | Optional (required if any graph declares `flow.Models`) | You | Maps logical model profile names (like `assistant` or `evidence_ranker`) to concrete providers, models, temperature, token ceilings, and timeouts. |
| `config/policies.yaml` | Optional in `development`/`test`; **required in `production`** | You | Defines fail-closed authorization grants (`authorization.grants`) and human approval rules (`approval.rules`) scoped by principal class, graph, tool, effect, and resource scope. |
| `config/environments/<env>.yaml` | Optional | You | Environment-specific overrides (e.g., `development.yaml`, `test.yaml`, `production.yaml`, or custom lower-snake names like `staging.yaml`). |

Wayfoundry parses a strict, closed YAML subset: unknown keys, duplicate keys, YAML anchors/aliases, and raw plaintext secrets are rejected immediately before startup. See [Configuring Wayfoundry Applications](configuration.md) for full details and examples.

---

## 5. Inside `internal/` — Auto-Generated Wiring vs. Your Private Adapters

This is the directory that surprises newcomers most often, because `internal/` holds **one fully auto-generated folder** alongside **two optional hand-written folders**.

### 5.1 `internal/wayfoundrygen/` (Automatically Created During Development)

**You never create `internal/wayfoundrygen/` yourself, and you never hand-edit any file inside it.**

Whenever you run `wayfoundry compile` during development (or after scaffolding a new graph or tool), the Wayfoundry compiler stages a brand-new set of files beside `internal/wayfoundrygen/` and swaps the directory into place **atomically**. If compilation fails partway through, your previous valid `internal/wayfoundrygen/` stays untouched.

Here is every file `wayfoundry compile` automatically generates inside `internal/wayfoundrygen/`:

| Generated File | What It Is | Why It Exists |
| --- | --- | --- |
| `registry.gen.go` | Generated Go package exposing `wayfoundrygen.Registry(adapters, providers)` | Wires all discovered graphs, tools, contracts, and source/definition digests together in plain, compiled Go — zero reflection, zero `init()` magic. |
| `contracts.gen.go` | Generated Go contract schema bindings | Embeds canonical JSON Schema 2020-12 definitions derived from your `contract.go` structs for runtime validation. |
| `manifest.gen.json` | Canonical compiled workflow map | Lists every graph, node, edge, parallel group, collection, loop, tool, effect, scope template, contract, and digest. Read by `wayfoundry graph`, `wayfoundry manifest`, and the Run Viewer. |
| `source_map.gen.json` | Symbol-to-source-location map | Links every compiled graph, node, edge, and tool ID back to its exact Go file path and line numbers for diagnostics and visual inspection. |
| `bindings/<category>/<name>/v<N>/binding.gen.go` | Typed Go reference package (exports `V1`, etc.) | Whenever one graph calls a child graph (`flow.Call(..., child.V1)`) or tool (`flow.Uses(mytool.V1)`), it imports this generated binding instead of importing the target implementation package directly. |

!!! warning "Do Not Hand-Edit — Do Commit to Git"
    - **Never edit files inside `internal/wayfoundrygen/`:** your edits will be overwritten on the next `wayfoundry compile` and rejected by `wayfoundry check`.
    - **Do commit `internal/wayfoundrygen/` to Git:** Wayfoundry treats generated Go and `manifest.gen.json` as committed build artifacts (`WF-CONFORMANCE-007`). In CI and before releases, `wayfoundry check --release` recompiles in memory and fails with exit code `4` if committed generated files drifted out of sync with `app/` or `config/`.

### 5.2 `internal/adapters/` (Optional, Hand-Written)

You only create `internal/adapters/` when your application has effectful tools (`read`, `write`, `communicate`, `destroy`) that need concrete implementations talking to real outside services (such as a GitHub REST client, Postgres driver, or Slack webhook sender).

A conventional layout mirrors your tool paths:

```text
internal/adapters/github/get_issue/v1/adapter.go
```

Keeping concrete adapters under `internal/adapters/` guarantees that:

- Graph packages in `app/` can never accidentally import real SDK clients or credentials directly (enforced by compiler call-graph analysis).
- Your `cmd/<service>/main.go` wires concrete adapters into `wayfoundrygen.Registry(adapters, providers)` in one explicit place at startup.

### 5.3 `internal/modelproviders/` (Optional, Hand-Written)

For built-in drivers such as `ollama`, you only declare connection settings in `config/application.yaml` — you do not need to write any Go provider code. Create `internal/modelproviders/` only when integrating a custom AI model client that implements Wayfoundry's provider interface.

---

## 6. Other Top-Level Directories (`cmd/`, `var/`, `testdata/`)

### 6.1 `cmd/<service>/main.go`

`wayfoundry new` creates a starter `cmd/<app_id>/main.go` for you.

- **During local development and CLI runs:** You do **not** even need to edit `cmd/` to run your workflows. `wayfoundry run <graph_id> --input input.json --wait` automatically builds and executes a temporary runner against your compiled `internal/wayfoundrygen/` registry.
- **When shipping your own binary or HTTP/gRPC server:** Edit `cmd/<service>/main.go` to pass your real adapters and model providers into `wayfoundrygen.Registry(adapters, providers)` and embed the Wayfoundry runtime directly in your Go service.

### 6.2 `var/wayfoundry/` (Automatically Created at Runtime)

You never create `var/wayfoundry/` by hand, and you should **add `var/` (or `var/wayfoundry/`) to `.gitignore`**. Wayfoundry creates it automatically whenever:

- An `L2` run executes with the default storage settings:
  - `var/wayfoundry/runtime.db` (plus SQLite `-wal` / `-shm` sidecar files) stores runs, events, checkpoints, approvals, and tool operation logs.
  - `var/wayfoundry/artifacts/` stores content-addressed run-owned artifacts written via `artifact.CommitJSON` or `artifact.CommitBytes`.
- You run `wayfoundry destroy <dir> --yes`:
  - `var/wayfoundry/quarantine/` receives the moved definition directory so removals remain safely reversible.

### 6.3 `testdata/wayfoundry/` (Optional)

Used for reviewed test fixtures (`testdata/wayfoundry/fixtures/`) and golden manifest or diagram snapshots (`testdata/wayfoundry/golden/`). Golden snapshots are never silently overwritten during ordinary `go test` runs — they update only when you intentionally request a snapshot refresh.

---

## 7. How Paths Turn into Durable Identities

Wayfoundry derives every durable ID mechanically from your `application_id` in `config/application.yaml` and the directory path under `app/` — converting `snake_case` Go folder names into canonical `kebab-case` runtime IDs:

| Directory Path | Compiled Runtime ID (`application_id: acme`) |
| --- | --- |
| `app/orchestrators/issue_triage/v1/` | `acme/orchestrator/issue-triage/v1` |
| `app/contexts/evidence_search/v1/` | `acme/context/evidence-search/v1` |
| `app/tasks/resolve_issue/v1/` | `acme/task/resolve-issue/v1` |
| `app/targets/stripe/` | `acme/target/stripe` |
| `app/tools/github/get_issue/v1/` | `acme/tool/github/get-issue/v1` |

!!! warning "Moving or Renaming a Directory Changes Its Durable Identity"
    Because a definition's path determines its durable ID, moving `app/tasks/resolve_issue/v1/` to `app/tasks/resolve_report/v1/` changes the graph ID from `acme/task/resolve-issue/v1` to `acme/task/resolve-report/v1`. Existing paused `L2` checkpoints for the old ID will not resume against the new path without an explicit migration. By contrast, changing your Go module path in `go.mod` never changes runtime IDs.

---

## 8. Lifecycle Timeline: Which Command Touches Which Folder?

| Step | Command You Run | Directories Created or Updated |
| --- | --- | --- |
| **1. Create app** | `wayfoundry new acme ./my-app` | Creates `go.mod`, `config/application.yaml`, `cmd/acme/main.go`. |
| **2. Scaffold graph, tool, or target** | `wayfoundry generate graph task greet --major 1` (or `generate tool` / `generate target`) | Creates `app/tasks/greet/v1/...`, `app/tools/...`, or `app/targets/<name>/target.go`. |
| **3. Compile during dev** | `wayfoundry compile` | **Creates / atomically replaces `internal/wayfoundrygen/`** (registry, contracts, manifest, source map, bindings). |
| **4. Verify cleanliness** | `wayfoundry check --release` | Read-only check; verifies zero errors and zero drift in `internal/wayfoundrygen/`. |
| **5. Execute a run (`L2`)** | `wayfoundry run acme/task/greet/v1 --input input.json --wait` | **Creates / updates `var/wayfoundry/runtime.db`** and `var/wayfoundry/artifacts/`. |
| **6. Remove a definition** | `wayfoundry destroy app/tasks/greet/v1 --yes` | Moves the directory into `var/wayfoundry/quarantine/` (reversible). |

---

## 9. Compiler Boundaries and What Can Fail

To guarantee that every dependency and side effect is statically visible in the manifest, the compiler enforces strict architectural rules and stops with deterministic, platform-independent diagnostics if any check fails:

- **Misplaced definitions or symlinks:** Placing a graph outside `app/{orchestrators,contexts,tasks}/<name>/v<N>/`, using symbolic links to escape the repository root, or mismatching the folder and constructor (e.g., `flow.Task` inside `app/contexts/`) fails compilation.
- **Forbidden imports:** Graphs may only call peer graphs and tools through `internal/wayfoundrygen/bindings/...` — never by directly importing another graph package or `internal/adapters/`. Packages in `app/core/` cannot import workflow internals, clocks, environment variables, or I/O adapters.
- **No dynamic registration:** Using `init()`, reflection, mutable globals, or function-valued topology inside `app/` is rejected statically.
- **Offline locked builds:** Compilation runs completely offline against your locked `go.mod` / `go.sum` graph — it never silently downloads dependencies.
- **Stale generated files:** Editing files in `app/` or `config/` without re-running `wayfoundry compile` causes `wayfoundry check` (and startup digest checks) to fail with `WF-GENERATOR-006`.
- **Missing startup wiring:** Forgetting to supply a required tool adapter or model provider to `wayfoundrygen.Registry(adapters, providers)` fails cleanly at startup before any run is accepted.

---

## 10. Specification Reference and Next Steps

- **Normative specifications:** [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md) (`WF-CONVENTION-*`, `WF-NAME-*`, `WF-FILE-*`, `WF-COMPILER-*`, `WF-GENERATOR-*`), [Authoring API](../reference/specification/AUTHORING_API.md) (`WF-AUTHOR-*`), and [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-GO-*`, `WF-GRAPH-*`).
- **Requirement evidence:** [Application Layout requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-application-layout) in the Requirement Evidence Catalog.
- **Continue reading:** Build a complete runnable graph step by step in [Your First Graph](first-graph.md), or wire up an external service in [Your First Tool](first-tool.md).
