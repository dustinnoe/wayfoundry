---
title: Application conventions
status: draft
audience: application and runtime implementer
normative: true
requirements:
  - WF-CONVENTION-001
  - WF-NAME-001
  - WF-COMPILER-001
---

# Application conventions

## 1. Purpose

This document defines the application shape that lets Wayfoundry replace registration and configuration code with names, directories, and typed Go declarations. It is normative for Wayfoundry 0.1 and uses the interpretation rules in the [runtime specification](WAYFOUNDRY_RUNTIME_SPECIFICATION.md) and exact signatures in the [Authoring API](AUTHORING_API.md).

- <a id="wf-convention-001"></a> **WF-CONVENTION-001:** A conforming application MUST use the directory and file conventions in this document. The compiler MUST reject misplaced definitions instead of silently discovering them.
- <a id="wf-convention-002"></a> **WF-CONVENTION-002:** A conventional path is semantic input. Moving a definition can change its canonical ID and is therefore subject to compatibility rules.
- <a id="wf-convention-003"></a> **WF-CONVENTION-003:** There is no configuration escape hatch for changing category directories, definition file names, version-directory syntax, or generated registry location in 0.1.

## 2. Canonical application tree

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
│   │           ├── node_<node>.go
│   │           ├── prompt_<node>.md.tmpl
│   │           ├── support_<purpose>.go
│   │           └── graph_test.go
│   ├── tasks/
│   │   └── <name>/v1/
│   │       ├── graph.go
│   │       ├── contract.go
│   │       ├── node_<node>.go
│   │       ├── prompt_<node>.md.tmpl
│   │       ├── support_<purpose>.go
│   │       └── graph_test.go
│   ├── contexts/
│   │   └── <name>/v1/
│   │       ├── graph.go
│   │       ├── contract.go
│   │       ├── node_<node>.go
│   │       ├── prompt_<node>.md.tmpl
│   │       ├── support_<purpose>.go
│   │       └── graph_test.go
│   ├── tools/
│   │   └── <namespace>/
│   │       └── <name>/v1/
│   │           ├── tool.go
│   │           ├── contract.go
│   │           ├── adapter.go          # required except for Pure
│   │           └── tool_test.go
│   └── core/
│       └── <domain>/
│           ├── *.go
│           └── *_test.go
├── config/
│   ├── application.yaml
│   ├── models.yaml
│   ├── policies.yaml
│   └── environments/
│       ├── development.yaml
│       ├── test.yaml
│       └── production.yaml
├── internal/
│   ├── adapters/
│   │   └── <namespace>/<name>/v1/adapter.go
│   ├── modelproviders/
│   │   └── <provider>/provider.go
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

- <a id="wf-convention-004"></a> **WF-CONVENTION-004:** `graph.go`, `contract.go`, and every referenced `node_<node>.go` are required for a graph. Prompt files are required only for model nodes. `graph_test.go` is required before `wayfoundry check --release` succeeds.
- <a id="wf-convention-005"></a> **WF-CONVENTION-005:** `tool.go`, `contract.go`, and `tool_test.go` are required for every tool before release checking succeeds. Every non-`Pure` tool additionally requires `app/tools/<namespace>/<name>/v<major>/adapter.go`, containing the one application-owned `Adapter` interface required by WF-AUTHOR-069. A `Pure` tool MUST NOT contain that interface file.
- <a id="wf-convention-006"></a> **WF-CONVENTION-006:** Reusable domain logic belongs under `app/core`; it MUST NOT depend on graphs, `flow`, `tool`, models, provider SDKs, generated registries, persistence/runtime adapters, network or database clients, filesystem/process/environment access, ambient clock or randomness, mutable package state, or `init` side effects. Core functions receive every value explicitly and remain deterministic and effect-free.
- <a id="wf-convention-007"></a> **WF-CONVENTION-007:** Runtime bootstrap code belongs under `cmd`. Each concrete tool-adapter implementation belongs exactly at `internal/adapters/<namespace>/<name>/v<major>/adapter.go`, matching its tool path, and each model-provider implementation belongs at `internal/modelproviders/<provider>/provider.go`, where `<provider>` is the exact configured provider key. Bootstrap MAY import the application-owned tool adapter interfaces and these internal implementations to assemble generated `Adapters` and `Providers`; the implementations MAY import provider software-development kits and receive clients, endpoints, and secret-backed credentials from trusted bootstrap. Neither bootstrap nor an implementation may declare graphs, nodes, or tools. Graph packages still import tools and child graphs only through generated bindings.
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

- <a id="wf-name-007"></a> **WF-NAME-007:** A node identifier is `<graph_id>#<node_name>`, where `<node_name>` is derived from the node handler symbol and its `node_<node>.go` file.
- <a id="wf-name-008"></a> **WF-NAME-008:** Handler symbols use exported UpperCamelCase corresponding reversibly to the lower-snake file suffix. For example, `node_load_customer.go` declares `LoadCustomer`.
- <a id="wf-name-009"></a> **WF-NAME-009:** An edge identifier is always compiler-derived as `<graph_id>#edge/<from_node>_to_<to_node>`, using the lower-snake node-name suffixes. When more than one projected edge has the same base—for example different branch outcomes or a loop plus an exit—the second and later edges append `_2`, `_3`, and so on in the projection order defined by WF-MANIFEST-017. Wayfoundry 0.1 has no explicit edge-name authoring form, and a compiler MUST NOT invent a semantic label from prose.
- <a id="wf-name-010"></a> **WF-NAME-010:** A definition directory MUST NOT contain two declarations that map to the same canonical name, even when Go permits distinct symbols.
- <a id="wf-name-011"></a> **WF-NAME-011:** Renaming or moving a graph, tool, or node changes its ID. A node rename within a major is incompatible with resuming runs that reference the old ID unless a separately specified migration maps it.
- <a id="wf-name-012"></a> **WF-NAME-012:** Every graph name, tool namespace, and tool name source segment becomes a lower-kebab definition-ID segment by replacing every underscore with `-`. Node IDs remain lower snake so `node_<node>.go`, the reversible handler symbol, and `<graph_id>#<node>` map exactly. The conversion is mechanical and cannot be overridden.

