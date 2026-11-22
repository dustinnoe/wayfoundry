---
title: Application layout
summary: The conventional directories and filenames that let Wayfoundry discover, validate, and explain an application.
status: validated
audience: application authors, code reviewers, and tooling authors
normative: false
requirements: ["WF-CONVENTION-001", "WF-CONVENTION-007", "WF-NAME-002", "WF-FILE-001", "WF-FILE-005", "WF-COMPILER-001", "WF-GENERATOR-002", "WF-GENERATOR-007", "WF-AUTHOR-069"]
---

# Application layout

> **Explanatory, non-normative.** If this page and the specification differ, the specification wins.
>
> Wayfoundry is a proposed, unimplemented design. The exact convention rules are in [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md) (`WF-CONVENTION-*`, `WF-NAME-*`, `WF-FILE-*`, `WF-COMPILER-*`, `WF-GENERATOR-*`).

## What is it?

The layout is Wayfoundry’s canonical map from filesystem paths to workflow meaning. A file’s location identifies whether it defines an orchestrator, task, context graph, tool, pure core code, configuration, or generated registration.

```text
go.mod
go.sum
app/
  orchestrators/<name>/v1/
    graph.go
    contract.go
    node_<name>.go
    prompt_<node>.md.tmpl
    graph_test.go
  tasks/<name>/v1/
    ...
  contexts/<name>/v1/
    ...
  tools/<namespace>/<name>/v1/
    tool.go
    contract.go
    adapter.go
    tool_test.go
  core/<domain>/
config/
  application.yaml
  models.yaml
  policies.yaml
  environments/
    development.yaml
    test.yaml
    production.yaml
internal/
  adapters/<namespace>/<name>/v1/adapter.go
  modelproviders/<provider>/provider.go
  wayfoundrygen/
    registry.gen.go
    contracts.gen.go
    manifest.gen.json
    source_map.gen.json
    bindings/
      orchestrators/<name>/v1/binding.gen.go
      tasks/<name>/v1/binding.gen.go
      contexts/<name>/v1/binding.gen.go
      tools/<namespace>/<name>/v1/binding.gen.go
testdata/wayfoundry/{fixtures,golden}/
cmd/<service>/main.go
```

Not every optional node or prompt file appears in every graph. The path shape itself is consistent.

## Why does it exist?

The tree replaces repetitive registration and metadata. From `app/contexts/issue_snapshot/v1`, a person and the compiler can derive category, graph identifier (ID), and public major version before opening the code. Consistency also lets generators, editors, linters, and visualizers share one discovery model.

Rigidity is useful only when diagnostics are clear. Convention checks point to the unexpected path or name and explain the conventional home.

### Who depends on it?

Authors use it to know where new work belongs. The compiler uses it for discovery and identity checks. Reviewers use it to find contracts and topology quickly. Generators create it. Tooling can index it without executing arbitrary application code.

### When do you add each kind of directory?

- Add an **orchestrator** when coordinating child graphs is the main responsibility.
- Add a **task** for a bounded objective, especially one with domain effects.
- Add a **context** for information-producing, read-only workflow behavior.
- Add a **tool** for external or specialized capability at an enforced boundary.
- Add **core** code for pure deterministic functions shared by graphs or tools.
- Add **configuration** for deployment choices such as model aliases, runtime settings, and policy—not for redefining graph topology.

### Where does each concern live?

| Path/file | Meaning |
| --- | --- |
| `graph.go` | One graph’s declarative topology, dependencies, and graph-level options. |
| `contract.go` | Public input/output and private state data shapes for the owning component, as applicable. |
| `node_<name>.go` | One named unit of graph behavior whose name corresponds to the declaration. |
| `prompt_<node>.md.tmpl` | A reviewable prompt template associated with a model node. |
| `graph_test.go` | Contract, topology, category, and behavior tests near the graph. |
| `tool.go` | Tool declaration and effectful handler boundary. |
| `adapter.go` beside a non-pure tool | The one application-owned provider interface that the tool handler may acquire. Pure tools do not have this file. |
| `tool_test.go` | Contract, scope, effect, retry, and outcome tests. |
| `app/core/<domain>` | Pure functions with no runtime or external input/output (I/O) dependency. |
| `config/application.yaml` | Application ID, runtime specification, durability, storage, limits, and other validated application settings. |
| `config/models.yaml` and `config/policies.yaml` | Typed model-profile and authorization/approval configuration. |
| `internal/adapters/<namespace>/<name>/v1` | The trusted concrete implementation of the matching tool's narrow `Adapter` interface. Provider clients and credentials stay here. |
| `internal/modelproviders/<provider>` | The trusted model-provider implementation for the exact provider key referenced by `models.yaml`. |
| `internal/wayfoundrygen/bindings` | Generated typed graph/tool references and public contract aliases used by authored graph packages. |
| `internal/wayfoundrygen` | Compiler-generated typed registration, schemas, manifest, and source map; application authors do not hand-maintain it. |

### How do names become identity?

`config/application.yaml` declares `application_id` as a lowercase snake-case slug such as `acme`. It is the sole configured definition-ID prefix; the Go module path in `go.mod` is not a Wayfoundry ID. Definition IDs combine that slug with meaning derived from the conventional path and explicit major version. Source directory segments are lowercase snake case and definition-name segments are mechanically rendered as lowercase kebab case. For example, `app/tasks/triage_issue/v1` becomes `acme/task/triage-issue/v1`, while `app/tools/github/create_issue/v1` becomes `acme/tool/github/create-issue/v1`. Category directory names are plural in the filesystem (`tasks`) while the graph-ID category is singular (`task`). Tool namespace and tool name remain separate path segments.

