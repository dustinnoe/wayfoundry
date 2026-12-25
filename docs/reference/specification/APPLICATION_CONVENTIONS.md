---
title: Application conventions
status: alpha
audience: application and runtime implementer
normative: true
requirements:
  - WF-CONVENTION-001
  - WF-NAME-001
  - WF-COMPILER-001
---

# Application conventions

## 1. Purpose

This document defines the opinionated, Rails-like application layout that lets Wayfoundry replace registration boilerplate with predictable directories, names, and typed Go declarations. It is normative for Wayfoundry 0.1 and uses the rules in the [runtime specification](WAYFOUNDRY_RUNTIME_SPECIFICATION.md) and exact signatures in the [Authoring API](AUTHORING_API.md).

- <a id="wf-convention-001"></a> **WF-CONVENTION-001:** A conforming application MUST use the directory and file conventions in this document. The compiler MUST reject misplaced definitions instead of silently discovering them.
- <a id="wf-convention-002"></a> **WF-CONVENTION-002:** A conventional path is semantic input. Moving a definition can change its canonical ID and is therefore subject to compatibility rules.
- <a id="wf-convention-003"></a> **WF-CONVENTION-003:** There is no configuration escape hatch for changing category directories, definition file names, version-directory syntax, or generated registry location in 0.1.

## 2. Canonical application tree

A minimal graph package is just three files (`graph.go`, `contract.go`, `nodes.go`) plus `graph_test.go` for release checking:

```text
<repository>/
├── go.mod
├── go.sum
├── app/
│   ├── orchestrators/
│   │   └── <name>/
│   │       └── v1/
│   │           ├── graph.go
│   │           ├── contract.go
│   │           ├── nodes.go            # default home for handlers (optional split into node_<name>.go)
│   │           ├── prompt_<node>.md.tmpl  # only when a model node exists
│   │           └── graph_test.go
│   ├── tasks/
│   │   └── <name>/v1/
│   │       ├── graph.go
│   │       ├── contract.go
│   │       ├── nodes.go
│   │       ├── prompt_<node>.md.tmpl
│   │       └── graph_test.go
│   ├── contexts/
│   │   └── <name>/v1/
│   │       ├── graph.go
│   │       ├── contract.go
│   │       ├── nodes.go
│   │       ├── prompt_<node>.md.tmpl
│   │       └── graph_test.go
│   ├── targets/                        # optional reusable external-system target profiles
│   │   └── <name>/
│   │       └── target.go               # var Target = tool.DefineTarget(...)
│   ├── tools/
│   │   └── <namespace>/
│   │       └── <name>/v1/
│   │           ├── tool.go
│   │           ├── contract.go
│   │           ├── adapter.go          # optional (Adapter interface may live in tool.go or adapter.go)
│   │           └── tool_test.go
│   └── core/
│       └── <domain>/
│           ├── *.go
│           └── *_test.go
├── config/
│   ├── application.yaml                # required
│   ├── models.yaml                     # optional (required only when graphs use flow.Models)
│   ├── policies.yaml                   # optional in development/test (required in production)
│   └── environments/
│       └── <env>.yaml                  # optional
├── internal/
│   ├── adapters/                       # optional conventional home for external tool clients
│   ├── modelproviders/                 # optional conventional home for model provider clients
│   └── wayfoundrygen/
│       ├── registry.gen.go
│       ├── contracts.gen.go
│       ├── manifest.gen.json
│       ├── source_map.gen.json
│       └── bindings/
│           ├── orchestrators/<name>/v1/binding.gen.go
│           ├── tasks/<name>/v1/binding.gen.go
│           ├── contexts/<name>/v1/binding.gen.go
│           └── tools/<namespace>/<name>/v1/binding.gen.go
├── testdata/
│   └── wayfoundry/
│       ├── fixtures/
│       └── golden/
└── cmd/
    └── <service>/
        └── main.go
```