## 4. Application identity and runtime profile

`config/application.yaml` is the single application configuration root. Its required identity/profile fields are:

```yaml
schema_version: "0.1.0-draft"
application_id: acme
runtime_spec_version: "0.1.0-draft"
durability: L2
```

- <a id="wf-convention-009"></a> **WF-CONVENTION-009:** All four shown fields are required in `config/application.yaml`; the remaining allowed sections are defined in section 10. Unknown fields are errors.
- <a id="wf-convention-010"></a> **WF-CONVENTION-010:** `application_id` is the sole configured definition-ID prefix. The Go module path in the application's ordinary `go.mod` is not a Wayfoundry ID and is not repeated in Wayfoundry configuration.
- <a id="wf-convention-011"></a> **WF-CONVENTION-011:** `runtime_spec_version` MUST be `0.1.0-draft`; `durability` is `L1` or `L2`.
- <a id="wf-convention-012"></a> **WF-CONVENTION-012:** Generated output is fixed at `internal/wayfoundrygen` in 0.1 and has no configuration key.
- <a id="wf-convention-013"></a> **WF-CONVENTION-013:** YAML duplicate keys, anchors, aliases, merge keys, custom tags, and implicit non-string scalar coercion are forbidden in all Wayfoundry configuration files.

## 5. Graph package contract

### 5.1 `graph.go`

`graph.go` contains documentation and exactly one package-level `Graph` declaration:

```go
// Package triageissue decides how an incoming report should be handled.
package triageissue

// Graph: Triage one issue. Classify one issue and return a reviewable decision.
var Graph = flow.Task[Input, State, Output](
    flow.Uses(getissue.V1, createissue.V1),
    flow.Models("classifier"),
    flow.Seq(
        LoadIssue,
        flow.Switch(Classify).
            Case("actionable", CreateIssue).
            Case("question", DraftAnswer).
            Default(RequestReview),
        flow.Finish(PresentResult),
    ),
)
```

- <a id="wf-file-001"></a> **WF-FILE-001:** `graph.go` MAY contain imports, package documentation, same-file scalar `const` declarations permitted by WF-DSL-005, the documented `Graph` declaration, and compile-time interface assertions. It MUST NOT contain handler implementations, mutable variables, initialization functions, or unrelated declarations. A permitted constant is semantic source: the compiler records its definition location and resolved literal value even when several constants appear in one `const` block.
- <a id="wf-file-002"></a> **WF-FILE-002:** The constructor category MUST agree with the category directory. A mismatch is a compile error.
- <a id="wf-file-003"></a> **WF-FILE-003:** The doc comment on `Graph` is required and MUST match `Graph: <purpose>. <semantics>`. Purpose is the bounded first sentence after the marker; semantics is the bounded nonempty remainder after whitespace normalization. The purpose plus terminal period becomes the manifest description, and both fields project into `public_contract` under WF-AUTHOR-005 and WF-AUTHOR-049.
- <a id="wf-file-004"></a> **WF-FILE-004:** A graph declaration MUST use only the restricted static grammar in WF-DSL-005. The compiler does not execute `graph.go` to learn topology.
- <a id="wf-file-005"></a> **WF-FILE-005:** Graph packages MUST import child graphs and tools only through their generated packages below `internal/wayfoundrygen/bindings`, never through the child/tool implementation package. Each generated version package exports exactly public `Input` and `Output` type aliases and one immutable-by-rule `V<major>` typed reference. It MUST NOT export child `State`, `Adapter`, `Graph`, `Tool`, handlers, registry objects, or constructors. Stringly typed arbitrary definition IDs and assignment to a generated reference are forbidden in authored code.

### 5.2 `contract.go`

```go
package triageissue

type Input struct {
    Repository  string `json:"repository" validate:"required,resource_name"`
    IssueNumber int64  `json:"issue_number" validate:"gte=1"`
}

type State struct {
    Repository  string    `json:"repository" validate:"required,max=255,resource_name"`
    IssueNumber int64     `json:"issue_number"`
    Issue       *Issue    `json:"issue,omitempty"`
    Decision    *Decision `json:"decision,omitempty"`
}

type Output struct {
    Decision Decision `json:"decision"`
}
```

- <a id="wf-file-006"></a> **WF-FILE-006:** `contract.go` MUST declare `Input`, `State`, and `Output` and MAY declare types reachable only from those contracts. It MUST NOT contain handler logic, I/O, provider types, or graph topology.
- <a id="wf-file-007"></a> **WF-FILE-007:** JSON field names MUST be explicit lower snake case. Embedded/anonymous fields, `json:"-"`, conflicting names, and custom marshalers are forbidden in persisted contracts.
- <a id="wf-file-008"></a> **WF-FILE-008:** Supported scalar schema types are `string`, `bool`, `int8` through `int64`, `uint8` through `uint32`, finite `float64`, the closed Wayfoundry wrappers below, `artifact.Ref`, and named string enums generated by the rule below. `uint64`, platform-size `int` and `uint`, `float32`, byte slices, aliases of unsupported types, and implementation-specific serialized forms are forbidden. Integers use JSON numbers and MUST remain inside the exact Go type range and the I-JSON/RFC-8785 interoperable range `-(2^53-1)..(2^53-1)`; generated schemas emit both applicable bounds, and a narrower range wins.
- <a id="wf-file-009"></a> **WF-FILE-009:** `time.Time`, `time.Duration`, third-party URI/UUID/decimal types, and user-defined marshalers are forbidden in contracts. Time, duration, URI, UUID, and decimal values use exactly `wayfoundry.Time`, `wayfoundry.Duration`, `wayfoundry.URI`, `wayfoundry.UUID`, and `wayfoundry.Decimal` with the canonical encodings below.
- <a id="wf-file-010"></a> **WF-FILE-010:** The only 0.1 `validate` directives are `omitempty`, `required`, `min=N`, `max=N`, `gte=N`, `lte=N`, and `resource_name`, in that canonical order, comma-separated with no spaces. `N` is an unsigned base-10 integer with no leading zero except `0`. A repeated, inapplicable, out-of-order, contradictory, or unknown directive is a compile error. `dive`, `oneof`, regular-expression tags, custom validator names, and validator-library-specific behavior are not supported. Nested structs and collection elements are validated recursively from their declared Go type, so `dive` is unnecessary. Collections MUST declare `max`; plain strings MUST declare `max` unless `resource_name` or a built-in semantic wrapper supplies a lower limit.