A rename can change durable identity and recovery compatibility. Treat a rename of a persisted graph, node, tool, or contract version as an intentional migration, not cosmetic cleanup. The [persistence specification](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-MIGRATION-*`) governs compatibility.

Use the generator for a new component, then use compiler checks to catch a path/declaration mismatch. Generated registration remains derived output, but it is committed and regenerated with `wayfoundry compile`; `wayfoundry check` reports when that committed output is stale without rewriting it. Authored graph, contract, node, prompt, test, and configuration files remain the source.

## What do I write or configure?

Start with `go.mod` and the required identity/profile fields in `config/application.yaml`, then place authored definitions in their semantic directories and deployment choices in `config/`. Key each non-pure adapter record with the exact path suffix `<namespace>/<name>/v<major>` and each model-provider record with its exact provider key. A non-pure tool defines one narrow `Adapter` interface beside the tool. Generated `ResolveBindingConfig` gives trusted bootstrap one typed factory per key, and generated `Registry(bindings, adapters, providers)` accepts only the resulting key/build/configuration-bound receipts before work starts. Graph packages import child graphs and tools only through generated binding packages. Add tests beside graphs/tools and golden data under `testdata/wayfoundry`. Do not hand-edit generated bindings, registry, schemas, manifest, or source map.

## What does Wayfoundry guarantee?

Given a valid conventional tree, the compiler derives definition identities and roles deterministically without running application code. Equivalent canonical source/configuration produces deterministic generated output, and runtime startup checks that the generated registry, manifest, contracts, and digests agree.

## What can fail?

A misplaced or missing file, invalid name, case-folding collision, symlinked semantic path, category mismatch, stale generated file, module mismatch, illegal dependency edge, missing canonical binding key, or swapped/foreign binding receipt is a compile, assembly, or startup failure. Moving or renaming a definition can also make saved runs incompatible even when Go itself still compiles.

## Where is it specified?

- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): `WF-CONVENTION-*`, `WF-NAME-*`, `WF-FILE-*`, `WF-COMPILER-*`, `WF-GENERATOR-*`.
- [Runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): definition identity, compatibility, and conformance requirements.
- [Persistence and recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): migration and resume compatibility.

### Terms used here

| Term | Meaning |
| --- | --- |
| Conventional path | A path whose segments have documented meaning to the compiler. |
| Graph ID | The stable application-level name of a graph within its category and version. |
| Tool namespace | The grouping segment that prevents capability names from becoming a flat global list. |
| Public major version | The `v1`, `v2`, and similar package boundary for incompatible public-contract evolution. |
| Generated registration | Compiler-produced Go code that makes discovered components available without hand-written registries. |
| Binding configuration | The generated typed map from canonical adapter/provider keys to immutable deployment records and key-bound implementation receipts. |

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-COMPILER-001 — Compilation reads Go syntax and type information

<span id="explanation-wf-compiler-001"></span>
**Plain-language explanation.** Compilation reads Go syntax and type information statically, so application initialization and handler code cannot run merely because a developer asks for a manifest. This explains [WF-COMPILER-001](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-001).

<span id="example-wf-compiler-001"></span>
**Worked example.** Put panic("executed") in an invalid init function and compile; the compiler reports forbidden init syntax and completes without observing the panic or creating its sentinel file.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/no-execution/app/tasks/sample/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/no-execution/expected.json` (implementation gate).

#### WF-COMPILER-002 — The compiler examines every semantic directory confirms

<span id="explanation-wf-compiler-002"></span>
**Plain-language explanation.** The compiler examines every semantic directory, confirms its required files, type-checks it, accepts only approved declarations, and combines the result into one in-memory definition model. This explains [WF-COMPILER-002](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-002).

<span id="example-wf-compiler-002"></span>
**Worked example.** Add a valid context, a task missing contract.go, and a tool with a Go type error; one compile reports both invalid packages and includes only the valid context in its provisional model, with no output committed.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/compiler/full-semantic-scan` (implementation gate).

#### WF-COMPILER-003 — Before writing output the compiler validates the

<span id="explanation-wf-compiler-003"></span>
**Plain-language explanation.** Before writing output, the compiler validates the whole graph and contract system: reachability, identities, category rules, bounds, routes, joins, mappings, declarations, effects, limits, prompts, and schemas. This explains [WF-COMPILER-003](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-003).

<span id="example-wf-compiler-003"></span>
**Worked example.** Use a fixture with one unreachable node, an unbounded Repeat, a Switch without default, and an undeclared model; compilation reports all four before any registry file changes.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/pre-generation-validation/app/tasks/invalid/v1` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/pre-generation-validation/expected.json` (implementation gate).

#### WF-COMPILER-004 — Semantic application directories cannot hide definitions in

<span id="explanation-wf-compiler-004"></span>
**Plain-language explanation.** Semantic application directories cannot hide definitions in dynamic calls, reflection, initialization order, blank-import registration, function-valued topology, or mutable globals. This keeps the WF-COMPILER-004 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-COMPILER-004](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-004).

<span id="example-wf-compiler-004"></span>
**Worked example.** Construct topology through reflect.Call, register it from init via a blank import, and store it in a mutable function variable; static checking identifies each forbidden mechanism.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/dynamic-mechanisms/app/tasks/sample/v1` (implementation gate).

#### WF-COMPILER-005 — Package and call-graph analysis enforces dependency direction

<span id="explanation-wf-compiler-005"></span>
**Plain-language explanation.** Package and call-graph analysis enforces dependency direction and blocks direct effect routes, including indirect violations through helpers; graphs reach tools and peers only through generated bindings. This explains [WF-COMPILER-005](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-005).

<span id="example-wf-compiler-005"></span>
**Worked example.** Have a graph import an internal adapter through a local helper and another graph implementation directly; the compiler follows both edges and rejects them, while an app/core pure import remains accepted.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/compiler/forbidden-dependencies` (implementation gate).

#### WF-COMPILER-006 — Diagnostics have a platform-independent order based on

<span id="explanation-wf-compiler-006"></span>
**Plain-language explanation.** Diagnostics have a platform-independent order based on normalized path, byte offset, requirement ID, and message, so the same invalid repository yields the same set everywhere. This explains [WF-COMPILER-006](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-006).

<span id="example-wf-compiler-006"></span>
**Worked example.** Compile a five-error fixture on Windows and Linux; serialize diagnostics as JSON and compare bytes after path normalization, obtaining identical ordered arrays.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/diagnostic-order/source` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/diagnostic-order/expected.json` (implementation gate).

#### WF-COMPILER-007 — Warnings do not alter definition identity but

<span id="explanation-wf-compiler-007"></span>
**Plain-language explanation.** Warnings do not alter definition identity, but release mode promotes warnings in semantic application code to blocking errors. This keeps the WF-COMPILER-007 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-COMPILER-007](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-007).

<span id="example-wf-compiler-007"></span>
**Worked example.** Add a semantic deprecation warning without changing topology; ordinary compile keeps the previous definition digest, while wayfoundry check --release fails at that warning.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/compiler/warning-digest` (implementation gate).

#### WF-COMPILER-008 — Compilation is offline and resolves only the

<span id="explanation-wf-compiler-008"></span>
**Plain-language explanation.** Compilation is offline and resolves only the locked Go module graph; an absent module or generated dependency is a reproducible local failure, never an implicit download. This explains [WF-COMPILER-008](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-008).

<span id="example-wf-compiler-008"></span>
**Worked example.** Remove one module from the local cache, disable network access, and compile with go.sum locked; the command reports the exact unavailable module without a network attempt.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/offline-locked-modules/go.mod` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/offline-locked-modules/go.sum` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/offline-locked-modules/expected.json` (implementation gate).

#### WF-COMPILER-009 — Digest input normalizes source encoding and line

<span id="explanation-wf-compiler-009"></span>
**Plain-language explanation.** Digest input normalizes source encoding and line endings; formatting and ordinary comments are nonsemantic, while required documentation and literal contents still contribute. This explains [WF-COMPILER-009](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-009).

<span id="example-wf-compiler-009"></span>
**Worked example.** Compile gofmt output versus oddly spaced line-feed (LF) and carriage-return line-feed (CRLF) variants with an extra ordinary comment; semantic digests match. Edit the required Graph purpose or a string literal and the digest changes.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/compiler/source-normalization` (implementation gate).

#### WF-COMPILER-010 — The definition digest represents the complete executable

<span id="explanation-wf-compiler-010"></span>
**Plain-language explanation.** The definition digest represents the complete executable definition—semantic model, schemas, prompts, finite limits, bindings, policy, and relevant configuration—not incidental file metadata. This explains [WF-COMPILER-010](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-010).

<span id="example-wf-compiler-010"></span>
**Worked example.** Touch source timestamps and compile, then change the transition limit and compile again; timestamp-only output retains the digest, while the limit edit changes it.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/compiler/definition-digest-inputs` (implementation gate).

#### WF-COMPILER-011 — source digest covers canonical semantic Go files

<span id="explanation-wf-compiler-011"></span>
**Plain-language explanation.** source_digest covers canonical semantic Go files only, prompt_digest covers normalized prompts, and definition_digest includes both semantic domains while excluding generated output. This explains [WF-COMPILER-011](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-011).

<span id="example-wf-compiler-011"></span>
**Worked example.** Edit only prompt_rank_evidence: source_digest stays fixed while prompt_digest and definition_digest change. Edit registry.gen.go: none of those source identities change.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/compiler/digest-separation` (implementation gate).

#### WF-COMPILER-012 — Generated startup code carries source and definition

<span id="explanation-wf-compiler-012"></span>
**Plain-language explanation.** Generated startup code carries source and definition digests and refuses to assemble a manifest whose embedded values disagree. This keeps the WF-COMPILER-012 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-COMPILER-012](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-012).

<span id="example-wf-compiler-012"></span>
**Worked example.** Start with the issue-triage registry and manifest, then replace manifest definition_digest with zeros; registry startup reports the mismatch before accepting a run.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/compiler/startup-digest-mismatch/manifest.json` (implementation gate).

#### WF-COMPILER-013 — Core and tools cannot control graph routing

<span id="explanation-wf-compiler-013"></span>
**Plain-language explanation.** Core and tools cannot control graph routing or depend upward on graphs or generated runtime internals; when static analysis cannot prove that boundary, compilation stops. This explains [WF-COMPILER-013](../reference/specification/APPLICATION_CONVENTIONS.md#wf-compiler-013).

<span id="example-wf-compiler-013"></span>
**Worked example.** Have app/core/decision return a handler symbol selected from input and import internal/wayfoundrygen; call-graph analysis rejects both topology influence and upward dependency, while returning a typed Decision value passes.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/topology-boundary/app/core/decision/decision.go` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/topology-boundary/app/tasks/sample/v1/node_decide.go` (implementation gate).

#### WF-CONVENTION-001 — Wayfoundry treats its published application tree as

<span id="explanation-wf-convention-001"></span>
**Plain-language explanation.** Wayfoundry treats its published application tree as part of the language, so a definition outside that tree is an error rather than an alternate layout to discover. This explains [WF-CONVENTION-001](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-001).

<span id="example-wf-convention-001"></span>
**Worked example.** Place an otherwise valid task graph at app/workflows/triage/v1/graph.go and run wayfoundry check; the diagnostic identifies the misplaced definition and no graph is emitted.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/convention/misplaced-definition/app/workflows/triage/v1/graph.go` (implementation gate).

#### WF-CONVENTION-002 — A definition's path contributes to its durable

<span id="explanation-wf-convention-002"></span>
**Plain-language explanation.** A definition's path contributes to its durable identity; moving it is an identity change that has to be evaluated like any other compatibility change. This explains [WF-CONVENTION-002](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-002).

<span id="example-wf-convention-002"></span>
**Worked example.** Move app/tasks/resolve_issue/v1 to app/tasks/resolve_report/v1 and compile both revisions; the graph ID changes from acme/task/resolve-issue/v1 to acme/task/resolve-report/v1 and an old checkpoint cannot resume without a migration.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/fixtures/checkpoints.json), planned fixture `docs/reference/conformance/cases/convention/moved-task/app/tasks/resolve_report/v1/graph.go` (implementation gate).

#### WF-CONVENTION-003 — Version 0 1 deliberately fixes semantic directory

<span id="explanation-wf-convention-003"></span>
**Plain-language explanation.** Version 0.1 deliberately fixes semantic directory names, filenames, version syntax, and registry location instead of offering layout-remapping settings. This keeps the WF-CONVENTION-003 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-CONVENTION-003](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-003).