- <a id="wf-convention-004"></a> **WF-CONVENTION-004:** Each graph package MUST contain `graph.go`, `contract.go`, and at least one handler file (`nodes.go` by default; authors MAY optionally split large handlers into `node_<name>.go` or other non-test `.go` files in the same package). Model nodes require adjacent `prompt_<node>.md.tmpl` files. Release checking requires `graph_test.go`.
- <a id="wf-convention-005"></a> **WF-CONVENTION-005:** Each tool package MUST contain `tool.go` and `contract.go` (plus `tool_test.go` for release checking). A non-`Pure` tool that calls an external system MAY declare an exported `Adapter` interface in `tool.go` or `adapter.go`; a `Pure` tool MUST NOT declare or acquire an adapter.
- <a id="wf-convention-006"></a> **WF-CONVENTION-006:** Reusable domain logic belongs under `app/core`; it MUST NOT depend on graphs, `flow`, `tool`, models, provider SDKs, generated registries, persistence/runtime adapters, network or database clients, filesystem/process/environment access, ambient clock or randomness, mutable package state, or `init` side effects.
- <a id="wf-convention-007"></a> **WF-CONVENTION-007:** Runtime bootstrap code belongs under `cmd`. Concrete external tool adapters and model providers MAY live under `internal/adapters` and `internal/modelproviders` and be wired into `wayfoundrygen.Registry` by trusted bootstrap. Bootstrap and concrete implementations MUST NOT declare graphs, nodes, or tools. Graph packages import tools and child graphs only through generated bindings.
- <a id="wf-convention-008"></a> **WF-CONVENTION-008:** A symlink or filesystem alias MUST NOT be used to create a semantic definition path. The compiler resolves and verifies that each definition is physically inside the repository root.

## 3. Names and derived identifiers

### 3.1 Lexical rules

- <a id="wf-name-001"></a> **WF-NAME-001:** `config/application.yaml` MUST declare `application_id` as a lowercase snake-case slug matching `^[a-z][a-z0-9]*(?:_[a-z0-9]+)*$`, from 1 through 63 characters; labels are separate fields.
- <a id="wf-name-002"></a> **WF-NAME-002:** Source graph names, tool namespaces, tool names, node names, route keys, and domain directories MUST be lower snake case matching `^[a-z][a-z0-9_]*$` and MUST NOT contain consecutive or trailing underscores.
- <a id="wf-name-003"></a> **WF-NAME-003:** A version directory is exactly `v<major>`, where `<major>` is a base-10 integer from 1 through 65535 without leading zeroes.
- <a id="wf-name-004"></a> **WF-NAME-004:** Go package names equal the final non-version name segment with underscores removed only when Go syntax requires it. Package name is not an identifier input.
- <a id="wf-name-005"></a> **WF-NAME-005:** Reserved segments are `wayfoundry`, `internal`, `generated`, `system`, `default`, `unknown`, and `none`; application definitions MUST NOT use them as graph, namespace, tool, node, or route names.
- <a id="wf-name-006"></a> **WF-NAME-006:** Definition names are case-sensitive in source validation but canonical names are lower-case only. Case-folding collisions are compile errors on every operating system.

### 3.2 ID derivation

Given `application_id: acme`:

| Path | Derived definition ID |
|---|---|
| `app/orchestrators/resolve_ticket/v1` | `acme/orchestrator/resolve-ticket/v1` |
| `app/tasks/triage_issue/v2` | `acme/task/triage-issue/v2` |
| `app/contexts/load_customer/v1` | `acme/context/load-customer/v1` |
| `app/tools/github/create_issue/v1` | `acme/tool/github/create-issue/v1` |

- <a id="wf-name-007"></a> **WF-NAME-007:** A node identifier is `<graph_id>#<node_name>`, where `<node_name>` is mechanically derived as lower snake case from the exported Go handler symbol (for example, `LoadCustomer` becomes `load_customer`), regardless of whether the function lives in `nodes.go` or a split file such as `node_load_customer.go`.
- <a id="wf-name-008"></a> **WF-NAME-008:** Handler symbols MUST be exported UpperCamelCase identifiers whose lower-snake conversion is reversible and unique within the graph package.
- <a id="wf-name-009"></a> **WF-NAME-009:** Edge IDs MUST be compiler-derived from source and destination node names, with collision suffixes assigned in source declaration order.
- <a id="wf-name-010"></a> **WF-NAME-010:** A definition directory MUST NOT contain two declarations that map to the same canonical name, even when Go permits distinct symbols.
- <a id="wf-name-011"></a> **WF-NAME-011:** Renaming or moving a graph, tool, or node changes its ID. A node rename within a major is incompatible with resuming runs that reference the old ID.
- <a id="wf-name-012"></a> **WF-NAME-012:** Every graph name, tool namespace, and tool name source segment becomes a lower-kebab definition-ID segment by replacing every underscore with `-`. Node IDs remain lower snake so exported handler symbols and `<graph_id>#<node>` map directly.