The directives have these exact meanings and JSON Schema projections:

| Directive | Allowed field | Meaning and projection |
|---|---|---|
| `omitempty` | Pointer or `wayfoundry.Option[T]` only | Must agree with JSON `omitempty`. Absence is allowed; explicit JSON `null` is rejected. |
| `required` | String, slice, or map | The present value is nonempty; emits `minLength`, `minItems`, or `minProperties: 1`. Field presence itself comes from the absence of JSON `omitempty`. |
| `min=N`, `max=N` | String, slice, or map | Inclusive Unicode-scalar count for a string, item count for a slice, and property count for a map. They emit the matching draft 2020-12 length keywords. |
| `gte=N`, `lte=N` | Signed/unsigned integer or finite `float64` | Inclusive numeric bounds; emits `minimum` or `maximum`. Negative tag literals are not supported in 0.1. |
| `resource_name` | String | NFC-normalized ASCII `owner/name` or one segment, each segment matching `[A-Za-z0-9][A-Za-z0-9._-]{0,126}`. It supplies `max=255`; an explicit `max` may only narrow it. |

A JSON tag is exactly `json:"<lower_snake>"` for a required field or `json:"<lower_snake>,omitempty"` for an optional pointer/`Option`; no other JSON option is allowed. Requiredness is therefore structural and never inferred from a zero value. A value field without `omitempty` is present even when its valid value is `false`, `0`, an empty bounded collection, or an empty string permitted by its tags.

A named string enum is declared as `type <Name> string` plus one or more package-level constants whose explicit type is that exact name and whose values are nonempty string literals. Every constant of that type in `contract.go` is a member; duplicate values, computed values, aliases, methods that customize serialization, and constants outside `contract.go` are errors. The generated JSON Schema `enum` contains the unique literals in UTF-8 byte order. An empty string is valid only when explicitly declared as a member.

The wrapper contract is closed:

| Go type | Canonical JSON string |
|---|---|
| `wayfoundry.Time` | UTC RFC 3339 with `Z`; seconds are always present, fractional seconds are omitted when zero and otherwise contain 1–9 digits with no trailing zero. Leap seconds and offsets other than `Z` are rejected at the boundary. |
| `wayfoundry.Duration` | A positive base-10 integer followed by exactly `ms`, `s`, `m`, or `h`; zero, signs, fractions, whitespace, and compound units are rejected. |
| `wayfoundry.URI` | An absolute RFC 3986 URI of at most 2048 bytes, with lower-case scheme, no user information, no fragment, no dot segments, upper-case percent hex, and no percent-encoding of an unreserved byte. Parsing, RFC 3986 dot-segment removal, and canonical re-encoding must reproduce the input byte-for-byte. |
| `wayfoundry.UUID` | Lower-case RFC 9562 hyphenated form `xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`; nil UUID and noncanonical case are rejected. |
| `wayfoundry.Decimal` | At most 128 digits with scale at most 38, encoded as `-?(0|[1-9][0-9]*)(\.[0-9]*[1-9])?`; negative zero, exponent notation, plus signs, and trailing fractional zeros are rejected. |

`wayfoundry.Option[T]` is the only non-pointer optional wrapper. Its application surface is `wayfoundry.Some(T) Option[T]`, `wayfoundry.None[T]() Option[T]`, and `(Option[T]).Value() (T, bool)`; its fields and implementation are opaque. `None` causes the containing field to be omitted, `Some` encodes the canonical `T`, and neither form encodes JSON `null`. An optional pointer has the same wire distinction, but `Option` is preferred when mutation by alias would be unsafe.

For generated-initializer proof, `Option`/nil pointer, `bool`, numeric zero within declared bounds, an unrequired bounded empty string, and a bounded empty collection have valid zero values. Semantic wrappers, `artifact.Ref`, required values, and an enum without the empty member do not. The compiler uses these rules only; it never executes `Validate`, `MarshalJSON`, constructors, or user code.

For a required slice or map field (a value field without `omitempty`), the generated Wayfoundry codec canonically encodes Go `nil` as an empty JSON array or object and decodes only the corresponding JSON collection type; external JSON `null` is rejected. This specified empty-collection encoding makes the Go zero value contract-valid for generated initialization without invoking application code. An optional collection uses a pointer or `wayfoundry.Option[T]`, so absence remains distinct from an explicitly empty collection. Application code MUST use the generated boundary codec rather than depending on `encoding/json`'s nil-slice `null` behavior.

### 5.3 Node files

```go
package triageissue

// LoadIssue loads the issue declared by State.
func LoadIssue(ctx flow.NodeContext, state State) (State, error) {
    result := tool.Call(ctx, getissue.V1, getissue.Input{
        Repository: state.Repository,
        Number: state.IssueNumber,
    })
    if result.Status() != tool.StatusOK {
        return state, result.Err()
    }
    output, _ := result.Output()
    state.Issue = output.Issue
    return state, nil
}
```

- <a id="wf-file-011"></a> **WF-FILE-011:** `node_<node>.go` MUST declare exactly one graph handler whose symbol corresponds to `<node>`. Its required first doc-comment paragraph has exact normalized form `<Symbol> <description>.`, where the nonempty description is at most 240 Unicode scalar values after whitespace normalization. The manifest node description is that paragraph with the leading symbol and one space removed; no tense conversion, summarization, or model-generated text is permitted. A model-node file also declares exactly the concrete prompt-view and response structs used as `V` and `O` by its one `model.Structured[V,O]` call; those types are local to that model boundary unless already reachable from `Input`, `State`, or `Output`. Private helper functions MAY appear only when used solely by that handler and deterministic.
- <a id="wf-file-012"></a> **WF-FILE-012:** A handler MUST access tools, models, artifacts, clock, randomness, and child calls only through the typed capabilities on its context. Wayfoundry 0.1 exposes no arbitrary configuration getter to graph code: model profiles, limits, policy, storage, and adapters are consumed by their runtime boundaries, while domain-varying values enter through validated graph input. Direct environment/config-file reads and service-location through a context are forbidden.
- <a id="wf-file-013"></a> **WF-FILE-013:** Direct imports of network clients, database drivers, operating-system execution, filesystem mutation, environment access, and provider SDKs are forbidden in graph packages.
- <a id="wf-file-014"></a> **WF-FILE-014:** A handler's declared kind is inferred from its typed signature and use in the graph. A symbol MUST NOT serve as more than one node kind in the same graph major.
- <a id="wf-file-015"></a> **WF-FILE-015:** The compiler MUST report source file, line, column, graph ID, and requirement ID for convention violations.
- <a id="wf-file-029"></a> **WF-FILE-029:** A deterministic helper shared by two or more node handlers MUST live in `support_<purpose>.go`. A support file MUST NOT declare topology, node handlers, tool/model calls, external effects, or mutable package state. A private deterministic helper used by only one node MAY remain beside that handler in its `node_<node>.go` file.