<span id="example-wf-convention-003"></span>
**Worked example.** Add graph_filename: workflow.go and generated_root: build/registry to application.yaml; schema validation reports both as unknown rather than relocating source or output.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/convention/layout-escape/config/application.yaml` (implementation gate).

#### WF-CONVENTION-004 — Every graph has topology contracts and one

<span id="explanation-wf-convention-004"></span>
**Plain-language explanation.** Every graph has topology, contracts, and one file per referenced node; model nodes additionally have prompts, while the release gate also expects the graph test file. This explains [WF-CONVENTION-004](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-004).

<span id="example-wf-convention-004"></span>
**Worked example.** Delete node_create_issue.go from the resolve_issue example while Graph still references CreateIssue; ordinary check reports the missing handler file, and a separate fixture with no graph_test.go fails release checking.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/node_create_issue.go), planned fixture `docs/reference/conformance/cases/convention/graph-files-missing/app/tasks/resolve_issue/v1` (implementation gate).

#### WF-CONVENTION-005 — A tool always has declaration contract and

<span id="explanation-wf-convention-005"></span>
**Plain-language explanation.** A tool always has declaration, contract, and release test files; effectful tools also expose one application-owned adapter interface, while pure tools expose none. This explains [WF-CONVENTION-005](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-005).

<span id="example-wf-convention-005"></span>
**Worked example.** Compile the write tool issues/create without adapter.go and a pure-tool fixture with adapter.go; each fails for the opposite structural reason, and release mode also detects a missing tool_test.go.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/adapter.go), planned fixture `docs/reference/conformance/cases/convention/tool-file-matrix` (implementation gate).

#### WF-CONVENTION-006 — Code under app core is a deterministic

<span id="explanation-wf-convention-006"></span>
**Plain-language explanation.** Code under app/core is a deterministic domain layer: all inputs are explicit and it has no workflow, provider, persistence, process, clock, randomness, or mutable-global dependencies. This explains [WF-CONVENTION-006](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-006).

<span id="example-wf-convention-006"></span>
**Worked example.** Add os.Getenv and time.Now calls to app/core/scoring/rank.go; call-graph analysis rejects both even if the graph reaches the function only through a handler.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/convention/impure-core/app/core/scoring/rank.go` (implementation gate), planned fixture `docs/reference/conformance/cases/convention/pure-core/app/core/scoring/rank.go` (implementation gate).

#### WF-CONVENTION-007 — Startup assembly lives in cmd concrete adapters

<span id="explanation-wf-convention-007"></span>
**Plain-language explanation.** Startup assembly lives in cmd, concrete adapters and model providers occupy predictable internal paths, and graph code sees other definitions only through generated typed bindings. This explains [WF-CONVENTION-007](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-007).

<span id="example-wf-convention-007"></span>
**Worked example.** The issue-triage main package binds internal adapter implementations to generated receipts; changing an adapter path to internal/adapters/search/code/v2 or importing its implementation from a graph produces a convention error.

**Concrete evidence.** [artifact](../examples/issue-triage/source/cmd/issue-triage/main.go), [artifact](../examples/issue-triage/source/internal/adapters/search/code/v1/adapter.go), [artifact](../examples/issue-triage/source/internal/modelproviders/configured_provider/provider.go), planned fixture `docs/reference/conformance/cases/convention/misplaced-implementation` (implementation gate).

#### WF-CONVENTION-008 — Semantic definitions have to be real files

<span id="explanation-wf-convention-008"></span>
**Plain-language explanation.** Semantic definitions have to be real files beneath the repository root; aliases and symbolic links cannot manufacture an accepted definition path. This explains [WF-CONVENTION-008](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-008).

<span id="example-wf-convention-008"></span>
**Worked example.** Create app/tasks/linked/v1 as a symlink to a directory outside the repository and compile; canonical-path resolution reports the escape and emits no linked graph.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/convention/symlink-definition/setup.json` (implementation gate).

#### WF-CONVENTION-009 — The application root has four mandatory identity

<span id="explanation-wf-convention-009"></span>
**Plain-language explanation.** The application root has four mandatory identity and profile fields, and its schema is closed so misspelled or invented fields are visible errors. This explains [WF-CONVENTION-009](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-009).

<span id="example-wf-convention-009"></span>
**Worked example.** Validate application.yaml after removing runtime_spec_version and adding runtime_version; validation reports the missing required field and the unknown replacement. The recorded result makes the WF-CONVENTION-009 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/missing-root-fields/application.yaml` (implementation gate).

#### WF-CONVENTION-010 — Only application id prefixes Wayfoundry definition identities

<span id="explanation-wf-convention-010"></span>
**Plain-language explanation.** Only application_id prefixes Wayfoundry definition identities; the ordinary Go module path remains a build concern and is not duplicated into runtime configuration. This explains [WF-CONVENTION-010](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-010).

<span id="example-wf-convention-010"></span>
**Worked example.** Compile the same acme application under two different go.mod module paths; both manifests retain acme/task/triage/v1, while adding module_path to application.yaml is rejected.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/convention/module-path-a/go.mod` (implementation gate), planned fixture `docs/reference/conformance/cases/convention/module-path-b/go.mod` (implementation gate).

#### WF-CONVENTION-011 — This draft's application configuration accepts exactly runtime

<span id="explanation-wf-convention-011"></span>
**Plain-language explanation.** This draft's application configuration accepts exactly runtime specification version 0.1.0-draft and the durability values L1 or L2. This explains [WF-CONVENTION-011](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-011).

<span id="example-wf-convention-011"></span>
**Worked example.** Validate three configurations using 0.2.0, L3, and the accepted 0.1.0-draft/L2 pair; only the accepted pair reaches compilation.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/unsupported-profile/application.yaml` (implementation gate).

#### WF-CONVENTION-012 — All generated application artifacts have one fixed

<span id="explanation-wf-convention-012"></span>
**Plain-language explanation.** All generated application artifacts have one fixed home, internal/wayfoundrygen, which makes their location predictable to tools and readers. This keeps the WF-CONVENTION-012 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-CONVENTION-012](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-012).

<span id="example-wf-convention-012"></span>
**Worked example.** Run compilation on issue-triage and inspect the plan; registry.gen.go and bindings are under internal/wayfoundrygen, and a generated_root configuration key is rejected.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/bindings/tasks/resolve_issue/v1/binding.gen.go), [artifact](../reference/schemas/application-config.schema.json).

#### WF-CONVENTION-013 — Wayfoundry reads a deliberately small YAML subset

<span id="explanation-wf-convention-013"></span>
**Plain-language explanation.** Wayfoundry reads a deliberately small YAML subset so one visible value has one meaning and parsing does not depend on aliases, tags, merge behavior, or implicit scalar conversions. This explains [WF-CONVENTION-013](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-013).

<span id="example-wf-convention-013"></span>
**Worked example.** Feed configuration with duplicate durability keys, an anchor and merge key, and an unquoted date-like scalar; parsing stops with deterministic YAML-profile diagnostics.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/config/forbidden-yaml/application.yaml` (implementation gate), [artifact](../reference/schemas/application-config.schema.json).

#### WF-CONVENTION-014 — Local configuration paths are portable slash-separated locations

<span id="explanation-wf-convention-014"></span>
**Plain-language explanation.** Local configuration paths are portable slash-separated locations beneath the repository, while remote storage is described through separate connection fields instead of filesystem-like strings. This explains [WF-CONVENTION-014](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-014).

<span id="example-wf-convention-014"></span>
**Worked example.** Validate storage paths C:\data\run.db, ../run.db, and var/wayfoundry/runtime.db; only the final repository-relative path is accepted, and PostgreSQL uses host, port, and database fields.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/path-portability/application.yaml` (implementation gate).

#### WF-CONVENTION-015 — Durations use one positive whole-number quantity and

<span id="explanation-wf-convention-015"></span>
**Plain-language explanation.** Durations use one positive whole-number quantity and one of four units, avoiding fractional or compound spellings that could canonicalize differently. This explains [WF-CONVENTION-015](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-015).

<span id="example-wf-convention-015"></span>
**Worked example.** Validate wall_clock values 15m, 1.5h, 1h30m, and 0s; 15m resolves and the other three produce duration-format errors. The recorded result makes the WF-CONVENTION-015 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/duration-syntax/application.yaml` (implementation gate).

#### WF-CONVENTION-016 — Environment overlays follow field-specific replacement rules then

<span id="explanation-wf-convention-016"></span>
**Plain-language explanation.** Environment overlays follow field-specific replacement rules, then the entire merged value is validated and defaulted; they are not generic recursive YAML merges. This explains [WF-CONVENTION-016](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-016).

<span id="example-wf-convention-016"></span>
**Worked example.** Overlay an L2 base adapter record with only endpoint and omit credential_ref; the resolved record loses the credential field, while unmentioned adapter keys remain. Changing that base to L1 while inherited storage remains fails merged-value validation.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../examples/issue-triage/source/config/environments/development.yaml), planned fixture `docs/reference/conformance/cases/config/typed-overlay` (implementation gate).

#### WF-CONVENTION-017 — Development test and production are the familiar

<span id="explanation-wf-convention-017"></span>
**Plain-language explanation.** Development, test, and production are the familiar environment names; custom lower-snake names are allowed, but production semantics never activate merely because a name resembles production. This explains [WF-CONVENTION-017](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-017).

<span id="example-wf-convention-017"></span>
**Worked example.** Select custom environment preprod without the production selector and compare it with explicitly selected production; only the latter activates production behavior.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/environments/development.yaml), planned fixture `docs/reference/conformance/cases/config/custom-environment/config/environments/preprod.yaml` (implementation gate).

#### WF-CONVENTION-018 — Only documented WAYFOUNDRY variables trusted flags and

<span id="explanation-wf-convention-018"></span>
**Plain-language explanation.** Only documented WAYFOUNDRY_ variables, trusted flags, and secret-reference indirections can override configuration; key names do not automatically turn into environment-variable names. This explains [WF-CONVENTION-018](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-018).

<span id="example-wf-convention-018"></span>
**Worked example.** Set WAYFOUNDRY_LIMITS_CONCURRENCY and an invented WAYFOUNDRY_ADAPTERS_SEARCH_CODE_ENDPOINT; the declared limit mapping applies and the invented mapping is reported as unknown. The recorded result makes the WF-CONVENTION-018 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../reference/schemas/environment-config.schema.json), planned fixture `docs/reference/conformance/cases/config/environment-mappings/process.json` (implementation gate).

#### WF-CONVENTION-019 — Graph tests exercise all routing choices terminal

<span id="explanation-wf-convention-019"></span>
**Plain-language explanation.** Graph tests exercise all routing choices, terminal results, category boundaries, and locally overridden budgets against the deterministic process-local runtime. This keeps the WF-CONVENTION-019 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-CONVENTION-019](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-019).

<span id="example-wf-convention-019"></span>
**Worked example.** Run the proposed issue-triage graph suite with create and noop routes, success and empty terminals, an illegal category call, and a reduced transition budget; release checking reports any uncovered vector.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/release/graph-coverage/app/orchestrators/issue_triage/v1/graph_test.go` (implementation gate), [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go).