## 4. Application identity and runtime profile

`config/application.yaml` is the single required configuration root:

```yaml
schema_version: "0.1.0-alpha"
application_id: acme
runtime_spec_version: "0.1.0-alpha"
durability: L2
```

- <a id="wf-convention-009"></a> **WF-CONVENTION-009:** `schema_version`, `application_id`, and `runtime_spec_version` are required in `config/application.yaml`; `durability` defaults to `L2` when omitted. Unknown fields are errors.
- <a id="wf-convention-010"></a> **WF-CONVENTION-010:** `application_id` is the sole configured definition-ID prefix. The Go module path in `go.mod` is not a Wayfoundry ID and is not repeated in Wayfoundry configuration.
- <a id="wf-convention-011"></a> **WF-CONVENTION-011:** `runtime_spec_version` MUST be `0.1.0-alpha`; `durability` is `L1` or `L2`.
- <a id="wf-convention-012"></a> **WF-CONVENTION-012:** Generated output is fixed at `internal/wayfoundrygen` in 0.1 and has no configuration key.
- <a id="wf-convention-013"></a> **WF-CONVENTION-013:** YAML duplicate keys, anchors, aliases, merge keys, custom tags, and implicit non-string scalar coercion are forbidden in all Wayfoundry configuration files.

## 5. Graph package contract

### 5.1 `graph.go`

`graph.go` contains package documentation and one package-level `Graph` declaration:

```go
// Process one item and project a validated result.
var Graph = flow.Task[Input, State, Output](
    flow.Chain(Prepare, flow.Finish(Present)),
)
```

- <a id="wf-file-001"></a> **WF-FILE-001:** `graph.go` MAY contain imports, package documentation, same-file scalar `const` declarations permitted by `WF-DSL-005`, the `Graph` declaration, and compile-time interface assertions. It MUST NOT contain handler implementations, mutable variables, initialization functions, or unrelated declarations.
- <a id="wf-file-002"></a> **WF-FILE-002:** The constructor category MUST agree with the category directory. A mismatch is a compile error.
- <a id="wf-file-003"></a> **WF-FILE-003:** A standard Go doc comment on `Graph` populates the manifest `description` for documentation and inspection. Doc comments are plain prose—they are NOT subject to sentence-count regex validation and MUST NOT enter `definition_digest`.
- <a id="wf-file-004"></a> **WF-FILE-004:** A graph declaration MUST use only the restricted static grammar in `WF-DSL-005`. The compiler does not execute `graph.go` to learn topology.
- <a id="wf-file-005"></a> **WF-FILE-005:** Graph packages MUST import child graphs and tools only through their generated packages below `internal/wayfoundrygen/bindings`, never through the child/tool implementation package. Each generated binding exports `Input` and `Output` type aliases and one `V<major>` typed reference.

### 5.2 `contract.go`

```go
package triageissue

type Input struct {
    Repository  string `json:"repository" validate:"required,resource_name"`
    IssueNumber int    `json:"issue_number" validate:"gte=1"`
}

type State struct {
    Input
    Issue    *Issue    `json:"issue,omitempty"`
    Decision *Decision `json:"decision,omitempty"`
}

type Output struct {
    Decision Decision `json:"decision"`
}
```