### 5.4 Prompt files

- <a id="wf-file-016"></a> **WF-FILE-016:** A model handler named `Classify` uses `prompt_classify.md.tmpl`; the mapping is exact and case-normalized.
- <a id="wf-file-017"></a> **WF-FILE-017:** Prompt templates use the restricted Wayfoundry template language: escaped variable interpolation, conditionals over booleans/enums, and bounded iteration over contract collections. Function calls, file inclusion, environment access, and arbitrary Go templates are forbidden.
- <a id="wf-file-018"></a> **WF-FILE-018:** Every template variable MUST resolve to a field in the node's declared prompt view. Missing and unused required fields are compile errors.
- <a id="wf-file-019"></a> **WF-FILE-019:** Template source must be UTF-8 with LF normalization. The normalized bytes are included in the definition digest.

The 0.1 template grammar is closed. Text is any valid UTF-8 other than the opening token `{{`. Tags are exactly `{{ view.<field_path> }}`, `{{#if view.<boolean_path>}}`, `{{#if view.<enum_path> == "<declared_enum_literal>"}}`, optional `{{else}}`, `{{/if}}`, `{{#each view.<bounded_collection_path> as <lower_snake_item>}}`, `{{ <item>.<field_path> }}`, and `{{/each}}`. Whitespace inside a tag is exactly one space where shown; field paths are dot-separated Go JSON field names; blocks are properly nested to at most 16 levels; and an item name is scoped to its block. Comments, raw/unescaped tags, calls, filters, partials, dynamic indexes, map iteration, delimiter changes, and every other `{{...}}` form are compile errors.

Interpolation emits the RFC 8785 canonical JSON encoding of the selected value, including quotes around strings and `null` for an allowed absent value. `if` is true only for Boolean `true` or a declared enum value named in the tag's compiler-resolved comparison; it never applies language truthiness. `each` preserves contract collection order. Rendering begins from LF-normalized source, performs no implicit whitespace trimming, and must fit the resolved prompt-byte ceiling. These rules, the prompt-view schema, and normalized template bytes are definition-digest input; normalized template bytes also have the separate `prompt_digest` projection.

## 6. Tool package contract

### 6.1 `tool.go`

```go
// Package createissue creates a GitHub issue under an approved scope.
package createissue

// Tool: Create one issue. Create at most one issue in the normalized repository scope for a stable request identifier.
var Tool = tool.Write[Input, Output](
    Run,
    tool.Scope("github:repository/{repository}/issues"),
    tool.Idempotency(func(in Input) string {
        return in.Repository + ":" + in.RequestID
    }),
)

func Run(ctx tool.Context, input Input) tool.Outcome[Output] {
    // Provider adapter work; all returned values are structured.
}
```

- <a id="wf-file-020"></a> **WF-FILE-020:** `tool.go` MUST declare exactly one package-level variable named `Tool`, initialized by the constructor matching the declared effect. Its required doc comment MUST match `Tool: <purpose>. <semantics>` and projects into the manifest by the same normalization and digest rules as WF-FILE-003.
- <a id="wf-file-021"></a> **WF-FILE-021:** The resource-scope template is required and supplied as a direct string literal or same-`tool.go` scalar constant permitted by WF-DSL-005. Placeholders MUST name scalar `Input` fields and MUST be percent-encoded and normalized by the runtime before policy evaluation.
- <a id="wf-file-022"></a> **WF-FILE-022:** `Run` MUST be the only effect handler. Helpers MAY exist in the package but MUST NOT expose additional ungoverned effect entry points.
- <a id="wf-file-023"></a> **WF-FILE-023:** `tool.Pure` MUST NOT accept secret capabilities or import effectful adapters. `tool.Read` MUST receive read-only adapter capabilities. The other constructors receive only capabilities authorized for the normalized scope.
- <a id="wf-file-024"></a> **WF-FILE-024:** A `write`, `communicate`, or `destroy` tool MAY declare exactly one of `tool.Idempotency`, `tool.Reconcile`, or `tool.NeverAutoRetry`; absence means `tool.NeverAutoRetry`.
- <a id="wf-file-025"></a> **WF-FILE-025:** A `destroy` or `communicate` tool MUST declare `tool.Preview`, which returns a bounded, redacted target/destination summary used by approval. A `write` MAY declare a richer preview; otherwise the runtime uses the fixed safe metadata preview in WF-AUTHOR-037.

### 6.2 `contract.go`

- <a id="wf-file-026"></a> **WF-FILE-026:** A tool's `contract.go` declares exported `Input` and `Output` structs under the same rules as graph contracts.
- <a id="wf-file-027"></a> **WF-FILE-027:** Provider SDK request/response types MUST NOT cross the tool boundary. The tool maps them to stable application-owned contracts.
- <a id="wf-file-028"></a> **WF-FILE-028:** A field used in a resource scope or idempotency key is required, bounded, and normalized before either value is computed.

## 7. Static compiler

`wayfoundry compile` is the writing source compiler. `wayfoundry check` runs the identical compiler and policy checks in memory and compares the result with committed generated output; neither command is a runtime loader.