#### WF-CONVENTION-020 — Tool tests cover their wire contracts normalized

<span id="explanation-wf-convention-020"></span>
**Plain-language explanation.** Tool tests cover their wire contracts, normalized authorization scope, every outcome, observation redaction, replay strategy, and the approval preview for effectful operations. This explains [WF-CONVENTION-020](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-020).

<span id="example-wf-convention-020"></span>
**Worked example.** Exercise issues/create with invalid input, canonical repository scope, OK and Unknown outcomes, a redacted token, an idempotent replay, and its safe preview; remove the Unknown case and release checking identifies that gap.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), [artifact](../examples/issue-triage/fixtures/tool-outcome-create.json), planned fixture `docs/reference/conformance/cases/release/tool-coverage/app/tools/issues/create/v1/tool_test.go` (implementation gate).

#### WF-CONVENTION-021 — Reviewed manifest and visualization snapshots live in

<span id="explanation-wf-convention-021"></span>
**Plain-language explanation.** Reviewed manifest and visualization snapshots live in one golden directory and change only through a deliberate update command, not as an incidental test side effect. This explains [WF-CONVENTION-021](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-021).

<span id="example-wf-convention-021"></span>
**Worked example.** Run ordinary tests after changing topology; testdata/wayfoundry/golden/manifest.json remains untouched and the test fails with a diff until wayfoundry test --update-golden is invoked explicitly.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/release/golden-update/testdata/wayfoundry/golden/manifest.json` (implementation gate).

#### WF-CONVENTION-022 — The release gate blocks known incompleteness absent

<span id="explanation-wf-convention-022"></span>
**Plain-language explanation.** The release gate blocks known incompleteness: absent or disabled tests, stale snapshots, development-only grants, placeholder scopes, and generated files that are stale or uncommitted. This explains [WF-CONVENTION-022](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-022).

<span id="example-wf-convention-022"></span>
**Worked example.** Prepare one fixture with a skipped graph test, github:repository/{replace_me} scope, stale manifest, and an untracked registry.gen.go; a single release check lists every blocking condition.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/release/all-blockers` (implementation gate), [artifact](../examples/issue-triage/source/config/policies.yaml).

#### WF-CONVENTION-023 — Development reload can create a new build

<span id="explanation-wf-convention-023"></span>
**Plain-language explanation.** Development reload can create a new build for later runs, but an accepted run remains pinned to the registry, manifest, configuration, prompts, and handlers it began with. This explains [WF-CONVENTION-023](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-023).

<span id="example-wf-convention-023"></span>
**Worked example.** Suspend run A, edit DecideResolution, and trigger hot reload; run B uses the new digest while resuming run A either uses its pinned build or rejects a digest mismatch instead of switching code.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/resume-record.json), planned fixture `docs/reference/conformance/cases/development/hot-reload-pinning` (implementation gate).

#### WF-CONVENTION-024 — Configuration resolves in a fixed order from

<span id="explanation-wf-convention-024"></span>
**Plain-language explanation.** Configuration resolves in a fixed order from trusted flags down to defaults, and later deployment layers can only narrow capabilities already declared by source and manifest. This explains [WF-CONVENTION-024](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-024).

<span id="example-wf-convention-024"></span>
**Worked example.** Set concurrency to 4 by default, 3 in application YAML, 2 in environment YAML, and 1 by a trusted flag; resolution yields 1. A flag attempting to add an undeclared model profile is rejected.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../examples/issue-triage/source/config/environments/development.yaml), planned fixture `docs/reference/conformance/cases/config/precedence/process.json` (implementation gate).

#### WF-CONVENTION-025 — An L2 storage overlay replaces metadata and

<span id="explanation-wf-convention-025"></span>
**Plain-language explanation.** An L2 storage overlay replaces metadata and artifact storage as one pair; local paths remain physically inside the repository, private, and exclusive to one configured application. L1 has no authored storage field. This explains [WF-CONVENTION-025](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-025).

<span id="example-wf-convention-025"></span>
**Worked example.** Overlay only a metadata member onto an L2 pair and validate; the incomplete replacement fails instead of inheriting artifacts. A separate local path resolving through a symlink outside the repository also fails.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), [artifact](../reference/schemas/environment-config.schema.json), planned fixture `docs/reference/conformance/cases/config/storage-overlay` (implementation gate), planned fixture `docs/reference/conformance/cases/config/storage-symlink-escape` (implementation gate).

#### WF-CONVENTION-026 — Storage secrets have a closed list of

<span id="explanation-wf-convention-026"></span>
**Plain-language explanation.** Storage secrets have a closed list of flag and environment mappings, each carrying a secret:// reference; mappings irrelevant to the selected backend or encryption mode are treated as errors. This explains [WF-CONVENTION-026](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-026).

<span id="example-wf-convention-026"></span>
**Worked example.** For local SQLite/filesystem L2, set WAYFOUNDRY_STORAGE_POSTGRES_PASSWORD_REF=plain-text; resolution reports both an invalid secret reference and an unused PostgreSQL override. The same override is categorically invalid under L1.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/storage-secret-overrides/process.json` (implementation gate).

#### WF-CONVENTION-027 — Trusted bootstrap opens the selected storage pair

<span id="explanation-wf-convention-027"></span>
**Plain-language explanation.** Trusted bootstrap opens the selected storage pair once, outside the generated graph registry, completes validation and L2 recovery before work, and unwinds partially opened resources in reverse order after an error. This explains [WF-CONVENTION-027](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-027).

<span id="example-wf-convention-027"></span>
**Worked example.** Open metadata successfully, fail artifact opening, and record calls; bootstrap closes metadata, never accepts work, and never uses an init hook. In L1 it opens the fixed in-memory pair without consulting a secret resolver.

**Concrete evidence.** [artifact](../examples/issue-triage/source/cmd/issue-triage/main.go), planned fixture `docs/reference/conformance/cases/bootstrap/storage-open-order/trace.json` (implementation gate).

#### WF-CONVENTION-028 — Production storage endpoints are assembled from typed

<span id="explanation-wf-convention-028"></span>
**Plain-language explanation.** Production storage endpoints are assembled from typed fields, never opaque connection strings or ambient credentials, and every Transport Layer Security (TLS) connection verifies both trust and host identity using system roots plus any valid configured certificate. This explains [WF-CONVENTION-028](../reference/specification/APPLICATION_CONVENTIONS.md#wf-convention-028).

<span id="example-wf-convention-028"></span>
**Worked example.** Supply a PostgreSQL data source name (DSN) with an embedded password and an object signed Uniform Resource Locator (URL); validation rejects both. Then supply decomposed fields with a malformed Privacy-Enhanced Mail (PEM) certificate-authority (CA) value; opening fails without replacing or disabling the system trust pool.

**Concrete evidence.** [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/remote-storage-locators/application.yaml` (implementation gate), planned fixture `docs/reference/conformance/cases/bootstrap/invalid-storage-ca/trace.json` (implementation gate).

#### WF-FILE-001 — A graph go file is reserved for

<span id="explanation-wf-file-001"></span>
**Plain-language explanation.** A graph.go file is reserved for the one documented topology and a small closed set of static declarations; handler bodies, mutable globals, initialization, and unrelated code belong elsewhere. This explains [WF-FILE-001](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-001).

<span id="example-wf-file-001"></span>
**Worked example.** Add var attempts = 0 and func Validate(...) to the issue-triage graph.go while retaining a same-file const routeCreate = "create"; checking rejects the variable and handler but records the constant's source span and resolved value.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/files/graph-go-extras/app/orchestrators/issue_triage/v1/graph.go` (implementation gate).

#### WF-FILE-002 — The constructor spells the same graph category

<span id="explanation-wf-file-002"></span>
**Plain-language explanation.** The constructor spells the same graph category as its containing directory, preventing code and path from giving conflicting answers. This keeps the WF-FILE-002 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-FILE-002](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-002).

<span id="example-wf-file-002"></span>
**Worked example.** Change flow.Orchestrator to flow.Task in app/orchestrators/issue_triage/v1/graph.go; compilation reports the task/orchestrator mismatch at the constructor.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/files/category-mismatch/app/orchestrators/issue_triage/v1/graph.go` (implementation gate).

#### WF-FILE-003 — Each Graph declaration has a precisely shaped

<span id="explanation-wf-file-003"></span>
**Plain-language explanation.** Each Graph declaration has a precisely shaped two-part comment: a short purpose sentence and nonempty semantics, from which public contract text and the manifest description are derived mechanically. This explains [WF-FILE-003](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-003).

<span id="example-wf-file-003"></span>
**Worked example.** Compile the issue-triage comment and observe description "Coordinate issue triage." plus its normalized semantics; replace it with "Graph: Coordinate issue triage." and checking rejects the missing remainder.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/files/graph-comment-missing-semantics/app/tasks/sample/v1/graph.go` (implementation gate).

#### WF-FILE-004 — Topology is learned by parsing the closed

<span id="explanation-wf-file-004"></span>
**Plain-language explanation.** Topology is learned by parsing the closed declaration grammar, never by executing graph.go or asking application code to construct a graph dynamically. This explains [WF-FILE-004](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-004).