- <a id="wf-file-006"></a> **WF-FILE-006:** `contract.go` MUST declare `Input`, `State`, and `Output` and MAY declare types reachable from those contracts. It MUST NOT contain handler logic, I/O, provider types, or graph topology.
- <a id="wf-file-007"></a> **WF-FILE-007:** JSON field names MUST be explicit lower snake case. `State` MAY embed `Input` directly (`type State struct { Input; ... }`), in which case the compiler flattens `Input`'s fields into `State`'s JSON Schema and rejects colliding field names. Other anonymous embeddings, `json:"-"`, conflicting names, and custom JSON marshalers are forbidden in persisted contracts.
- <a id="wf-file-008"></a> **WF-FILE-008:** Supported scalar schema types are `string`, `bool`, `int`, `int8` through `int64`, `uint`, `uint8` through `uint32`, finite `float64`, `time.Time`, `time.Duration`, `artifact.Ref`, optional semantic wrappers (`wayfoundry.URI`, `wayfoundry.UUID`, `wayfoundry.Decimal`, `wayfoundry.Option[T]`), and named string enums. `uint64`, `float32`, byte slices, `any`, functions, channels, unsafe pointers, and complex numbers are forbidden. Integers MUST remain inside the I-JSON/RFC-8785 interoperable range `-(2^53-1)..(2^53-1)`.
- <a id="wf-file-009"></a> **WF-FILE-009:** Standard Go `time.Time` and `time.Duration` are supported directly in contracts and serialize canonically through the generated Wayfoundry codec (UTC RFC 3339 with `Z` and no trailing fractional zeroes for `time.Time`; positive `ms`/`s`/`m`/`h` strings for `time.Duration`). Optional semantic wrappers `wayfoundry.URI`, `wayfoundry.UUID`, and `wayfoundry.Decimal` enforce canonical string encodings when strict validation is needed.
- <a id="wf-file-010"></a> **WF-FILE-010:** Supported `validate` directives are `omitempty`, `required`, `min=N`, `max=N`, `gte=N`, `lte=N`, and `resource_name`, comma-separated in any order. Plain `string` fields automatically inherit the opinionated default bound `max=4096` Unicode scalars, and slices/maps automatically inherit `max=256` items/entries unless explicitly overridden with `max=N` (within profile ceilings). Nested structs and collection elements validate recursively from their Go type. Repeated, inapplicable, contradictory, or unknown directives are compile errors.

The directives map to JSON Schema draft 2020-12 as follows:

| Directive | Allowed field | Meaning and projection |
|---|---|---|
| `omitempty` | Pointer or `wayfoundry.Option[T]` only | Must agree with JSON `omitempty`. Absence is allowed; explicit JSON `null` is rejected. |
| `required` | String, slice, or map | Value is nonempty (`minLength`, `minItems`, or `minProperties: 1`). |
| `min=N`, `max=N` | String, slice, or map | Inclusive Unicode-scalar count for strings, item count for slices, property count for maps. Overrides default bounds (`4096` for strings, `256` for collections). |
| `gte=N`, `lte=N` | Integer or finite `float64` | Inclusive numeric bounds (`minimum` or `maximum`). |
| `resource_name` | String | NFC-normalized ASCII `owner/name` or one segment (`[A-Za-z0-9][A-Za-z0-9._-]{0,126}`), supplying `max=255`. |

A JSON tag is `json:"<lower_snake>"` for a required field or `json:"<lower_snake>,omitempty"` for an optional pointer/`Option`. Requiredness is structural and never inferred from a zero value. For a required slice or map field, the generated codec canonically encodes Go `nil` as an empty JSON array or object and rejects external JSON `null`.

A named string enum is declared as `type <Name> string` plus package-level typed constants in `contract.go` with nonempty string literals. The generated JSON Schema `enum` contains the unique literals in UTF-8 byte order.

### 5.3 Handler files (`nodes.go` and optional splits)

```go
package triageissue

// LoadIssue loads the issue declared by State.
func LoadIssue(ctx flow.NodeContext, state State) (State, error) {
    result := tool.Call(ctx, getissue.V1, getissue.Input{
        Repository: state.Repository,
        Number:     state.IssueNumber,
    })
    if result.Status() != tool.StatusOK {
        return state, result.Err()
    }
    output, _ := result.Output()
    state.Issue = &output
    return state, nil
}
```

- <a id="wf-file-011"></a> **WF-FILE-011:** Graph handlers live in `nodes.go` by default and MAY optionally be split into `node_<node>.go` or other non-test `.go` files in the graph package. Standard Go doc comments populate manifest node descriptions without rigid regex validation or digest coupling. Model handlers declare their prompt-view and response structs (`V` and `O`) in the package, and deterministic helper functions MAY live beside handlers in the package.
- <a id="wf-file-012"></a> **WF-FILE-012:** A handler MUST access tools, models, artifacts, clock, randomness, and child calls only through the typed capabilities on its context. Direct environment/config-file reads and service-location through a context are forbidden.
- <a id="wf-file-013"></a> **WF-FILE-013:** Direct imports of network clients, database drivers, operating-system execution, filesystem mutation, environment access, and provider SDKs are forbidden in graph packages.
- <a id="wf-file-014"></a> **WF-FILE-014:** A handler's declared kind is inferred from its typed signature and use in the graph. A symbol MUST NOT serve as more than one node kind in the same graph major.
- <a id="wf-file-015"></a> **WF-FILE-015:** The compiler MUST report source file, line, column, graph ID, and requirement ID for convention violations.

### 5.4 Prompt files