- <a id="wf-compiler-001"></a> **WF-COMPILER-001:** The compiler MUST parse Go syntax and type information without running application code.
- <a id="wf-compiler-002"></a> **WF-COMPILER-002:** It MUST inspect every semantic directory, verify required files, type-check packages, evaluate only the approved declaration grammar, and build an in-memory definition model.
- <a id="wf-compiler-003"></a> **WF-COMPILER-003:** It MUST validate graph reachability, unique IDs, category matrix, bounded loops/collections, route completeness, joins, typed mappings, declared tools/models, effect policies, limits, prompt variables, and contract schemas before generation.
- <a id="wf-compiler-004"></a> **WF-COMPILER-004:** It MUST reject dynamic calls, reflection-derived definitions, `init` registration, blank imports for registration, function-valued topology variables, and mutable global state in application semantic directories.
- <a id="wf-compiler-005"></a> **WF-COMPILER-005:** It MUST reject forbidden dependency edges and effect routes using Go package and call-graph analysis. `app/core` may be imported by graph/tool code but is checked for the pure restrictions in WF-CONVENTION-006; graph packages MUST NOT import tool implementation packages or one another except through generated public binding packages.
- <a id="wf-compiler-006"></a> **WF-COMPILER-006:** Diagnostic ordering is canonical: normalized path, byte offset, requirement ID, message. The same invalid source MUST produce the same diagnostic set on supported operating systems.
- <a id="wf-compiler-007"></a> **WF-COMPILER-007:** Warnings MUST NOT affect definition digests. Release checking treats warnings in semantic application code as errors.
- <a id="wf-compiler-008"></a> **WF-COMPILER-008:** Compilation MUST be network-free and MUST use the locked module graph. A missing module or unavailable generated dependency is a deterministic build failure.

### 7.1 Canonical source model

- <a id="wf-compiler-009"></a> **WF-COMPILER-009:** Source text is normalized to UTF-8 and LF for digesting. Go comments contribute only when used as required descriptions; whitespace and formatting outside literals do not contribute.
- <a id="wf-compiler-010"></a> **WF-COMPILER-010:** The definition digest is calculated over the canonical semantic model, generated contract schemas, normalized prompt bytes, resolved finite limits, declared bindings, and relevant policy/config digests, not raw filesystem timestamps.
- <a id="wf-compiler-011"></a> **WF-COMPILER-011:** The source digest separately covers all semantic Go source bytes in canonical path order and excludes prompt bytes and generated output. Prompt bytes are covered only by the separate `prompt_digest` while still contributing to `definition_digest`. This permits tooling to distinguish semantic Go-source equivalence from prompt changes and exact generated output.
- <a id="wf-compiler-012"></a> **WF-COMPILER-012:** Generated code MUST embed both digests and assert them against the loaded manifest during runtime startup.
- <a id="wf-compiler-013"></a> **WF-COMPILER-013:** Dependency direction is application-controlled. Graph and tool packages MAY import conforming `app/core` packages; `app/core` and tools MUST NOT import graph packages or generated runtime internals. Core/tool functions can return only typed values or tool outcomes and MUST NOT choose, return, inject, or mutate caller routes, successors, fan-out, or topology. The compiler MUST reject a call graph for which this boundary cannot be proved.

## 8. Generated registry and artifacts

The compiler writes only under `internal/wayfoundrygen`:

| File | Content |
|---|---|
| `registry.gen.go` | typed binding-configuration resolver and graph/tool constructor table keyed by canonical IDs |
| `contracts.gen.go` | schema bytes, validation adapters, typed mapping adapters |
| `manifest.gen.json` | canonical application manifest |
| `source_map.gen.json` | ID-to-source ranges for diagnostics and visualization |
| `bindings/**/v<major>/binding.gen.go` | public-contract aliases and the typed exact-major reference imported by graph source |

For a context graph, a generated binding package is equivalent to this shape; `implementation` is the compiler-resolved import from the target application's ordinary `go.mod`, not a Wayfoundry configuration value:

```go
package evidencesearch

type Input = implementation.Input
type Output = implementation.Output

var V1 flow.GraphRef[Input, Output] = generated.GraphReference[Input, Output](
    "acme/context/evidence-search/v1",
)
```

A tool binding package has the same shape with `tool.Ref[Input, Output]` and `generated.ToolReference`. Only compiler-owned code may call the `generated` reference constructors; the source checker rejects those calls anywhere under `app` or `cmd`. The reference value carries the generated canonical ID and contract type identity, has no application constructor, and is validated against the registry before startup. Generated reference variables are read-only by language profile rule even though Go represents the exported value as a variable.

`registry.gen.go` is the only generated package that imports all definition implementation packages. It generates one closed `Adapters` field for every non-`Pure` tool, typed as that tool's application-owned `Adapter` interface, and one closed `Providers` field of type `model.Provider` for every distinct provider key referenced by a declared model profile. An adapter field name is formed by splitting the lower-snake namespace and tool name into words, upper-casing the first ASCII letter of each word, and concatenating namespace words followed by tool-name words. A provider field uses the same conversion on its provider key. Adapter fields appear in canonical tool-ID order, provider fields in provider-key order, and a field-name collision is a compile error rather than an invitation to invent a suffix.

Configuration uses no free-form implementation selector. The canonical adapter configuration key is the collision-free semantic suffix `<namespace>/<name>/v<major>` derived from `app/tools/<namespace>/<name>/v<major>`; for example, `app/tools/search/code/v1` has key `search/code/v1`. `application.yaml.adapters` contains exactly one such key for every non-`Pure` tool and no other key. `application.yaml.model_providers` contains exactly the provider keys used by `models.yaml` and no other key. A concrete package is selected by its conventional `internal/adapters` or `internal/modelproviders` path and the locked build, never by configuration text.

The generated root exposes an opaque, build-pinned `BindingConfig`. `ResolveBindingConfig` accepts only the sealed, fully resolved `config.Application` value from the configuration loader, verifies those exact key sets, and maps each record to a generated typed factory method. A `config.Binding` is a sealed, immutable endpoint/credential-reference/timeout record; it does not expose resolved secret bytes or an implementation name. Each factory receives only its exact `config.Binding` and returns the statically required adapter/provider interface. The generated method validates the result and wraps it in an opaque receipt carrying the canonical key plus the binding-configuration/build identity. Generated methods are prefixed with `BindAdapter` or `BindProvider`, so the two namespaces cannot collide. `BindingConfig` and receipts cannot be constructed by application code. `Registry` accepts only receipts minted by the same `BindingConfig` and rejects a missing, swapped, foreign-build, or foreign-configuration receipt before accepting work.