<span id="example-wf-file-004"></span>
**Worked example.** Replace the direct flow.Seq declaration with buildGraph(), where buildGraph reads an environment variable; compilation rejects the call without executing it or reading the process environment.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/files/dynamic-graph-builder/app/tasks/resolve_issue/v1/graph.go` (implementation gate).

#### WF-FILE-005 — Graphs refer to child graphs and tools

<span id="explanation-wf-file-005"></span>
**Plain-language explanation.** Graphs refer to child graphs and tools through generated versioned bindings that reveal only input, output, and one typed reference; implementation state and constructors stay private. This explains [WF-FILE-005](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-005).

<span id="example-wf-file-005"></span>
**Worked example.** The resolve_issue graph imports the generated issues/create v1 binding. A fixture importing app/tools/issues/create/v1 directly or assigning a string ID to V1 fails, and the binding exposes no State or Adapter symbol.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/bindings/tools/issues/create/v1/binding.gen.go), planned fixture `docs/reference/conformance/cases/files/direct-child-import` (implementation gate).

#### WF-FILE-006 — A graph contract file contains Input State

<span id="explanation-wf-file-006"></span>
**Plain-language explanation.** A graph contract file contains Input, State, Output, and only types reachable from them; workflow execution, providers, effects, and topology stay out of this data boundary. This explains [WF-FILE-006](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-006).

<span id="example-wf-file-006"></span>
**Worked example.** Add a database client field and a flow.Seq variable to resolve_issue/contract.go; the compiler reports the provider type and topology declaration while retaining the three contract structs.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/contract.go), planned fixture `docs/reference/conformance/cases/files/contract-go-extras/app/tasks/resolve_issue/v1/contract.go` (implementation gate).

#### WF-FILE-007 — Persisted contract fields have explicit lower-snake JSON

<span id="explanation-wf-file-007"></span>
**Plain-language explanation.** Persisted contract fields have explicit lower-snake JSON names and no anonymous embedding, ignored fields, collisions, or custom serialization that could hide the actual wire shape. This explains [WF-FILE-007](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-007).

<span id="example-wf-file-007"></span>
**Worked example.** Define Repository with json:"repository", embed Metadata anonymously, and add Secret json:"-"; schema generation retains repository and rejects the embedded and ignored fields.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/contract.go), planned fixture `docs/reference/conformance/cases/contracts/json-field-shape/contract.go` (implementation gate).

#### WF-FILE-008 — Contract scalars come from a closed portable

<span id="explanation-wf-file-008"></span>
**Plain-language explanation.** Contract scalars come from a closed portable set, and integer schemas apply both the Go range and the interoperable JSON-number range so values round-trip consistently. This explains [WF-FILE-008](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-008).

<span id="example-wf-file-008"></span>
**Worked example.** Compile fields int64 issue_number, uint64 cursor, int count, float32 score, and []byte payload; only int64 is accepted, with schema bounds capped at ±(2^53-1).

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/contract.go), [artifact](../examples/issue-triage/fixtures/contracts/resolve-issue.input.schema.json), planned fixture `docs/reference/conformance/cases/contracts/unsupported-scalars/contract.go` (implementation gate).

#### WF-FILE-009 — Portable semantic values use Wayfoundry's time duration

<span id="explanation-wf-file-009"></span>
**Plain-language explanation.** Portable semantic values use Wayfoundry's time, duration, Uniform Resource Identifier (URI), Universally Unique Identifier (UUID), and decimal wrappers; standard-library, third-party, or user-custom serialization substitutes are not contract types. This explains [WF-FILE-009](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-009).

<span id="example-wf-file-009"></span>
**Worked example.** Replace wayfoundry.Time received_at with time.Time and add MarshalJSON; compilation rejects both. A canonical wrapper fixture accepts 2026-11-21T12:00:00Z and rejects an offset timestamp.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/contracts/wrapper-types/contract.go` (implementation gate), [artifact](../reference/schemas/common.schema.json).

#### WF-FILE-010 — Validation tags use seven directives in one

<span id="explanation-wf-file-010"></span>
**Plain-language explanation.** Validation tags use seven directives in one canonical order with type-appropriate, noncontradictory values; bounded collections and ordinary strings carry explicit maxima. This explains [WF-FILE-010](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-010).

<span id="example-wf-file-010"></span>
**Worked example.** Compile string tags validate:"required,max=255,resource_name" and validate:"max=20,required", plus an unbounded []string; the canonical resource tag passes while the reordered tag and missing collection max fail.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/contract.go), planned fixture `docs/reference/conformance/cases/contracts/validation-directives/contract.go` (implementation gate).

#### WF-FILE-011 — Each node file owns one matching handler

<span id="explanation-wf-file-011"></span>
**Plain-language explanation.** Each node file owns one matching handler and a bounded normalized description; model-node boundary structs are local, and only single-handler deterministic helpers can remain beside it. This explains [WF-FILE-011](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-011).

<span id="example-wf-file-011"></span>
**Worked example.** node_rank_evidence.go declares RankEvidence and its prompt/response structs. Add a second handler and a 241-character first paragraph; checking reports both, while the original description projects verbatim after removing the symbol.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_rank_evidence.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/files/node-shape/app/contexts/evidence_search/v1/node_rank_evidence.go` (implementation gate).

#### WF-FILE-012 — A handler reaches tools models artifacts clock

<span id="explanation-wf-file-012"></span>
**Plain-language explanation.** A handler reaches tools, models, artifacts, clock, randomness, and child graphs through typed context capabilities, while deployment configuration remains outside graph code. This explains [WF-FILE-012](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-012).

<span id="example-wf-file-012"></span>
**Worked example.** Modify DecideResolution to call os.Getenv for a model name and ctx.Lookup("storage"); compilation rejects environment access and the nonexistent service locator, while ctx.Model with the declared profile remains valid.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_decide_resolution.go), planned fixture `docs/reference/conformance/cases/files/handler-config-access/node_decide_resolution.go` (implementation gate).

#### WF-FILE-013 — Graph packages cannot import direct effect routes

<span id="explanation-wf-file-013"></span>
**Plain-language explanation.** Graph packages cannot import direct effect routes such as network clients, database drivers, process execution, filesystem mutation, environment APIs, or provider software-development kits. This explains [WF-FILE-013](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-013).

<span id="example-wf-file-013"></span>
**Worked example.** Add net/http and os/exec imports to GatherEvidence; package analysis rejects both even if their calls are hidden in a private helper.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_gather_evidence.go), planned fixture `docs/reference/conformance/cases/files/direct-effect-imports/node_gather_evidence.go` (implementation gate).

#### WF-FILE-014 — A handler's typed signature and topology position

<span id="explanation-wf-file-014"></span>
**Plain-language explanation.** A handler's typed signature and topology position determine one node kind within a graph major; reusing the symbol as two different kinds is ambiguous and invalid. This explains [WF-FILE-014](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-014).

<span id="example-wf-file-014"></span>
**Worked example.** Use Decide once as a flow.Switch router and again as a deterministic Seq node; the compiler reports the conflicting inferred kinds at both references.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/files/multiple-node-kinds/app/tasks/sample/v1/graph.go` (implementation gate).

#### WF-FILE-015 — Every convention diagnostic carries enough stable context

<span id="explanation-wf-file-015"></span>
**Plain-language explanation.** Every convention diagnostic carries enough stable context to locate and classify the problem: file, line, column, graph identity, and governing requirement. This explains [WF-FILE-015](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-015).

<span id="example-wf-file-015"></span>
**Worked example.** Introduce a constructor mismatch at line 12 column 13 of resolve_issue/graph.go; the diagnostic includes that normalized path and position, issue-triage/task/resolve-issue/v1, and WF-FILE-002.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/files/diagnostic-context/expected.json` (implementation gate).

#### WF-FILE-016 — A model handler maps to one adjacent

<span id="explanation-wf-file-016"></span>
**Plain-language explanation.** A model handler maps to one adjacent prompt filename by reversible lower-snake conversion of its symbol. This keeps the WF-FILE-016 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-FILE-016](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-016).

<span id="example-wf-file-016"></span>
**Worked example.** RankEvidence resolves to prompt_rank_evidence.md.tmpl; renaming the file to prompt_RankEvidence.md.tmpl makes the model node's prompt missing rather than case-insensitively discovering it.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_rank_evidence.go), [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), planned fixture `docs/reference/conformance/cases/files/prompt-name-mismatch` (implementation gate).

#### WF-FILE-017 — Prompt templates support escaped fields simple boolean

<span id="explanation-wf-file-017"></span>
**Plain-language explanation.** Prompt templates support escaped fields, simple boolean or enum conditions, and bounded contract iteration; they cannot call functions, include files, read the environment, or use general Go-template behavior. This explains [WF-FILE-017](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-017).

<span id="example-wf-file-017"></span>
**Worked example.** Render the rank prompt's bounded evidence loop, then add {{ env "TOKEN" }} and {{ template "partial" }}; compilation rejects both constructs without reading TOKEN or another file.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), planned fixture `docs/reference/conformance/cases/prompts/forbidden-functions/prompt_rank_evidence.md.tmpl` (implementation gate).

#### WF-FILE-018 — Every prompt variable is checked against the

<span id="explanation-wf-file-018"></span>
**Plain-language explanation.** Every prompt variable is checked against the model node's declared view, and every required view field participates so prompt input cannot silently drift. This explains [WF-FILE-018](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-018).

<span id="example-wf-file-018"></span>
**Worked example.** Reference {{.Unknown}} while leaving required Evidence unused in RankEvidenceView; checking reports one missing variable and one unused required field. The recorded result makes the WF-FILE-018 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_rank_evidence.go), [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), planned fixture `docs/reference/conformance/cases/prompts/view-drift` (implementation gate).

#### WF-FILE-019 — Prompt files are canonicalized as Unicode Transformation

<span id="explanation-wf-file-019"></span>
**Plain-language explanation.** Prompt files are canonicalized as Unicode Transformation Format 8-bit (UTF-8) with line-feed (LF) endings, and those normalized bytes participate in the definition identity. This explains [WF-FILE-019](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-019).

<span id="example-wf-file-019"></span>
**Worked example.** Compile identical prompt text once with carriage-return line-feed (CRLF) endings and once with LF endings; normalized prompt and definition digests match. Change one word and both prompt_digest and definition_digest change.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/prompts/normalization` (implementation gate).