- <a id="wf-file-016"></a> **WF-FILE-016:** A model handler named `Classify` uses `prompt_classify.md.tmpl`; the mapping is exact and case-normalized.
- <a id="wf-file-017"></a> **WF-FILE-017:** Prompt templates use the restricted Wayfoundry template language: variable interpolation, conditionals over booleans/enums, and bounded iteration over contract collections. Function calls, file inclusion, environment access, and arbitrary code execution are forbidden.
- <a id="wf-file-018"></a> **WF-FILE-018:** Every template variable MUST resolve to a field in the node's declared prompt view struct. Missing fields are compile errors.
- <a id="wf-file-019"></a> **WF-FILE-019:** Template source must be UTF-8 with LF normalization. The normalized bytes are included in `definition_digest`.

The 0.1 template tags are `{{ view.<field_path> }}` (flexible internal whitespace such as `{{view.title}}` is allowed), `{{#if view.<boolean_path>}}`, `{{#if view.<enum_path> == "<declared_enum_literal>"}}`, optional `{{else}}`, `{{/if}}`, `{{#each view.<collection_path> as <item>}}`, `{{ <item>.<field_path> }}`, and `{{/each}}`. String fields interpolate as **plain UTF-8 text** (never wrapped in extra JSON quotes); booleans and numbers interpolate as their canonical string text; absent optional values interpolate as empty text. Nested blocks are bounded to 16 levels and rendered output must fit the prompt-byte ceiling.

## 6. Tool package contract

### 6.1 `tool.go`

```go
package createissue

// Adapter is the optional external client interface wired at bootstrap.
type Adapter interface {
    Create(tool.Context, Input) (Output, *tool.AdapterError)
}

// Create at most one issue in the normalized repository scope.
var Tool = tool.Write[Input, Output](
    Run,
    tool.Scope("github:repository/{repository}/issues"),
    tool.Idempotency(func(in Input) string {
        return in.Repository + ":" + in.RequestID
    }),
)

func Run(ctx tool.Context, input Input) tool.Outcome[Output] {
    out, problem := tool.Adapter[Adapter](ctx).Create(ctx, input)
    if problem != nil {
        if problem.Completion() == tool.CompletionUnknown {
            return tool.Unknown[Output](problem.Failure())
        }
        return tool.Fail[Output](problem.Failure())
    }
    return tool.OK(out)
}
```

- <a id="wf-file-020"></a> **WF-FILE-020:** `tool.go` MUST declare one package-level variable named `Tool`, initialized by the constructor matching the declared effect. A standard Go doc comment populates the manifest `description` and does not enter `definition_digest`.
- <a id="wf-file-021"></a> **WF-FILE-021:** The resource-scope template is required and supplied as a direct string literal or same-`tool.go` scalar constant. Placeholders MUST name scalar `Input` fields and MUST be percent-encoded and normalized by the runtime before policy evaluation.
- <a id="wf-file-022"></a> **WF-FILE-022:** `Run` MUST be the only effect handler. Helpers MAY exist in the package but MUST NOT expose additional ungoverned effect entry points.
- <a id="wf-file-023"></a> **WF-FILE-023:** `tool.Pure` MUST NOT accept secret capabilities or import effectful adapters. `tool.Read` MUST receive read-only adapter capabilities. The other constructors receive only capabilities authorized for the normalized scope.
- <a id="wf-file-024"></a> **WF-FILE-024:** A `write`, `communicate`, or `destroy` tool MAY declare `tool.Target(...)` (optionally referencing a shared `app/targets/<name>.Target` with field-level overrides) or at most one legacy shorthand (`tool.Idempotency`, `tool.Reconcile`, or `tool.NeverAutoRetry`); absence defaults to `tool.NeverAutoRetry`.
- <a id="wf-file-025"></a> **WF-FILE-025:** A `destroy` or `communicate` tool MUST declare `tool.Preview`, which returns a bounded, redacted target/destination summary used by approval. A `write` MAY declare a richer preview; otherwise the runtime uses the fixed safe metadata preview in `WF-AUTHOR-037`.

### 6.2 `contract.go`

- <a id="wf-file-026"></a> **WF-FILE-026:** A tool's `contract.go` declares exported `Input` and `Output` structs under the same rules as graph contracts.
- <a id="wf-file-027"></a> **WF-FILE-027:** Provider SDK request/response types MUST NOT cross the tool boundary. The tool maps them to stable application-owned contracts.
- <a id="wf-file-028"></a> **WF-FILE-028:** A field used in a resource scope or idempotency key is required, bounded, and normalized before either value is computed.