The sealed configuration values used by generated code have this exact read-only surface. A false boolean means the optional field was absent. Returned strings are canonical validated copies; `CredentialRef` returns the opaque reference, never its resolved secret. A factory may close over the trusted secret resolver needed to build its client.

```go
package config

import "time"

type Application interface {
    resolvedApplication() // sealed: only the validated loader constructs it
}

type Binding interface {
    Endpoint() (string, bool)
    CredentialRef() (string, bool)
    Timeout() (time.Duration, bool)
    binding() // sealed: only ResolveBindingConfig supplies it
}
```

The exported bootstrap surface has this semantic shape:

```go
type Adapters struct {
    IssuesCreate generated.AdapterBinding[createissueimplementation.Adapter]
    SearchCode   generated.AdapterBinding[searchcodeimplementation.Adapter]
    SearchDocs   generated.AdapterBinding[searchdocsimplementation.Adapter]
}

type Providers struct {
    ConfiguredProvider generated.ProviderBinding[model.Provider]
}

type BindingConfig struct { /* opaque; created only by ResolveBindingConfig */ }

func ResolveBindingConfig(config.Application) (BindingConfig, error)
func (BindingConfig) BindAdapterIssuesCreate(func(config.Binding) (createissueimplementation.Adapter, error)) (generated.AdapterBinding[createissueimplementation.Adapter], error)
func (BindingConfig) BindAdapterSearchCode(func(config.Binding) (searchcodeimplementation.Adapter, error)) (generated.AdapterBinding[searchcodeimplementation.Adapter], error)
func (BindingConfig) BindAdapterSearchDocs(func(config.Binding) (searchdocsimplementation.Adapter, error)) (generated.AdapterBinding[searchdocsimplementation.Adapter], error)
func (BindingConfig) BindProviderConfiguredProvider(func(config.Binding) (model.Provider, error)) (generated.ProviderBinding[model.Provider], error)

func Registry(bindings BindingConfig, adapters Adapters, providers Providers) (generated.Registry, error) {
    return generated.NewRegistry(
        generated.BindConfiguration(bindings),
        generated.BindModelProvider("configured_provider", providers.ConfiguredProvider),
        generated.BindGraph(evidencesearch.V1, evidenceimplementation.Graph),
        generated.BindTool(createissue.V1, createissueimplementation.Tool, adapters.IssuesCreate),
        generated.BindTool(searchcode.V1, searchcodeimplementation.Tool, adapters.SearchCode),
        generated.BindTool(searchdocs.V1, searchdocsimplementation.Tool, adapters.SearchDocs),
        // every remaining definition in canonical ID order
    )
}
```

`BindConfiguration` accepts only the opaque `BindingConfig` produced for that generated build and resolved configuration. `BindModelProvider` accepts the one receipt for its exact configured provider key. Provider bindings appear first in provider-key order, followed by graphs in graph-ID order and tools in tool-ID order; the single `BindConfiguration` record precedes them. `BindGraph` accepts one exact `flow.GraphRef[I,O]` and its `flow.Definition[I,S,O]`. For a non-`Pure` tool, `BindTool` accepts one exact `tool.Ref[I,O]`, its `tool.Definition[I,O]`, and the matching generated adapter receipt; for a `Pure` tool it accepts no adapter argument. The generated registry verifies every receipt's canonical key and binding identity, then unwraps the typed value. It also embeds the manifest, contracts, source map, initialization mappings, binding keys, and their digests. Trusted bootstrap resolves `BindingConfig`, uses its typed factory methods with the matching conventional `internal/adapters` and `internal/modelproviders` implementations, and calls `Registry(bindings, adapters, providers)` directly; semantic application packages never import the root registry, concrete adapters, provider implementations, binding configuration, or receipts. `generated` denotes a runtime support package, not a module path selected by this specification.

- <a id="wf-generator-001"></a> **WF-GENERATOR-001:** Generated files MUST begin with an unambiguous generated notice and runtime/compiler version.
- <a id="wf-generator-002"></a> **WF-GENERATOR-002:** The registry MUST generate `ResolveBindingConfig`, one opaque build-pinned `BindingConfig`, one key-specific typed factory method and opaque receipt for every configured adapter/provider, the explicit `BindConfiguration` and `BindModelProvider` records, typed definition packages, and `BindGraph`/`BindTool` entries above. Every canonical adapter/provider configuration key, referenced provider key, and definition appears exactly once in its canonical order; every referenced provider receives one typed provider-receipt field, every non-`Pure` tool receives exactly one statically typed adapter-receipt field, and a `Pure` tool receives none. Free-form implementation selectors, raw string lookup from bootstrap, application-created receipts, runtime reflection, filesystem scans, service location, package initialization order, blank imports, `init`, and mutable registration functions are forbidden.
- <a id="wf-generator-003"></a> **WF-GENERATOR-003:** Generation MUST be atomic: write a complete staged set, validate it, then replace the prior set. A failed generation MUST leave the prior complete set intact.
- <a id="wf-generator-004"></a> **WF-GENERATOR-004:** The generated set MUST be byte-identical for equivalent canonical source, configuration, compiler version, and platform-independent inputs.
- <a id="wf-generator-005"></a> **WF-GENERATOR-005:** Generated timestamps, absolute paths, host names, usernames, and random values are forbidden.
- <a id="wf-generator-006"></a> **WF-GENERATOR-006:** All generated files MUST be committed. `wayfoundry compile` MUST atomically write the complete deterministic set. `wayfoundry check` MUST regenerate in memory and fail with a file list if the committed set is stale.
- <a id="wf-generator-007"></a> **WF-GENERATOR-007:** Runtime bootstrap MUST import the generated root registry directly, call `ResolveBindingConfig` once, invoke every key-specific factory exactly once, and call `Registry(bindings, adapters, providers)` exactly once before accepting work. Resolution, factory binding, or assembly MUST return an error for a missing, duplicate, unknown, or noncanonical adapter/provider configuration key; a binding configuration or receipt from another build/configuration digest; a nil factory result; a missing, duplicate, swapped, or wrong-key adapter/provider receipt; a configured provider unused by all declared profiles; a profile whose provider is unbound; an adapter with the wrong tool interface; a missing/duplicate reference; a reference-to-definition type mismatch; a definition absent from the manifest; or disagreement among manifest, registry, contracts, source map, initialization mappings, binding keys, and build metadata. It MUST NOT defer configuration lookup, adapter/provider lookup, receipt verification, or type checking to an invocation.
- <a id="wf-generator-008"></a> **WF-GENERATOR-008:** Source-map paths are repository-relative slash-separated paths and MUST NOT escape the repository.