#### WF-FILE-020 — A tool go file exposes one Tool

<span id="explanation-wf-file-020"></span>
**Plain-language explanation.** A tool.go file exposes one Tool variable whose constructor states its effect, and its two-part comment feeds purpose, semantics, description, and digests just like graph documentation. This explains [WF-FILE-020](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-020).

<span id="example-wf-file-020"></span>
**Worked example.** The issues/create file declares one tool.Write variable and a Tool comment. Add a second Tool2 or change the constructor to tool.Read; checking reports the extra declaration or effect mismatch.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/files/tool-declaration-shape/tool.go` (implementation gate).

#### WF-FILE-021 — A tool scope is a direct static

<span id="explanation-wf-file-021"></span>
**Plain-language explanation.** A tool scope is a direct static template whose placeholders name scalar input fields; runtime canonicalizes and percent-encodes their values before policy sees the scope. This explains [WF-FILE-021](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-021).

<span id="example-wf-file-021"></span>
**Worked example.** For scope issues:{repository}, input repository "acme/widgets docs" becomes the normalized percent-encoded resource. A placeholder {labels} targeting []string fails compilation.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/contract.go), planned fixture `docs/reference/conformance/cases/tools/scope-placeholders` (implementation gate).

#### WF-FILE-022 — Run is the sole governed effect entry

<span id="explanation-wf-file-022"></span>
**Plain-language explanation.** Run is the sole governed effect entry point in a tool package; helpers can support it but cannot expose another callable route around policy and journaling. This explains [WF-FILE-022](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-022).

<span id="example-wf-file-022"></span>
**Worked example.** Add exported DeleteDirectly(ctx, input) beside Run in issues/create and call the adapter there; call-graph analysis reports a second effect entry point.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tools/extra-effect-entry/tool.go` (implementation gate).

#### WF-FILE-023 — Capability types match effect strength pure tools

<span id="explanation-wf-file-023"></span>
**Plain-language explanation.** Capability types match effect strength: pure tools receive no secrets or adapters, reads receive read-only adapters, and mutations receive only capabilities authorized for their normalized scope. This explains [WF-FILE-023](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-023).

<span id="example-wf-file-023"></span>
**Worked example.** Give a tool.Pure handler an issues writer and a tool.Read handler a delete-capable adapter; type and capability analysis rejects both before registry binding.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/search/code/v1/tool.go), [artifact](../examples/issue-triage/source/app/tools/search/code/v1/adapter.go), planned fixture `docs/reference/conformance/cases/tools/effect-capability-mismatch` (implementation gate).

#### WF-FILE-024 — Each mutating or communicating tool chooses at

<span id="explanation-wf-file-024"></span>
**Plain-language explanation.** Each mutating or communicating tool chooses at most one replay strategy—idempotency, reconciliation, or no automatic retry—and omission safely means no automatic retry. This explains [WF-FILE-024](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-024).

<span id="example-wf-file-024"></span>
**Worked example.** Declare both tool.Idempotency and tool.Reconcile on issues/create; compilation rejects the conflict. Remove both and inspect the canonical model, which records NeverAutoRetry.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tools/replay-strategy-conflict/tool.go` (implementation gate).

#### WF-FILE-025 — Destructive and communication tools provide a bounded

<span id="explanation-wf-file-025"></span>
**Plain-language explanation.** Destructive and communication tools provide a bounded redacted approval preview; writes can provide one, otherwise the runtime supplies only its fixed safe metadata preview. This explains [WF-FILE-025](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-025).

<span id="example-wf-file-025"></span>
**Worked example.** Generate a communicate tool without tool.Preview and a write tool without one; checking rejects the communicator, while the write tool's approval record contains fixed safe metadata and no raw arguments.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), planned fixture `docs/reference/conformance/cases/tools/preview-requirements` (implementation gate).

#### WF-FILE-026 — A tool contract exposes application-owned Input and

<span id="explanation-wf-file-026"></span>
**Plain-language explanation.** A tool contract exposes application-owned Input and Output structs and follows the same closed persistence rules as graph contracts. This keeps the WF-FILE-026 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-FILE-026](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-026).

<span id="example-wf-file-026"></span>
**Worked example.** Compile search/code contract.go with exported Input and Output, then rename Output to Result; the first generates two schemas and the second reports the missing required contract.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/search/code/v1/contract.go), [artifact](../examples/issue-triage/fixtures/contracts/search-code.input.schema.json), [artifact](../examples/issue-triage/fixtures/contracts/search-code.output.schema.json), planned fixture `docs/reference/conformance/cases/tools/missing-output/contract.go` (implementation gate).

#### WF-FILE-027 — Provider request and response objects stop inside

<span id="explanation-wf-file-027"></span>
**Plain-language explanation.** Provider request and response objects stop inside the adapter; the public tool boundary maps them into stable contracts owned by the application. This explains [WF-FILE-027](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-027).

<span id="example-wf-file-027"></span>
**Worked example.** Change issues/create Output to github.Issue and compile; dependency/type analysis rejects the software development kit (SDK) type. The valid example maps the provider result to its own Output fields.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/contract.go), [artifact](../examples/issue-triage/source/internal/adapters/issues/create/v1/adapter.go), planned fixture `docs/reference/conformance/cases/tools/provider-type-leak/contract.go` (implementation gate).

#### WF-FILE-028 — Any input contributing to authorization scope or

<span id="explanation-wf-file-028"></span>
**Plain-language explanation.** Any input contributing to authorization scope or an idempotency key is mandatory, bounded, and canonicalized before either security-sensitive value is derived. This explains [WF-FILE-028](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-028).

<span id="example-wf-file-028"></span>
**Worked example.** Make RequestID optional and unbounded while using it in issues/create idempotency; compilation reports both properties. With required max=64 input, normalization occurs before key function invocation.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/contract.go), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tools/key-field-validation` (implementation gate).

#### WF-FILE-029 — A deterministic helper shared across handlers has

<span id="explanation-wf-file-029"></span>
**Plain-language explanation.** A deterministic helper shared across handlers has a support_<purpose>.go home; a helper used by only one node can stay local, while support files remain free of nodes, topology, capabilities, effects, and mutable state. This explains [WF-FILE-029](../reference/specification/APPLICATION_CONVENTIONS.md#wf-file-029).

<span id="example-wf-file-029"></span>
**Worked example.** Move normalizeEvidence, used by two nodes, into support_evidence.go; checking accepts it. Put a tool call and var cache in that support file and both are rejected.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/files/shared-support/app/contexts/evidence_search/v1/support_evidence.go` (implementation gate), planned fixture `docs/reference/conformance/cases/files/effectful-support/app/contexts/evidence_search/v1/support_evidence.go` (implementation gate).

#### WF-GENERATOR-001 — Every generated file identifies itself unambiguously and

<span id="explanation-wf-generator-001"></span>
**Plain-language explanation.** Every generated file identifies itself unambiguously and records the runtime and compiler versions that produced it, making ownership and provenance visible before reading its body. This explains [WF-GENERATOR-001](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-001).

<span id="example-wf-generator-001"></span>
**Worked example.** Inspect registry.gen.go and a generated binding: each first line carries the generated notice and exact versions. Remove the notice from one file and wayfoundry check reports that artifact as stale.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/bindings/tools/issues/create/v1/binding.gen.go), planned fixture `docs/reference/conformance/cases/generator/missing-notice/registry.gen.go` (implementation gate).

#### WF-GENERATOR-002 — The generated registry is a complete ordered

<span id="explanation-wf-generator-002"></span>
**Plain-language explanation.** The generated registry is a complete, ordered, typed assembly: one sealed binding configuration, one factory and receipt per configured implementation, and exactly one typed binding per provider, graph, and tool, with no reflective or string-based registration path. This explains [WF-GENERATOR-002](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-002).

<span id="example-wf-generator-002"></span>
**Worked example.** For issue-triage, inspect factories for three adapter keys and configured_provider, one provider field, adapter receipts only on three non-pure tools, and canonical BindGraph/BindTool ordering; a pure fixture has no adapter receipt.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [artifact](../examples/issue-triage/source/config/application.yaml), planned fixture `docs/reference/conformance/cases/generator/typed-registry/expected-registry.gen.go` (implementation gate).

#### WF-GENERATOR-003 — Generation builds and validates a complete staged

<span id="explanation-wf-generator-003"></span>
**Plain-language explanation.** Generation builds and validates a complete staged artifact set before replacing the previous set, so any failure preserves the last internally consistent output. This explains [WF-GENERATOR-003](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-003).

<span id="example-wf-generator-003"></span>
**Worked example.** Seed a valid generated directory, inject a failure after staging contracts but before validation, and compare directory digests; the staged files are discarded and the prior registry, contracts, manifest, and map remain unchanged.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/atomic-failure/setup.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/atomic-failure/expected-trace.json` (implementation gate).

#### WF-GENERATOR-004 — Equivalent canonical inputs and the same compiler

<span id="explanation-wf-generator-004"></span>
**Plain-language explanation.** Equivalent canonical inputs and the same compiler version produce exactly the same generated bytes regardless of supported host platform. This keeps the WF-GENERATOR-004 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-GENERATOR-004](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-004).