## 7. Static compiler

`wayfoundry compile` writes generated artifacts. `wayfoundry check` runs the same compilation and policy checks in memory and compares against committed generated output.

- <a id="wf-compiler-001"></a> **WF-COMPILER-001:** The compiler MUST parse Go syntax and type information without running application code.
- <a id="wf-compiler-002"></a> **WF-COMPILER-002:** It MUST inspect every semantic directory, verify required files, type-check packages, evaluate only the approved declaration grammar, and build an in-memory definition model.
- <a id="wf-compiler-003"></a> **WF-COMPILER-003:** It MUST validate graph reachability, unique IDs, category matrix, bounded loops/collections, route completeness, joins, typed mappings, declared tools/models, effect policies, limits, prompt variables, and contract schemas before generation.
- <a id="wf-compiler-004"></a> **WF-COMPILER-004:** It MUST reject dynamic calls, reflection-derived definitions, `init` registration, blank imports for registration, function-valued topology variables, and mutable global state in application semantic directories.
- <a id="wf-compiler-005"></a> **WF-COMPILER-005:** It MUST reject forbidden dependency edges and imports via static package and AST analysis. `app/core` may be imported by graph/tool code under `WF-CONVENTION-006`; graph packages MUST NOT import tool implementation packages or one another except through generated public binding packages.
- <a id="wf-compiler-006"></a> **WF-COMPILER-006:** Diagnostic ordering is canonical: normalized path, byte offset, requirement ID, message.
- <a id="wf-compiler-007"></a> **WF-COMPILER-007:** Warnings MUST NOT affect definition digests. Release checking treats warnings in semantic application code as errors.
- <a id="wf-compiler-008"></a> **WF-COMPILER-008:** Compilation MUST be network-free and MUST use the locked module graph.

### 7.1 Canonical source model

- <a id="wf-compiler-009"></a> **WF-COMPILER-009:** Source and prompt text are normalized to UTF-8 and LF. Comments, formatting, and whitespace outside string literals and prompts do not affect `definition_digest`.
- <a id="wf-compiler-010"></a> **WF-COMPILER-010:** `definition_digest` is calculated over the canonical semantic model, generated contract schemas, normalized prompt bytes, resolved finite limits, declared bindings, and tool effect/scope semantics—never filesystem timestamps or doc comments.
- <a id="wf-compiler-011"></a> **WF-COMPILER-011:** Generated code embeds `definition_digest` so startup can verify that the compiled registry matches the loaded manifest.
- <a id="wf-compiler-012"></a> **WF-COMPILER-012:** Generated code MUST assert manifest and contract digests during runtime startup before accepting work.
- <a id="wf-compiler-013"></a> **WF-COMPILER-013:** Dependency direction is application-controlled. Graph and tool packages MAY import conforming `app/core` packages; `app/core` and tools MUST NOT import graph packages or generated runtime internals, and tools MUST NOT return or mutate caller routing.

## 8. Generated registry and artifacts

The compiler writes only under `internal/wayfoundrygen`:

| File | Content |
|---|---|
| `registry.gen.go` | typed `Adapters`, `Providers`, and `Registry` constructor keyed by canonical IDs |
| `contracts.gen.go` | schema bytes, validation codecs, generated initialization mappings |
| `manifest.gen.json` | canonical application manifest |
| `source_map.gen.json` | ID-to-source ranges for diagnostics and visualization |
| `bindings/**/v<major>/binding.gen.go` | public-contract aliases and the typed `V<major>` reference imported by graph source |

For a context graph, a generated binding package has this shape:

```go
package evidencesearch

type Input = implementation.Input
type Output = implementation.Output

var V1 flow.GraphRef[Input, Output] = generated.GraphReference[Input, Output](
    "acme/context/evidence-search/v1",
)
```

`registry.gen.go` exposes plain, idiomatic Go structs—no opaque receipt builders or manual factory loops:

```go
type Adapters struct {
    IssuesCreate createissueimplementation.Adapter
    SearchCode   searchcodeimplementation.Adapter
    SearchDocs   searchdocsimplementation.Adapter
}

type Providers struct {
    ConfiguredProvider model.Provider
}

func Registry(adapters Adapters, providers Providers) (generated.Registry, error) {
    return generated.NewRegistry(
        generated.BindModelProvider("configured_provider", providers.ConfiguredProvider),
        generated.BindGraph(evidencesearch.V1, evidenceimplementation.Graph),
        generated.BindGraph(issuetriage.V1, issuetriageimplementation.Graph),
        generated.BindGraph(resolveissue.V1, resolveissueimplementation.Graph),
        generated.BindTool(createissue.V1, createissueimplementation.Tool, adapters.IssuesCreate),
        generated.BindTool(searchcode.V1, searchcodeimplementation.Tool, adapters.SearchCode),
        generated.BindTool(searchdocs.V1, searchdocsimplementation.Tool, adapters.SearchDocs),
    )
}
```

Trusted bootstrap in `cmd/<service>/main.go` simply constructs the concrete adapters/providers and passes them directly to `wayfoundrygen.Registry(adapters, providers)`. Go's type system guarantees every required adapter interface matches at compile time, and `Registry` rejects any `nil` required adapter or provider at startup. Applications with no external tools or models pass empty structs (or call a zero-argument `Registry()`).

- <a id="wf-generator-001"></a> **WF-GENERATOR-001:** Generated files MUST begin with an unambiguous generated notice and runtime/compiler version.
- <a id="wf-generator-002"></a> **WF-GENERATOR-002:** The generated registry MUST expose statically typed `Adapters` and `Providers` structs (one field per tool declaring an `Adapter` interface and one field per referenced model provider key, in canonical order) and a `Registry` constructor that binds every graph, tool, and provider without reflection, `init` hooks, or string lookup from application code.
- <a id="wf-generator-003"></a> **WF-GENERATOR-003:** Generation MUST be atomic: write a staged set, validate it, then replace the prior set.
- <a id="wf-generator-004"></a> **WF-GENERATOR-004:** Generated files MUST be byte-identical for equivalent canonical source, configuration, and compiler version.
- <a id="wf-generator-005"></a> **WF-GENERATOR-005:** Generated timestamps, absolute paths, host names, usernames, and random values are forbidden.
- <a id="wf-generator-006"></a> **WF-GENERATOR-006:** All generated files MUST be committed. `wayfoundry compile` writes them atomically; `wayfoundry check` regenerates in memory and fails if committed files are stale.
- <a id="wf-generator-007"></a> **WF-GENERATOR-007:** Runtime bootstrap MUST call `wayfoundrygen.Registry` once before accepting work. Assembly MUST fail immediately if any required adapter or provider is nil, if a configured model profile references an unbound provider, or if manifest, registry, and contract digests disagree.
- <a id="wf-generator-008"></a> **WF-GENERATOR-008:** Source-map paths are repository-relative slash-separated paths and MUST NOT escape the repository.

## 9. Generator commands

### 9.1 Graph generation

`wayfoundry generate graph task triage_issue --major 1` creates `app/tasks/triage_issue/v1/` with `graph.go`, `contract.go`, `nodes.go`, and `graph_test.go`.

- <a id="wf-generator-009"></a> **WF-GENERATOR-009:** Generation MUST first display or emit a machine-readable plan naming every create, overwrite, move, or delete. `--pretend` emits that plan without writing.
- <a id="wf-generator-010"></a> **WF-GENERATOR-010:** Existing files MUST NOT be overwritten unless `--force` names each target or interactive confirmation approves them, with a backup created first.
- <a id="wf-generator-011"></a> **WF-GENERATOR-011:** The generated graph skeleton MUST contain typed contracts, a compiling `flow.Chain` graph, `nodes.go`, and a starter behavior test.
- <a id="wf-generator-012"></a> **WF-GENERATOR-012:** The generator MUST NOT invent external tool/model bindings or production policy grants.

### 9.2 Tool generation

`wayfoundry generate tool github create_issue --effect write --major 1` creates `app/tools/github/create_issue/v1/` with `tool.go`, `contract.go`, and `tool_test.go`.

- <a id="wf-generator-013"></a> **WF-GENERATOR-013:** `--effect` is required and limited to `pure`, `read`, `write`, `communicate`, or `destroy`.
- <a id="wf-generator-014"></a> **WF-GENERATOR-014:** A generated mutating tool defaults to `NeverAutoRetry`, includes a placeholder scope template, and fails `check` until a concrete scope is supplied.
- <a id="wf-generator-015"></a> **WF-GENERATOR-015:** A generated `destroy` tool includes a required preview stub and fails `check` while the stub remains.