## 9. Generator commands

### 9.1 Graph generation

`wayfoundry generate graph task triage_issue --major 1` creates only the conventional directory and minimal compiling files.

- <a id="wf-generator-009"></a> **WF-GENERATOR-009:** Generation MUST first display or emit a machine-readable plan naming every create, overwrite, move, or delete. `--pretend` emits that plan and performs no write. By default generation may create missing files only.
- <a id="wf-generator-010"></a> **WF-GENERATOR-010:** Existing files MUST NOT be overwritten unless `--force` names each target or an interactive confirmation lists them. The command MUST create a recoverable backup before an approved overwrite.
- <a id="wf-generator-011"></a> **WF-GENERATOR-011:** The generated graph skeleton MUST contain typed contracts, one entry node, one finish node, a category-correct constructor, documentation, and a failing behavior test that directs the author to define behavior.
- <a id="wf-generator-012"></a> **WF-GENERATOR-012:** The generator MUST NOT invent external tool/model bindings or production policy grants.

### 9.2 Tool generation

`wayfoundry generate tool github create_issue --effect write --major 1` creates the tool files and an approval-required policy stub.

- <a id="wf-generator-013"></a> **WF-GENERATOR-013:** `--effect` is required and limited to `pure`, `read`, `write`, `communicate`, or `destroy`.
- <a id="wf-generator-014"></a> **WF-GENERATOR-014:** A generated mutating tool defaults to `NeverAutoRetry`, requires a concrete resource-scope placeholder to be filled, and remains a compile error until that scope is valid.
- <a id="wf-generator-015"></a> **WF-GENERATOR-015:** A generated `destroy` tool additionally contains a required preview stub and cannot pass checking while the stub remains.

### 9.3 Safe removal and rename

- <a id="wf-generator-016"></a> **WF-GENERATOR-016:** `wayfoundry destroy` MUST show reverse dependencies, active persisted-run references, affected definition IDs, and a `--pretend` plan before requesting confirmation. It MUST NOT remove a definition referenced by an active run.
- <a id="wf-generator-017"></a> **WF-GENERATOR-017:** Reversible destroy may remove only files recorded as generator-owned whose current digest equals their generated digest. Modified or user-created files MUST be retained and reported. Eligible files use the operating system's recoverable trash facility when available or a timestamped repository-local quarantine outside semantic paths; permanent removal requires a separate explicit command.
- <a id="wf-generator-018"></a> **WF-GENERATOR-018:** A rename is modeled as creating a new canonical ID plus an explicit compatibility/migration decision. The generator MUST NOT imply that a filesystem rename preserves run compatibility.

## 10. Configuration conventions

`config/application.yaml` contains safe runtime settings:

```yaml
schema_version: "0.1.0-draft"
application_id: acme
runtime_spec_version: "0.1.0-draft"
durability: L2
limits:
  wall_clock: 15m
  transitions: 256
  model_calls: 32
  tool_calls: 64
  concurrency: 4
  retries: 32
storage:
  metadata:
    kind: sqlite
    path: var/wayfoundry/runtime.db
  artifacts:
    kind: filesystem
    root: var/wayfoundry/artifacts
```

For `durability: L2`, omitting `storage` resolves to that exact local pair after overlays are merged and the merged value is validated. For `durability: L1`, authors omit `storage`; the runtime selects the unconfigurable in-memory metadata and artifact pair. Production L2 uses one explicit remote pair:

```yaml
storage:
  metadata:
    kind: postgres
    host: db.internal.example
    port: 5432
    database: wayfoundry
    username: wayfoundry_runtime
    password_ref: secret://production/postgres-password
    tls:
      mode: verify_full
      ca_certificate_ref: secret://production/internal-ca
  artifacts:
    kind: object
    host: objects.internal.example
    port: 443
    bucket: wayfoundry-runs
    prefix: production/artifacts
    region: us-central-1
    addressing_style: virtual_hosted
    access_key_id_ref: secret://production/object-access-key-id
    secret_access_key_ref: secret://production/object-secret-access-key
    tls:
      mode: verify_full
      ca_certificate_ref: secret://production/internal-ca
    encryption:
      mode: customer_provided
      key_ref: secret://production/object-encryption-key
```

`config/models.yaml` binds model profiles; each profile's `provider` is an exact key under `config/application.yaml`'s `model_providers` object, generated `BindingConfig`, and generated `Providers`. An adapter record is keyed by its exact semantic tool suffix such as `search/code/v1`; underscores are never flattened across path segments. The endpoint, credential reference, and timeout are deployment data for that one typed binding. The schemas reject an `implementation` field because conventional package paths and the locked build select code. `config/policies.yaml` defines authorization and approval rules. Environment files may lower limits and, for an effective L2 profile, replace the complete typed `storage`, adapter, or provider field but may not weaken a production policy unless the replacement rule is explicit and audited.