<span id="example-wf-generator-004"></span>
**Worked example.** Generate issue-triage on Windows and Linux from the same locked tree and compare a sorted path-to-SHA-256 map; every file path and digest matches.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), planned fixture `docs/reference/conformance/cases/generator/cross-platform-determinism/expected-digests.json` (implementation gate).

#### WF-GENERATOR-005 — Generated artifacts contain no volatile or host-specific

<span id="explanation-wf-generator-005"></span>
**Plain-language explanation.** Generated artifacts contain no volatile or host-specific material such as timestamps, absolute paths, machine names, usernames, or randomness. This keeps the WF-GENERATOR-005 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-GENERATOR-005](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-005).

<span id="example-wf-generator-005"></span>
**Worked example.** Generate under users Alice and Bob on hosts one and two at different times with distinct random seeds; a sensitive-token scan finds none of those values and output digests match.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/no-host-data/expected-scan.json` (implementation gate), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go).

#### WF-GENERATOR-006 — Generated output is version-controlled compile replaces the

<span id="explanation-wf-generator-006"></span>
**Plain-language explanation.** Generated output is version-controlled: compile replaces the full deterministic set atomically, while check computes that set in memory and reports exactly which committed files differ without writing. This explains [WF-GENERATOR-006](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-006).

<span id="example-wf-generator-006"></span>
**Worked example.** Edit one byte in registry.gen.go and delete contracts.gen.go; wayfoundry check lists both paths and leaves the worktree untouched, while wayfoundry compile restores the complete set in one replacement.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), planned fixture `docs/reference/conformance/cases/generator/stale-committed-output/expected.json` (implementation gate).

#### WF-GENERATOR-007 — Startup resolves configuration once calls every typed

<span id="explanation-wf-generator-007"></span>
**Plain-language explanation.** Startup resolves configuration once, calls every typed factory once, and assembles one registry before work; all keys, receipts, definitions, contracts, mappings, and digests are verified eagerly rather than during a node invocation. This explains [WF-GENERATOR-007](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-007).

<span id="example-wf-generator-007"></span>
**Worked example.** Use the issue-triage bootstrap trace, then swap SearchCode and SearchDocs receipts; registry assembly fails before accept-work, and each resolver/factory/Registry call count remains one or zero as appropriate.

**Concrete evidence.** [artifact](../examples/issue-triage/source/cmd/issue-triage/main.go), [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), planned fixture `docs/reference/conformance/cases/generator/swapped-receipts/expected-trace.json` (implementation gate).

#### WF-GENERATOR-008 — Generated source maps use slash-separated paths relative

<span id="explanation-wf-generator-008"></span>
**Plain-language explanation.** Generated source maps use slash-separated paths relative to the repository and cannot point through parent traversal or an absolute host location. This explains [WF-GENERATOR-008](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-008).

<span id="example-wf-generator-008"></span>
**Worked example.** Map ReceiveIssue to docs-style relative source app/orchestrators/issue_triage/v1/node_receive_issue.go; attempts to emit C:\repo\... or ../../outside.go fail validation.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/generator/source-map-paths/source_map.gen.json` (implementation gate).

#### WF-GENERATOR-009 — A generator first presents a complete machine-readable

<span id="explanation-wf-generator-009"></span>
**Plain-language explanation.** A generator first presents a complete machine-readable file-operation plan; pretend mode performs none of it, and the default mode creates only paths that do not already exist. This explains [WF-GENERATOR-009](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-009).

<span id="example-wf-generator-009"></span>
**Worked example.** Run generate graph task triage_issue --major 1 --pretend; the plan lists graph.go, contract.go, node files, and test creation while filesystem hashes remain unchanged. Re-run without pretend against an existing graph.go and it refuses that overwrite.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/graph-pretend/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/graph-pretend/before-tree.json` (implementation gate).

#### WF-GENERATOR-010 — Overwriting an existing file requires per-target force

<span id="explanation-wf-generator-010"></span>
**Plain-language explanation.** Overwriting an existing file requires per-target force selection or an explicit interactive list, and an approved overwrite first creates a recoverable backup. This explains [WF-GENERATOR-010](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-010).

<span id="example-wf-generator-010"></span>
**Worked example.** Generate over graph.go and contract.go with --force graph.go only; graph.go is backed up then replaced, while contract.go remains untouched and is reported.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/scoped-force/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/scoped-force/expected-tree.json` (implementation gate).

#### WF-GENERATOR-011 — A generated graph starts as a compiling

<span id="explanation-wf-generator-011"></span>
**Plain-language explanation.** A generated graph starts as a compiling, category-correct teaching skeleton with typed contracts, an entry, a finish, documentation, and one intentionally failing behavior test that asks the author to supply real behavior. This explains [WF-GENERATOR-011](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-011).

<span id="example-wf-generator-011"></span>
**Worked example.** Generate task triage_issue v1 and inspect Graph as flow.Task, Input/State/Output, Start and Finish node files, Graph documentation, and graph_test.go whose failure message says behavior is undefined.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/graph-skeleton/expected-tree` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/graph-skeleton/expected-test-output.txt` (implementation gate).

#### WF-GENERATOR-012 — Scaffolding does not guess deployment integrations or

<span id="explanation-wf-generator-012"></span>
**Plain-language explanation.** Scaffolding does not guess deployment integrations or grant production authority; tool/model bindings and policy grants remain explicit author decisions. This explains [WF-GENERATOR-012](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-012).

<span id="example-wf-generator-012"></span>
**Worked example.** Generate a graph that includes a model-like node name; inspect its source and config diffs—no model profile, external tool binding, adapter record, or allow policy is added.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/no-invented-bindings/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/no-invented-bindings/expected-tree.json` (implementation gate).

#### WF-GENERATOR-013 — Tool generation always receives one explicit effect

<span id="explanation-wf-generator-013"></span>
**Plain-language explanation.** Tool generation always receives one explicit effect from the five supported values, preventing filenames or prose from silently deciding security behavior. This explains [WF-GENERATOR-013](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-013).

<span id="example-wf-generator-013"></span>
**Worked example.** Run generate tool search code without --effect and with --effect cache; both fail. Re-run with --effect read and observe a tool.Read declaration.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/tool-effect/expected.json` (implementation gate), [artifact](../examples/issue-triage/source/app/tools/search/code/v1/tool.go).

#### WF-GENERATOR-014 — A newly generated mutating tool starts with

<span id="explanation-wf-generator-014"></span>
**Plain-language explanation.** A newly generated mutating tool starts with no automatic retry and an intentionally incomplete concrete resource scope, so it cannot compile until an author defines the protected resource. This explains [WF-GENERATOR-014](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-014).

<span id="example-wf-generator-014"></span>
**Worked example.** Generate issues/create with --effect write; tool.go contains NeverAutoRetry and a scope placeholder marker. wayfoundry check fails specifically on the placeholder until it becomes a valid concrete template such as issues:{repository}.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/write-tool-skeleton/expected-tree/app/tools/issues/create/v1/tool.go` (implementation gate), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go).

#### WF-GENERATOR-015 — A destructive-tool skeleton includes an intentionally unfinished

<span id="explanation-wf-generator-015"></span>
**Plain-language explanation.** A destructive-tool skeleton includes an intentionally unfinished preview, keeping approval output unsafe-by-default until the author supplies a bounded redacted summary. This explains [WF-GENERATOR-015](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-015).

<span id="example-wf-generator-015"></span>
**Worked example.** Generate records/delete with --effect destroy; the preview stub is present and release checking fails with a precise unfinished-preview diagnostic.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/destroy-tool-skeleton/expected-tree/app/tools/records/delete/v1/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/destroy-tool-skeleton/expected-check.json` (implementation gate).

#### WF-GENERATOR-016 — Safe destroy explains reverse dependencies persisted active-run

<span id="explanation-wf-generator-016"></span>
**Plain-language explanation.** Safe destroy explains reverse dependencies, persisted active-run references, affected identities, and its pretend plan before confirmation, and it refuses to remove anything still needed by an active run. This explains [WF-GENERATOR-016](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-016).

<span id="example-wf-generator-016"></span>
**Worked example.** Run wayfoundry destroy on issues/create while an active checkpoint references it; output lists resolve_issue as a reverse dependency, the run ID, affected tool ID, and planned files, then refuses deletion.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), planned fixture `docs/reference/conformance/cases/generator/destroy-active-reference/expected-plan.json` (implementation gate).

#### WF-GENERATOR-017 — Reversible destroy removes only unchanged files known

<span id="explanation-wf-generator-017"></span>
**Plain-language explanation.** Reversible destroy removes only unchanged files known to be generator-owned; modified or authored files stay in place, and eligible files go to recoverable trash or repository quarantine unless a separate permanent command is used. This explains [WF-GENERATOR-017](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-017).

<span id="example-wf-generator-017"></span>
**Worked example.** Modify generated graph.go, add notes.md, and leave an unchanged generated contract.go; destroy retains and reports the first two and moves only contract.go to the recoverable quarantine.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/reversible-destroy/ownership.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/reversible-destroy/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/reversible-destroy/expected-tree.json` (implementation gate).

#### WF-GENERATOR-018 — A generator-assisted rename creates a newly identified

<span id="explanation-wf-generator-018"></span>
**Plain-language explanation.** A generator-assisted rename creates a newly identified definition and records an explicit compatibility or migration choice; it never promises that moving files preserves persisted-run identity. This explains [WF-GENERATOR-018](../reference/specification/APPLICATION_CONVENTIONS.md#wf-generator-018).

<span id="example-wf-generator-018"></span>
**Worked example.** Plan renaming resolve_issue to resolve_report; the plan shows a new issue-triage/task/resolve-report/v1 ID and requires either an incompatibility declaration or a migration record before moving eligible files.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/rename-identity/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/rename-identity/migration-decision.json` (implementation gate).