### 9.3 Safe removal and rename

- <a id="wf-generator-016"></a> **WF-GENERATOR-016:** `wayfoundry destroy` MUST show reverse dependencies, active persisted-run references, and a `--pretend` plan before requesting confirmation. It MUST NOT remove a definition referenced by an active run.
- <a id="wf-generator-017"></a> **WF-GENERATOR-017:** Reversible destroy removes only unmodified generator-owned files to recoverable trash or local quarantine; user-modified files are retained and reported.
- <a id="wf-generator-018"></a> **WF-GENERATOR-018:** A rename is modeled as creating a new canonical ID plus an explicit compatibility decision; filesystem renames never imply run compatibility.

## 10. Configuration conventions

A minimal `config/application.yaml` needs only four lines (with `limits` and local `storage` inheriting omakase defaults):

```yaml
schema_version: "0.1.0-alpha"
application_id: acme
runtime_spec_version: "0.1.0-alpha"
durability: L2
```

When omitted under `durability: L2`, `storage` resolves to `sqlite` at `var/wayfoundry/runtime.db` and `filesystem` at `var/wayfoundry/artifacts`, and `limits` resolves to the runtime defaults. Under `durability: L1`, `storage` is omitted and the runtime uses in-memory metadata and artifacts. Optional `outage_policy` may be set to `fail` (default) or `suspend` (`L2`/`L3` only) in `config/application.yaml`, per-environment overlays, or per model profile in `config/models.yaml`.

Environment overlays under `config/environments/<env>.yaml` specify `schema_version` plus only the fields overridden for that environment:

```yaml
schema_version: "0.1.0-alpha"
outage_policy: suspend
limits:
  wall_clock: 5m
  concurrency: 4
```

`config/models.yaml` is optional and needed only when graphs declare `flow.Models`. `config/policies.yaml` is optional in `development`/`test` (safe local defaults apply) and required in `production`.

- <a id="wf-convention-014"></a> **WF-CONVENTION-014:** Filesystem paths in configuration are slash-separated and repository-relative in 0.1. Absolute paths, drive-qualified paths, `.` or `..` segments, backslashes, and symlink escapes outside the repository root are rejected.
- <a id="wf-convention-015"></a> **WF-CONVENTION-015:** Duration syntax is a positive integer followed by `ms`, `s`, `m`, or `h`.
- <a id="wf-convention-016"></a> **WF-CONVENTION-016:** Environment overlay merging is closed and typed: top-level scalars replace, `limits` merges by named scalar fields, and a present `storage` value replaces the local pair. The merged value is revalidated before defaults are applied.
- <a id="wf-convention-017"></a> **WF-CONVENTION-017:** `development`, `test`, and `production` are conventional environment names. Custom lower-snake names MAY exist, but production behavior MUST be selected explicitly.
- <a id="wf-convention-018"></a> **WF-CONVENTION-018:** Environment variables and trusted process flags are limited to schema-declared `WAYFOUNDRY_` mappings and secret-reference indirections.

## 11. Tests and release boundary

- <a id="wf-convention-019"></a> **WF-CONVENTION-019:** Graph tests MUST cover declared routes, terminal outcomes, category boundaries, and budget overrides using the deterministic L1 test runtime.
- <a id="wf-convention-020"></a> **WF-CONVENTION-020:** Tool tests MUST cover contract validation, scope normalization, declared outcomes, redaction, retry/idempotency or reconciliation semantics, and approval previews where applicable.
- <a id="wf-convention-021"></a> **WF-CONVENTION-021:** Golden manifests and visualizations belong under `testdata/wayfoundry/golden` and MUST be regenerated only by an explicit update command.
- <a id="wf-convention-022"></a> **WF-CONVENTION-022:** `wayfoundry check --release` MUST fail for missing required tests, skipped tests, stale golden files, placeholder scopes, missing production `policies.yaml`, or uncommitted generated output.
- <a id="wf-convention-023"></a> **WF-CONVENTION-023:** Hot reload MAY rebuild and start new development runs. It MUST NOT change the registry, manifest, configuration, or handler code of an already accepted run.
- <a id="wf-convention-024"></a> **WF-CONVENTION-024:** Resolved configuration precedence is, highest to lowest: trusted process flags; schema-declared environment variables and resolved secret references; the selected environment YAML; `application.yaml`; specification defaults. No layer may widen source-declared capabilities.