- <a id="wf-convention-014"></a> **WF-CONVENTION-014:** Filesystem paths in configuration are slash-separated and repository-relative in 0.1. Absolute paths, drive-qualified paths, `.` or `..` segments, backslashes, and traversal outside the resolved repository root are rejected. Production remote storage uses decomposed host/database/bucket fields rather than filesystem paths.
- <a id="wf-convention-015"></a> **WF-CONVENTION-015:** Duration syntax is a positive integer followed by `ms`, `s`, `m`, or `h`. Compound and fractional durations are forbidden for canonical portability.
- <a id="wf-convention-016"></a> **WF-CONVENTION-016:** Environment overlay merging is closed and typed, never arbitrary YAML deep merge. Top-level scalar fields replace; `limits` merges by its named scalar fields; a present `storage` value replaces the complete pair; each present canonical `adapters.<namespace>/<name>/v<major>` or exact `model_providers.<provider>` value replaces that complete adapter/provider record while unmentioned keys remain; lists replace and never concatenate. An omitted optional field in a replacement record is removed rather than inherited. The complete merged application value is revalidated before defaults: effective L1 rejects any inherited or overlaid `storage`, while effective L2 resolves an absent `storage` to the integrated local pair. Therefore an overlay cannot change a base with explicit storage to L1 without producing an invalid merged value. After profile validation and default resolution, `ResolveBindingConfig` requires the exact adapter and provider key sets for the generated application.
- <a id="wf-convention-017"></a> **WF-CONVENTION-017:** `development`, `test`, and `production` are conventional environment names. Custom lower-snake names MAY exist, but production behavior MUST be selected explicitly.
- <a id="wf-convention-018"></a> **WF-CONVENTION-018:** Environment variables and trusted process flags are limited to schema-declared `WAYFOUNDRY_` mappings and secret-reference indirections. Their precedence is above environment YAML, application YAML, and defaults; an arbitrary key-to-variable convention is forbidden.
- <a id="wf-convention-025"></a> **WF-CONVENTION-025:** An L2 `storage` overlay replaces the complete storage pair; it is not deep-merged. L1 rejects the field at merged-value validation and has no storage overlay. Local L2 `path` and `root` values are slash-separated repository-relative paths, reject `.` and `..` segments, resolve symlinks before use, and MUST remain beneath the repository root. The local adapters create missing private parent directories but reject an existing non-directory, symlink escape, or storage root shared by another configured application.
- <a id="wf-convention-026"></a> **WF-CONVENTION-026:** L2 storage has only these schema-declared secret-reference overrides. In decreasing precedence, the process flag and environment variable names are: `--storage-postgres-password-ref` / `WAYFOUNDRY_STORAGE_POSTGRES_PASSWORD_REF`, `--storage-postgres-tls-ca-certificate-ref` / `WAYFOUNDRY_STORAGE_POSTGRES_TLS_CA_CERTIFICATE_REF`, `--storage-object-access-key-id-ref` / `WAYFOUNDRY_STORAGE_OBJECT_ACCESS_KEY_ID_REF`, `--storage-object-secret-access-key-ref` / `WAYFOUNDRY_STORAGE_OBJECT_SECRET_ACCESS_KEY_REF`, `--storage-object-session-token-ref` / `WAYFOUNDRY_STORAGE_OBJECT_SESSION_TOKEN_REF`, `--storage-object-tls-ca-certificate-ref` / `WAYFOUNDRY_STORAGE_OBJECT_TLS_CA_CERTIFICATE_REF`, and `--storage-object-encryption-key-ref` / `WAYFOUNDRY_STORAGE_OBJECT_ENCRYPTION_KEY_REF`. Each value MUST itself be a valid `secret://` reference. L1 rejects every storage override; L2 rejects a mapping for an unselected storage kind or encryption mode as unused configuration.
- <a id="wf-convention-027"></a> **WF-CONVENTION-027:** Storage assembly is not part of the generated graph registry and has no application `init` hook. Trusted bootstrap loads the resolved typed configuration and calls `storage.Open` once. For L1 the sealed configuration selects the built-in in-memory pair and the secret resolver is never invoked. For L2 bootstrap supplies one `storage.SecretResolver` and the sealed configuration selects the exact integrated or production pair. Bootstrap passes the opaque opened backends and generated registry to the runtime. It MUST finish all checks and any L2 recovery before accepting work and MUST close partially opened resources in reverse order after any error.
- <a id="wf-convention-028"></a> **WF-CONVENTION-028:** PostgreSQL and object locators are assembled from their individual fields. The runtime MUST NOT accept or reconstruct configuration from a DSN, URL user information, query string, signed URL, ambient provider credential chain, home-directory file, or provider software-development-kit default. TLS is always enabled with certificate and host-name verification. A configured certificate reference is parsed as PEM and appended to the successfully loaded system trust pool; it never replaces verification or permits an empty trust pool.

## 11. Tests and release boundary

- <a id="wf-convention-019"></a> **WF-CONVENTION-019:** Graph tests MUST cover every route key, terminal outcome, category boundary, and declared budget override using the deterministic L1 test runtime.
- <a id="wf-convention-020"></a> **WF-CONVENTION-020:** Tool tests MUST cover contract validation, scope normalization, each declared outcome, redaction, retry/idempotency or reconciliation semantics, and approval preview where applicable.
- <a id="wf-convention-021"></a> **WF-CONVENTION-021:** Golden manifests and visualizations belong under `testdata/wayfoundry/golden` and MUST be regenerated only by an explicit update command.
- <a id="wf-convention-022"></a> **WF-CONVENTION-022:** `wayfoundry check --release` MUST fail for missing required tests, focused/skipped tests, stale golden files, development-only policy grants, placeholder scopes, or uncommitted generated output.
- <a id="wf-convention-023"></a> **WF-CONVENTION-023:** Hot reload MAY rebuild and start new development runs. It MUST NOT change the registry, manifest, configuration, or handler code of an already accepted run.
- <a id="wf-convention-024"></a> **WF-CONVENTION-024:** Resolved configuration precedence is, highest to lowest: trusted process flags; schema-declared environment variables and resolved secret references; the selected environment YAML; `application.yaml`; specification defaults. No layer may widen graph, tool, effect, scope, model, or limit capabilities declared by source and the generated manifest.

## 12. Why the rigidity is intentional

The fixed tree is part of the runtime interface. A reader or machine can locate a graph's contract, nodes, prompts, tests, tool boundaries, generated manifest, and source map without evaluating the program. The cost is reduced freedom to organize packages; the benefit is less registration code, static visualization, precise policy checks, and repeatable recovery. A project that needs arbitrary package layout can adapt its logic behind conventional nodes and tools, but it is not conforming if it changes the semantic layout itself.