#### WF-GO-001 — The authoring profile is Go 1 27

<span id="explanation-wf-go-001"></span>
**Plain-language explanation.** The authoring profile is Go 1.27, and a runtime implementation records one exact Go 1.27 patch toolchain in both build configuration and release metadata. This explains [WF-GO-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-001).

<span id="example-wf-go-001"></span>
**Worked example.** A proposed runtime repository declares go 1.27 and toolchain go1.27.3, and its release manifest repeats go1.27.3; a bare 1.27 toolchain pin fails the release check.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/go/toolchain-pinning/go.mod` (implementation gate), planned fixture `docs/reference/conformance/cases/go/toolchain-pinning/release-metadata.json` (implementation gate).

#### WF-GO-002 — Generated Go is canonical Go 1 27

<span id="explanation-wf-go-002"></span>
**Plain-language explanation.** Generated Go is canonical Go 1.27 source and passes both the standard vet analysis and Wayfoundry's application analyzer. This explains [WF-GO-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-002).

<span id="example-wf-go-002"></span>
**Worked example.** Run the Go 1.27 formatter, go vet, and wayfoundry analyzer over registry.gen.go; then inject unformatted spacing and a copied-lock value to demonstrate format and vet failures.

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), planned fixture `docs/reference/conformance/cases/go/generated-quality/commands.json` (implementation gate).

#### WF-GO-003 — Public APIs retain graph and tool contract

<span id="explanation-wf-go-003"></span>
**Plain-language explanation.** Public APIs retain graph and tool contract types with generics and do not depend on reflection, initialization registration, build tags, or declaration order in application code. This explains [WF-GO-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-003).

<span id="example-wf-go-003"></span>
**Worked example.** Type-check flow.Task[Input,State,Output] and tool.Read[Input,Output], then inspect an invalid fixture using init registration and //go:build; the typed calls pass while the hidden mechanisms fail analysis.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/source/app/tools/search/code/v1/tool.go), planned fixture `docs/reference/conformance/cases/go/hidden-registration` (implementation gate).

#### WF-NAME-001 — application id is a 1 63 character

<span id="explanation-wf-name-001"></span>
**Plain-language explanation.** application_id is a 1–63 character lower-snake slug beginning with a letter; human-facing labels live separately and do not alter identity. This explains [WF-NAME-001](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-001).

<span id="example-wf-name-001"></span>
**Worked example.** Validate acme_support_2, 2acme, Acme, and a 64-character slug; only acme_support_2 is accepted as application_id. The recorded result makes the WF-NAME-001 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/application.yaml), [artifact](../reference/schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/names/application-id/application.yaml` (implementation gate).

#### WF-NAME-002 — Source names for graphs tools nodes routes

<span id="explanation-wf-name-002"></span>
**Plain-language explanation.** Source names for graphs, tools, nodes, routes, and domains use lower snake case without doubled or trailing underscores, giving every path and symbol a reversible spelling. This explains [WF-NAME-002](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-002).

<span id="example-wf-name-002"></span>
**Worked example.** Try graph names issue_triage, IssueTriage, issue__triage, and issue_triage_; only issue_triage passes and derives issue-triage in its definition ID. The recorded result makes the WF-NAME-002 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/names/lower-snake` (implementation gate).

#### WF-NAME-003 — A major-version directory is the letter v

<span id="explanation-wf-name-003"></span>
**Plain-language explanation.** A major-version directory is the letter v followed by a canonical decimal integer from 1 through 65535, with no zero padding. This explains [WF-NAME-003](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-003).

<span id="example-wf-name-003"></span>
**Worked example.** Scan v1, v01, v0, v65535, and v65536 directories; v1 and v65535 are recognized, while the other three produce version-path errors.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/names/version-directories` (implementation gate).

#### WF-NAME-004 — The Go package name follows the final

<span id="explanation-wf-name-004"></span>
**Plain-language explanation.** The Go package name follows the final source-name segment, removing underscores only as Go syntax requires; durable identifiers continue to come from the path, not the package clause. This explains [WF-NAME-004](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-004).

<span id="example-wf-name-004"></span>
**Worked example.** app/tasks/resolve_issue/v1 uses package resolveissue and still derives acme/task/resolve-issue/v1; renaming only the package cannot change that ID and a nonmatching package is rejected.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/names/package-mismatch` (implementation gate).

#### WF-NAME-005 — Several framework and sentinel words are unavailable

<span id="explanation-wf-name-005"></span>
**Plain-language explanation.** Several framework and sentinel words are unavailable as graph, tool, namespace, node, or route names so user identities cannot collide with runtime meanings. This explains [WF-NAME-005](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-005).

<span id="example-wf-name-005"></span>
**Worked example.** Declare a route named default and a tool namespace named system; compilation rejects both reserved segments while a descriptive fallback route is accepted.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/names/reserved-segments/app/tasks/sample/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/names/reserved-segments/app/tools/system/read/v1/tool.go` (implementation gate).

#### WF-NAME-006 — Canonical definition names are lowercase and collisions

<span id="explanation-wf-name-006"></span>
**Plain-language explanation.** Canonical definition names are lowercase, and collisions after case folding fail on every platform even when the local filesystem could keep both names. This explains [WF-NAME-006](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-006).

<span id="example-wf-name-006"></span>
**Worked example.** Place Issue_Triage and issue_triage definition directories in a case-sensitive test filesystem; cross-platform validation reports one collision instead of producing platform-dependent manifests.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/names/case-fold-collision/layout.json` (implementation gate).

#### WF-NAME-007 — A node identity joins its graph ID

<span id="explanation-wf-name-007"></span>
**Plain-language explanation.** A node identity joins its graph ID with # and the lower-snake name proven jointly by the handler symbol and node filename. This explains [WF-NAME-007](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-007).

<span id="example-wf-name-007"></span>
**Worked example.** ReceiveIssue in node_receive_issue.go under the acme application derives acme/orchestrator/issue-triage/v1#receive_issue, matching the manifest node record. The recorded result makes the WF-NAME-007 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/orchestrators/issue_triage/v1/node_receive_issue.go), [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-NAME-008 — Node filenames and exported handlers convert reversibly

<span id="explanation-wf-name-008"></span>
**Plain-language explanation.** Node filenames and exported handlers convert reversibly between lower snake case and UpperCamelCase, preventing a fuzzy or acronym-dependent match. This keeps the WF-NAME-008 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-NAME-008](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-008).

<span id="example-wf-name-008"></span>
**Worked example.** node_load_customer.go with LoadCustomer passes; the same file with Loadcustomer or FetchCustomer fails the exact symbol-to-suffix check. The recorded result makes the WF-NAME-008 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/names/handler-symbol/app/contexts/customer/v1/node_load_customer.go` (implementation gate).

#### WF-NAME-009 — Edge IDs are derived from graph and

<span id="explanation-wf-name-009"></span>
**Plain-language explanation.** Edge IDs are derived from graph and endpoint node names; repeated endpoint pairs receive deterministic numeric suffixes in projection order, never labels invented from prose. This explains [WF-NAME-009](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-009).

<span id="example-wf-name-009"></span>
**Worked example.** Project two structural edges from decide to finish; the manifest contains #edge/decide_to_finish and #edge/decide_to_finish_2 in canonical order, while their safe labels do not affect either ID.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/names/duplicate-edge-projection/expected-manifest.json` (implementation gate).

#### WF-NAME-010 — One definition directory cannot contain declarations that

<span id="explanation-wf-name-010"></span>
**Plain-language explanation.** One definition directory cannot contain declarations that collapse to the same canonical name, even if Go treats their symbols as different. This explains [WF-NAME-010](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-010).

<span id="example-wf-name-010"></span>
**Worked example.** Declare node files whose symbols normalize to the same source name through an acronym/case variant; the compiler reports the canonical collision before deriving IDs.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/names/intra-definition-collision/app/tasks/sample/v1` (implementation gate).

#### WF-NAME-011 — Moving or renaming a graph tool or

<span id="explanation-wf-name-011"></span>
**Plain-language explanation.** Moving or renaming a graph, tool, or node creates a new identity; old persisted runs need a separately declared migration rather than an automatic guess. This explains [WF-NAME-011](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-011).

<span id="example-wf-name-011"></span>
**Worked example.** Rename node_create_issue.go/CreateIssue to node_open_issue.go/OpenIssue while a checkpoint references #create_issue; resume rejects the new manifest until a tested mapping explicitly translates the node.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/node_create_issue.go), planned fixture `docs/reference/conformance/cases/names/node-rename-migration` (implementation gate).

#### WF-NAME-012 — Graph and tool path segments change underscores

<span id="explanation-wf-name-012"></span>
**Plain-language explanation.** Graph and tool path segments change underscores to hyphens in definition IDs, while node suffixes remain lower snake; this conversion is mechanical and has no author override. This explains [WF-NAME-012](../reference/specification/APPLICATION_CONVENTIONS.md#wf-name-012).

<span id="example-wf-name-012"></span>
**Worked example.** Under application acme, app/tools/search/code_index/v1 derives acme/tool/search/code-index/v1, and node_build_query.go derives #build_query. Adding an id field that requests different spellings is rejected.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/contexts/evidence_search/v1/node_build_query.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/names/id-override/config/application.yaml` (implementation gate).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
