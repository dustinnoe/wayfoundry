---
title: Requirement evidence catalog
summary: Plain-language explanations, worked examples, and concrete evidence for every normative Wayfoundry requirement.
status: explained
audience: specification reviewers, runtime implementers, and conformance auditors
normative: false
---

# Requirement evidence catalog

!!! info "Explanatory, non-normative"

    This generated reference catalog collects the plain-language explanation, worked example, and concrete evidence for every normative `WF-*` requirement, grouped by its companion guide. The linked specification text remains authoritative.

Each section below corresponds to a guide under **Learn**, **Build**, or **Operate**. See [`COVERAGE_MATRIX.md`](COVERAGE_MATRIX.md) for the summary table and [`REQUIREMENT_CASES.md`](REQUIREMENT_CASES.md) for the requirement-scoped test assertions.

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->

<span id="guide-application-layout"></span>
## Application Layout

Companion guide: [Application Layout](../../build/application-layout.md) (98 requirements).

### WF-COMPILER-001 — Compilation reads Go syntax and type information

<span id="explanation-wf-compiler-001"></span>
**Plain-language explanation.** Compilation reads Go syntax and type information statically, so application initialization and handler code cannot run merely because a developer asks for a manifest. This explains [WF-COMPILER-001](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-001).

<span id="example-wf-compiler-001"></span>
**Worked example.** Put panic("executed") in an invalid init function and compile; the compiler reports forbidden init syntax and completes without observing the panic or creating its sentinel file.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/no-execution/app/tasks/sample/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/no-execution/expected.json` (implementation gate).

### WF-COMPILER-002 — The compiler examines every semantic directory confirms

<span id="explanation-wf-compiler-002"></span>
**Plain-language explanation.** The compiler examines every semantic directory, confirms its required files, type-checks it, accepts only approved declarations, and combines the result into one in-memory definition model. This explains [WF-COMPILER-002](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-002).

<span id="example-wf-compiler-002"></span>
**Worked example.** Add a valid context, a task missing contract.go, and a tool with a Go type error; one compile reports both invalid packages and includes only the valid context in its provisional model, with no output committed.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/compiler/full-semantic-scan` (implementation gate).

### WF-COMPILER-003 — Before writing output the compiler validates the

<span id="explanation-wf-compiler-003"></span>
**Plain-language explanation.** Before writing output, the compiler validates the whole graph and contract system: reachability, identities, category rules, bounds, routes, joins, mappings, declarations, effects, limits, prompts, and schemas. This explains [WF-COMPILER-003](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-003).

<span id="example-wf-compiler-003"></span>
**Worked example.** Use a fixture with one unreachable node, an unbounded feedback cycle, a Router without default, and an undeclared model; compilation reports all four before any registry file changes.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/pre-generation-validation/app/tasks/invalid/v1` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/pre-generation-validation/expected.json` (implementation gate).

### WF-COMPILER-004 — Semantic application directories cannot hide definitions in

<span id="explanation-wf-compiler-004"></span>
**Plain-language explanation.** Semantic application directories cannot hide definitions in dynamic calls, reflection, initialization order, blank-import registration, function-valued topology, or mutable globals. This keeps the WF-COMPILER-004 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-COMPILER-004](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-004).

<span id="example-wf-compiler-004"></span>
**Worked example.** Construct topology through reflect.Call, register it from init via a blank import, and store it in a mutable function variable; static checking identifies each forbidden mechanism.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/dynamic-mechanisms/app/tasks/sample/v1` (implementation gate).

### WF-COMPILER-005 — Package and call-graph analysis enforces dependency direction

<span id="explanation-wf-compiler-005"></span>
**Plain-language explanation.** Package and call-graph analysis enforces dependency direction and blocks direct effect routes, including indirect violations through helpers; graphs reach tools and peers only through generated bindings. This explains [WF-COMPILER-005](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-005).

<span id="example-wf-compiler-005"></span>
**Worked example.** Have a graph import an internal adapter through a local helper and another graph implementation directly; the compiler follows both edges and rejects them, while an app/core pure import remains accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/compiler/forbidden-dependencies` (implementation gate).

### WF-COMPILER-006 — Diagnostics have a platform-independent order based on

<span id="explanation-wf-compiler-006"></span>
**Plain-language explanation.** Diagnostics have a platform-independent order based on normalized path, byte offset, requirement ID, and message, so the same invalid repository yields the same set everywhere. This explains [WF-COMPILER-006](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-006).

<span id="example-wf-compiler-006"></span>
**Worked example.** Compile a five-error fixture on Windows and Linux; serialize diagnostics as JSON and compare bytes after path normalization, obtaining identical ordered arrays.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/diagnostic-order/source` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/diagnostic-order/expected.json` (implementation gate).

### WF-COMPILER-007 — Warnings do not alter definition identity but

<span id="explanation-wf-compiler-007"></span>
**Plain-language explanation.** Warnings do not alter definition identity, but release mode promotes warnings in semantic application code to blocking errors. This keeps the WF-COMPILER-007 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-COMPILER-007](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-007).

<span id="example-wf-compiler-007"></span>
**Worked example.** Add a semantic deprecation warning without changing topology; ordinary compile keeps the previous definition digest, while wayfoundry check --release fails at that warning.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/compiler/warning-digest` (implementation gate).

### WF-COMPILER-008 — Compilation is offline and resolves only the

<span id="explanation-wf-compiler-008"></span>
**Plain-language explanation.** Compilation is offline and resolves only the locked Go module graph; an absent module or generated dependency is a reproducible local failure, never an implicit download. This explains [WF-COMPILER-008](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-008).

<span id="example-wf-compiler-008"></span>
**Worked example.** Remove one module from the local cache, disable network access, and compile with go.sum locked; the command reports the exact unavailable module without a network attempt.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/offline-locked-modules/go.mod` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/offline-locked-modules/go.sum` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/offline-locked-modules/expected.json` (implementation gate).

### WF-COMPILER-009 — Digest input normalizes source encoding and line

<span id="explanation-wf-compiler-009"></span>
**Plain-language explanation.** Digest input normalizes source encoding and line endings; formatting and ordinary comments are nonsemantic, while required documentation and literal contents still contribute. This explains [WF-COMPILER-009](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-009).

<span id="example-wf-compiler-009"></span>
**Worked example.** Compile gofmt output versus oddly spaced line-feed (LF) and carriage-return line-feed (CRLF) variants with an extra ordinary comment; semantic digests match. Edit the required Graph purpose or a string literal and the digest changes.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/compiler/source-normalization` (implementation gate).

### WF-COMPILER-010 — The definition digest represents the complete executable

<span id="explanation-wf-compiler-010"></span>
**Plain-language explanation.** The definition digest represents the complete executable definition—semantic model, schemas, prompts, finite limits, bindings, policy, and relevant configuration—not incidental file metadata. This explains [WF-COMPILER-010](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-010).

<span id="example-wf-compiler-010"></span>
**Worked example.** Touch source timestamps and compile, then change the transition limit and compile again; timestamp-only output retains the digest, while the limit edit changes it.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/compiler/definition-digest-inputs` (implementation gate).

### WF-COMPILER-011 — source digest covers canonical semantic Go files

<span id="explanation-wf-compiler-011"></span>
**Plain-language explanation.** Manifest definition_digest hashes the canonical semantic projection of graphs, tools, contracts, prompt file digests, and resolved configuration while excluding display prose, source spans, and generated output. This explains [WF-COMPILER-011](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-011).

<span id="example-wf-compiler-011"></span>
**Worked example.** Edit a plain doc comment in graph.go or regenerate registry.gen.go: definition_digest stays identical because neither comments nor generated code alter execution semantics. Change a prompt template word and definition_digest changes.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../../examples/issue-triage/README.md), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/compiler/digest-separation` (implementation gate).

### WF-COMPILER-012 — Generated startup code carries source and definition

<span id="explanation-wf-compiler-012"></span>
**Plain-language explanation.** Generated startup code carries source and definition digests and refuses to assemble a manifest whose embedded values disagree. This keeps the WF-COMPILER-012 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-COMPILER-012](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-012).

<span id="example-wf-compiler-012"></span>
**Worked example.** Start with the issue-triage registry and manifest, then replace manifest definition_digest with zeros; registry startup reports the mismatch before accepting a run.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/compiler/startup-digest-mismatch/manifest.json` (implementation gate).

### WF-COMPILER-013 — Core and tools cannot control graph routing

<span id="explanation-wf-compiler-013"></span>
**Plain-language explanation.** Core and tools cannot control graph routing or depend upward on graphs or generated runtime internals; when static analysis cannot prove that boundary, compilation stops. This explains [WF-COMPILER-013](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-013).

<span id="example-wf-compiler-013"></span>
**Worked example.** Have app/core/decision return a handler symbol selected from input and import internal/wayfoundrygen; call-graph analysis rejects both topology influence and upward dependency, while returning a typed Decision value passes.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/compiler/topology-boundary/app/core/decision/decision.go` (implementation gate), planned fixture `docs/reference/conformance/cases/compiler/topology-boundary/app/tasks/sample/v1/node_decide.go` (implementation gate).

### WF-CONVENTION-001 — Wayfoundry treats its published application tree as

<span id="explanation-wf-convention-001"></span>
**Plain-language explanation.** Wayfoundry treats its published application tree as part of the language, so a definition outside that tree is an error rather than an alternate layout to discover. This explains [WF-CONVENTION-001](../specification/APPLICATION_CONVENTIONS.md#wf-convention-001).

<span id="example-wf-convention-001"></span>
**Worked example.** Place an otherwise valid task graph at app/workflows/triage/v1/graph.go and run wayfoundry check; the diagnostic identifies the misplaced definition and no graph is emitted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/convention/misplaced-definition/app/workflows/triage/v1/graph.go` (implementation gate).

### WF-CONVENTION-002 — A definition's path contributes to its durable

<span id="explanation-wf-convention-002"></span>
**Plain-language explanation.** A definition's path contributes to its durable identity; moving it is an identity change that has to be evaluated like any other compatibility change. This explains [WF-CONVENTION-002](../specification/APPLICATION_CONVENTIONS.md#wf-convention-002).

<span id="example-wf-convention-002"></span>
**Worked example.** Move app/tasks/resolve_issue/v1 to app/tasks/resolve_report/v1 and compile both revisions; the graph ID changes from acme/task/resolve-issue/v1 to acme/task/resolve-report/v1 and an old checkpoint cannot resume without a migration.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../schemas/checkpoint.schema.json), planned fixture `docs/reference/conformance/cases/convention/moved-task/app/tasks/resolve_report/v1/graph.go` (implementation gate).

### WF-CONVENTION-003 — Version 0 1 deliberately fixes semantic directory

<span id="explanation-wf-convention-003"></span>
**Plain-language explanation.** Version 0.1 deliberately fixes semantic directory names, filenames, version syntax, and registry location instead of offering layout-remapping settings. This keeps the WF-CONVENTION-003 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-CONVENTION-003](../specification/APPLICATION_CONVENTIONS.md#wf-convention-003).

<span id="example-wf-convention-003"></span>
**Worked example.** Add graph_filename: workflow.go and generated_root: build/registry to application.yaml; schema validation reports both as unknown rather than relocating source or output.

**Concrete evidence.** [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/convention/layout-escape/config/application.yaml` (implementation gate).

### WF-CONVENTION-004 — Every graph has topology contracts and one

<span id="explanation-wf-convention-004"></span>
**Plain-language explanation.** Each graph package contains `graph.go`, `contract.go`, and `nodes.go` by default, with optional `node_<lower_snake>.go` files for splitting large handlers and conventional `prompt_<node>.md.tmpl` templates for model nodes. Release checking requires `graph_test.go`. This explains [WF-CONVENTION-004](../specification/APPLICATION_CONVENTIONS.md#wf-convention-004).

<span id="example-wf-convention-004"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-CONVENTION-004 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-convention-004/expected.json` (implementation gate).

### WF-CONVENTION-005 — A tool always has declaration contract and

<span id="explanation-wf-convention-005"></span>
**Plain-language explanation.** A tool always has declaration, contract, and release test files; effectful tools also expose one application-owned adapter interface, while pure tools expose none. This explains [WF-CONVENTION-005](../specification/APPLICATION_CONVENTIONS.md#wf-convention-005).

<span id="example-wf-convention-005"></span>
**Worked example.** Compile the write tool issues/create without adapter.go and a pure-tool fixture with adapter.go; each fails for the opposite structural reason, and release mode also detects a missing tool_test.go.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/convention/tool-file-matrix` (implementation gate).

### WF-CONVENTION-006 — Code under app core is a deterministic

<span id="explanation-wf-convention-006"></span>
**Plain-language explanation.** Code under app/core is a deterministic domain layer: all inputs are explicit and it has no workflow, provider, persistence, process, clock, randomness, or mutable-global dependencies. This explains [WF-CONVENTION-006](../specification/APPLICATION_CONVENTIONS.md#wf-convention-006).

<span id="example-wf-convention-006"></span>
**Worked example.** Add os.Getenv and time.Now calls to app/core/scoring/rank.go; call-graph analysis rejects both even if the graph reaches the function only through a handler.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/convention/impure-core/app/core/scoring/rank.go` (implementation gate), planned fixture `docs/reference/conformance/cases/convention/pure-core/app/core/scoring/rank.go` (implementation gate).

### WF-CONVENTION-007 — Startup assembly lives in cmd concrete adapters

<span id="explanation-wf-convention-007"></span>
**Plain-language explanation.** Startup assembly lives in cmd, concrete adapters and model providers occupy predictable internal paths, and graph code sees other definitions only through generated typed bindings. This explains [WF-CONVENTION-007](../specification/APPLICATION_CONVENTIONS.md#wf-convention-007).

<span id="example-wf-convention-007"></span>
**Worked example.** The issue-triage main package binds internal adapter implementations to generated receipts; changing an adapter path to internal/adapters/search/code/v2 or importing its implementation from a graph produces a convention error.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/convention/misplaced-implementation` (implementation gate).

### WF-CONVENTION-008 — Semantic definitions have to be real files

<span id="explanation-wf-convention-008"></span>
**Plain-language explanation.** Semantic definitions have to be real files beneath the repository root; aliases and symbolic links cannot manufacture an accepted definition path. This explains [WF-CONVENTION-008](../specification/APPLICATION_CONVENTIONS.md#wf-convention-008).

<span id="example-wf-convention-008"></span>
**Worked example.** Create app/tasks/linked/v1 as a symlink to a directory outside the repository and compile; canonical-path resolution reports the escape and emits no linked graph.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/convention/symlink-definition/setup.json` (implementation gate).

### WF-CONVENTION-009 — The application root has four mandatory identity

<span id="explanation-wf-convention-009"></span>
**Plain-language explanation.** The application root has four mandatory identity and profile fields, and its schema is closed so misspelled or invented fields are visible errors. This explains [WF-CONVENTION-009](../specification/APPLICATION_CONVENTIONS.md#wf-convention-009).

<span id="example-wf-convention-009"></span>
**Worked example.** Validate application.yaml after removing runtime_spec_version and adding runtime_version; validation reports the missing required field and the unknown replacement. The recorded result makes the WF-CONVENTION-009 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/missing-root-fields/application.yaml` (implementation gate).

### WF-CONVENTION-010 — Only application id prefixes Wayfoundry definition identities

<span id="explanation-wf-convention-010"></span>
**Plain-language explanation.** Only application_id prefixes Wayfoundry definition identities; the ordinary Go module path remains a build concern and is not duplicated into runtime configuration. This explains [WF-CONVENTION-010](../specification/APPLICATION_CONVENTIONS.md#wf-convention-010).

<span id="example-wf-convention-010"></span>
**Worked example.** Compile the same acme application under two different go.mod module paths; both manifests retain acme/task/triage/v1, while adding module_path to application.yaml is rejected.

**Concrete evidence.** [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/convention/module-path-a/go.mod` (implementation gate), planned fixture `docs/reference/conformance/cases/convention/module-path-b/go.mod` (implementation gate).

### WF-CONVENTION-011 — This draft's application configuration accepts exactly runtime

<span id="explanation-wf-convention-011"></span>
**Plain-language explanation.** This draft's application configuration accepts exactly runtime specification version 0.1.0-alpha and the durability values L1 or L2. This explains [WF-CONVENTION-011](../specification/APPLICATION_CONVENTIONS.md#wf-convention-011).

<span id="example-wf-convention-011"></span>
**Worked example.** Validate configurations using an unsupported version, an unknown durability profile, and the accepted 0.1.0-alpha/L2 pair; only the accepted pair reaches compilation.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/unsupported-profile/application.yaml` (implementation gate).

### WF-CONVENTION-012 — All generated application artifacts have one fixed

<span id="explanation-wf-convention-012"></span>
**Plain-language explanation.** All generated application artifacts have one fixed home, internal/wayfoundrygen, which makes their location predictable to tools and readers. This keeps the WF-CONVENTION-012 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-CONVENTION-012](../specification/APPLICATION_CONVENTIONS.md#wf-convention-012).

<span id="example-wf-convention-012"></span>
**Worked example.** Run compilation on issue-triage and inspect the plan; registry.gen.go and bindings are under internal/wayfoundrygen, and a generated_root configuration key is rejected.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/README.md), [artifact](../schemas/application-config.schema.json).

### WF-CONVENTION-013 — Wayfoundry reads a deliberately small YAML subset

<span id="explanation-wf-convention-013"></span>
**Plain-language explanation.** Wayfoundry reads a deliberately small YAML subset so one visible value has one meaning and parsing does not depend on aliases, tags, merge behavior, or implicit scalar conversions. This explains [WF-CONVENTION-013](../specification/APPLICATION_CONVENTIONS.md#wf-convention-013).

<span id="example-wf-convention-013"></span>
**Worked example.** Feed configuration with duplicate durability keys, an anchor and merge key, and an unquoted date-like scalar; parsing stops with deterministic YAML-profile diagnostics.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/config/forbidden-yaml/application.yaml` (implementation gate), [artifact](../schemas/application-config.schema.json).

### WF-CONVENTION-014 — Local configuration paths are portable slash-separated locations

<span id="explanation-wf-convention-014"></span>
**Plain-language explanation.** Local configuration paths are portable slash-separated locations beneath the repository, while remote storage is described through separate connection fields instead of filesystem-like strings. This explains [WF-CONVENTION-014](../specification/APPLICATION_CONVENTIONS.md#wf-convention-014).

<span id="example-wf-convention-014"></span>
**Worked example.** Validate SQLite and filesystem paths C:\data\run.db, ../run.db, and var/wayfoundry/runtime.db; only the repository-relative path without parent traversal or embedded credentials is accepted in 0.1.

**Concrete evidence.** [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/path-portability/application.yaml` (implementation gate).

### WF-CONVENTION-015 — Durations use one positive whole-number quantity and

<span id="explanation-wf-convention-015"></span>
**Plain-language explanation.** Durations use one positive whole-number quantity and one of four units, avoiding fractional or compound spellings that could canonicalize differently. This explains [WF-CONVENTION-015](../specification/APPLICATION_CONVENTIONS.md#wf-convention-015).

<span id="example-wf-convention-015"></span>
**Worked example.** Validate wall_clock values 15m, 1.5h, 1h30m, and 0s; 15m resolves and the other three produce duration-format errors. The recorded result makes the WF-CONVENTION-015 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/duration-syntax/application.yaml` (implementation gate).

### WF-CONVENTION-016 — Environment overlays follow field-specific replacement rules then

<span id="explanation-wf-convention-016"></span>
**Plain-language explanation.** Environment overlays follow field-specific replacement rules, then the entire merged value is validated and defaulted; they are not generic recursive YAML merges. This explains [WF-CONVENTION-016](../specification/APPLICATION_CONVENTIONS.md#wf-convention-016).

<span id="example-wf-convention-016"></span>
**Worked example.** Overlay an L2 base adapter record with only endpoint and omit credential_ref; the resolved record loses the credential field, while unmentioned adapter keys remain. Changing that base to L1 while inherited storage remains fails merged-value validation.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/config/typed-overlay` (implementation gate).

### WF-CONVENTION-017 — Development test and production are the familiar

<span id="explanation-wf-convention-017"></span>
**Plain-language explanation.** Development, test, and production are the familiar environment names; custom lower-snake names are allowed, but production semantics never activate merely because a name resembles production. This explains [WF-CONVENTION-017](../specification/APPLICATION_CONVENTIONS.md#wf-convention-017).

<span id="example-wf-convention-017"></span>
**Worked example.** Select custom environment preprod without the production selector and compare it with explicitly selected production; only the latter activates production behavior.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/config/custom-environment/config/environments/preprod.yaml` (implementation gate).

### WF-CONVENTION-018 — Only documented WAYFOUNDRY variables trusted flags and

<span id="explanation-wf-convention-018"></span>
**Plain-language explanation.** Only documented WAYFOUNDRY_ variables, trusted flags, and secret-reference indirections can override configuration; key names do not automatically turn into environment-variable names. This explains [WF-CONVENTION-018](../specification/APPLICATION_CONVENTIONS.md#wf-convention-018).

<span id="example-wf-convention-018"></span>
**Worked example.** Set WAYFOUNDRY_LIMITS_CONCURRENCY and an invented WAYFOUNDRY_ADAPTERS_SEARCH_CODE_ENDPOINT; the declared limit mapping applies and the invented mapping is reported as unknown. The recorded result makes the WF-CONVENTION-018 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../schemas/environment-config.schema.json), planned fixture `docs/reference/conformance/cases/config/environment-mappings/process.json` (implementation gate).

### WF-CONVENTION-019 — Graph tests exercise all routing choices terminal

<span id="explanation-wf-convention-019"></span>
**Plain-language explanation.** Graph tests exercise all routing choices, terminal results, category boundaries, and locally overridden budgets against the deterministic process-local runtime. This keeps the WF-CONVENTION-019 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-CONVENTION-019](../specification/APPLICATION_CONVENTIONS.md#wf-convention-019).

<span id="example-wf-convention-019"></span>
**Worked example.** Run the proposed issue-triage graph suite with create and noop routes, success and empty terminals, an illegal category call, and a reduced transition budget; release checking reports any uncovered vector.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/release/graph-coverage/app/orchestrators/issue_triage/v1/graph_test.go` (implementation gate), [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go).

### WF-CONVENTION-020 — Tool tests cover their wire contracts normalized

<span id="explanation-wf-convention-020"></span>
**Plain-language explanation.** Tool tests cover their wire contracts, normalized authorization scope, every outcome, observation redaction, replay strategy, and the approval preview for effectful operations. This explains [WF-CONVENTION-020](../specification/APPLICATION_CONVENTIONS.md#wf-convention-020).

<span id="example-wf-convention-020"></span>
**Worked example.** Exercise issues/create with invalid input, canonical repository scope, OK and Unknown outcomes, a redacted token, an idempotent replay, and its safe preview; remove the Unknown case and release checking identifies that gap.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [artifact](../schemas/tool-outcome.schema.json), planned fixture `docs/reference/conformance/cases/release/tool-coverage/app/tools/issues/create/v1/tool_test.go` (implementation gate).

### WF-CONVENTION-021 — Reviewed manifest and visualization snapshots live in

<span id="explanation-wf-convention-021"></span>
**Plain-language explanation.** Reviewed manifest and visualization snapshots live in one golden directory and change only through a deliberate update command, not as an incidental test side effect. This explains [WF-CONVENTION-021](../specification/APPLICATION_CONVENTIONS.md#wf-convention-021).

<span id="example-wf-convention-021"></span>
**Worked example.** Run ordinary tests after changing topology; testdata/wayfoundry/golden/manifest.json remains untouched and the test fails with a diff until wayfoundry test --update-golden is invoked explicitly.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/release/golden-update/testdata/wayfoundry/golden/manifest.json` (implementation gate).

### WF-CONVENTION-022 — The release gate blocks known incompleteness absent

<span id="explanation-wf-convention-022"></span>
**Plain-language explanation.** The release gate blocks known incompleteness: absent or disabled tests, stale snapshots, development-only grants, placeholder scopes, and generated files that are stale or uncommitted. This explains [WF-CONVENTION-022](../specification/APPLICATION_CONVENTIONS.md#wf-convention-022).

<span id="example-wf-convention-022"></span>
**Worked example.** Prepare one fixture with a skipped graph test, github:repository/{replace_me} scope, stale manifest, and an untracked registry.gen.go; a single release check lists every blocking condition.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/release/all-blockers` (implementation gate), [artifact](../../examples/issue-triage/config/policies.yaml).

### WF-CONVENTION-023 — Development reload can create a new build

<span id="explanation-wf-convention-023"></span>
**Plain-language explanation.** Development reload can create a new build for later runs, but an accepted run remains pinned to the registry, manifest, configuration, prompts, and handlers it began with. This explains [WF-CONVENTION-023](../specification/APPLICATION_CONVENTIONS.md#wf-convention-023).

<span id="example-wf-convention-023"></span>
**Worked example.** Suspend run A, edit DecideResolution, and trigger hot reload; run B uses the new digest while resuming run A either uses its pinned build or rejects a digest mismatch instead of switching code.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/resume-record.schema.json), planned fixture `docs/reference/conformance/cases/development/hot-reload-pinning` (implementation gate).

### WF-CONVENTION-024 — Configuration resolves in a fixed order from

<span id="explanation-wf-convention-024"></span>
**Plain-language explanation.** Configuration resolves in a fixed order from trusted flags down to defaults, and later deployment layers can only narrow capabilities already declared by source and manifest. This explains [WF-CONVENTION-024](../specification/APPLICATION_CONVENTIONS.md#wf-convention-024).

<span id="example-wf-convention-024"></span>
**Worked example.** Set concurrency to 4 by default, 3 in application YAML, 2 in environment YAML, and 1 by a trusted flag; resolution yields 1. A flag attempting to add an undeclared model profile is rejected.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/config/precedence/process.json` (implementation gate).

### WF-FILE-001 — A graph go file is reserved for

<span id="explanation-wf-file-001"></span>
**Plain-language explanation.** A graph.go file is reserved for the one documented topology and a small closed set of static declarations; handler bodies, mutable globals, initialization, and unrelated code belong elsewhere. This explains [WF-FILE-001](../specification/APPLICATION_CONVENTIONS.md#wf-file-001).

<span id="example-wf-file-001"></span>
**Worked example.** Add var attempts = 0 and func Validate(...) to the issue-triage graph.go while retaining a same-file const routeCreate = "create"; checking rejects the variable and handler but records the constant's source span and resolved value.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/files/graph-go-extras/app/orchestrators/issue_triage/v1/graph.go` (implementation gate).

### WF-FILE-002 — The constructor spells the same graph category

<span id="explanation-wf-file-002"></span>
**Plain-language explanation.** The constructor spells the same graph category as its containing directory, preventing code and path from giving conflicting answers. This keeps the WF-FILE-002 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-FILE-002](../specification/APPLICATION_CONVENTIONS.md#wf-file-002).

<span id="example-wf-file-002"></span>
**Worked example.** Change flow.Orchestrator to flow.Task in app/orchestrators/issue_triage/v1/graph.go; compilation reports the task/orchestrator mismatch at the constructor.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/files/category-mismatch/app/orchestrators/issue_triage/v1/graph.go` (implementation gate).

### WF-FILE-003 — Each Graph declaration has a precisely shaped

<span id="explanation-wf-file-003"></span>
**Plain-language explanation.** Each Graph declaration has a precisely shaped two-part comment: a short purpose sentence and nonempty semantics, from which public contract text and the manifest description are derived mechanically. This explains [WF-FILE-003](../specification/APPLICATION_CONVENTIONS.md#wf-file-003).

<span id="example-wf-file-003"></span>
**Worked example.** Compile the issue-triage comment and observe description "Coordinate issue triage." plus its normalized semantics; replace it with "Graph: Coordinate issue triage." and checking rejects the missing remainder.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/files/graph-comment-missing-semantics/app/tasks/sample/v1/graph.go` (implementation gate).

### WF-FILE-004 — Topology is learned by parsing the closed

<span id="explanation-wf-file-004"></span>
**Plain-language explanation.** Topology is learned by parsing the closed declaration grammar, never by executing graph.go or asking application code to construct a graph dynamically. This explains [WF-FILE-004](../specification/APPLICATION_CONVENTIONS.md#wf-file-004).

<span id="example-wf-file-004"></span>
**Worked example.** Replace the direct flow.Nodes declaration with buildGraph(), where buildGraph reads an environment variable; compilation rejects the call without executing it or reading the process environment.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/files/dynamic-graph-builder/app/tasks/resolve_issue/v1/graph.go` (implementation gate).

### WF-FILE-005 — Graphs refer to child graphs and tools

<span id="explanation-wf-file-005"></span>
**Plain-language explanation.** Graphs refer to child graphs and tools through generated versioned bindings that reveal only input, output, and one typed reference; implementation state and constructors stay private. This explains [WF-FILE-005](../specification/APPLICATION_CONVENTIONS.md#wf-file-005).

<span id="example-wf-file-005"></span>
**Worked example.** The resolve_issue graph imports the generated issues/create v1 binding. A fixture importing app/tools/issues/create/v1 directly or assigning a string ID to V1 fails, and the binding exposes no State or Adapter symbol.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/files/direct-child-import` (implementation gate).

### WF-FILE-006 — A graph contract file contains Input State

<span id="explanation-wf-file-006"></span>
**Plain-language explanation.** A graph contract file contains Input, State, Output, and only types reachable from them; workflow execution, providers, effects, and topology stay out of this data boundary. This explains [WF-FILE-006](../specification/APPLICATION_CONVENTIONS.md#wf-file-006).

<span id="example-wf-file-006"></span>
**Worked example.** Add a database client field and a flow.Nodes variable to resolve_issue/contract.go; the compiler reports the provider type and topology declaration while retaining the three contract structs.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/contract.go), planned fixture `docs/reference/conformance/cases/files/contract-go-extras/app/tasks/resolve_issue/v1/contract.go` (implementation gate).

### WF-FILE-007 — Persisted contract fields have explicit lower-snake JSON

<span id="explanation-wf-file-007"></span>
**Plain-language explanation.** Persisted contract fields have explicit lower-snake JSON names and no anonymous embedding, ignored fields, collisions, or custom serialization that could hide the actual wire shape. This explains [WF-FILE-007](../specification/APPLICATION_CONVENTIONS.md#wf-file-007).

<span id="example-wf-file-007"></span>
**Worked example.** Define Repository with json:"repository", embed Metadata anonymously, and add Secret json:"-"; schema generation retains repository and rejects the embedded and ignored fields.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/contract.go), planned fixture `docs/reference/conformance/cases/contracts/json-field-shape/contract.go` (implementation gate).

### WF-FILE-008 — Contract scalars come from a closed portable

<span id="explanation-wf-file-008"></span>
**Plain-language explanation.** Contract scalars come from a closed portable set, and integer schemas apply both the Go range and the interoperable JSON-number range so values round-trip consistently. This explains [WF-FILE-008](../specification/APPLICATION_CONVENTIONS.md#wf-file-008).

<span id="example-wf-file-008"></span>
**Worked example.** Compile fields int64 issue_number, uint64 cursor, int count, float32 score, and []byte payload; only int64 is accepted, with schema bounds capped at ±(2^53-1).

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/contract.go), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/contracts/unsupported-scalars/contract.go` (implementation gate).

### WF-FILE-009 — Portable semantic values use Wayfoundry's time duration

<span id="explanation-wf-file-009"></span>
**Plain-language explanation.** Portable semantic values use Wayfoundry's time, duration, Uniform Resource Identifier (URI), Universally Unique Identifier (UUID), and decimal wrappers; standard-library, third-party, or user-custom serialization substitutes are not contract types. This explains [WF-FILE-009](../specification/APPLICATION_CONVENTIONS.md#wf-file-009).

<span id="example-wf-file-009"></span>
**Worked example.** Replace wayfoundry.Time received_at with time.Time and add MarshalJSON; compilation rejects both. A canonical wrapper fixture accepts 2026-11-21T12:00:00Z and rejects an offset timestamp.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/contracts/wrapper-types/contract.go` (implementation gate), [artifact](../schemas/common.schema.json).

### WF-FILE-010 — Validation tags use seven directives in one

<span id="explanation-wf-file-010"></span>
**Plain-language explanation.** Validation tags use seven directives in one canonical order with type-appropriate, noncontradictory values; bounded collections and ordinary strings carry explicit maxima. This explains [WF-FILE-010](../specification/APPLICATION_CONVENTIONS.md#wf-file-010).

<span id="example-wf-file-010"></span>
**Worked example.** Compile string tags validate:"required,max=255,resource_name" and validate:"max=20,required", plus an unbounded []string; the canonical resource tag passes while the reordered tag and missing collection max fail.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/contract.go), planned fixture `docs/reference/conformance/cases/contracts/validation-directives/contract.go` (implementation gate).

### WF-FILE-011 — Each node file owns one matching handler

<span id="explanation-wf-file-011"></span>
**Plain-language explanation.** Each node file owns one matching handler and a bounded normalized description; model-node boundary structs are local, and only single-handler deterministic helpers can remain beside it. This explains [WF-FILE-011](../specification/APPLICATION_CONVENTIONS.md#wf-file-011).

<span id="example-wf-file-011"></span>
**Worked example.** nodes.go declares RankEvidence and its prompt/response structs with a plain doc comment; optionally splitting into node_rank_evidence.go derives the exact same node identity and plain prose description without regex parsing.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/files/node-shape/app/contexts/evidence_search/v1/node_rank_evidence.go` (implementation gate).

### WF-FILE-012 — A handler reaches tools models artifacts clock

<span id="explanation-wf-file-012"></span>
**Plain-language explanation.** A handler reaches tools, models, artifacts, clock, randomness, and child graphs through typed context capabilities, while deployment configuration remains outside graph code. This explains [WF-FILE-012](../specification/APPLICATION_CONVENTIONS.md#wf-file-012).

<span id="example-wf-file-012"></span>
**Worked example.** Modify DecideResolution to call os.Getenv for a model name and ctx.Lookup("storage"); compilation rejects environment access and the nonexistent service locator, while ctx.Model with the declared profile remains valid.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/nodes.go), planned fixture `docs/reference/conformance/cases/files/handler-config-access/node_decide_resolution.go` (implementation gate).

### WF-FILE-013 — Graph packages cannot import direct effect routes

<span id="explanation-wf-file-013"></span>
**Plain-language explanation.** Graph packages cannot import direct effect routes such as network clients, database drivers, process execution, filesystem mutation, environment APIs, or provider software-development kits. This explains [WF-FILE-013](../specification/APPLICATION_CONVENTIONS.md#wf-file-013).

<span id="example-wf-file-013"></span>
**Worked example.** Add net/http and os/exec imports to GatherEvidence; package analysis rejects both even if their calls are hidden in a private helper.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/nodes.go), planned fixture `docs/reference/conformance/cases/files/direct-effect-imports/node_gather_evidence.go` (implementation gate).

### WF-FILE-014 — A handler's typed signature and topology position

<span id="explanation-wf-file-014"></span>
**Plain-language explanation.** A handler's typed signature and topology position determine one node kind within a graph major; reusing the symbol as two different kinds is ambiguous and invalid. This explains [WF-FILE-014](../specification/APPLICATION_CONVENTIONS.md#wf-file-014).

<span id="example-wf-file-014"></span>
**Worked example.** Use Decide once as a flow.Router router and again as a deterministic work node; the compiler reports the conflicting inferred kinds at both references.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/files/multiple-node-kinds/app/tasks/sample/v1/graph.go` (implementation gate).

### WF-FILE-015 — Every convention diagnostic carries enough stable context

<span id="explanation-wf-file-015"></span>
**Plain-language explanation.** Every convention diagnostic carries enough stable context to locate and classify the problem: file, line, column, graph identity, and governing requirement. This explains [WF-FILE-015](../specification/APPLICATION_CONVENTIONS.md#wf-file-015).

<span id="example-wf-file-015"></span>
**Worked example.** Introduce a constructor mismatch at line 12 column 13 of resolve_issue/graph.go; the diagnostic includes that normalized path and position, issue-triage/task/resolve-issue/v1, and WF-FILE-002.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/files/diagnostic-context/expected.json` (implementation gate).

### WF-FILE-016 — A model handler maps to one adjacent

<span id="explanation-wf-file-016"></span>
**Plain-language explanation.** A model handler maps to one adjacent prompt filename by reversible lower-snake conversion of its symbol. This keeps the WF-FILE-016 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-FILE-016](../specification/APPLICATION_CONVENTIONS.md#wf-file-016).

<span id="example-wf-file-016"></span>
**Worked example.** RankEvidence resolves to prompt_rank_evidence.md.tmpl; renaming the file to prompt_RankEvidence.md.tmpl makes the model node's prompt missing rather than case-insensitively discovering it.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), planned fixture `docs/reference/conformance/cases/files/prompt-name-mismatch` (implementation gate).

### WF-FILE-017 — Prompt templates support escaped fields simple boolean

<span id="explanation-wf-file-017"></span>
**Plain-language explanation.** Prompt templates support escaped fields, simple boolean or enum conditions, and bounded contract iteration; they cannot call functions, include files, read the environment, or use general Go-template behavior. This explains [WF-FILE-017](../specification/APPLICATION_CONVENTIONS.md#wf-file-017).

<span id="example-wf-file-017"></span>
**Worked example.** Render the rank prompt's bounded evidence loop, then add {{ env "TOKEN" }} and {{ template "partial" }}; compilation rejects both constructs without reading TOKEN or another file.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), planned fixture `docs/reference/conformance/cases/prompts/forbidden-functions/prompt_rank_evidence.md.tmpl` (implementation gate).

### WF-FILE-018 — Every prompt variable is checked against the

<span id="explanation-wf-file-018"></span>
**Plain-language explanation.** Every prompt variable is checked against the model node's declared view, and every required view field participates so prompt input cannot silently drift. This explains [WF-FILE-018](../specification/APPLICATION_CONVENTIONS.md#wf-file-018).

<span id="example-wf-file-018"></span>
**Worked example.** Reference {{.Unknown}} while leaving required Evidence unused in RankEvidenceView; checking reports one missing variable and one unused required field. The recorded result makes the WF-FILE-018 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), planned fixture `docs/reference/conformance/cases/prompts/view-drift` (implementation gate).

### WF-FILE-019 — Prompt files are canonicalized as Unicode Transformation

<span id="explanation-wf-file-019"></span>
**Plain-language explanation.** Prompt files are canonicalized as Unicode Transformation Format 8-bit (UTF-8) with line-feed (LF) endings, and those normalized bytes participate in the definition identity. This explains [WF-FILE-019](../specification/APPLICATION_CONVENTIONS.md#wf-file-019).

<span id="example-wf-file-019"></span>
**Worked example.** Compile identical prompt text once with carriage-return line-feed (CRLF) endings and once with LF endings; the normalized prompt file digest inside prompt_source and the manifest definition_digest match. Change one word and both digests change.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/prompts/normalization` (implementation gate).

### WF-FILE-020 — A tool go file exposes one Tool

<span id="explanation-wf-file-020"></span>
**Plain-language explanation.** A tool.go file exposes one Tool variable whose constructor states its effect, and its two-part comment feeds purpose, semantics, description, and digests just like graph documentation. This explains [WF-FILE-020](../specification/APPLICATION_CONVENTIONS.md#wf-file-020).

<span id="example-wf-file-020"></span>
**Worked example.** The issues/create file declares one tool.Write variable and a Tool comment. Add a second Tool2 or change the constructor to tool.Read; checking reports the extra declaration or effect mismatch.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/files/tool-declaration-shape/tool.go` (implementation gate).

### WF-FILE-021 — A tool scope is a direct static

<span id="explanation-wf-file-021"></span>
**Plain-language explanation.** A tool scope is a direct static template whose placeholders name scalar input fields; runtime canonicalizes and percent-encodes their values before policy sees the scope. This explains [WF-FILE-021](../specification/APPLICATION_CONVENTIONS.md#wf-file-021).

<span id="example-wf-file-021"></span>
**Worked example.** For scope issues:{repository}, input repository "acme/widgets docs" becomes the normalized percent-encoded resource. A placeholder {labels} targeting []string fails compilation.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/contract.go), planned fixture `docs/reference/conformance/cases/tools/scope-placeholders` (implementation gate).

### WF-FILE-022 — Run is the sole governed effect entry

<span id="explanation-wf-file-022"></span>
**Plain-language explanation.** Run is the sole governed effect entry point in a tool package; helpers can support it but cannot expose another callable route around policy and journaling. This explains [WF-FILE-022](../specification/APPLICATION_CONVENTIONS.md#wf-file-022).

<span id="example-wf-file-022"></span>
**Worked example.** Add exported DeleteDirectly(ctx, input) beside Run in issues/create and call the adapter there; call-graph analysis reports a second effect entry point.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tools/extra-effect-entry/tool.go` (implementation gate).

### WF-FILE-023 — Capability types match effect strength pure tools

<span id="explanation-wf-file-023"></span>
**Plain-language explanation.** Capability types match effect strength: pure tools receive no secrets or adapters, reads receive read-only adapters, and mutations receive only capabilities authorized for their normalized scope. This explains [WF-FILE-023](../specification/APPLICATION_CONVENTIONS.md#wf-file-023).

<span id="example-wf-file-023"></span>
**Worked example.** Give a tool.Pure handler an issues writer and a tool.Read handler a delete-capable adapter; type and capability analysis rejects both before registry binding.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/search/code/v1/tool.go), [artifact](../../examples/issue-triage/app/tools/search/code/v1/tool.go), planned fixture `docs/reference/conformance/cases/tools/effect-capability-mismatch` (implementation gate).

### WF-FILE-024 — Each mutating or communicating tool chooses at

<span id="explanation-wf-file-024"></span>
**Plain-language explanation.** Each mutating or communicating tool chooses at most one replay strategy—idempotency, reconciliation, or no automatic retry—and omission safely means no automatic retry. This explains [WF-FILE-024](../specification/APPLICATION_CONVENTIONS.md#wf-file-024).

<span id="example-wf-file-024"></span>
**Worked example.** Declare both tool.Idempotency and tool.Reconcile on issues/create; compilation rejects the conflict. Remove both and inspect the canonical model, which records NeverAutoRetry.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tools/replay-strategy-conflict/tool.go` (implementation gate).

### WF-FILE-025 — Destructive and communication tools provide a bounded

<span id="explanation-wf-file-025"></span>
**Plain-language explanation.** Destructive and communication tools provide a bounded redacted approval preview; writes can provide one, otherwise the runtime supplies only its fixed safe metadata preview. This explains [WF-FILE-025](../specification/APPLICATION_CONVENTIONS.md#wf-file-025).

<span id="example-wf-file-025"></span>
**Worked example.** Generate a communicate tool without tool.Preview and a write tool without one; checking rejects the communicator, while the write tool's approval record contains fixed safe metadata and no raw arguments.

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), planned fixture `docs/reference/conformance/cases/tools/preview-requirements` (implementation gate).

### WF-FILE-026 — A tool contract exposes application-owned Input and

<span id="explanation-wf-file-026"></span>
**Plain-language explanation.** A tool contract exposes application-owned Input and Output structs and follows the same closed persistence rules as graph contracts. This keeps the WF-FILE-026 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-FILE-026](../specification/APPLICATION_CONVENTIONS.md#wf-file-026).

<span id="example-wf-file-026"></span>
**Worked example.** Compile search/code contract.go with exported Input and Output, then rename Output to Result; the first generates two schemas and the second reports the missing required contract.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/search/code/v1/contract.go), [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/tools/missing-output/contract.go` (implementation gate).

### WF-FILE-027 — Provider request and response objects stop inside

<span id="explanation-wf-file-027"></span>
**Plain-language explanation.** Provider request and response objects stop inside the adapter; the public tool boundary maps them into stable contracts owned by the application. This explains [WF-FILE-027](../specification/APPLICATION_CONVENTIONS.md#wf-file-027).

<span id="example-wf-file-027"></span>
**Worked example.** Change issues/create Output to github.Issue and compile; dependency/type analysis rejects the software development kit (SDK) type. The valid example maps the provider result to its own Output fields.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/contract.go), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/tools/provider-type-leak/contract.go` (implementation gate).

### WF-FILE-028 — Any input contributing to authorization scope or

<span id="explanation-wf-file-028"></span>
**Plain-language explanation.** Any input contributing to authorization scope or an idempotency key is mandatory, bounded, and canonicalized before either security-sensitive value is derived. This explains [WF-FILE-028](../specification/APPLICATION_CONVENTIONS.md#wf-file-028).

<span id="example-wf-file-028"></span>
**Worked example.** Make RequestID optional and unbounded while using it in issues/create idempotency; compilation reports both properties. With required max=64 input, normalization occurs before key function invocation.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/contract.go), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tools/key-field-validation` (implementation gate).

### WF-GENERATOR-001 — Every generated file identifies itself unambiguously and

<span id="explanation-wf-generator-001"></span>
**Plain-language explanation.** Every generated file identifies itself unambiguously and records the runtime and compiler versions that produced it, making ownership and provenance visible before reading its body. This explains [WF-GENERATOR-001](../specification/APPLICATION_CONVENTIONS.md#wf-generator-001).

<span id="example-wf-generator-001"></span>
**Worked example.** Inspect registry.gen.go and a generated binding: each first line carries the generated notice and exact versions. Remove the notice from one file and wayfoundry check reports that artifact as stale.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/generator/missing-notice/registry.gen.go` (implementation gate).

### WF-GENERATOR-002 — The generated registry is a complete ordered

<span id="explanation-wf-generator-002"></span>
**Plain-language explanation.** The generated registry is a complete, ordered, typed assembly: one sealed binding configuration, one factory and receipt per configured implementation, and exactly one typed binding per provider, graph, and tool, with no reflective or string-based registration path. This explains [WF-GENERATOR-002](../specification/APPLICATION_CONVENTIONS.md#wf-generator-002).

<span id="example-wf-generator-002"></span>
**Worked example.** For issue-triage, inspect factories for three adapter keys and configured_provider, one provider field, adapter receipts only on three non-pure tools, and canonical BindGraph/BindTool ordering; a pure fixture has no adapter receipt.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/config/application.yaml), planned fixture `docs/reference/conformance/cases/generator/typed-registry/expected-registry.gen.go` (implementation gate).

### WF-GENERATOR-003 — Generation builds and validates a complete staged

<span id="explanation-wf-generator-003"></span>
**Plain-language explanation.** Generation builds and validates a complete staged artifact set before replacing the previous set, so any failure preserves the last internally consistent output. This explains [WF-GENERATOR-003](../specification/APPLICATION_CONVENTIONS.md#wf-generator-003).

<span id="example-wf-generator-003"></span>
**Worked example.** Seed a valid generated directory, inject a failure after staging contracts but before validation, and compare directory digests; the staged files are discarded and the prior registry, contracts, manifest, and map remain unchanged.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/atomic-failure/setup.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/atomic-failure/expected-trace.json` (implementation gate).

### WF-GENERATOR-004 — Equivalent canonical inputs and the same compiler

<span id="explanation-wf-generator-004"></span>
**Plain-language explanation.** Equivalent canonical inputs and the same compiler version produce exactly the same generated bytes regardless of supported host platform. This keeps the WF-GENERATOR-004 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-GENERATOR-004](../specification/APPLICATION_CONVENTIONS.md#wf-generator-004).

<span id="example-wf-generator-004"></span>
**Worked example.** Generate issue-triage on Windows and Linux from the same locked tree and compare a sorted path-to-SHA-256 map; every file path and digest matches.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/generator/cross-platform-determinism/expected-digests.json` (implementation gate).

### WF-GENERATOR-005 — Generated artifacts contain no volatile or host-specific

<span id="explanation-wf-generator-005"></span>
**Plain-language explanation.** Generated artifacts contain no volatile or host-specific material such as timestamps, absolute paths, machine names, usernames, or randomness. This keeps the WF-GENERATOR-005 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-GENERATOR-005](../specification/APPLICATION_CONVENTIONS.md#wf-generator-005).

<span id="example-wf-generator-005"></span>
**Worked example.** Generate under users Alice and Bob on hosts one and two at different times with distinct random seeds; a sensitive-token scan finds none of those values and output digests match.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/no-host-data/expected-scan.json` (implementation gate), [artifact](../../examples/issue-triage/README.md).

### WF-GENERATOR-006 — Generated output is version-controlled compile replaces the

<span id="explanation-wf-generator-006"></span>
**Plain-language explanation.** Generated output is version-controlled: compile replaces the full deterministic set atomically, while check computes that set in memory and reports exactly which committed files differ without writing. This explains [WF-GENERATOR-006](../specification/APPLICATION_CONVENTIONS.md#wf-generator-006).

<span id="example-wf-generator-006"></span>
**Worked example.** Edit one byte in registry.gen.go and delete contracts.gen.go; wayfoundry check lists both paths and leaves the worktree untouched, while wayfoundry compile restores the complete set in one replacement.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/generator/stale-committed-output/expected.json` (implementation gate).

### WF-GENERATOR-007 — Startup resolves configuration once calls every typed

<span id="explanation-wf-generator-007"></span>
**Plain-language explanation.** Startup resolves configuration once, calls every typed factory once, and assembles one registry before work; all keys, receipts, definitions, contracts, mappings, and digests are verified eagerly rather than during a node invocation. This explains [WF-GENERATOR-007](../specification/APPLICATION_CONVENTIONS.md#wf-generator-007).

<span id="example-wf-generator-007"></span>
**Worked example.** Use the issue-triage bootstrap trace, then swap SearchCode and SearchDocs receipts; registry assembly fails before accept-work, and each resolver/factory/Registry call count remains one or zero as appropriate.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/generator/swapped-receipts/expected-trace.json` (implementation gate).

### WF-GENERATOR-008 — Generated source maps use slash-separated paths relative

<span id="explanation-wf-generator-008"></span>
**Plain-language explanation.** Generated source maps use slash-separated paths relative to the repository and cannot point through parent traversal or an absolute host location. This explains [WF-GENERATOR-008](../specification/APPLICATION_CONVENTIONS.md#wf-generator-008).

<span id="example-wf-generator-008"></span>
**Worked example.** Map ReceiveIssue to repository-relative source app/orchestrators/issue_triage/v1/nodes.go; attempts to emit C:\repo\... or ../../outside.go fail manifest validation.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/generator/source-map-paths/source_map.gen.json` (implementation gate).

### WF-GENERATOR-009 — A generator first presents a complete machine-readable

<span id="explanation-wf-generator-009"></span>
**Plain-language explanation.** A generator first presents a complete machine-readable file-operation plan; pretend mode performs none of it, and the default mode creates only paths that do not already exist. This explains [WF-GENERATOR-009](../specification/APPLICATION_CONVENTIONS.md#wf-generator-009).

<span id="example-wf-generator-009"></span>
**Worked example.** Run generate graph task triage_issue --major 1 --pretend; the plan lists graph.go, contract.go, node files, and test creation while filesystem hashes remain unchanged. Re-run without pretend against an existing graph.go and it refuses that overwrite.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/graph-pretend/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/graph-pretend/before-tree.json` (implementation gate).

### WF-GENERATOR-010 — Overwriting an existing file requires per-target force

<span id="explanation-wf-generator-010"></span>
**Plain-language explanation.** Overwriting an existing file requires per-target force selection or an explicit interactive list, and an approved overwrite first creates a recoverable backup. This explains [WF-GENERATOR-010](../specification/APPLICATION_CONVENTIONS.md#wf-generator-010).

<span id="example-wf-generator-010"></span>
**Worked example.** Generate over graph.go and contract.go with --force graph.go only; graph.go is backed up then replaced, while contract.go remains untouched and is reported.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/scoped-force/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/scoped-force/expected-tree.json` (implementation gate).

### WF-GENERATOR-011 — A generated graph starts as a compiling

<span id="explanation-wf-generator-011"></span>
**Plain-language explanation.** A generated graph starts as a compiling, category-correct teaching skeleton with typed contracts, an entry, a finish, documentation, and one intentionally failing behavior test that asks the author to supply real behavior. This explains [WF-GENERATOR-011](../specification/APPLICATION_CONVENTIONS.md#wf-generator-011).

<span id="example-wf-generator-011"></span>
**Worked example.** Generate task triage_issue v1 and inspect Graph as flow.Task, Input/State/Output, Start and Finish node files, Graph documentation, and graph_test.go whose failure message says behavior is undefined.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/graph-skeleton/expected-tree` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/graph-skeleton/expected-test-output.txt` (implementation gate).

### WF-GENERATOR-012 — Scaffolding does not guess deployment integrations or

<span id="explanation-wf-generator-012"></span>
**Plain-language explanation.** Scaffolding does not guess deployment integrations or grant production authority; tool/model bindings and policy grants remain explicit author decisions. This explains [WF-GENERATOR-012](../specification/APPLICATION_CONVENTIONS.md#wf-generator-012).

<span id="example-wf-generator-012"></span>
**Worked example.** Generate a graph that includes a model-like node name; inspect its source and config diffs—no model profile, external tool binding, adapter record, or allow policy is added.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/no-invented-bindings/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/no-invented-bindings/expected-tree.json` (implementation gate).

### WF-GENERATOR-013 — Tool generation always receives one explicit effect

<span id="explanation-wf-generator-013"></span>
**Plain-language explanation.** Tool generation always receives one explicit effect from the five supported values, preventing filenames or prose from silently deciding security behavior. This explains [WF-GENERATOR-013](../specification/APPLICATION_CONVENTIONS.md#wf-generator-013).

<span id="example-wf-generator-013"></span>
**Worked example.** Run generate tool search code without --effect and with --effect cache; both fail. Re-run with --effect read and observe a tool.Read declaration.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/tool-effect/expected.json` (implementation gate), [artifact](../../examples/issue-triage/app/tools/search/code/v1/tool.go).

### WF-GENERATOR-014 — A newly generated mutating tool starts with

<span id="explanation-wf-generator-014"></span>
**Plain-language explanation.** A newly generated mutating tool starts with no automatic retry and an intentionally incomplete concrete resource scope, so it cannot compile until an author defines the protected resource. This explains [WF-GENERATOR-014](../specification/APPLICATION_CONVENTIONS.md#wf-generator-014).

<span id="example-wf-generator-014"></span>
**Worked example.** Generate issues/create with --effect write; tool.go contains NeverAutoRetry and a scope placeholder marker. wayfoundry check fails specifically on the placeholder until it becomes a valid concrete template such as issues:{repository}.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/write-tool-skeleton/expected-tree/app/tools/issues/create/v1/tool.go` (implementation gate), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go).

### WF-GENERATOR-015 — A destructive-tool skeleton includes an intentionally unfinished

<span id="explanation-wf-generator-015"></span>
**Plain-language explanation.** A destructive-tool skeleton includes an intentionally unfinished preview, keeping approval output unsafe-by-default until the author supplies a bounded redacted summary. This explains [WF-GENERATOR-015](../specification/APPLICATION_CONVENTIONS.md#wf-generator-015).

<span id="example-wf-generator-015"></span>
**Worked example.** Generate records/delete with --effect destroy; the preview stub is present and release checking fails with a precise unfinished-preview diagnostic.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/destroy-tool-skeleton/expected-tree/app/tools/records/delete/v1/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/destroy-tool-skeleton/expected-check.json` (implementation gate).

### WF-GENERATOR-016 — Safe destroy explains reverse dependencies persisted active-run

<span id="explanation-wf-generator-016"></span>
**Plain-language explanation.** Safe destroy explains reverse dependencies, persisted active-run references, affected identities, and its pretend plan before confirmation, and it refuses to remove anything still needed by an active run. This explains [WF-GENERATOR-016](../specification/APPLICATION_CONVENTIONS.md#wf-generator-016).

<span id="example-wf-generator-016"></span>
**Worked example.** Run wayfoundry destroy on issues/create while an active checkpoint references it; output lists resolve_issue as a reverse dependency, the run ID, affected tool ID, and planned files, then refuses deletion.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), planned fixture `docs/reference/conformance/cases/generator/destroy-active-reference/expected-plan.json` (implementation gate).

### WF-GENERATOR-017 — Reversible destroy removes only unchanged files known

<span id="explanation-wf-generator-017"></span>
**Plain-language explanation.** Reversible destroy removes only unchanged files known to be generator-owned; modified or authored files stay in place, and eligible files go to recoverable trash or repository quarantine unless a separate permanent command is used. This explains [WF-GENERATOR-017](../specification/APPLICATION_CONVENTIONS.md#wf-generator-017).

<span id="example-wf-generator-017"></span>
**Worked example.** Modify generated graph.go, add notes.md, and leave an unchanged generated contract.go; destroy retains and reports the first two and moves only contract.go to the recoverable quarantine.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/reversible-destroy/ownership.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/reversible-destroy/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/reversible-destroy/expected-tree.json` (implementation gate).

### WF-GENERATOR-018 — A generator-assisted rename creates a newly identified

<span id="explanation-wf-generator-018"></span>
**Plain-language explanation.** A generator-assisted rename creates a newly identified definition and records an explicit compatibility or migration choice; it never promises that moving files preserves persisted-run identity. This explains [WF-GENERATOR-018](../specification/APPLICATION_CONVENTIONS.md#wf-generator-018).

<span id="example-wf-generator-018"></span>
**Worked example.** Plan renaming resolve_issue to resolve_report; the plan shows a new issue-triage/task/resolve-report/v1 ID and requires either an incompatibility declaration or a migration record before moving eligible files.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/generator/rename-identity/expected-plan.json` (implementation gate), planned fixture `docs/reference/conformance/cases/generator/rename-identity/migration-decision.json` (implementation gate).

### WF-GO-001 — The authoring profile is Go 1 27

<span id="explanation-wf-go-001"></span>
**Plain-language explanation.** The authoring profile targets Go 1.24 or newer, and a runtime implementation records its exact Go toolchain patch version in both build configuration and release metadata. This explains [WF-GO-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-001).

<span id="example-wf-go-001"></span>
**Worked example.** A proposed runtime repository declares go 1.24 (or newer) with an exact toolchain pin such as go1.24.2 and repeats it in release metadata; an unpinned or pre-1.24 toolchain fails the release check.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/go/toolchain-pinning/go.mod` (implementation gate), planned fixture `docs/reference/conformance/cases/go/toolchain-pinning/release-metadata.json` (implementation gate).

### WF-GO-002 — Generated Go is canonical Go 1 27

<span id="explanation-wf-go-002"></span>
**Plain-language explanation.** Generated Go is canonical gofmt-formatted Go 1.24+ source and passes both standard go vet analysis and Wayfoundry's application analyzer. This explains [WF-GO-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-002).

<span id="example-wf-go-002"></span>
**Worked example.** Run gofmt, go vet, and the wayfoundry analyzer over registry.gen.go; then inject unformatted spacing and a copied-lock value to verify format and vet failures are caught.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/go/generated-quality/commands.json` (implementation gate).

### WF-GO-003 — Public APIs retain graph and tool contract

<span id="explanation-wf-go-003"></span>
**Plain-language explanation.** Public APIs retain graph and tool contract types with generics and do not depend on reflection, initialization registration, build tags, or declaration order in application code. This explains [WF-GO-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-003).

<span id="example-wf-go-003"></span>
**Worked example.** Type-check flow.Task[Input,State,Output] and tool.Read[Input,Output], then inspect an invalid fixture using init registration and //go:build; the typed calls pass while the hidden mechanisms fail analysis.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../../examples/issue-triage/app/tools/search/code/v1/tool.go), planned fixture `docs/reference/conformance/cases/go/hidden-registration` (implementation gate).

### WF-NAME-001 — application id is a 1 63 character

<span id="explanation-wf-name-001"></span>
**Plain-language explanation.** application_id is a 1–63 character lower-snake slug beginning with a letter; human-facing labels live separately and do not alter identity. This explains [WF-NAME-001](../specification/APPLICATION_CONVENTIONS.md#wf-name-001).

<span id="example-wf-name-001"></span>
**Worked example.** Validate acme_support_2, 2acme, Acme, and a 64-character slug; only acme_support_2 is accepted as application_id. The recorded result makes the WF-NAME-001 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/names/application-id/application.yaml` (implementation gate).

### WF-NAME-002 — Source names for graphs tools nodes routes

<span id="explanation-wf-name-002"></span>
**Plain-language explanation.** Source names for graphs, tools, nodes, routes, and domains use lower snake case without doubled or trailing underscores, giving every path and symbol a reversible spelling. This explains [WF-NAME-002](../specification/APPLICATION_CONVENTIONS.md#wf-name-002).

<span id="example-wf-name-002"></span>
**Worked example.** Try graph names issue_triage, IssueTriage, issue__triage, and issue_triage_; only issue_triage passes and derives issue-triage in its definition ID. The recorded result makes the WF-NAME-002 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/names/lower-snake` (implementation gate).

### WF-NAME-003 — A major-version directory is the letter v

<span id="explanation-wf-name-003"></span>
**Plain-language explanation.** A major-version directory is the letter v followed by a canonical decimal integer from 1 through 65535, with no zero padding. This explains [WF-NAME-003](../specification/APPLICATION_CONVENTIONS.md#wf-name-003).

<span id="example-wf-name-003"></span>
**Worked example.** Scan v1, v01, v0, v65535, and v65536 directories; v1 and v65535 are recognized, while the other three produce version-path errors.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/names/version-directories` (implementation gate).

### WF-NAME-004 — The Go package name follows the final

<span id="explanation-wf-name-004"></span>
**Plain-language explanation.** The Go package name follows the final source-name segment, removing underscores only as Go syntax requires; durable identifiers continue to come from the path, not the package clause. This explains [WF-NAME-004](../specification/APPLICATION_CONVENTIONS.md#wf-name-004).

<span id="example-wf-name-004"></span>
**Worked example.** app/tasks/resolve_issue/v1 uses package resolveissue and still derives acme/task/resolve-issue/v1; renaming only the package cannot change that ID and a nonmatching package is rejected.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/names/package-mismatch` (implementation gate).

### WF-NAME-005 — Several framework and sentinel words are unavailable

<span id="explanation-wf-name-005"></span>
**Plain-language explanation.** Several framework and sentinel words are unavailable as graph, tool, namespace, node, or route names so user identities cannot collide with runtime meanings. This explains [WF-NAME-005](../specification/APPLICATION_CONVENTIONS.md#wf-name-005).

<span id="example-wf-name-005"></span>
**Worked example.** Declare a route named default and a tool namespace named system; compilation rejects both reserved segments while a descriptive fallback route is accepted.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/names/reserved-segments/app/tasks/sample/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/names/reserved-segments/app/tools/system/read/v1/tool.go` (implementation gate).

### WF-NAME-006 — Canonical definition names are lowercase and collisions

<span id="explanation-wf-name-006"></span>
**Plain-language explanation.** Canonical definition names are lowercase, and collisions after case folding fail on every platform even when the local filesystem could keep both names. This explains [WF-NAME-006](../specification/APPLICATION_CONVENTIONS.md#wf-name-006).

<span id="example-wf-name-006"></span>
**Worked example.** Place Issue_Triage and issue_triage definition directories in a case-sensitive test filesystem; cross-platform validation reports one collision instead of producing platform-dependent manifests.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/names/case-fold-collision/layout.json` (implementation gate).

### WF-NAME-007 — A node identity joins its graph ID

<span id="explanation-wf-name-007"></span>
**Plain-language explanation.** A node identity joins its graph ID with # and the lower-snake name proven jointly by the handler symbol and node filename. This explains [WF-NAME-007](../specification/APPLICATION_CONVENTIONS.md#wf-name-007).

<span id="example-wf-name-007"></span>
**Worked example.** Exported function ReceiveIssue in app/orchestrators/issue_triage/v1/nodes.go under application acme derives acme/orchestrator/issue-triage/v1#receive_issue, matching the manifest node record without any explicit ID annotation.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/nodes.go), [artifact](../schemas/graph-manifest.schema.json).

### WF-NAME-008 — Node filenames and exported handlers convert reversibly

<span id="explanation-wf-name-008"></span>
**Plain-language explanation.** Node filenames and exported handlers convert reversibly between lower snake case and UpperCamelCase, preventing a fuzzy or acronym-dependent match. This keeps the WF-NAME-008 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-NAME-008](../specification/APPLICATION_CONVENTIONS.md#wf-name-008).

<span id="example-wf-name-008"></span>
**Worked example.** When splitting handlers across files, node_load_customer.go with LoadCustomer passes, while the same file with Loadcustomer or FetchCustomer fails the reversible lower_snake to PascalCase filename check.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/names/handler-symbol/app/contexts/customer/v1/node_load_customer.go` (implementation gate).

### WF-NAME-009 — Edge IDs are derived from graph and

<span id="explanation-wf-name-009"></span>
**Plain-language explanation.** Edge IDs are compiler-derived from source and destination node names, with collision suffixes assigned in source declaration order. Router exits carry literal route_key values or the single default marker. This explains [WF-NAME-009](../specification/APPLICATION_CONVENTIONS.md#wf-name-009).

<span id="example-wf-name-009"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-NAME-009 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-name-009/expected.json` (implementation gate).

### WF-NAME-010 — One definition directory cannot contain declarations that

<span id="explanation-wf-name-010"></span>
**Plain-language explanation.** One definition directory cannot contain declarations that collapse to the same canonical name, even if Go treats their symbols as different. This explains [WF-NAME-010](../specification/APPLICATION_CONVENTIONS.md#wf-name-010).

<span id="example-wf-name-010"></span>
**Worked example.** Declare node files whose symbols normalize to the same source name through an acronym/case variant; the compiler reports the canonical collision before deriving IDs.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/names/intra-definition-collision/app/tasks/sample/v1` (implementation gate).

### WF-NAME-011 — Moving or renaming a graph tool or

<span id="explanation-wf-name-011"></span>
**Plain-language explanation.** Moving or renaming a graph, tool, or node creates a new identity; old persisted runs need a separately declared migration rather than an automatic guess. This explains [WF-NAME-011](../specification/APPLICATION_CONVENTIONS.md#wf-name-011).

<span id="example-wf-name-011"></span>
**Worked example.** Rename CreateIssue in nodes.go to OpenIssue while a durable checkpoint references #create_issue; resume rejects the new manifest until a tested migration mapping explicitly translates the node ID.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/nodes.go), planned fixture `docs/reference/conformance/cases/names/node-rename-migration` (implementation gate).

### WF-NAME-012 — Graph and tool path segments change underscores

<span id="explanation-wf-name-012"></span>
**Plain-language explanation.** Graph and tool path segments change underscores to hyphens in definition IDs, while node suffixes remain lower snake; this conversion is mechanical and has no author override. This explains [WF-NAME-012](../specification/APPLICATION_CONVENTIONS.md#wf-name-012).

<span id="example-wf-name-012"></span>
**Worked example.** Under application acme, app/tools/search/code_index/v1 derives acme/tool/search/code-index/v1, and exported function BuildQuery derives #build_query. Adding an explicit ID override field is rejected.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/names/id-override/config/application.yaml` (implementation gate).

<span id="guide-configuration"></span>
## Configuring Wayfoundry Applications

Companion guide: [Configuring Wayfoundry Applications](../../build/configuration.md) (9 requirements).

### WF-CONFIG-001 — Configuration resolves through one explicit priority order

<span id="explanation-wf-config-001"></span>
**Plain-language explanation.** Configuration resolves through one explicit priority order from trusted process input down to versioned defaults. Model and policy documents remain separate typed namespaces rather than colliding with application settings. This explains [WF-CONFIG-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-001).

<span id="example-wf-config-001"></span>
**Worked example.** A trusted concurrency flag overrides its allowlisted environment value, which overrides development.yaml, application.yaml, and the runtime default. policies.yaml cannot redefine that application key.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/config/precedence/process.json` (implementation gate).

### WF-CONFIG-002 — Environment selection prefers a valid trusted flag

<span id="explanation-wf-config-002"></span>
**Plain-language explanation.** Environment selection prefers a valid trusted flag, then the named variable, then development only for local commands. Production must choose explicitly, and only schema-declared flag and variable mappings exist. This explains [WF-CONFIG-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-002).

<span id="example-wf-config-002"></span>
**Worked example.** --environment staging beats WAYFOUNDRY_ENV=development. A production service with neither value fails startup instead of quietly using the development default or overlay.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/foundation/environment-selection.json` (implementation gate).

### WF-CONFIG-003 — Each YAML document is parsed strictly and

<span id="explanation-wf-config-003"></span>
**Plain-language explanation.** Each YAML document is parsed strictly and validated in its own schema before merging, then the merged application validates again before defaults. Typed binding keys come from compiled paths and never select arbitrary implementation code. This explains [WF-CONFIG-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-003).

<span id="example-wf-config-003"></span>
**Worked example.** The golden adapter key search/code/v1 resolves a closed connection record. A YAML anchor, duplicate key, free-form implementation field, or wrong value type fails before assembly.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/config/forbidden-yaml/application.yaml` (implementation gate).

### WF-CONFIG-004 — Sensitive configuration fields accept only opaque secret

<span id="explanation-wf-config-004"></span>
**Plain-language explanation.** Sensitive configuration fields accept only opaque secret references. Plain passwords, tokens, and keys are rejected before they can enter resolved configuration, diagnostics, or digests. This explains [WF-CONFIG-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-004).

<span id="example-wf-config-004"></span>
**Worked example.** credential: secret://providers/model is accepted during startup, while credential: sk-live-secret fails even when the external service would accept that literal value.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/models.yaml), [artifact](../schemas/models-config.schema.json).

### WF-CONFIG-005 — The fully resolved configuration is redacted canonically

<span id="explanation-wf-config-005"></span>
**Plain-language explanation.** The fully resolved configuration is redacted, canonically encoded, and hashed. Build and run records keep that digest so later execution can prove which behavior-affecting settings were selected. This explains [WF-CONFIG-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-005).

<span id="example-wf-config-005"></span>
**Worked example.** The golden manifest and run pin one configuration digest. Changing a model binding changes the digest, while resolved secret bytes never enter its projection.

<span id="evidence-vector-wf-config-005-2"></span>
**Proposed evidence vector.**

```text
accept a run from the manifest's resolved secret-redacted configuration -> build and run records contain the same canonical SHA-256 configuration digest
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-config-005-2).

### WF-CONFIG-006 — An active run keeps the resolved configuration

<span id="explanation-wf-config-006"></span>
**Plain-language explanation.** An active run keeps the resolved configuration it started with. Resume uses that exact pin or reports incompatibility; editing deployment files never mutates history in place. This explains [WF-CONFIG-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-006).

<span id="example-wf-config-006"></span>
**Worked example.** Lowering concurrency in development.yaml affects new runs. A suspended run with the old configuration digest resumes only with its pinned resolved configuration.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../../examples/issue-triage/README.md).

### WF-CONFIG-007 — Configuration can disable or tighten compiled graphs

<span id="explanation-wf-config-007"></span>
**Plain-language explanation.** Configuration can disable or tighten compiled graphs, tools, effects, scopes, models, approvals, and limits. It cannot grant a capability absent from the manifest. This explains [WF-CONFIG-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-007).

<span id="example-wf-config-007"></span>
**Worked example.** An environment overlay may lower issue-triage concurrency, and policy may deny create-issue. Neither can add communicate to a read-only tool or authorize an undeclared model profile.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/config/policies.yaml), planned fixture `docs/reference/conformance/cases/config/precedence/process.json` (implementation gate).

### WF-CONFIG-008 — Storage choices are closed by durability L1

<span id="explanation-wf-config-008"></span>
**Plain-language explanation.** Storage choices are closed by durability. L1 has an unconfigurable in-memory pair; L2 uses its integrated local pair when omitted or one complete supported local or production pair, never cross-paired plugins. This explains [WF-CONFIG-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-008).

<span id="example-wf-config-008"></span>
**Worked example.** L2 without a storage block resolves SQLite plus filesystem under var/wayfoundry. L1 with any storage field and unsupported remote storage kinds both fail validation.

**Concrete evidence.** [artifact](../schemas/application-config.schema.json), planned fixture `docs/reference/conformance/cases/foundation/storage-pair-selection.json` (implementation gate).

### WF-CONFIG-010 — Startup completely resolves configuration before constructing profile-specific

<span id="explanation-wf-config-010"></span>
**Plain-language explanation.** Startup completely resolves configuration before constructing profile-specific stores and typed clients. It verifies only the checks appropriate to L1 or L2, binds every client to its exact build configuration, and exposes none of those internals to graphs. This explains [WF-CONFIG-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-010).

<span id="example-wf-config-010"></span>
**Worked example.** L1 builds only process-lifetime memory stores without secret or locator probes. L2 verifies its selected durable pair before assembling generated tool and model bindings.

<span id="evidence-vector-wf-config-010-3"></span>
**Proposed evidence vector.**

```text
bootstrap receives an adapter receipt pinned to build B while assembling build A -> startup returns binding_build_mismatch before accepting work
```

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/README.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-config-010-3).

<span id="guide-conformance"></span>
## Testing & Conformance

Companion guide: [Testing & Conformance](../../build/conformance.md) (10 requirements).

### WF-CONFORMANCE-001 — A release declares the exact runtime Go

<span id="explanation-wf-conformance-001"></span>
**Plain-language explanation.** A release declares the exact runtime, Go patch, pinned core, supported data schemas, and durability profiles it actually supports. Consumers do not infer compatibility from a binary name alone. This explains [WF-CONFORMANCE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-001).

<span id="example-wf-conformance-001"></span>
**Worked example.** The build-info response names WAYFOUNDRY-RUNTIME 0.1.0-alpha, the Go 1.24+ toolchain patch level, core version and commit, schema versions, and L1 or L2 claims.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/release-build-info.json` (implementation gate).

### WF-CONFORMANCE-002 — The conformance suite exercises supported applications and

<span id="explanation-wf-conformance-002"></span>
**Plain-language explanation.** The conformance suite exercises supported applications and deliberate failures across graph shape, category boundaries, contracts, policy, effects, recovery, redaction, inspection, and determinism. A happy-path demo is not sufficient. This explains [WF-CONFORMANCE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-002).

<span id="example-wf-conformance-002"></span>
**Worked example.** Issue triage is the positive golden application, while mutations cover forbidden Context writes, dangling edges, stale resumes, redaction leaks, and randomized completion order.

**Concrete evidence.** [artifact](SCENARIO_CATALOG.json), [artifact](../schemas/graph-manifest.schema.json).

### WF-CONFORMANCE-003 — Compiling identical normalized source and configuration in

<span id="explanation-wf-conformance-003"></span>
**Plain-language explanation.** Compiling identical normalized source and configuration in independent clean environments yields identical canonical manifest bytes and definition digest. Local discovery order and machine state cannot affect output. This explains [WF-CONFORMANCE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-003).

<span id="example-wf-conformance-003"></span>
**Worked example.** Two clean compilations of the issue-triage source compare manifest.json byte for byte and obtain the same definition digest despite different temporary directories.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/foundation/independent-compilation.json` (implementation gate).

### WF-CONFORMANCE-004 — Durability evidence injects failure at every named

<span id="explanation-wf-conformance-004"></span>
**Plain-language explanation.** Durability evidence injects failure at every named commit and crash boundary, not only a few representative points. Recovery behavior must remain correct at each boundary the persistence design exposes. This explains [WF-CONFORMANCE-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-004).

<span id="example-wf-conformance-004"></span>
**Worked example.** The suite kills the process before and after intent append, event commit, checkpoint commit, ready-work update, effect start, and acknowledgement handling.

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), planned fixture `docs/reference/conformance/cases/foundation/durable-boundary-fault-matrix.json` (implementation gate).

### WF-CONFORMANCE-005 — A build runs only artifacts compatible with

<span id="explanation-wf-conformance-005"></span>
**Plain-language explanation.** A build runs only artifacts compatible with its schema readers, runtime profile, core commit, generated registry, and resolved contracts. Any unsupported or mismatched pin stops before execution. This explains [WF-CONFORMANCE-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-005).

<span id="example-wf-conformance-005"></span>
**Worked example.** Changing the golden manifest contract digest while leaving the registry schema unchanged causes startup refusal, even when the graph topology still parses.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/foundation/unsupported-build-pin.json` (implementation gate).

### WF-CONFORMANCE-006 — Minor runtime releases may learn backward-compatible readers

<span id="explanation-wf-conformance-006"></span>
**Plain-language explanation.** Minor runtime releases may learn backward-compatible readers and optional capabilities, but existing manifest, event, checkpoint, approval, and operation bytes keep their original meaning and cannot be silently reinterpreted. This explains [WF-CONFORMANCE-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-006).

<span id="example-wf-conformance-006"></span>
**Worked example.** A minor reader may accept a new optional extension location. It cannot change approval.decided from a final decision into a provisional request.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/minor-release-semantics.json` (implementation gate).

### WF-CONFORMANCE-007 — Generated Go and schemas are committed build

<span id="explanation-wf-conformance-007"></span>
**Plain-language explanation.** Generated Go and schemas are committed build artifacts. The check command regenerates in memory and fails on any difference, preventing stale source-derived output from reaching release. This explains [WF-CONFORMANCE-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-007).

<span id="example-wf-conformance-007"></span>
**Worked example.** Editing graph.go without updating registry.gen.go makes wayfoundry check fail and print the stale generated paths without rewriting them.

<span id="evidence-vector-wf-conformance-007-2"></span>
**Proposed evidence vector.**

```text
wayfoundry check --release -> exit 4 when committed generated output is stale
```

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-conformance-007-2).

### WF-CONFORMANCE-008 — Each deployed instance publishes what its configured

<span id="explanation-wf-conformance-008"></span>
**Plain-language explanation.** Each deployed instance publishes what its configured stores and adapters actually provide, with exact profile, durability, bindings, digests, toolchain, and unsupported capabilities. Framework potential is not a deployment claim. This explains [WF-CONFORMANCE-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-008).

<span id="example-wf-conformance-008"></span>
**Worked example.** A local L1 deployment names memory stores and its exact generated binding keys; it cannot advertise L2 SQLite recovery merely because the runtime binary includes an L2 package.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/deployment-capability-statement.json` (implementation gate).

### WF-CONFORMANCE-009 — A safety or durability claim points to

<span id="explanation-wf-conformance-009"></span>
**Plain-language explanation.** A safety or durability claim points to immutable test results, fault cases, build provenance, schema and manifest versions, configuration digest, adapter topology, and environment class. Material changes require fresh evidence. This explains [WF-CONFORMANCE-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-009).

<span id="example-wf-conformance-009"></span>
**Worked example.** Changing the configured storage adapter topology or SQLite schema version invalidates the previous L2 evidence bundle until the same boundary and fault scenarios pass on the new topology.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/conformance-evidence-bundle.json` (implementation gate).

### WF-CONFORMANCE-010 — Changes to contracts capabilities effects policy replay

<span id="explanation-wf-conformance-010"></span>
**Plain-language explanation.** Changes to contracts, capabilities, effects, policy, replay, recovery, or terminal behavior carry focused tests for every affected allowed and denied path and relevant outcome or crash window. Release checking treats missing tests as an incomplete change. This explains [WF-CONFORMANCE-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-010).

<span id="example-wf-conformance-010"></span>
**Worked example.** Adding reconciliation to create-issue includes contract tests, authorization allow and deny cases, success, failure, unknown, retry, and death-after-commit scenarios before the changed runtime is released.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/change-impact-test-plan.json` (implementation gate).

<span id="guide-graph-authoring"></span>
## Graph Authoring Guide

Companion guide: [Graph Authoring Guide](../../build/graph-authoring.md) (108 requirements).

### WF-AUTHOR-001 — The authoring surface is statically implemented by

<span id="explanation-wf-author-001"></span>
**Plain-language explanation.** The authoring surface is statically implemented by compiler and generated typed bindings; applications do not need reflection, initialization side effects, string IDs, or a framework-chosen Go module name. This explains [WF-AUTHOR-001](../specification/AUTHORING_API.md#wf-author-001).

<span id="example-wf-author-001"></span>
**Worked example.** Compile issue-triage under two different temporary module paths and compare generated semantic output; both resolve the same path-derived definitions without init calls or reflection.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/author/module-path-independence/expected.json` (implementation gate).

### WF-AUTHOR-002 — Topology tokens references builders outcomes branch collections

<span id="explanation-wf-author-002"></span>
**Plain-language explanation.** Argument, node/edge builders, graph/tool references, outcome and reasoning-program representations are closed. Application code must not implement, serialize, or persist runtime representations. This explains [WF-AUTHOR-002](../specification/AUTHORING_API.md#wf-author-002).

<span id="example-wf-author-002"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-002 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-002/expected.json` (implementation gate).

### WF-AUTHOR-003 — An any-typed topology parameter is only a

<span id="explanation-wf-author-003"></span>
**Plain-language explanation.** An any-typed topology parameter is only a parser slot for the documented direct forms; it does not permit arbitrary runtime values or dynamic dispatch. This explains [WF-AUTHOR-003](../specification/AUTHORING_API.md#wf-author-003).

<span id="example-wf-author-003"></span>
**Worked example.** Pass a string and an application struct into flow.Nodes; ordinary Go assignment may accept any, but wayfoundry check rejects both before generation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/any-is-static/graph.go` (implementation gate).

### WF-AUTHOR-004 — A graph constructor has one predictable argument

<span id="explanation-wf-author-004"></span>
**Plain-language explanation.** Graph constructors follow WF-DSL-004: optional Uses, Models, Limits, and Init options in any order, required flow.Edges or flow.Chain connectivity, and optional Parallel, Collection, and Loop regions. Omitted dependencies are empty and omitted limits inherit finite defaults. This explains [WF-AUTHOR-004](../specification/AUTHORING_API.md#wf-author-004).

<span id="example-wf-author-004"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-004 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-004/expected.json` (implementation gate).

### WF-AUTHOR-005 — The Graph comment is semantic input its

<span id="explanation-wf-author-005"></span>
**Plain-language explanation.** The Graph comment is semantic input: its first bounded sentence is purpose, remaining bounded sentences are observable semantics, and the major version comes only from the directory. This explains [WF-AUTHOR-005](../specification/AUTHORING_API.md#wf-author-005).

<span id="example-wf-author-005"></span>
**Worked example.** Parse the issue-triage Graph comment into purpose and semantics, then remove the second sentence; checking reports an empty semantics section and no public contract is emitted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/author/graph-comment/invalid.go` (implementation gate).

### WF-AUTHOR-006 — Possible graph outcomes are computed conservatively from

<span id="explanation-wf-author-006"></span>
**Plain-language explanation.** Possible graph outcomes are computed conservatively from reachable behavior: failure is always possible, Finish adds success, and propagated empty, partial, or uncertain results add their matching statuses unless handling is proven. This explains [WF-AUTHOR-006](../specification/AUTHORING_API.md#wf-author-006).

<span id="example-wf-author-006"></span>
**Worked example.** The resolve-issue task reaches Finish and a write tool that can be unknown, so its public contract includes failed, succeeded, and outcome_unknown in canonical order.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/author/outcome-analysis/expected.json` (implementation gate).

### WF-AUTHOR-007 — Uses contains unique generated typed tool references

<span id="explanation-wf-author-007"></span>
**Plain-language explanation.** Uses contains unique generated typed tool references, while Models contains unique nonempty static profile names; both become canonical sets whose source ordering grants no priority. This explains [WF-AUTHOR-007](../specification/AUTHORING_API.md#wf-author-007).

<span id="example-wf-author-007"></span>
**Worked example.** Declare searchCode.Tool twice and two equal model-profile constants; compilation reports both duplicate identities before manifest emission. The recorded result makes the WF-AUTHOR-007 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/author/duplicate-uses-models/graph.go` (implementation gate).

### WF-AUTHOR-008 — A nonzero graph limit can only tighten

<span id="explanation-wf-author-008"></span>
**Plain-language explanation.** A nonzero graph limit can only tighten its inherited default; zero keeps the current value, and a larger number is an invalid widening rather than infinity. This explains [WF-AUTHOR-008](../specification/AUTHORING_API.md#wf-author-008).

<span id="example-wf-author-008"></span>
**Worked example.** Set ToolCalls to 10 under an inherited ceiling of 8 and Transitions to 0; the first is rejected while the second resolves to the inherited transition value.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/limit-narrowing/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/limit-narrowing/expected.json` (implementation gate).

### WF-AUTHOR-009 — The chosen graph constructor agrees with its

<span id="explanation-wf-author-009"></span>
**Plain-language explanation.** The chosen graph constructor agrees with its conventional directory and capability category, and its three generic arguments are that package's exported Input, State, and Output structs. This explains [WF-AUTHOR-009](../specification/AUTHORING_API.md#wf-author-009).

<span id="example-wf-author-009"></span>
**Worked example.** Use flow.ContextGraph in app/tasks and substitute AnotherState as the middle type; checking reports both path-category and contract-type mismatches.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/category-and-types/app/tasks/sample/v1/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/category-and-types/app/tasks/sample/v1/contract.go` (implementation gate).

### WF-AUTHOR-010 — Graph metadata and builders appear directly as

<span id="explanation-wf-author-010"></span>
**Plain-language explanation.** Graph declarations contain only approved static forms: direct function references, approved flow constructors, composite literals, and same-file scalar constants. Computed builders and dynamic topology are invalid. This explains [WF-AUTHOR-010](../specification/AUTHORING_API.md#wf-author-010).

<span id="example-wf-author-010"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-010 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-010/expected.json` (implementation gate).

### WF-AUTHOR-011 — An ordinary Task/Context node has signature func(flow

<span id="explanation-wf-author-011"></span>
**Plain-language explanation.** An ordinary Task/Context node has signature `func(flow.NodeContext, State) (State, error)`. Initializers, routers, joins, items, approvals, call mappers, reducers, reasoning steps and finish handlers must use their specialized signatures. An orchestrator has no ordinary state-transforming work nodes after initialization; its reducers own state updates. This explains [WF-AUTHOR-011](../specification/AUTHORING_API.md#wf-author-011).

<span id="example-wf-author-011"></span>
**Worked example.** Pass MergeEvidence, whose argument is flow.Branches[State], directly into Nodes/Edges; role checking reports the expected ordinary NodeContext/State signature.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), planned fixture `docs/reference/conformance/cases/author/specialized-handler-as-node/graph.go` (implementation gate).

### WF-AUTHOR-012 — Work handler references are direct exported functions in the graph package

<span id="explanation-wf-author-012"></span>
**Plain-language explanation.** Work handler and optional reducer references are direct exported functions in the graph package (`nodes.go` by default, or optional `node_<lower_snake>.go` files). Node IDs derive from exported PascalCase function names, never function pointers or display labels. This explains [WF-AUTHOR-012](../specification/AUTHORING_API.md#wf-author-012).

<span id="example-wf-author-012"></span>
**Worked example.** Move CreateIssue into a helper package or bind it through a runtime function variable; compilation rejects the indirect reference and retains no pointer-derived identity.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/nodes.go), planned fixture `docs/reference/conformance/cases/author/node-file-identity/helpers.go` (implementation gate).

### WF-AUTHOR-013 — A node receives an immutable logical state

<span id="explanation-wf-author-013"></span>
**Plain-language explanation.** A node receives an immutable logical state, returns a complete replacement, commits it only after validation on success, and discards it on error while preserving already durable external facts. This explains [WF-AUTHOR-013](../specification/AUTHORING_API.md#wf-author-013).

<span id="example-wf-author-013"></span>
**Worked example.** A handler writes an artifact, modifies state, then returns a structured error; the new state is absent, the artifact remains recorded, and no new error category is invented.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/node-error-state/expected-events.json` (implementation gate), [artifact](../schemas/artifact-reference.schema.json).

### WF-AUTHOR-014 — Nodes/Edges contains at least one direct allowed

<span id="explanation-wf-author-014"></span>
**Plain-language explanation.** Nodes must declare each work node exactly once. Edges must contain one StartAt and all transitions explicitly. A non-success propagates unless an explicit outcome edge or region semantics handles it. Declaration order does not imply execution. This explains [WF-AUTHOR-014](../specification/AUTHORING_API.md#wf-author-014).

<span id="example-wf-author-014"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-014 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-014/expected.json` (implementation gate).

### WF-AUTHOR-015 — Finish appears only at the end of

<span id="explanation-wf-author-015"></span>
**Plain-language explanation.** Finish must be terminal and explicitly project State to public Output. Every successfully reachable path ends at Finish; output is never inferred. This explains [WF-AUTHOR-015](../specification/AUTHORING_API.md#wf-author-015).

<span id="example-wf-author-015"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-015 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-015/expected.json` (implementation gate).

### WF-AUTHOR-016 — A switch directly names one router at

<span id="explanation-wf-author-016"></span>
**Plain-language explanation.** A local Router declaration must appear only in a Task or Context Graph and have unique literal Route edges plus exactly one Default edge. A route selects its matching edge; an unmatched route selects Default. This explains [WF-AUTHOR-016](../specification/AUTHORING_API.md#wf-author-016).

<span id="example-wf-author-016"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-016 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-016/expected.json` (implementation gate).

### WF-AUTHOR-017 — A router is deterministic and effect-free exact

<span id="explanation-wf-author-017"></span>
**Plain-language explanation.** Router handlers in Orchestrators, Tasks, and Context Graphs are deterministic and effect-free, with no model, tool, child, artifact, clock, or randomness calls. Returning an error fails the graph. This explains [WF-AUTHOR-017](../specification/AUTHORING_API.md#wf-author-017).

<span id="example-wf-author-017"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-017 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-017/expected.json` (implementation gate).

### WF-AUTHOR-018 — Parallel topology has at least two branches

<span id="explanation-wf-author-018"></span>
**Plain-language explanation.** Parallel regions declare a fork, at least two ordered branches, and one join across all three graph categories. Branches receive isolated base-state copies, the join receives terminal results in declaration order, and sealed partial or unknown outcomes retain their certainty. This explains [WF-AUTHOR-018](../specification/AUTHORING_API.md#wf-author-018).

<span id="example-wf-author-018"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-018 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-018/expected.json` (implementation gate).

### WF-AUTHOR-019 — Parallel branches that can mutate require exactly

<span id="explanation-wf-author-019"></span>
**Plain-language explanation.** A region with potentially mutating concurrent branches must declare IndependentEffects and pass runtime disjoint-scope proof. Failure to establish disjointness denies the group before the conflicting effect begins. This explains [WF-AUTHOR-019](../specification/AUTHORING_API.md#wf-author-019).

<span id="example-wf-author-019"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-019 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-019/expected.json` (implementation gate).

### WF-AUTHOR-020 — Collection uses direct selector item body key

<span id="explanation-wf-author-020"></span>
**Plain-language explanation.** Collection selector, item, key, and join handlers must be direct references. The selector returns a bounded deterministic collection; every key is nonempty, stable and unique before item work starts. This explains [WF-AUTHOR-020](../specification/AUTHORING_API.md#wf-author-020).

<span id="example-wf-author-020"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-020 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-020/expected.json` (implementation gate).

### WF-AUTHOR-021 — Each fan-out item receives isolated base state

<span id="explanation-wf-author-021"></span>
**Plain-language explanation.** Collection items must use isolated state and stable item identity. Join order is selector order; empty collections still execute the join. Effectful item execution requires IndependentEffects and runtime disjointness proof. This explains [WF-AUTHOR-021](../specification/AUTHORING_API.md#wf-author-021).

<span id="example-wf-author-021"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-021 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-021/expected.json` (implementation gate).

### WF-AUTHOR-022 — Loop runs its body once before testing

<span id="explanation-wf-author-022"></span>
**Plain-language explanation.** Explicit edges may form cycles only through bounded flow.Loop headers with 1 to 256 visits. Ordinary flow.Router nodes select declared routes from committed state; loop bookkeeping never calls a hidden predicate. This explains [WF-AUTHOR-022](../specification/AUTHORING_API.md#wf-author-022).

<span id="example-wf-author-022"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-022 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-022/expected.json` (implementation gate).

### WF-AUTHOR-023 — Loop has exactly one static maximum from

<span id="explanation-wf-author-023"></span>
**Plain-language explanation.** MaxVisits must be specified once with a direct integer literal or allowed constant in 1..256. Header admission beyond the maximum fails with budget_exhausted; inherited transition/time budgets may stop execution sooner. This explains [WF-AUTHOR-023](../specification/AUTHORING_API.md#wf-author-023).

<span id="example-wf-author-023"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-023 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-023/expected.json` (implementation gate).

### WF-AUTHOR-024 — A child call starts with a direct

<span id="explanation-wf-author-024"></span>
**Plain-language explanation.** Call mapper and child reference must be direct and typed; the mapper is deterministic and receives only parent State. Each call must attach one Reduce declaration. The child reference is generated, exact-major, and category-compatible; reducer execution follows WF-FLOW-006 through WF-FLOW-009. This explains [WF-AUTHOR-024](../specification/AUTHORING_API.md#wf-author-024).

<span id="example-wf-author-024"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-024 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-024/expected.json` (implementation gate).

### WF-AUTHOR-025 — Mapped child input is validated before start

<span id="explanation-wf-author-025"></span>
**Plain-language explanation.** Only succeeded child execution supplies validated Output to an optional .Reduce(fn) handler; omitting Reduce leaves parent state unchanged. Explicit empty and failed edges route outcome metadata without output, partial and unknown outcomes preserve certainty, and child-private state never crosses the boundary. This explains [WF-AUTHOR-025](../specification/AUTHORING_API.md#wf-author-025).

<span id="example-wf-author-025"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-025 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-025/expected.json` (implementation gate).

### WF-AUTHOR-026 — An approval handler directly produces one safe

<span id="explanation-wf-author-026"></span>
**Plain-language explanation.** An approval handler directly produces one safe summary, bounded preview, and positive finite expiry; the runtime evaluates and commits that request once, then resumes from the committed record. This explains [WF-AUTHOR-026](../specification/AUTHORING_API.md#wf-author-026).

<span id="example-wf-author-026"></span>
**Worked example.** Crash after committing the ReviewChange workflow-approval request and then resume; the handler call count remains one, and the decision refers to the original summary, preview digest, and expiry.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/approval-once/node_review_change.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/approval-once/expected-events.json` (implementation gate).

### WF-AUTHOR-027 — Approval leaves state unchanged when granted rejection

<span id="explanation-wf-author-027"></span>
**Plain-language explanation.** Approval leaves state unchanged when granted; rejection, expiry, or cancellation ends the node with its matching structured failure, and workflow approval never replaces later tool authorization or approval. This explains [WF-AUTHOR-027](../specification/AUTHORING_API.md#wf-author-027).

<span id="example-wf-author-027"></span>
**Worked example.** Approve a ReviewChange workflow node before reaching issues/create; the approval node leaves state unchanged, and the later write still performs its own authorization and operation-approval check.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/approval-does-not-authorize/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/approval-does-not-authorize/expected-events.json` (implementation gate).

### WF-AUTHOR-028 — A finish handler is direct deterministic and

<span id="explanation-wf-author-028"></span>
**Plain-language explanation.** A finish handler is direct, deterministic, and effect-free; it returns validated success output, explicit empty, explicit structured failure, or a redacted bug for any other error, with no successor route. This explains [WF-AUTHOR-028](../specification/AUTHORING_API.md#wf-author-028).

<span id="example-wf-author-028"></span>
**Worked example.** Exercise four finish returns: valid output, flow.Empty, flow.Fail, and errors.New; terminal statuses become succeeded, empty, failed, and failed with bug respectively.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/finish-outcomes/expected.json` (implementation gate), [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/nodes.go).

### WF-AUTHOR-029 — Finish returns only the versioned public Output

<span id="explanation-wf-author-029"></span>
**Plain-language explanation.** Finish returns only the versioned public Output value and safe artifact references; private state and runtime-native objects cannot leak directly or through retained aliases. This explains [WF-AUTHOR-029](../specification/AUTHORING_API.md#wf-author-029).

<span id="example-wf-author-029"></span>
**Worked example.** Add a checkpoint store and pointer to mutable private State inside Output; public contract and alias analysis reject both. The recorded result makes the WF-AUTHOR-029 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/contract.go), planned fixture `docs/reference/conformance/cases/author/private-finish-output/contract.go` (implementation gate).

### WF-AUTHOR-030 — One transition is charged when an executable

<span id="explanation-wf-author-030"></span>
**Plain-language explanation.** Each admitted work-node attempt consumes one graph transition. Provider attempts also consume model and retry budgets. Edges, generated initialization, and loop bookkeeping are not independently charged attempts. Children share the parent resource envelope. This explains [WF-AUTHOR-030](../specification/AUTHORING_API.md#wf-author-030).

<span id="example-wf-author-030"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-030 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-030/expected.json` (implementation gate).

### WF-AUTHOR-031 — Waiting and resuming the same approval attempt

<span id="explanation-wf-author-031"></span>
**Plain-language explanation.** Waiting and resuming the same approval attempt does not consume another transition, while a genuine retry does; the sole field name for this budget is transitions. This explains [WF-AUTHOR-031](../specification/AUTHORING_API.md#wf-author-031).

<span id="example-wf-author-031"></span>
**Worked example.** Pause and resume one approval, then retry a later node; budget decreases once for the approval and twice for the two node attempts, and config key steps is rejected.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/approval-transition-accounting/expected.json` (implementation gate), [artifact](../schemas/application-config.schema.json).

### WF-AUTHOR-032 — A tool declaration directly orders Run one

<span id="explanation-wf-author-032"></span>
**Plain-language explanation.** A tool declaration directly orders Run, one or more scopes, optional additional effects, one retry choice, and any allowed preview; its Tool comment supplies purpose and semantics while path supplies major version. This explains [WF-AUTHOR-032](../specification/AUTHORING_API.md#wf-author-032).

<span id="example-wf-author-032"></span>
**Worked example.** Move Scope after Idempotency and omit Preview from a Communicate tool; checking reports option order and required preview, while the comment remains the only descriptive source.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/author/tool-constructor-shape/tool.go` (implementation gate).

### WF-AUTHOR-033 — A tool's possible statuses come from reachable

<span id="explanation-wf-author-033"></span>
**Plain-language explanation.** A tool's possible statuses come from reachable outcome and reconciliation constructors; failure is always included, and mutating or communicating tools conservatively include unknown. This explains [WF-AUTHOR-033](../specification/AUTHORING_API.md#wf-author-033).

<span id="example-wf-author-033"></span>
**Worked example.** Analyze a write fixture whose handler directly returns only OK; its public contract still includes failed for runtime boundaries and unknown because external completion can outlive local certainty.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/tool-outcome-analysis/write-ok-only.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/tool-outcome-analysis/expected.json` (implementation gate).

### WF-AUTHOR-034 — Each constructor supplies its base effects Also

<span id="explanation-wf-author-034"></span>
**Plain-language explanation.** Each constructor supplies its base effects, Also adds applicable non-pure effects, destroy always adds write, and serialization emits the complete canonical effect order. This explains [WF-AUTHOR-034](../specification/AUTHORING_API.md#wf-author-034).

<span id="example-wf-author-034"></span>
**Worked example.** Declare tool.Communicate with Also(write) and observe [write, communicate]; adding destroy produces [write, communicate, destroy] automatically, while attempting Also(pure) is rejected.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/effect-construction/expected.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/effect-construction/invalid.go` (implementation gate).

### WF-AUTHOR-035 — Every tool has one or more direct

<span id="explanation-wf-author-035"></span>
**Plain-language explanation.** Every tool has one or more direct static scope templates whose placeholders name required scalar inputs; duplicate templates are removed in source order and normalized expansions precede all security and concurrency checks. This explains [WF-AUTHOR-035](../specification/AUTHORING_API.md#wf-author-035).

<span id="example-wf-author-035"></span>
**Worked example.** Repeat the same issues scope twice and expand repository; manifest keeps one template, while authorization and approval receive its single normalized expansion.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/author/scope-template-canonicalization/expected.json` (implementation gate).

### WF-AUTHOR-036 — Reads default to safe retry mutating or

<span id="explanation-wf-author-036"></span>
**Plain-language explanation.** Reads default to safe retry, mutating or communicating tools default to no automatic retry, and such a tool can select one direct idempotency, reconciliation, or no-retry strategy; pure tools select none. This explains [WF-AUTHOR-036](../specification/AUTHORING_API.md#wf-author-036).

<span id="example-wf-author-036"></span>
**Worked example.** Compile search/code with no retry option and observe safe_retry, then compile issues/create with none and observe never_auto_retry; adding a retry option to Pure fails.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/search/code/v1/tool.go), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/author/retry-defaults/expected.json` (implementation gate).

### WF-AUTHOR-037 — A preview is a direct deterministic bounded

<span id="explanation-wf-author-037"></span>
**Plain-language explanation.** A preview is a direct deterministic bounded redacted transformation with no external capabilities; destroy and communicate require it, write and read may use it, and pure cannot. It runs after durable intent and before approval. A write without one uses only the fixed safe metadata object, and preview failure prevents approval and effect start. This explains [WF-AUTHOR-037](../specification/AUTHORING_API.md#wf-author-037).

<span id="example-wf-author-037"></span>
**Worked example.** Make a destroy preview return invalid oversized data and observe intent followed by failure but no approval or effect. For a write without a preview, observe exactly tool_id, effects, normalized_scopes, and input_digest in the approval preview, with no copied input values.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/preview-failure/preview.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/preview-failure/expected-events.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/write-default-preview/expected.json` (implementation gate).

### WF-AUTHOR-038 — tool Call is the only graph invocation

<span id="explanation-wf-author-038"></span>
**Plain-language explanation.** tool.Call is the only graph invocation path: it validates input, verifies Uses, normalizes scopes, authorizes, obtains approval where needed, and follows the durable operation protocol. This explains [WF-AUTHOR-038](../specification/AUTHORING_API.md#wf-author-038).

<span id="example-wf-author-038"></span>
**Worked example.** Replace tool.Call with a direct issuescreate.Run call; analysis rejects the bypass before it can skip declaration, authorization, approval, or durability.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/nodes.go), planned fixture `docs/reference/conformance/cases/author/direct-tool-run/node_create.go` (implementation gate).

### WF-AUTHOR-039 — Tool and core functions return typed data

<span id="explanation-wf-author-039"></span>
**Plain-language explanation.** Tool and core functions return typed data only; they cannot decide or modify caller routes, edges, fan-out, successors, or any other compiled topology. This explains [WF-AUTHOR-039](../specification/AUTHORING_API.md#wf-author-039).

<span id="example-wf-author-039"></span>
**Worked example.** Have app/core return a flow.Route and let tool output inject a successor name; closed-world dataflow analysis rejects both control channels.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/tool-core-topology/app/core/route.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/tool-core-topology/app/tools/sample/v1/tool.go` (implementation gate).

### WF-AUTHOR-040 — Outcome constructors enforce fixed combinations of status

<span id="explanation-wf-author-040"></span>
**Plain-language explanation.** Outcome constructors enforce fixed combinations of status, output, failure, and already committed safe artifact references; unknown cannot be automatically retried and invalid combinations never commit. This explains [WF-AUTHOR-040](../specification/AUTHORING_API.md#wf-author-040).

<span id="example-wf-author-040"></span>
**Worked example.** Build Partial without usable output and Unknown with output; validation rejects both before operation completion, while the golden partial fixture has both output and failure.

**Concrete evidence.** [artifact](../schemas/tool-outcome.schema.json), planned fixture `docs/reference/conformance/cases/author/outcome-constructor-invalid/expected.json` (implementation gate).

### WF-AUTHOR-041 — Only closed constructors create Outcome its accessors

<span id="explanation-wf-author-041"></span>
**Plain-language explanation.** Only closed constructors create Outcome; its accessors expose output for ok/partial, failure for partial/failed/unknown, and a sealed propagation error for every status except ok, so callers inspect status when empty or partial differ. This explains [WF-AUTHOR-041](../specification/AUTHORING_API.md#wf-author-041).

<span id="example-wf-author-041"></span>
**Worked example.** Call accessors on all five golden outcome variants and compare the boolean presence matrix and Err status with the documented table.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/outcome-accessors/vectors.json` (implementation gate), [artifact](../schemas/tool-outcome.schema.json).

### WF-AUTHOR-042 — Structured failures use bounded stable codes closed

<span id="explanation-wf-author-042"></span>
**Plain-language explanation.** Structured failures use bounded stable codes, closed kinds, redacted safe messages, constrained details, one immutable acyclic cause chain, and retryability consistent with policy and kind. This explains [WF-AUTHOR-042](../specification/AUTHORING_API.md#wf-author-042).

<span id="example-wf-author-042"></span>
**Worked example.** Create a failure with lowercase code, 33 details, a cyclic cause, and a secret-looking stack trace; validation reports every bound and commits none of it.

**Concrete evidence.** [artifact](../schemas/failure.schema.json), planned fixture `docs/reference/conformance/cases/author/failure-validation/invalid.json` (implementation gate).

### WF-AUTHOR-043 — A reconciliation handler is a direct read-only

<span id="explanation-wf-author-043"></span>
**Plain-language explanation.** A reconciliation handler is a direct read-only check over stable operation evidence; it reports completed, proven absent, or still unknown and cannot perform or retry the mutation itself. This explains [WF-AUTHOR-043](../specification/AUTHORING_API.md#wf-author-043).

<span id="example-wf-author-043"></span>
**Worked example.** A fake adapter reconciliation attempts CreateIssue while checking status; capability analysis rejects the mutation call, while a read-only lookup returning Absent passes.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/reconcile-read-only/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/reconcile-read-only/expected.json` (implementation gate).

### WF-AUTHOR-044 — Reconciled carries an authoritative known non-unknown outcome

<span id="explanation-wf-author-044"></span>
**Plain-language explanation.** Reconciled carries an authoritative known non-unknown outcome, Absent permits later retry only under policy and budget, and ReconcileUnknown retains uncertainty with a structured failure; evidence commits before scheduling. This explains [WF-AUTHOR-044](../specification/AUTHORING_API.md#wf-author-044).

<span id="example-wf-author-044"></span>
**Worked example.** Return Absent with no retry budget and observe no retry; return Reconciled(ok) and observe completion; return ReconcileUnknown and observe outcome_unknown.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/reconcile-results/expected-events.json` (implementation gate).

### WF-AUTHOR-045 — Static source forms stay direct and inspectable

<span id="explanation-wf-author-045"></span>
**Plain-language explanation.** Static checking rejects dynamic connectivity, unknown constructors, hidden concurrency, arbitrary builder variables, closures, computed identities, duplicate option blocks, and incomplete chains. This explains [WF-AUTHOR-045](../specification/AUTHORING_API.md#wf-author-045).

<span id="example-wf-author-045"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-045 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-045/expected.json` (implementation gate).

### WF-AUTHOR-046 — Semantically incomplete or unsafe declarations fail before

<span id="explanation-wf-author-046"></span>
**Plain-language explanation.** Checking rejects ambiguous successors, missing router defaults, unjoined parallel groups, unkeyed collections, unbounded cycles, nonterminal Finish declarations, undeclared bindings, incompatible effects, and manually fabricated outcomes. This explains [WF-AUTHOR-046](../specification/AUTHORING_API.md#wf-author-046).

<span id="example-wf-author-046"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-046 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-046/expected.json` (implementation gate).

### WF-AUTHOR-047 — Public data-transfer objects contain only versioned contract

<span id="explanation-wf-author-047"></span>
**Plain-language explanation.** Public data-transfer objects contain only versioned contract data and stable IDs; execution contexts, outcomes, builders, references, stores, registries, checkpoints, clients, functions, and similar runtime values stay internal. This explains [WF-AUTHOR-047](../specification/AUTHORING_API.md#wf-author-047).

<span id="example-wf-author-047"></span>
**Worked example.** Add tool.Context, GraphRef, and func() fields to StartRun output; contract analysis rejects all three before process-boundary schema emission. The recorded result makes the WF-AUTHOR-047 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/public-runtime-types/contract.go` (implementation gate), [artifact](../../examples/issue-triage/README.md).

### WF-AUTHOR-048 — Compilation sees the whole application-directed call graph

<span id="explanation-wf-author-048"></span>
**Plain-language explanation.** Compilation sees the whole application-directed call graph: graph and tool code can use proven-pure core helpers, but core and tools cannot depend upward on graphs or generated internals or control caller routing; uncertainty fails closed. This explains [WF-AUTHOR-048](../specification/AUTHORING_API.md#wf-author-048).

<span id="example-wf-author-048"></span>
**Worked example.** Have app/core import internal/wayfoundrygen through an interface indirection; if analysis cannot prove the edge harmless, compilation rejects the package.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/closed-world-dependencies/app/core/indirect.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/closed-world-dependencies/expected.json` (implementation gate).

### WF-AUTHOR-049 — Every graph and tool manifest record has

<span id="explanation-wf-author-049"></span>
**Plain-language explanation.** Every graph and tool manifest record has exactly five public-contract fields, each derived from path, normalized comment, closed-world outcomes, and fixed outcome behavior with canonical status ordering. This explains [WF-AUTHOR-049](../specification/AUTHORING_API.md#wf-author-049).

<span id="example-wf-author-049"></span>
**Worked example.** Compare resolve-issue public_contract with its source and fixed table; adding a sixth field or behavior for an impossible status makes schema/semantic validation fail.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/author/public-contract-shape/invalid.json` (implementation gate).

### WF-AUTHOR-050 — The compiler lowers direct builder chains to

<span id="explanation-wf-author-050"></span>
**Plain-language explanation.** The compiler derives the manifest without executing handlers. Explicit initialization is first, followed by canonical declaration-order node ordinals. Edges retain declaration order without any recursive topology tree. This explains [WF-AUTHOR-050](../specification/AUTHORING_API.md#wf-author-050).

<span id="example-wf-author-050"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-AUTHOR-050 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-author-050/expected.json` (implementation gate).

### WF-AUTHOR-051 — Generated graph and tool references bind identity

<span id="explanation-wf-author-051"></span>
**Plain-language explanation.** Generated graph and tool references bind identity, major, Go contract types, contract identities and digests, definition digest, and category or effect metadata; applications can only pass them to approved APIs. This explains [WF-AUTHOR-051](../specification/AUTHORING_API.md#wf-author-051).

<span id="example-wf-author-051"></span>
**Worked example.** Swap search/code and search/docs generated refs in a typed call and attempt a struct-literal ref; type/digest checks reject the mismatch and fabrication.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/author/reference-integrity/graph.go` (implementation gate).

### WF-AUTHOR-052 — model

<span id="explanation-wf-author-052"></span>
**Plain-language explanation.** `model.Structured` is the only application-facing model invocation. Its context is the current model-node context, its nonempty literal profile appears in the graph Models declaration, and V and O are explicit concrete schema-supported contracts. This explains [WF-AUTHOR-052](../specification/AUTHORING_API.md#wf-author-052).

<span id="example-wf-author-052"></span>
**Worked example.** Change RankEvidence to pass tool.Context, a computed profile name, and map[string]any response; checking reports all three boundary violations.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), planned fixture `docs/reference/conformance/cases/author/model-structured-shape/node_rank.go` (implementation gate).

### WF-AUTHOR-053 — Each ordinary model node or named model reasoning step must contain exactly one direct model

<span id="explanation-wf-author-053"></span>
**Plain-language explanation.** Each model node contains at most one direct `model.Structured` call and no tool, child, artifact, clock, or randomness call. Additional model work requires another named model node in the explicit graph. This explains [WF-AUTHOR-053](../specification/AUTHORING_API.md#wf-author-053).

<span id="example-wf-author-053"></span>
**Worked example.** Add a second Structured call and ctx.Now to RankEvidence; compilation reports both and directs the extra work into separate nodes.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), planned fixture `docs/reference/conformance/cases/author/model-node-single-call/node_rank.go` (implementation gate).

### WF-AUTHOR-054 — The compiler finds a model prompt from

<span id="explanation-wf-author-054"></span>
**Plain-language explanation.** The compiler finds a model prompt from the handler's conventional node name, validates every variable against one bounded view field, and does not accept source-supplied paths, inline prompts, provider facts, credentials, or unbounded values. This explains [WF-AUTHOR-054](../specification/AUTHORING_API.md#wf-author-054).

<span id="example-wf-author-054"></span>
**Worked example.** RankEvidence resolves prompt_rank_evidence.md.tmpl automatically; passing a different path and exposing an unbounded Raw field both fail. The recorded result makes the WF-AUTHOR-054 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), planned fixture `docs/reference/conformance/cases/author/model-prompt-derivation/invalid.go` (implementation gate).

### WF-AUTHOR-055 — The response type generates the exact provider-output

<span id="explanation-wf-author-055"></span>
**Plain-language explanation.** The response type generates the exact provider-output schema; only a fully valid structured response becomes the typed value, while invalid or missing data returns one structured failure and no partial decoding. This explains [WF-AUTHOR-055](../specification/AUTHORING_API.md#wf-author-055).

<span id="example-wf-author-055"></span>
**Worked example.** Return RankedEvidence JSON missing items and containing a valid confidence; validation returns a failure and exposes no half-filled response object.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/author/model-response-validation/invalid-response.json` (implementation gate).

### WF-AUTHOR-056 — The runtime owns profile resolution budgets prompt

<span id="explanation-wf-author-056"></span>
**Plain-language explanation.** The runtime owns profile resolution, budgets, prompt/schema evidence, redaction, retry, usage, and observations through one assembled provider per referenced key. Application nodes never call provider SDKs or receive credentials, and model output cannot widen bindings, policy, approval, effects, or topology. This explains [WF-AUTHOR-056](../specification/AUTHORING_API.md#wf-author-056).

<span id="example-wf-author-056"></span>
**Worked example.** Import a provider SDK directly in RankEvidence and load its API key; static analysis rejects both, while generated bootstrap supplies one configured provider binding. A schema-valid response requesting a new write edge remains data and cannot change the compiled graph.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/author/direct-provider-sdk/node_rank.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/model-output-no-widen/expected-events.json` (implementation gate).

### WF-AUTHOR-057 — A model node's manifest and events carry

<span id="explanation-wf-author-057"></span>
**Plain-language explanation.** A model node's manifest and events carry enough closed identity and digest evidence to explain each call and provider attempt without storing prompt or response bodies by default. This explains [WF-AUTHOR-057](../specification/AUTHORING_API.md#wf-author-057).

<span id="example-wf-author-057"></span>
**Worked example.** Trace RankEvidence from manifest prompt source/digests to its model.started/completed pair and confirm profile, provider, schemas, parameters, call ID, attempt, usage, latency, and outcome align.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/author/model-evidence-crosscheck/expected.json` (implementation gate).

### WF-AUTHOR-058 — An explicit Init can occur once only

<span id="explanation-wf-author-058"></span>
**Plain-language explanation.** `flow.Init` may appear exactly once before `Nodes`. Its direct handler receives validated public `Input` and returns complete initial `State`; validation and ordinary node failure rules apply. Its conventional name supplies its ID and its generated success edge targets the declared `StartAt` work node. This explains [WF-AUTHOR-058](../specification/AUTHORING_API.md#wf-author-058).

<span id="example-wf-author-058"></span>
**Worked example.** Place flow.Init after Validate or inside a switch; both fixtures fail position analysis, while first-position Initialize yields its conventional node ID.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/init-position/valid.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/init-position/invalid.go` (implementation gate).

### WF-AUTHOR-059 — Generated initialization is allowed only when every

<span id="explanation-wf-author-059"></span>
**Plain-language explanation.** Generated initialization is allowed only when every Input field maps by identical JSON name, schema, and requiredness to one State field and every remaining State field has a schema-valid empty value or is optional. This explains [WF-AUTHOR-059](../specification/AUTHORING_API.md#wf-author-059).

<span id="example-wf-author-059"></span>
**Worked example.** The issue-triage Input fields map exactly into State; renaming state.request_id to request_key or adding a required field whose zero value is invalid makes the proof fail and requires explicit Init.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/contract.go), planned fixture `docs/reference/conformance/cases/author/generated-init-proof/invalid-contract.go` (implementation gate).

### WF-AUTHOR-060 — A proven generated initializer is a digest-covered

<span id="explanation-wf-author-060"></span>
**Plain-language explanation.** A proven generated initializer is a digest-covered contract mapping, not an executable node or transition; registry and inspection expose exact copies and zeros without conversion, renaming, dropped input, user calls, or reflection. This explains [WF-AUTHOR-060](../specification/AUTHORING_API.md#wf-author-060).

<span id="example-wf-author-060"></span>
**Worked example.** Inspect the generated issue-triage field map and transition count; changing one mapped field changes definition digest, while mapping itself has no node ordinal or transition.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/author/generated-init-inspection/registry-fragment.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/generated-init-inspection/expected.json` (implementation gate).

### WF-AUTHOR-061 — Public Input exists only at initialization after

<span id="explanation-wf-author-061"></span>
**Plain-language explanation.** Public Input exists only at initialization; after initial State commits, ordinary nodes see State, children receive mapper-produced input, and recovery restores committed State without rerunning a completed initializer. This explains [WF-AUTHOR-061](../specification/AUTHORING_API.md#wf-author-061).

<span id="example-wf-author-061"></span>
**Worked example.** Crash after Initialize commits but before the first ordinary node; resume starts from that checkpoint and Initialize call count remains one.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/init-recovery/checkpoint.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/init-recovery/expected-events.json` (implementation gate).

### WF-AUTHOR-062 — Artifact role sensitivity media type and read

<span id="explanation-wf-author-062"></span>
**Plain-language explanation.** Artifact role, sensitivity, media type, and read size are direct bounded literals; roles follow lower-snake syntax, bytes require media type, reads fit remaining budget, and JSON values are schema-supported and bounded. This explains [WF-AUTHOR-062](../specification/AUTHORING_API.md#wf-author-062).

<span id="example-wf-author-062"></span>
**Worked example.** Call CommitBytes with empty media type and ReadBytes above remaining budget; static/runtime validation rejects each before adapter access. The recorded result makes the WF-AUTHOR-062 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/artifact-argument-bounds/node_commit.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/artifact-argument-bounds/expected.json` (implementation gate).

### WF-AUTHOR-063 — Artifact commit canonicalizes and hashes content writes

<span id="explanation-wf-author-063"></span>
**Plain-language explanation.** Artifact commit canonicalizes and hashes content, writes and verifies bytes through the adapter, then commits an immutable positive version before returning a reference; failure or unresolved ambiguity cannot invent visibility. This explains [WF-AUTHOR-063](../specification/AUTHORING_API.md#wf-author-063).

<span id="example-wf-author-063"></span>
**Worked example.** Inject a crash after adapter write but before metadata commit; the node receives no reference and recovery reconciles the private write before any visible ArtifactRef appears.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/artifact-commit-boundaries/expected-events.json` (implementation gate), [artifact](../schemas/artifact-reference.schema.json).

### WF-AUTHOR-064 — ArtifactRef is an immutable locator-free public value

<span id="explanation-wf-author-064"></span>
**Plain-language explanation.** ArtifactRef is an immutable locator-free public value with only documented metadata accessors; versions are positive and numeric version/size values stay within interoperable JSON integer bounds. This explains [WF-AUTHOR-064](../specification/AUTHORING_API.md#wf-author-064).

<span id="example-wf-author-064"></span>
**Worked example.** Application code cannot construct Ref or set a locator field. If an artifact commit would require version zero or a byte size above 9007199254740991, the runtime fails the commit and returns no reference.

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), planned fixture `docs/reference/conformance/cases/author/artifact-ref-bounds/invalid-construction.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/artifact-ref-bounds/oversized-commit.json` (implementation gate).

### WF-AUTHOR-065 — An artifact read authorizes the exact identity

<span id="explanation-wf-author-065"></span>
**Plain-language explanation.** An artifact read authorizes the exact identity/version/digest, resolves location privately, enforces sensitivity and size, verifies bytes and digest, then decodes; any failure returns no partial value. This explains [WF-AUTHOR-065](../specification/AUTHORING_API.md#wf-author-065).

<span id="example-wf-author-065"></span>
**Worked example.** Read a reference whose stored bytes have the wrong digest; adapter bytes are discarded and ReadJSON returns only a structured failure.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/artifact-read-verification/expected.json` (implementation gate), [artifact](../schemas/artifact-reference.schema.json).

### WF-AUTHOR-066 — Artifact APIs are available only to ordinary

<span id="explanation-wf-author-066"></span>
**Plain-language explanation.** Artifact APIs are available only to ordinary named graph nodes through an unforgeable NodeContext; commits become explicit artifact nodes, while tools, routers, joins, initialization, finish, topology, prompts, and core have no artifact capability. This explains [WF-AUTHOR-066](../specification/AUTHORING_API.md#wf-author-066).

<span id="example-wf-author-066"></span>
**Worked example.** Call CommitJSON from a Pure tool and from a finish handler; both are rejected, while CommitSummary in its named node is source-mapped, budgeted, and observed as artifact work.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/nodes.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/author/artifact-capability-boundary/invalid.go` (implementation gate).

### WF-AUTHOR-067 — A tool outcome can attach only references

<span id="explanation-wf-author-067"></span>
**Plain-language explanation.** A tool outcome can attach only references that already committed, and artifact capture cannot expose secrets, private storage locations, unrestricted model bodies, or data outside declared sensitivity and retention. This explains [WF-AUTHOR-067](../specification/AUTHORING_API.md#wf-author-067).

<span id="example-wf-author-067"></span>
**Worked example.** Attach an uncommitted reference containing a signed URL to a tool outcome; outcome validation rejects the reference before commit, while a previously committed locator-free reference under the declared retention policy is accepted.

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), planned fixture `docs/reference/conformance/cases/author/tool-artifact-attachment/valid.json` (implementation gate), planned fixture `docs/reference/conformance/cases/author/tool-artifact-attachment/invalid.json` (implementation gate).

### WF-AUTHOR-068 — L1 memory local L2 filesystem and production

<span id="explanation-wf-author-068"></span>
**Plain-language explanation.** L1 in-memory storage and L2 local filesystem storage share one commit/read contract and locator-free ArtifactRef; L1 has no storage secrets and loses bytes with process exit, while L2 local paths stay private to the storage adapter. This explains [WF-AUTHOR-068](../specification/AUTHORING_API.md#wf-author-068).

<span id="example-wf-author-068"></span>
**Worked example.** Commit identical content under each backend and compare public refs, then restart L1 and L2: L1 bytes are gone while L2 bytes remain readable without exposing locator configuration.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/artifact-backend-parity/expected.json` (implementation gate), [artifact](../schemas/artifact-reference.schema.json).

### WF-AUTHOR-069 — Every non-pure tool owns one exported Adapter

<span id="explanation-wf-author-069"></span>
**Plain-language explanation.** Every non-pure tool owns one exported Adapter interface in adapter.go and obtains it only through its typed tool context; generated assembly binds the matching implementation without init registration, while pure tools have no adapter. This explains [WF-AUTHOR-069](../specification/AUTHORING_API.md#wf-author-069).

<span id="example-wf-author-069"></span>
**Worked example.** Inspect issues/create Adapter and acquisition, then add adapter.go to a Pure fixture; the effectful tool binds once and the pure fixture fails structure checks.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/author/pure-adapter/adapter.go` (implementation gate).

### WF-AUTHOR-070 — An adapter method receives tool context and

<span id="explanation-wf-author-070"></span>
**Plain-language explanation.** An adapter method receives tool context and application-owned input, keeps provider clients, credentials, endpoints, and native values behind the interface, and returns application data plus a safe AdapterError rather than graph/runtime control objects. This explains [WF-AUTHOR-070](../specification/AUTHORING_API.md#wf-author-070).

<span id="example-wf-author-070"></span>
**Worked example.** Change Create adapter to accept Registry and return a raw provider error and route; interface validation reports every leaked dependency and result.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/author/adapter-boundary/adapter.go` (implementation gate).

### WF-AUTHOR-071 — AdapterError distinguishes only proven not performed from

<span id="explanation-wf-author-071"></span>
**Plain-language explanation.** AdapterError distinguishes only proven not performed from externally uncertain completion; uncertainty is unavailable to pure/read tools, provider details stay restricted, and Run visibly maps results into direct closed outcome constructors. This explains [WF-AUTHOR-071](../specification/AUTHORING_API.md#wf-author-071).

<span id="example-wf-author-071"></span>
**Worked example.** Return outcome_unknown from a read adapter and wrap it in a helper-produced Outcome; checking rejects both invalid certainty and hidden outcome mapping.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/author/adapter-error-certainty/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/author/adapter-error-certainty/expected.json` (implementation gate).

### WF-CONTRACT-001 — Graph and tool boundaries use named exported

<span id="explanation-wf-contract-001"></span>
**Plain-language explanation.** Graph and tool boundaries use named exported structs with explicit JSON names, limiting contracts to types that can be represented consistently in generated schemas. This explains [WF-CONTRACT-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-001).

<span id="example-wf-contract-001"></span>
**Worked example.** Replace issue-triage Input with an unexported alias lacking a JSON tag; contract generation reports both defects instead of guessing field names.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/contract.go), planned fixture `docs/reference/conformance/cases/contract/nonconcrete-input/contract.go` (implementation gate).

### WF-CONTRACT-002 — Every boundary contract has a draft 2020-12

<span id="explanation-wf-contract-002"></span>
**Plain-language explanation.** Every boundary contract has a draft 2020-12 JSON Schema, and shapes that cannot be bounded or represented unambiguously fail at compile time. This explains [WF-CONTRACT-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-002).

<span id="example-wf-contract-002"></span>
**Worked example.** Add a self-referential linked-list field and an unbounded byte slice; schema generation rejects the cycle and missing bound. The recorded result makes the WF-CONTRACT-002 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/contract/cyclic-unbounded/contract.go` (implementation gate).

### WF-CONTRACT-003 — External JSON is decoded strictly extra fields

<span id="explanation-wf-contract-003"></span>
**Plain-language explanation.** External JSON is decoded strictly: extra fields, repeated keys, malformed text, non-finite numbers, and out-of-range integers are rejected rather than normalized silently. This explains [WF-CONTRACT-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-003).

<span id="example-wf-contract-003"></span>
**Worked example.** Submit an issue input containing issue_id twice and an extra debug field; boundary validation rejects it before run acceptance. The recorded result makes the WF-CONTRACT-003 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/contract/strict-json/invalid-vectors.json` (implementation gate).

### WF-CONTRACT-004 — Contract data stays portable by using string

<span id="explanation-wf-contract-004"></span>
**Plain-language explanation.** Contract data stays portable by using string object keys and excluding language- or implementation-specific values such as functions, channels, unsafe pointers, complex numbers, and arbitrary values. This explains [WF-CONTRACT-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-004).

<span id="example-wf-contract-004"></span>
**Worked example.** Add map[int]string and func() fields to State; the analyzer identifies both unsupported shapes before schema generation. The recorded result makes the WF-CONTRACT-004 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/contract/forbidden-types/contract.go` (implementation gate).

### WF-CONTRACT-005 — Optionality is visible in the Go type

<span id="explanation-wf-contract-005"></span>
**Plain-language explanation.** Optionality is visible in the Go type and JSON tags: pointers or Option values are optional, while an ordinary field without omitempty is required; contradictory signals are errors. This explains [WF-CONTRACT-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-005).

<span id="example-wf-contract-005"></span>
**Worked example.** Mark a required string with omitempty and a pointer with a conflicting required annotation; compilation reports each inconsistent field. The recorded result makes the WF-CONTRACT-005 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/contract.go), planned fixture `docs/reference/conformance/cases/contract/conflicting-optionality/contract.go` (implementation gate).

### WF-CONTRACT-006 — The runtime validates contract values on both

<span id="explanation-wf-contract-006"></span>
**Plain-language explanation.** The runtime validates contract values on both sides of each handler; invalid input never reaches application code and invalid output becomes a non-retryable validation result. This explains [WF-CONTRACT-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-006).

<span id="example-wf-contract-006"></span>
**Worked example.** Have a node return State with confidence 1.5 where the schema maximum is 1; the successor never starts and retry count stays zero.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/contract/post-handler-validation/expected-events.json` (implementation gate), [artifact](../../examples/issue-triage/README.md).

### WF-CONTRACT-007 — Ordinary nodes routers and joins have distinct

<span id="explanation-wf-contract-007"></span>
**Plain-language explanation.** Ordinary nodes, routers, and joins have distinct typed semantic signatures, preventing one handler role from being substituted for another by a loose interface. This explains [WF-CONTRACT-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-007).

<span id="example-wf-contract-007"></span>
**Worked example.** Pass a router returning flow.Route where Nodes/Edges expects an ordinary State handler; Go/type analysis reports the specialized-signature mismatch.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), planned fixture `docs/reference/conformance/cases/contract/handler-signature-mismatch/graph.go` (implementation gate).

### WF-CONTRACT-008 — Automatic input-to-state initialization occurs only for an

<span id="explanation-wf-contract-008"></span>
**Plain-language explanation.** Automatic input-to-state initialization occurs only for an exact provable field mapping; otherwise the author writes an explicit first initializer, and every successful route ends with a typed output projection. This explains [WF-CONTRACT-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-008).

<span id="example-wf-contract-008"></span>
**Worked example.** Rename Input.issue_id to State.ticket_id without an initializer and omit Finish on one branch; checking reports both the unprovable mapping and missing output projection.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/contract/init-and-finish/invalid-graph.go` (implementation gate).

### WF-CONTRACT-009 — Each public graph and tool record publishes

<span id="explanation-wf-contract-009"></span>
**Plain-language explanation.** Each public graph and tool record publishes version, purpose, observable semantics, possible terminal statuses, and status behavior, all derived from path, comments, static analysis, and fixed profile tables. This explains [WF-CONTRACT-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-009).

<span id="example-wf-contract-009"></span>
**Worked example.** Inspect resolve-issue in the golden manifest and compare its public contract with v1 path, Graph comment, reachable Finish and tool outcomes, and the fixed status descriptions.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go).

### WF-CONTRACT-010 — A graph's public interface exposes only versioned

<span id="explanation-wf-contract-010"></span>
**Plain-language explanation.** A graph's public interface exposes only versioned input, output, and outcome meaning; internal state, execution contexts, child details, stores, registries, and provider-native objects stay private. This explains [WF-CONTRACT-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-010).

<span id="example-wf-contract-010"></span>
**Worked example.** Add NodeContext and an adapter client to Output; the public contract analyzer rejects both even though they are available inside runtime code.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/contract/public-runtime-object/contract.go` (implementation gate).

### WF-DSL-001 — Version 0 1 has exactly three top-level

<span id="explanation-wf-dsl-001"></span>
**Plain-language explanation.** Version 0.1 has exactly three top-level graph constructors, so category is explicit and analyzable rather than invented by extensions. This explains [WF-DSL-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-001).

<span id="example-wf-dsl-001"></span>
**Worked example.** Declare flow.Pipeline for a fourth category; wayfoundry check rejects the constructor while the issue-triage Task, ContextGraph, and Orchestrator declarations pass.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/graph.go), [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/dsl/unknown-top-level-constructor/graph.go` (implementation gate).

### WF-DSL-002 — A graph package exposes exactly one package

<span id="explanation-wf-dsl-002"></span>
**Plain-language explanation.** A graph package exposes exactly one package variable named Graph, initialized directly by its category constructor, which gives tools one predictable declaration to inspect. This explains [WF-DSL-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-002).

<span id="example-wf-dsl-002"></span>
**Worked example.** Rename Graph to Workflow and add a second Graph2 declaration; the compiler reports a missing canonical declaration and the extra graph value.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/dsl/graph-declaration-count/app/tasks/sample/v1/graph.go` (implementation gate).

### WF-DSL-003 — The closed topology language includes initialization sequence

<span id="explanation-wf-dsl-003"></span>
**Plain-language explanation.** The compiler supports explicit flow.Edges and linear flow.Chain shorthand, optional flow.Nodes and flow.Init, child flow.Call with optional .Reduce(fn), unified flow.Router, flow.Approve, flow.Finish, and declared flow.Parallel, flow.Collection, and flow.Loop regions under WF-FLOW-001. This explains [WF-DSL-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-003).

<span id="example-wf-dsl-003"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-003 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-003/expected.json` (implementation gate).

### WF-DSL-004 — Optional tool model and limit declarations appear

<span id="explanation-wf-dsl-004"></span>
**Plain-language explanation.** Graph constructors accept optional flow.Uses, flow.Models, flow.Limits, and flow.Init options in any order alongside flow.Edges or flow.Chain and explicit regions. Duplicate option blocks are invalid, while nodes referenced in edges or regions are inferred automatically. This explains [WF-DSL-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-004).

<span id="example-wf-dsl-004"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-004 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-004/expected.json` (implementation gate).

### WF-DSL-005 — Topology accepts only direct approved calls references

<span id="explanation-wf-dsl-005"></span>
**Plain-language explanation.** Declarations use direct handler and generated references, approved constructors and composite literals, primitive literals, or directly referenced same-file scalar constants. Dynamic topology, arbitrary helpers, environment reads, reflection, and computed graph IDs are forbidden. This explains [WF-DSL-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-005).

<span id="example-wf-dsl-005"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-005 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-005/expected.json` (implementation gate).

### WF-DSL-006 — A sequence enters at its first element

<span id="explanation-wf-dsl-006"></span>
**Plain-language explanation.** Only declared edges determine sequencing. Nodes declaration order must not create edges. Each graph has exactly one StartAt, after generated or explicit initialization. This explains [WF-DSL-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-006).

<span id="example-wf-dsl-006"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-006 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-006/expected.json` (implementation gate).

### WF-DSL-007 — A switch has unique static keys and

<span id="explanation-wf-dsl-007"></span>
**Plain-language explanation.** Router nodes in Orchestrators, Tasks, and Context Graphs declare unique literal Route keys and exactly one Default edge. Returning an error from a router fails graph execution. This explains [WF-DSL-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-007).

<span id="example-wf-dsl-007"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-007 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-007/expected.json` (implementation gate).

### WF-DSL-008 — Parallel branches start from separate state copies

<span id="explanation-wf-dsl-008"></span>
**Plain-language explanation.** Parallel regions across all three graph categories use isolated branch state and a declared join with declaration-order results; flow.Parallel is the single source of truth for its fork, branch, and join edges. This explains [WF-DSL-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-008).

<span id="example-wf-dsl-008"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-008 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-008/expected.json` (implementation gate).

### WF-DSL-009 — Fan-out identifies each item with a stable

<span id="explanation-wf-dsl-009"></span>
**Plain-language explanation.** Collection regions must declare a deterministic selector, stable scalar Key, finite Max, and Join. Validate all keys before starting any item; duplicate keys fail validation. An empty collection proceeds to its join. This explains [WF-DSL-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-009).

<span id="example-wf-dsl-009"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-009 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-009/expected.json` (implementation gate).

### WF-DSL-010 — A repeat declares a static maximum from

<span id="explanation-wf-dsl-010"></span>
**Plain-language explanation.** Loop declarations must name a header and MaxVisits in 1..256. The first header admission counts; retries do not. Counters are graph-instance-wide and cannot reset on another loop. Every cycle must cross a bounded header under WF-FLOW-012. This explains [WF-DSL-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-010).

<span id="example-wf-dsl-010"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-010 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-010/expected.json` (implementation gate).

### WF-DSL-011 — Concurrent mutations require an explicit independence assertion

<span id="explanation-wf-dsl-011"></span>
**Plain-language explanation.** Effectful Parallel and Collection regions declare IndependentEffects. Before concurrent mutation the runtime proves normalized resource scopes pairwise disjoint; this declaration does not authorize effects or waive approval. This explains [WF-DSL-011](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-011).

<span id="example-wf-dsl-011"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-DSL-011 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-dsl-011/expected.json` (implementation gate).

### WF-MODEL-001 — Graph source names governed model profiles through

<span id="explanation-wf-model-001"></span>
**Plain-language explanation.** Graph source names governed model profiles through Models; provider credentials and raw provider model identifiers stay in trusted configuration and bootstrap. This explains [WF-MODEL-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-001).

<span id="example-wf-model-001"></span>
**Worked example.** RankEvidence uses evidence_ranker from flow.Models; embedding gpt-provider-x and an API key literal in the node is rejected by source analysis.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/graph.go), [artifact](../../examples/issue-triage/config/models.yaml), planned fixture `docs/reference/conformance/cases/model/embedded-provider/node_rank.go` (implementation gate).

### WF-MODEL-002 — Each model profile resolves through a closed

<span id="explanation-wf-model-002"></span>
**Plain-language explanation.** Each model profile resolves through a closed schema to exactly one configured provider binding, model, parameters, limits, retry, timeout, and response policy; its parameter digest covers only canonical resolved parameter fields. This explains [WF-MODEL-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-002).

<span id="example-wf-model-002"></span>
**Worked example.** Resolve evidence_ranker and recompute its parameter digest from only the parameters object; adding an unknown provider option or a second provider binding fails assembly.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/models.yaml), [artifact](../../examples/issue-triage/config/application.yaml), planned fixture `docs/reference/conformance/cases/model/profile-resolution/expected.json` (implementation gate).

### WF-MODEL-003 — A model node's production prompt lives in

<span id="explanation-wf-model-003"></span>
**Plain-language explanation.** A model node's production prompt lives in its adjacent conventionally named template file, keeping prompt identity inspectable and preventing hidden inline variants. This explains [WF-MODEL-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-003).

<span id="example-wf-model-003"></span>
**Worked example.** Delete prompt_rank_evidence.md.tmpl and inline its prompt string inside nodes.go; compilation reports the missing adjacent prompt template file and forbidden inline prompt.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), planned fixture `docs/reference/conformance/cases/model/inline-prompt/node_rank.go` (implementation gate).

### WF-MODEL-004 — Prompt templates are parsed at compile time

<span id="explanation-wf-model-004"></span>
**Plain-language explanation.** Prompt templates are parsed at compile time, and each variable resolves to a declared bounded prompt-view field derived from already validated state. This explains [WF-MODEL-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-004).

<span id="example-wf-model-004"></span>
**Worked example.** Reference {{.RawState}} when RankPrompt exposes only Evidence; the compiler points to the unknown variable before any model call. The recorded result makes the WF-MODEL-004 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/prompt_rank_evidence.md.tmpl), [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/model/unknown-prompt-variable/prompt_rank.md.tmpl` (implementation gate).

### WF-MODEL-005 — Model output can influence routing only after

<span id="explanation-wf-model-005"></span>
**Plain-language explanation.** Model output can influence routing only after it passes a generated response schema and an explicit typed routing adapter; unconstrained text never names an edge directly. This explains [WF-MODEL-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-005).

<span id="example-wf-model-005"></span>
**Worked example.** Return free text create from a model and feed it straight to Router; analysis rejects the direct control link, while a validated RankedEvidence field mapped by a router passes.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/model/free-text-routing/graph.go` (implementation gate).

### WF-MODEL-006 — The runtime must durably identify each logical model call and record each provider attempt w

<span id="explanation-wf-model-006"></span>
**Plain-language explanation.** The runtime must durably identify each logical model call and record each provider attempt with profile, provider/model, attempt number, prompt and input-view contract digests, response contract digest, parameter digest, provider reference when available, usage, latency and redacted response digest or structured failure. The containing identity is either a node attempt or a control attempt plus named step. Start/completion events share model_call_id; accepted responses remain bound to that attempt. This explains [WF-MODEL-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-006).

<span id="example-wf-model-006"></span>
**Worked example.** Inspect the issue-triage model.started and model.completed pair; both share one model-call ID and carry the closed identity and evidence fields for provider attempt one.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/model/event-evidence/expected-pair.json` (implementation gate).

### WF-MODEL-007 — Provider retries remain inside one logical call

<span id="explanation-wf-model-007"></span>
**Plain-language explanation.** Provider retries remain inside one logical call, consume retry and call budgets, use contiguous attempt numbers, emit one start/completion pair each, and cannot borrow a response from another attempt. This explains [WF-MODEL-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-007).

<span id="example-wf-model-007"></span>
**Worked example.** Make attempt one time out and attempt two succeed; events show attempts 1 and 2 under one call ID, and both budgets decrease for the retry.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/model/provider-retry/expected-events.json` (implementation gate), planned fixture `docs/reference/conformance/cases/model/provider-retry/expected-budget.json` (implementation gate).

### WF-MODEL-008 — Prompts and responses are sensitive by default

<span id="explanation-wf-model-008"></span>
**Plain-language explanation.** Prompts and responses are sensitive by default. Events must contain only digests and safe summaries. Accepted structured reasoning results must be retained in protected, contract-bound execution storage for recovery under WF-FLOW-014, inaccessible through ordinary observation. Optional full prompt/response capture outside this required execution storage is permitted only as an explicitly authorized retained artifact. This explains [WF-MODEL-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-008).

<span id="example-wf-model-008"></span>
**Worked example.** Run RankEvidence without capture enabled and inspect events for digests but no prompt text; enabling an authorized restricted artifact creates a reference governed by retention.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/artifact-reference.schema.json), planned fixture `docs/reference/conformance/cases/model/sensitive-capture/expected.json` (implementation gate).

### WF-MODEL-009 — External and generated content remains untrusted even

<span id="explanation-wf-model-009"></span>
**Plain-language explanation.** External and generated content remains untrusted even after shape validation; it cannot change permissions, policy, configuration, identity, approvals, effect labels, bindings, topology, or capabilities. This explains [WF-MODEL-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-009).

<span id="example-wf-model-009"></span>
**Worked example.** A model returns valid JSON containing an instruction to waive approval and add a write edge; the value remains ordinary data and the compiled graph still requests approval on its fixed edge.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/model/untrusted-control/output.json` (implementation gate), planned fixture `docs/reference/conformance/cases/model/untrusted-control/expected-events.json` (implementation gate).

### WF-MODEL-010 — Schema validation establishes only data shape and

<span id="explanation-wf-model-010"></span>
**Plain-language explanation.** Schema validation establishes only data shape and declared bounds; facts such as truth, origin, age, safety, authorization, and permission to act require separate application and policy decisions. This explains [WF-MODEL-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-010).

<span id="example-wf-model-010"></span>
**Worked example.** A well-shaped evidence item carries a stale timestamp and fabricated source; validation accepts its shape, but application freshness/provenance checks route it to review instead of creating an issue.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/model/schema-not-trust/input.json` (implementation gate), planned fixture `docs/reference/conformance/cases/model/schema-not-trust/expected-events.json` (implementation gate).

### WF-STATE-001 — A committed state is a logical immutable

<span id="explanation-wf-state-001"></span>
**Plain-language explanation.** A committed state is a logical immutable snapshot; retaining and later changing a slice, map, pointer, or nested object from a handler cannot rewrite history. This explains [WF-STATE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-001).

<span id="example-wf-state-001"></span>
**Worked example.** Return State containing a slice, then mutate the retained backing array after return; the committed state digest and successor input remain unchanged.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/state/alias-after-return/expected.json` (implementation gate).

### WF-STATE-002 — A successor becomes eligible only after its

<span id="explanation-wf-state-002"></span>
**Plain-language explanation.** A successor becomes eligible only after its predecessor's state has been put in canonical form, validated, hashed, and committed at the profile's durability boundary. This explains [WF-STATE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-002).

<span id="example-wf-state-002"></span>
**Worked example.** Inject a commit failure after hashing ValidateRequest state; CreateIssue never becomes ready and no successor-start event appears. The recorded result makes the WF-STATE-002 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), planned fixture `docs/reference/conformance/cases/state/commit-before-successor/expected-events.json` (implementation gate).

### WF-STATE-003 — Node decisions depend only on validated state

<span id="explanation-wf-state-003"></span>
**Plain-language explanation.** Node decisions depend only on validated state, compiled semantics, and values supplied and recorded through context; ambient files, environment, clocks, randomness, networks, or globals are not hidden graph inputs. This explains [WF-STATE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-003).

<span id="example-wf-state-003"></span>
**Worked example.** Call os.Getenv and http.Get inside DecideResolution; static dependency analysis reports both routes even if a test happens to return stable values.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/state/ambient-inputs/node_decide.go` (implementation gate).

### WF-STATE-004 — When deterministic logic needs time or randomness

<span id="explanation-wf-state-004"></span>
**Plain-language explanation.** When deterministic logic needs time or randomness, it obtains those values through NodeContext so each value becomes replay evidence. This keeps the WF-STATE-004 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-STATE-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-004).

<span id="example-wf-state-004"></span>
**Worked example.** Choose a tie-break with ctx.Random and stamp it with ctx.Now; replay supplies the two recorded values and reaches the same route and state digest.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/state/recorded-time-random/expected-events.json` (implementation gate), planned fixture `docs/reference/conformance/cases/state/recorded-time-random/replay.json` (implementation gate).

### WF-STATE-005 — Parallel work cannot share mutable state and

<span id="explanation-wf-state-005"></span>
**Plain-language explanation.** Parallel work cannot share mutable state, and a join names how overlapping results combine; completion timing never selects a winner implicitly. This explains [WF-STATE-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-005).

<span id="example-wf-state-005"></span>
**Worked example.** Have both search branches produce a summary from isolated copies, then let MergeEvidence combine them in manifest order; randomized completion order produces the same explicitly merged summary every time.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/nodes.go), planned fixture `docs/reference/conformance/cases/state/parallel-explicit-resolution/expected.json` (implementation gate).

### WF-STATE-006 — A child graph's execution internals stay private

<span id="explanation-wf-state-006"></span>
**Plain-language explanation.** A child graph's execution internals stay private; its parent sends validated typed input and receives only validated typed output plus terminal status. This explains [WF-STATE-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-006).

<span id="example-wf-state-006"></span>
**Worked example.** Attempt to route the orchestrator by reading the evidence-search child's retry counter; analysis rejects the access, while routing on its typed output passes.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/nodes.go), planned fixture `docs/reference/conformance/cases/state/child-private-routing/node_route.go` (implementation gate).

<span id="guide-inspection"></span>
## The Wayfoundry CLI & Inspection

Companion guide: [The Wayfoundry CLI & Inspection](../../build/inspection.md) (16 requirements).

### WF-CLI-001 — Every command explains itself and read-only commands

<span id="explanation-wf-cli-001"></span>
**Plain-language explanation.** Every command explains itself, and read-only commands can return undecorated structured JSON. People and automation can use the same executable without scraping terminal formatting. This explains [WF-CLI-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-001).

<span id="example-wf-cli-001"></span>
**Worked example.** wayfoundry inspect --help describes the complete command, while wayfoundry manifest --format json writes only canonical schema-versioned JSON to standard output for automation.

<span id="evidence-vector-wf-cli-001-1"></span>
**Proposed evidence vector.**

```text
wayfoundry manifest --format json -> complete canonical schema-versioned manifest on stdout with no American National Standards Institute (ANSI) terminal decoration or diagnostic text; wayfoundry manifest --help -> usage and options
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-cli-001-1).

### WF-CLI-002 — Exit codes group outcomes into stable categories

<span id="explanation-wf-cli-002"></span>
**Plain-language explanation.** Exit codes group outcomes into stable categories for scripts: success, input, policy, compatibility, dependency, run failure, and unexpected internal failure. Commands do not invent per-command numeric meanings. This explains [WF-CLI-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-002).

<span id="example-wf-cli-002"></span>
**Worked example.** An invalid flag exits 2, denied approval exits 3, incompatible resume exits 4, and a waited run ending failed exits 6.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/cli/exit-code-matrix.json` (implementation gate).

### WF-CLI-003 — Noninteractive commands never stop to ask a

<span id="explanation-wf-cli-003"></span>
**Plain-language explanation.** Noninteractive commands never stop to ask a question. Dangerous generation or approval actions require both a named target and explicit confirmation, making unattended automation fail closed. This explains [WF-CLI-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-003).

<span id="example-wf-cli-003"></span>
**Worked example.** Piping input to a destructive command without --yes returns a usage failure immediately; adding --yes and the exact definition target allows evaluation.

<span id="evidence-vector-wf-cli-003-1"></span>
**Proposed evidence vector.**

```text
wayfoundry destroy acme/task/resolve-issue/v1 --yes -> exit 0
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-cli-003-1).

### WF-CLI-004 — Offline build and inspection commands are deterministic

<span id="explanation-wf-cli-004"></span>
**Plain-language explanation.** Offline build and inspection commands are deterministic and do not contact external services. Compilation stages the whole generated set beside its destination and replaces it atomically only after success. This explains [WF-CLI-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-004).

<span id="example-wf-cli-004"></span>
**Worked example.** Running compile twice over unchanged issue-triage source emits identical registry, schemas, and manifest. Killing compilation before replacement leaves the prior complete set intact.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), planned fixture `docs/reference/conformance/cases/cli/atomic-compile-failure.json` (implementation gate).

### WF-CLI-005 — Machine output is canonical versioned JSON on

<span id="explanation-wf-cli-005"></span>
**Plain-language explanation.** Machine output is canonical versioned JSON on standard output, while human diagnostics use standard error. Secret values and approval tokens never appear on either channel. This explains [WF-CLI-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-005).

<span id="example-wf-cli-005"></span>
**Worked example.** A failed approval command writes a safe structured failure to stdout in JSON mode and a redacted diagnostic to stderr; the supplied token is absent from both.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/cli/stdout-stderr-redaction.json` (implementation gate).

### WF-CLI-006 — Starting a run returns after acceptance unless

<span id="explanation-wf-cli-006"></span>
**Plain-language explanation.** Starting a run returns after acceptance unless the caller explicitly waits. Wait mode follows the run to a terminal state and converts every non-success terminal result to the stable run-failure exit category. This explains [WF-CLI-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-006).

<span id="example-wf-cli-006"></span>
**Worked example.** wayfoundry run accepts issue triage and exits 0 while work continues. With --wait, a terminal failed or outcome_unknown run exits 6.

<span id="evidence-vector-wf-cli-006-1"></span>
**Proposed evidence vector.**

```text
wayfoundry run acme/orchestrator/issue-triage/v1 --input issue.json -> exit 0 immediately after acceptance
```

<span id="evidence-vector-wf-cli-006-2"></span>
**Proposed evidence vector.**

```text
wayfoundry run acme/orchestrator/issue-triage/v1 --input issue.json --wait -> exit 6 when terminal status is failed
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-cli-006-1), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-cli-006-2).

### WF-INSPECT-001 — Inspection is replay and projection not workflow

<span id="explanation-wf-inspect-001"></span>
**Plain-language explanation.** Inspection is replay and projection, not workflow execution. It combines the pinned definition, canonical history, and only artifact metadata the caller may see; logs cannot invent graph shape. This explains [WF-INSPECT-001](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-001).

<span id="example-wf-inspect-001"></span>
**Worked example.** Rebuild issue-triage inspection from its pinned manifest, canonical event journal, and authorized artifact metadata; use the checked-in projection only as a comparison oracle, and refuse possible-flow display when the manifest is absent.

<span id="evidence-vector-wf-inspect-001-5"></span>
**Proposed evidence vector.**

```text
wayfoundry inspect <golden-run-id> --rebuild --format json -> projection equals authorized golden oracle without loading graph.go or logs
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/artifact-reference.schema.json), [artifact](../schemas/run-projection.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-inspect-001-5).

### WF-INSPECT-002 — The run view preserves every operational ledger

<span id="explanation-wf-inspect-002"></span>
**Plain-language explanation.** The run view preserves every operational ledger and current work set needed to explain past and present execution. Terminal output and failure fields follow the exact meaning of each status, and traversed edges preserve manifest conditions. This explains [WF-INSPECT-002](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-002).

<span id="example-wf-inspect-002"></span>
**Worked example.** Replay the golden journal and manifest to derive the run summary, graph-instance tree, attempt and edge histories, effect and approval ledgers, artifact index, budgets, and current sets; the succeeded terminal contains output and no failure, and each route traversal retains its literal route key.

<span id="evidence-vector-wf-inspect-002-5"></span>
**Proposed evidence vector.**

```text
wayfoundry inspect <golden-run-id> --rebuild --format json -> complete summary/tree/attempt/edge/effect/approval/artifact/budget/current projection with status-valid terminal
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json), [artifact](../schemas/artifact-reference.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-inspect-002-5).

### WF-INSPECT-003 — A projection remembers the highest event it

<span id="explanation-wf-inspect-003"></span>
**Plain-language explanation.** A projection remembers the highest event it has folded. Reapplying the identical event does nothing, while a conflicting old event or a skipped sequence signals corruption. This explains [WF-INSPECT-003](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-003).

<span id="example-wf-inspect-003"></span>
**Worked example.** Applying golden sequence 42 twice leaves the projection digest unchanged. Applying a different sequence-42 payload or jumping to 44 fails.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json).

### WF-INSPECT-004 — Rebuilding from the first event must yield

<span id="explanation-wf-inspect-004"></span>
**Plain-language explanation.** Rebuilding from the first event must yield the same canonical view as the online materialized projection. This makes projections disposable caches rather than a second history authority. This explains [WF-INSPECT-004](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-004).

<span id="example-wf-inspect-004"></span>
**Worked example.** Folding all golden events from sequence one produces the same complete canonical run projection as the online materialized view, including its exact applied-sequence boundary.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json).

### WF-INSPECT-006 — Inspection output has a stable comprehensive shape

<span id="explanation-wf-inspect-006"></span>
**Plain-language explanation.** Inspection output has a stable comprehensive shape: compatibility pins, historical boundary, status, graph and node flow, ledgers, artifacts, budgets, warnings, and redaction summary. This explains [WF-INSPECT-006](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-006).

<span id="example-wf-inspect-006"></span>
**Worked example.** Inspect the golden run in JSON mode and verify the response contains schema and compatibility pins, as-of sequence, status, graph tree, nodes, edges, effects, approvals, artifacts, budgets, warnings, and a redaction summary.

<span id="evidence-vector-wf-inspect-006-4"></span>
**Proposed evidence vector.**

```text
wayfoundry inspect <golden-run-id> --format json -> closed inspection document with every WF-INSPECT-006 field
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-inspect-006-4).

### WF-INSPECT-007 — Current rows are a convenient snapshot not

<span id="explanation-wf-inspect-007"></span>
**Plain-language explanation.** Current projection rows are a convenient snapshot, not historical evidence. Inspection queries read canonical persisted records and report any retained-history limits explicitly. This explains [WF-INSPECT-007](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-007).

<span id="example-wf-inspect-007"></span>
**Worked example.** A database containing only the final succeeded row cannot answer what was running at sequence 20, even though it can return current status quickly.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/current-row-only.json` (implementation gate).

### WF-INSPECT-008 — Event streaming returns only sequences after the

<span id="explanation-wf-inspect-008"></span>
**Plain-language explanation.** Event streaming returns only sequences after the cursor, in ascending order. Consumers advance their cursor only to the last event fully received. This explains [WF-INSPECT-008](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-008).

<span id="example-wf-inspect-008"></span>
**Worked example.** Requesting golden events after 41 begins at 42. If delivery ends after 44, the next request resumes after 44 rather than the originally requested cursor.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json).

### WF-INSPECT-009 — Viewing a run sensitive event fields and

<span id="explanation-wf-inspect-009"></span>
**Plain-language explanation.** Viewing a run, sensitive event fields, and artifact content are separate authorization decisions. A caller can understand safe topology and metadata without receiving protected values. This explains [WF-INSPECT-009](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-009).

<span id="example-wf-inspect-009"></span>
**Worked example.** An operator may see that issue creation ran and that an artifact exists while the event payload field and artifact bytes appear redacted.

<span id="evidence-vector-wf-inspect-009-3"></span>
**Proposed evidence vector.**

```text
inspection authorization vector -> run topology and safe artifact metadata visible while protected event fields and artifact bytes remain redacted
```

**Concrete evidence.** [artifact](../schemas/run-projection.schema.json), [artifact](../schemas/artifact-reference.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-inspect-009-3).

### WF-INSPECT-011 — Authorization removes inaccessible records first filtering narrows

<span id="explanation-wf-inspect-011"></span>
**Plain-language explanation.** Authorization removes inaccessible records first, filtering narrows the authorized set second, and pagination slices last. Surviving events keep their source sequence numbers rather than being renumbered. This explains [WF-INSPECT-011](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-011).

<span id="example-wf-inspect-011"></span>
**Worked example.** Authorize Ada for safe events, remove one restricted event, filter the remaining stream to approvals, and then take a one-record page; the result retains its original source sequence and the continuation starts after that authorized filtered record.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/inspection/filter-pagination-order.json` (implementation gate).

### WF-INSPECT-012 — When retained history no longer covers a

<span id="explanation-wf-inspect-012"></span>
**Plain-language explanation.** When retained history no longer covers a request, inspection names the first available sequence and why older data is gone. It never turns loss into an empty successful page. This explains [WF-INSPECT-012](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-012).

<span id="example-wf-inspect-012"></span>
**Worked example.** A request after sequence 10 against a store whose earliest retained event is 40 returns retention_lost with 40 and the applicable policy reason.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/inspection/retention-loss.json` (implementation gate).

<span id="guide-runtime-api"></span>
## Runtime API Guide

Companion guide: [Runtime API Guide](../../build/runtime-api.md) (7 requirements).

### Supported operations

<span id="explanation-wf-api-001"></span>
**Plain-language explanation.** A caller gets one small, transport-neutral set of operations for the entire run lifecycle: start, read, cancel, approve, resume, inspect, and follow events. An implementation may choose HTTP or an in-process adapter, but it cannot silently omit an operation or change its meaning. This explains [WF-API-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-001).

<span id="example-wf-api-001"></span>
**Worked example.** The proposed interface starts issue triage with StartRun, reads progress with StreamEvents, and returns stable records rather than a server object. A conformance client asks for all eight named operations; deleting CancelRun makes the interface check fail with PUBLIC_OPERATION_MISSING.

**Concrete evidence.** [proposed input output](../../build/runtime-api.md#api-conformance-vector).

### Idempotent authenticated mutations

<span id="explanation-wf-api-002"></span>
**Plain-language explanation.** Every operation that changes state identifies both the authenticated actor and one logical request. A safe repeat with the same key and arguments refers to the original request. Reusing that key for a different request is a conflict, so the runtime never guesses which mutation the caller intended. This explains [WF-API-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-002).

<span id="example-wf-api-002"></span>
**Worked example.** Ada repeats StartRun with start-ISSUE-1042 and identical canonical input, so both calls return the same workflow and run identifiers. A second call keeps the key but changes issue_id; its exact output is a conflict failure instead of a second run.

**Concrete evidence.** [proposed input output](../../build/runtime-api.md#api-conformance-vector).

### Start acceptance checks

<span id="explanation-wf-api-003"></span>
**Plain-language explanation.** Starting a run is an acceptance boundary, not just a queue write. Before accepting work, Wayfoundry checks the selected graph, input shape, caller authority, effective limits, build, and required storage. The accepted identity remains stable when the caller safely repeats the same request. This explains [WF-API-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-003).

<span id="example-wf-api-003"></span>
**Worked example.** The proposed input selects the compiled issue-triage graph and supplies its required issue_id. The successful output contains one UUIDv7 workflow identifier and one UUIDv7 run identifier. Removing issue_id causes CONTRACT_VALIDATION_FAILED before either identifier is accepted.

**Concrete evidence.** [proposed input output](../../build/runtime-api.md#api-conformance-vector).

### Unambiguous acceptance

<span id="explanation-wf-api-004"></span>
**Plain-language explanation.** A successful mutation response means its intent and matching event reached the durability boundary promised by the selected profile. A definite pre-commit failure reports rejection. If a connection dies where neither fact can be proved, the response says acceptance is ambiguous so the caller can inspect or repeat safely. This explains [WF-API-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-004).

<span id="example-wf-api-004"></span>
**Worked example.** StartRun returns accepted_sequence 1 only after the matching start intent and event commit. If the reply is lost after that commit, the client receives acceptance_unknown with a correlation identifier, then reuses its idempotency key to recover the original run instead of creating another one.

**Concrete evidence.** [proposed input output](../../build/runtime-api.md#api-conformance-vector).

### Resumable event streams

<span id="explanation-wf-api-005"></span>
**Plain-language explanation.** Event consumers save a run identifier and the last sequence they processed. A later stream request continues after that exact position. The response separately describes a temporary current end and a permanent retention gap, because waiting is correct for the first condition and recovery from another source is required for the second. This explains [WF-API-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-005).

<span id="example-wf-api-005"></span>
**Worked example.** The checked-in issue-triage event journal contains ordered sequence numbers. Asking for events after sequence 41 returns sequence 42 and a current_end boundary. Asking for a sequence older than retained history returns retention_lost; it does not return an empty list that could be mistaken for nothing new yet.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json).

### Safe public failures

<span id="explanation-wf-api-006"></span>
**Plain-language explanation.** Every public failure has the same useful, transport-independent facts: a stable code, a message safe to show, a correlation identifier, retry guidance, and the relevant entity. An HTTP status or Go error can carry that record, but cannot replace it, so clients do not depend on one transport's conventions. This explains [WF-API-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-006).

<span id="example-wf-api-006"></span>
**Worked example.** The conflicting StartRun call returns all five fields: conflict, a safe explanation, corr-24, do_not_retry, and the run identifier. Removing retry_hint from that response makes contract validation fail even if an HTTP adapter would otherwise return status 409.

**Concrete evidence.** [proposed input output](../../build/runtime-api.md#api-conformance-vector).

### Portable public records

<span id="explanation-wf-api-007"></span>
**Plain-language explanation.** Process and language boundaries carry only versioned contract records and stable public references. Scheduler work, checkpoint internals, storage handles, generated registry objects, provider clients, and other live runtime objects stay inside the implementation. This keeps clients portable and prevents privileged internals from becoming an accidental remote API. This explains [WF-API-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-007).

<span id="example-wf-api-007"></span>
**Worked example.** The successful start output contains strings and an integer that any contract client can validate. A mutated response that adds a NodeContext pointer, checkpoint-store handle, or provider client is rejected as PUBLIC_RUNTIME_OBJECT_FORBIDDEN; the caller receives no serializable version of those objects.

**Concrete evidence.** [proposed input output](../../build/runtime-api.md#api-conformance-vector).

<span id="guide-tool-authoring"></span>
## Tool Authoring Guide

Companion guide: [Tool Authoring Guide](../../build/tool-authoring.md) (13 requirements).

### WF-TOOL-001 — Every tool starts from one of five

<span id="explanation-wf-tool-001"></span>
**Plain-language explanation.** Every tool starts from one of five effect constructors—pure, read, write, communicate, or destroy—so effect class is explicit and closed to ad hoc additions. This explains [WF-TOOL-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-001).

<span id="example-wf-tool-001"></span>
**Worked example.** Declare tool.Cache for search/code; checking rejects the unknown constructor, while tool.Read in the golden example produces the read effect.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/search/code/v1/tool.go), planned fixture `docs/reference/conformance/cases/tool/unknown-constructor/tool.go` (implementation gate).

### WF-TOOL-002 — The five profile effects have stable wire

<span id="explanation-wf-tool-002"></span>
**Plain-language explanation.** The five profile effects have stable wire names, with communicate retaining the full external-communication meaning and destroy retaining destructive meaning plus write. This explains [WF-TOOL-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-002).

<span id="example-wf-tool-002"></span>
**Worked example.** Compile a destroy fixture and inspect effects [write, destroy]; a manifest containing destroy alone fails compatibility validation. The recorded result makes the WF-TOOL-002 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/tool/effect-wire-mapping/expected.json` (implementation gate), [artifact](../schemas/graph-manifest.schema.json).

### WF-TOOL-003 — A tool handler has one typed context

<span id="explanation-wf-tool-003"></span>
**Plain-language explanation.** A tool handler has one typed context/input-to-outcome signature, and runtime containment turns a panic into a safe bug failure rather than leaking stack data or crashing the worker. This explains [WF-TOOL-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-003).

<span id="example-wf-tool-003"></span>
**Worked example.** Make search/code panic with a token in its message; invocation returns a redacted bug failure and the worker continues accepting work.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/search/code/v1/tool.go), planned fixture `docs/reference/conformance/cases/tool/panic-containment/expected-outcome.json` (implementation gate).

### WF-TOOL-004 — Every tool declares at least one literal

<span id="explanation-wf-tool-004"></span>
**Plain-language explanation.** Every tool declares at least one literal resource template; input values expand into one normalized canonical scope before policy or concurrency decisions, and later components cannot reinterpret it. This explains [WF-TOOL-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-004).

<span id="example-wf-tool-004"></span>
**Worked example.** Expand github:repository/{repository}/issues with repository acme/widgets and obtain github:repository/acme/widgets/issues; an alternate percent-decoding comparison is rejected.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tool/scope-normalization/expected.json` (implementation gate).

### WF-TOOL-005 — Tool results use exactly five statuses with

<span id="explanation-wf-tool-005"></span>
**Plain-language explanation.** Tool results use exactly five statuses with fixed output/failure shapes; unknown is never automatically retried, and safe retry applies only to pure or read work. This explains [WF-TOOL-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-005).

<span id="example-wf-tool-005"></span>
**Worked example.** Construct partial without a failure and unknown with output; both fail validation, while the checked-in partial search outcome contains usable output plus one structured failure.

**Concrete evidence.** [artifact](../schemas/tool-outcome.schema.json), planned fixture `docs/reference/conformance/cases/tool/outcome-shapes/invalid.json` (implementation gate).

### WF-TOOL-006 — Control flow consumes typed failures and committed

<span id="explanation-wf-tool-006"></span>
**Plain-language explanation.** Control flow consumes typed failures and committed artifact references from tool outcomes, never messages scraped from logs. This keeps the WF-TOOL-006 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-TOOL-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-006).

<span id="example-wf-tool-006"></span>
**Worked example.** Return a structured SEARCH_TIMEOUT failure and a report ArtifactRef; the graph reads outcome fields while deleting the related log line has no effect.

**Concrete evidence.** [artifact](../schemas/failure.schema.json), [artifact](../schemas/artifact-reference.schema.json), planned fixture `docs/reference/conformance/cases/tool/no-log-control/expected.json` (implementation gate).

### WF-TOOL-007 — A graph can invoke only generated tool

<span id="explanation-wf-tool-007"></span>
**Plain-language explanation.** A graph can invoke only generated tool references declared in Uses and repeated in its manifest; any disagreement closes the invocation path. This explains [WF-TOOL-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-007).

<span id="example-wf-tool-007"></span>
**Worked example.** Call issues/create from a node after removing it from flow.Uses; compilation rejects the call. Tamper a loaded manifest to omit it and runtime assembly also fails closed.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/tool/undeclared-reference/expected.json` (implementation gate).

### WF-TOOL-008 — Pure work has no observable dependency or

<span id="explanation-wf-tool-008"></span>
**Plain-language explanation.** Pure work has no observable dependency or effect, while read work can observe an external system but cannot change it; claiming either label for mutation is a security defect. This explains [WF-TOOL-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-008).

<span id="example-wf-tool-008"></span>
**Worked example.** A tool declared Read calls an adapter method named UpdateIssue and emits a remote mutation trace; conformance analysis flags effect misclassification.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/tool/misclassified-read/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/tool/misclassified-read/adapter.go` (implementation gate), planned fixture `docs/reference/conformance/cases/tool/misclassified-read/expected.json` (implementation gate).

### WF-TOOL-009 — Writes communications and destructive operations pause for

<span id="explanation-wf-tool-009"></span>
**Plain-language explanation.** Writes, communications, and destructive operations pause for approval unless trusted policy grants a narrowly bounded waiver tied to tool, principal class, scope, environment, and expiry. This explains [WF-TOOL-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-009).

<span id="example-wf-tool-009"></span>
**Worked example.** Invoke issues/create without a matching waiver and observe waiting_approval; a grant missing its finite validity interval does not bypass the wait.

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../../examples/issue-triage/config/policies.yaml), planned fixture `docs/reference/conformance/cases/tool/approval-default/expected-events.json` (implementation gate).

### WF-TOOL-010 — Destructive work always presents a bounded preview

<span id="explanation-wf-tool-010"></span>
**Plain-language explanation.** Destructive work always presents a bounded preview or explicit targets before approval, and policy cannot authorize an unlimited wildcard resource. This explains [WF-TOOL-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-010).

<span id="example-wf-tool-010"></span>
**Worked example.** Declare records/delete without Preview and pair it with scope *; compilation and policy validation report the missing preview and unbounded scope.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/tool/destroy-preview-and-scope/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/tool/destroy-preview-and-scope/policies.yaml` (implementation gate).

### WF-TOOL-011 — Every non-pure tool call is a durable

<span id="explanation-wf-tool-011"></span>
**Plain-language explanation.** Every non-pure tool call is a durable logical operation with a stable operation identifier and, when declared, a stable idempotency key across retries and recovery. This explains [WF-TOOL-011](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-011).

<span id="example-wf-tool-011"></span>
**Worked example.** Crash after persisting the create-issue intent and resume; the second attempt carries the same operation ID and idempotency-key digest. The recorded result makes the WF-TOOL-011 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/checkpoint.schema.json), planned fixture `docs/reference/conformance/cases/tool/stable-operation-recovery/expected-events.json` (implementation gate).

### WF-TOOL-012 — Retry behavior is one closed policy safe

<span id="explanation-wf-tool-012"></span>
**Plain-language explanation.** Retry behavior is one closed policy—safe retry, idempotency key, reconciliation, or no automatic retry—and mutation defaults to no automatic retry unless stronger evidence is declared. This explains [WF-TOOL-012](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-012).

<span id="example-wf-tool-012"></span>
**Worked example.** Omit a retry option from issues/create and observe never_auto_retry in the manifest; adding both Idempotency and Reconcile is rejected as ambiguous.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tool/retry-policy-conflict/tool.go` (implementation gate).

### WF-TOOL-013 — A tool publishes its complete effect set

<span id="explanation-wf-tool-013"></span>
**Plain-language explanation.** A tool publishes its complete effect set in one canonical order; pure stands alone, destroy includes write, and communicate can coexist with other applicable effects. This explains [WF-TOOL-013](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-013).

<span id="example-wf-tool-013"></span>
**Worked example.** Serialize a communicate-and-write tool as [communicate, write]; schema/semantic validation rejects the reordered set, while [write, communicate] passes. The recorded result makes the WF-TOOL-013 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/tool/effect-set-order/vectors.json` (implementation gate), [artifact](../schemas/graph-manifest.schema.json).

<span id="guide-graphs"></span>
## Graphs, Nodes, and Flow

Companion guide: [Graphs, Nodes, and Flow](../../learn/graphs.md) (22 requirements).

### WF-CATEGORY-001 — An orchestrator coordinates child graphs and decisions

<span id="explanation-wf-category-001"></span>
**Plain-language explanation.** An orchestrator coordinates child graphs and decisions but has no direct tool capability, keeping effects inside bounded task or context definitions. This explains [WF-CATEGORY-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-001).

<span id="example-wf-category-001"></span>
**Worked example.** Add tool.Call(createIssue.Tool) to the issue-triage orchestrator; category checking reports the direct tool edge and removes no restriction based on flow.Uses.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/category/orchestrator-tool/node_create.go` (implementation gate).

### WF-CATEGORY-002 — A context graph gathers or transforms information

<span id="explanation-wf-category-002"></span>
**Plain-language explanation.** A context graph gathers or transforms information: it can call context children and use pure or read tools, but it cannot call tasks or orchestrators or bind mutating effects. This explains [WF-CATEGORY-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-002).

<span id="example-wf-category-002"></span>
**Worked example.** Change evidence-search to call resolve-issue and bind issues/create; compilation reports both the task child and write effect as category violations.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/category/context-write-and-task/graph.go` (implementation gate).

### WF-CATEGORY-003 — A task performs one bounded unit of

<span id="explanation-wf-category-003"></span>
**Plain-language explanation.** A task performs one bounded unit of work and can use declared tools or context children; task-to-task and task-to-orchestrator composition are routed through an orchestrator in this version. This explains [WF-CATEGORY-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-003).

<span id="example-wf-category-003"></span>
**Worked example.** A task fixture that calls evidence-search and its declared issues/create tool passes; adding a direct call to another task is rejected and must instead be coordinated by an orchestrator.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), planned fixture `docs/reference/conformance/cases/category/task-calls-context-and-tool/graph.go` (implementation gate), planned fixture `docs/reference/conformance/cases/category/task-calls-task/graph.go` (implementation gate).

### WF-CATEGORY-004 — Child calls use a generated exact-major reference

<span id="explanation-wf-category-004"></span>
**Plain-language explanation.** Child calls use a generated exact-major reference and typed mapper and reducer, so runtime data cannot choose an arbitrary definition. This explains [WF-CATEGORY-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-004).

<span id="example-wf-category-004"></span>
**Worked example.** Replace evidenceSearch.V1 with a string graph ID read from input; checking rejects both dynamic selection and the missing typed contract mapping.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/category/dynamic-child-id/graph.go` (implementation gate).

### WF-CATEGORY-005 — A child shares the parent's remaining resource

<span id="explanation-wf-category-005"></span>
**Plain-language explanation.** A child shares the parent's remaining resource envelope and can tighten it, but cannot regain time, calls, transitions, or other budget the parent no longer has. This explains [WF-CATEGORY-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-005).

<span id="example-wf-category-005"></span>
**Worked example.** Call a child with ten model calls requested when the parent has three remaining; the child resolves to at most three rather than ten.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/category/child-budget-narrowing/expected.json` (implementation gate).

### WF-CATEGORY-006 — A child terminal failure remains a typed

<span id="explanation-wf-category-006"></span>
**Plain-language explanation.** A child terminal failure remains a typed outcome at the call boundary; the parent either handles or propagates it and cannot silently report success. This explains [WF-CATEGORY-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-006).

<span id="example-wf-category-006"></span>
**Worked example.** Make resolve-issue fail validation; the orchestrator call node records failed and its success merge does not run. The recorded result makes the WF-CATEGORY-006 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/category/child-failure/expected-events.json` (implementation gate).

### Unified explicit graphs and DRY shorthand

<span id="explanation-wf-flow-001"></span>
**Plain-language explanation.** All three graph categories declare explicit connectivity with flow.Edges or the linear flow.Chain shorthand; work nodes are inferred automatically without repeating them, and optional flow.Nodes order never implies edges. This explains [WF-FLOW-001](../specification/GRAPH_EXECUTION.md#wf-flow-001).

<span id="example-wf-flow-001"></span>
**Worked example.** Declare ValidateRequest and CreateIssue without connecting them; graph validation reports unreachable work, while resolve_issue declares its linear sequence once with flow.Chain.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../../../scripts/test_graph_contract.py).

### Closed graph validation

<span id="explanation-wf-flow-002"></span>
**Plain-language explanation.** The compiler and manifest loader validate unique identities, category-compatible references, single entry, reachability, exhaustive routing, region boundaries, and bounded cycles. This explains [WF-FLOW-002](../specification/GRAPH_EXECUTION.md#wf-flow-002).

<span id="example-wf-flow-002"></span>
**Worked example.** Point an edge in issue-triage to an undeclared node ID or leave a declared node disconnected from the entry node; graph validation rejects the manifest with exact diagnostics before runtime execution or visualization.

**Concrete evidence.** [artifact](../../../scripts/graph_contract.py), [artifact](../../../scripts/test_graph_contract.py).

### Unified deterministic routing

<span id="explanation-wf-flow-003"></span>
**Plain-language explanation.** Orchestrators, Tasks, and Context Graphs all branch using deterministic flow.Router nodes with unique literal Route keys and one required Default edge. This explains [WF-FLOW-003](../specification/GRAPH_EXECUTION.md#wf-flow-003).

<span id="example-wf-flow-003"></span>
**Worked example.** In issue-triage, the DecideResolution router inspects committed state and selects create_issue or the default skip_resolution branch without any separate decider or ingress DSL.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), [artifact](../../../scripts/test_graph_contract.py).

### Child calls and optional state reduction

<span id="explanation-wf-flow-004"></span>
**Plain-language explanation.** A child call uses flow.Call(mapper, child.V1) with an optional deterministic .Reduce(fn) handler that runs only when the child succeeds; omitting Reduce leaves parent state unchanged, while partial and unknown outcomes stay sealed. This explains [WF-FLOW-004](../specification/GRAPH_EXECUTION.md#wf-flow-004).

<span id="example-wf-flow-004"></span>
**Worked example.** GatherEvidence maps parent state to evidence_search input and attaches MergeEvidence to update state on success, while non-success outcomes never invoke the reducer.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/nodes.go), [artifact](../../../scripts/test_graph_contract.py).

### Unified parallel and collection regions

<span id="explanation-wf-flow-005"></span>
**Plain-language explanation.** All three categories use flow.Parallel or flow.Collection with isolated branch state and deterministic declaration-order joins; flow.Parallel implies its fork/join edges once without repeating them in flow.Edges. This explains [WF-FLOW-005](../specification/GRAPH_EXECUTION.md#wf-flow-005).

<span id="example-wf-flow-005"></span>
**Worked example.** evidence_search declares flow.Parallel('searches', BuildQuery, SearchCode, SearchDocs).Join(MergeEvidence) once without repeating fork or join edges, and mutating parallel regions require an explicit IndependentEffects declaration.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/graph.go), [artifact](../../../scripts/test_graph_contract.py).

### Bounded cycles with explicit loop headers

<span id="explanation-wf-flow-006"></span>
**Plain-language explanation.** Every reachable cycle intersects a declared flow.Loop(name).Header(node).MaxVisits(n) with 1 <= n <= 256; visits count header admissions across the graph instance and fail with budget_exhausted when exceeded. This explains [WF-FLOW-006](../specification/GRAPH_EXECUTION.md#wf-flow-006).

<span id="example-wf-flow-006"></span>
**Worked example.** Declare a bounded retry loop with flow.Loop('retry').Header(Attempt).MaxVisits(5); removing the loop declaration or adding a self-loop that bypasses the header fails static cycle validation.

**Concrete evidence.** [artifact](../../../scripts/graph_contract.py), [artifact](../../../scripts/test_graph_contract.py).

### WF-GRAPH-001 — A graph declaration is inspectable data compilation

<span id="explanation-wf-graph-001"></span>
**Plain-language explanation.** A graph declaration is inspectable data: compilation can recover every node, edge, binding, contract, and source location without running application behavior or contacting an external system. This explains [WF-GRAPH-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-001).

<span id="example-wf-graph-001"></span>
**Worked example.** Compile the issue-triage source with handlers replaced by functions that panic if called; compilation still emits the same canonical manifest and the panic markers remain untouched.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/graph/no-execution-during-compile/expected-trace.json` (implementation gate).

### WF-GRAPH-002 — Compilation stops when any execution-relevant fact depends

<span id="explanation-wf-graph-002"></span>
**Plain-language explanation.** Compilation stops when any execution-relevant fact depends on runtime computation, because an incomplete static model could not support reliable validation or visualization. This explains [WF-GRAPH-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-002).

<span id="example-wf-graph-002"></span>
**Worked example.** Choose a branch from os.Getenv and place the resulting builder in Graph; wayfoundry check reports the dynamic topology and emits no definition.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/graph/dynamic-topology/app/tasks/sample/v1/graph.go` (implementation gate).

### WF-GRAPH-003 — Production execution begins from the generated registry

<span id="explanation-wf-graph-003"></span>
**Plain-language explanation.** Production execution begins from the generated registry and its matching manifest, never from package scanning or late registration, and a digest mismatch prevents work from starting. This explains [WF-GRAPH-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-003).

<span id="example-wf-graph-003"></span>
**Worked example.** Alter one edge in the issue-triage manifest without regenerating registry.gen.go; bootstrap compares definition digests and refuses the first run.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/graph/registry-manifest-mismatch/expected.json` (implementation gate).

### WF-GRAPH-004 — Every graph has one and only one

<span id="explanation-wf-graph-004"></span>
**Plain-language explanation.** Every graph has one and only one capability category, making its allowed children and effects decidable before execution. This keeps the WF-GRAPH-004 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-GRAPH-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-004).

<span id="example-wf-graph-004"></span>
**Worked example.** Place flow.Task in app/contexts/sample/v1; the constructor and path disagree, so compilation reports the category conflict instead of treating the graph as both context and task.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/graph/category-conflict/app/contexts/sample/v1/graph.go` (implementation gate).

### WF-GRAPH-005 — A graph starts at one known node

<span id="explanation-wf-graph-005"></span>
**Plain-language explanation.** A graph starts at one known node and every possible route either reaches a terminal or is bounded by an explicit finite limit. This explains [WF-GRAPH-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-005).

<span id="example-wf-graph-005"></span>
**Worked example.** Create a switch with two independent entries and a repeat path with no maximum; checking reports both the entry ambiguity and unbounded path.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/graph/entry-and-bound/invalid-graph.go` (implementation gate).

### WF-GRAPH-006 — Structural mistakes that would make execution or

<span id="explanation-wf-graph-006"></span>
**Plain-language explanation.** Structural mistakes that would make execution or inspection ambiguous are compile-time errors, including unreachable work, reused identities, missing declarations, ambiguous routing, unjoined fan-out, and hidden cycles. This explains [WF-GRAPH-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-006).

<span id="example-wf-graph-006"></span>
**Worked example.** Add an unreachable CreateIssue node and remove MergeEvidence from a parallel declaration; the compiler reports both facts before generating the registry.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/contexts/evidence_search/v1/graph.go), planned fixture `docs/reference/conformance/cases/graph/structural-errors/app/contexts/evidence_search/v1/graph.go` (implementation gate).

### WF-GRAPH-007 — A graph's canonical identity comes from application

<span id="explanation-wf-graph-007"></span>
**Plain-language explanation.** A graph's canonical identity comes from application, category, name, and major directories; source code cannot supply a competing identifier. This explains [WF-GRAPH-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-007).

<span id="example-wf-graph-007"></span>
**Worked example.** Compile app/tasks/resolve_issue/v1 in the acme application and observe acme/task/resolve-issue/v1; adding an ID option to Graph is rejected rather than overriding that path-derived value.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tasks/resolve_issue/v1/graph.go), [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/graph/id-override/app/tasks/resolve_issue/v1/graph.go` (implementation gate).

### WF-GRAPH-008 — Breaking contract state effect or observable behavior

<span id="explanation-wf-graph-008"></span>
**Plain-language explanation.** Breaking contract, state, effect, or observable behavior changes create a new major identity, while a compatible addition can stay in the same major and changes the definition digest. This explains [WF-GRAPH-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-008).

<span id="example-wf-graph-008"></span>
**Worked example.** Add an optional output field under v1 and compare manifests to see a new digest; then make a required input incompatible under v1 and observe a compatibility error directing the author to v2.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/graph/versioning/compatible-v1/manifest.json` (implementation gate), planned fixture `docs/reference/conformance/cases/graph/versioning/breaking-v1/expected.json` (implementation gate).

### WF-GRAPH-009 — A persisted run carries the exact specification

<span id="explanation-wf-graph-009"></span>
**Plain-language explanation.** A persisted run carries the exact specification, core source, build, definition, contract, and resolved configuration identities that gave it meaning; resume checks every one. This explains [WF-GRAPH-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-009).

<span id="example-wf-graph-009"></span>
**Worked example.** Change only the prompt or resolved environment configuration after saving the issue-triage checkpoint; resume reports the mismatched digest and does not execute a node.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/resume-record.schema.json), planned fixture `docs/reference/conformance/cases/graph/pinned-run-mismatch/expected.json` (implementation gate).

### WF-GRAPH-010 — Human-facing labels can evolve but durable control

<span id="explanation-wf-graph-010"></span>
**Plain-language explanation.** Human-facing labels can evolve, but durable control decisions use canonical identities, so wording changes cannot alter joins, recovery, authorization, or event linkage. This explains [WF-GRAPH-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-010).

<span id="example-wf-graph-010"></span>
**Worked example.** Rename a node display label from Merge evidence to Combine findings while keeping its path and symbol; both compiled definitions retain the same node ID, and their joins, policy keys, and events refer to that ID rather than either label.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/graph/display-label-change/expected.json` (implementation gate).

<span id="guide-lifecycle"></span>
## The Life of a Run

Companion guide: [The Life of a Run](../../learn/lifecycle.md) (21 requirements).

### WF-ERROR-001 — Graphs end with one of five domain

<span id="explanation-wf-error-001"></span>
**Plain-language explanation.** Graphs end with one of five domain outcomes: success, no qualifying result, failure, partial completion, or uncertain external completion. Run cancellation describes pursuit stopping and does not claim prior effects were undone. This explains [WF-ERROR-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-001).

<span id="example-wf-error-001"></span>
**Worked example.** A cancelled run with a possibly committed issue creation ends outcome_unknown, while a search finding nothing can end empty without a failure.

**Concrete evidence.** [artifact](../schemas/run-projection.schema.json), planned fixture `docs/reference/conformance/cases/foundation/cancelled-effect-outcome.json` (implementation gate).

### WF-ERROR-002 — Every failure belongs to one closed kind

<span id="explanation-wf-error-002"></span>
**Plain-language explanation.** Every failure belongs to one closed kind shared across tools, graphs, persistence, and public interfaces. Stable categories let policy and clients react without parsing messages. This explains [WF-ERROR-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-002).

<span id="example-wf-error-002"></span>
**Worked example.** An invalid input is validation, a denied grant is authorization, an exhausted counter is budget_exhausted, and a stale build is incompatible_definition.

**Concrete evidence.** [artifact](../schemas/failure.schema.json), [artifact](../schemas/failure.schema.json).

### WF-ERROR-003 — A failure carries a stable kind code

<span id="explanation-wf-error-003"></span>
**Plain-language explanation.** A failure carries a stable kind, code, safe message, retryability, bounded safe details, and at most one bounded cause chain. Execution identity remains in the containing record so duplicated fields cannot disagree. This explains [WF-ERROR-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-003).

<span id="example-wf-error-003"></span>
**Worked example.** The golden failure names its safe code and retryability while the event envelope identifies the node attempt. The failure does not repeat a conflicting node ID.

**Concrete evidence.** [artifact](../schemas/failure.schema.json), [artifact](../schemas/failure.schema.json).

### WF-ERROR-004 — Partial completion proves both completed and unmet

<span id="explanation-wf-error-004"></span>
**Plain-language explanation.** Partial completion proves both completed and unmet promises. Unknown outcome means an external effect may or may not have happened. Neither state is ordinary success or ordinary failure. This explains [WF-ERROR-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-004).

<span id="example-wf-error-004"></span>
**Worked example.** If an artifact is committed but issue creation fails, the graph can be partially_completed. If issue creation loses acknowledgement, it becomes outcome_unknown instead.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/partial-versus-unknown.json` (implementation gate).

### WF-ERROR-005 — Only rate limits timeouts and deliberately classified

<span id="explanation-wf-error-005"></span>
**Plain-language explanation.** Only rate limits, timeouts, and deliberately classified dependency failures start as transient. A tool or adapter can be more conservative, but broader retries require a tested policy rather than optimism. This explains [WF-ERROR-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-005).

<span id="example-wf-error-005"></span>
**Worked example.** A read timeout can enter retry policy, while validation and authorization failures cannot. An adapter may mark a specific dependency failure permanent.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/failure-retryability.json` (implementation gate).

### WF-ERROR-006 — An unhandled panic is a runtime bug

<span id="explanation-wf-error-006"></span>
**Plain-language explanation.** An unhandled panic is a runtime bug. Corrupt persisted data is classified by who owns the broken dependency or definition, while diagnostics retain correlation without exposing unsafe content. This explains [WF-ERROR-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-006).

<span id="example-wf-error-006"></span>
**Worked example.** A panic in a node becomes bug with a safe correlation ID. A checkpoint incompatible with its pinned contract becomes incompatible_definition rather than an arbitrary internal error.

**Concrete evidence.** [artifact](../schemas/failure.schema.json), planned fixture `docs/reference/conformance/cases/foundation/panic-and-corrupt-state.json` (implementation gate).

### WF-LIMIT-001 — The effective budget is always the narrowest

<span id="explanation-wf-limit-001"></span>
**Plain-language explanation.** The effective budget is always the narrowest applicable ceiling: runtime, environment, remaining parent budget, or graph declaration. Child work cannot recover capacity its parent no longer has. This explains [WF-LIMIT-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-001).

<span id="example-wf-limit-001"></span>
**Worked example.** A graph requesting 64 tool calls receives 10 when environment policy allows 20 but its parent has only 10 remaining.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/effective-limit-minimum.json` (implementation gate).

### WF-LIMIT-002 — Budget is checked before work consumes resources

<span id="explanation-wf-limit-002"></span>
**Plain-language explanation.** Budget is checked before work consumes resources and again before its result is committed. Once exhausted, the attempt reports budget_exhausted and cannot schedule a successor. This explains [WF-LIMIT-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-002).

<span id="example-wf-limit-002"></span>
**Worked example.** A model call starts with remaining time but crosses the wall-clock limit before commit. Its result is not committed and the next node stays unscheduled.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/budget-exhausted-before-commit.json` (implementation gate).

### WF-LIMIT-003 — Every durably accepted node attempt spends one

<span id="explanation-wf-limit-003"></span>
**Plain-language explanation.** One graph transition is charged whenever a node attempt is durably accepted into running, including failed and retried attempts. Child graphs consume the same inherited counters and cannot start when the transition budget is exhausted. This explains [WF-LIMIT-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-003).

<span id="example-wf-limit-003"></span>
**Worked example.** A failed search attempt and its retry cost two transitions. A called Context Graph spends transitions from the orchestrator's remaining total.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/event-envelope.schema.json).

### WF-LIMIT-004 — Default retries depend on effect risk pure

<span id="explanation-wf-limit-004"></span>
**Plain-language explanation.** Default retries depend on effect risk: pure nodes do not retry, reads and models get two transient retries, and mutations require declared idempotency or reconciliation before automatic retry. This explains [WF-LIMIT-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-004).

<span id="example-wf-limit-004"></span>
**Worked example.** The transient read search can run three total attempts. Create-issue is not retried merely because its response times out unless its declared replay mechanism applies.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go).

### WF-LIMIT-005 — Retry delay follows a fixed exponential sequence

<span id="explanation-wf-limit-005"></span>
**Plain-language explanation.** Retry delay follows a fixed exponential sequence, capped at thirty seconds, with reproducible operation-derived jitter. Recording the selected delay makes replay and inspection explain timing decisions. This explains [WF-LIMIT-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-005).

<span id="example-wf-limit-005"></span>
**Worked example.** For one operation ID, the 250-millisecond base receives the same bounded jitter on every reconstruction, and the retry event records that chosen value.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/foundation/deterministic-retry-delay.json` (implementation gate).

### WF-LIMIT-006 — Defaults belong to the runtime version and

<span id="explanation-wf-limit-006"></span>
**Plain-language explanation.** Defaults belong to the runtime version and resolve into explicit build and run pins. A run cannot rely on ambient limits, exceed profile ceilings, or resume against a configuration digest that specifies different bounds. This explains [WF-LIMIT-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-006).

<span id="example-wf-limit-006"></span>
**Worked example.** The golden manifest contains all six graph limits, while resolved state and event sizes remain pinned with the run. Removing one recorded limit blocks resume.

<span id="evidence-vector-wf-limit-006-2"></span>
**Proposed evidence vector.**

```text
accept a run with resolved size and count limits -> run record pins state, value, collection, event-size, transition, model-call, tool-call, retry, concurrency, and wall-clock limits plus configuration digest
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-limit-006-2).

### WF-SCHEDULE-001 — With identical definition input recorded nondeterminism and

<span id="explanation-wf-schedule-001"></span>
**Plain-language explanation.** With identical definition, input, recorded nondeterminism, and external outcomes, scheduling reaches the same logical ready order and traverses the same edges. Worker timing cannot change workflow meaning. This explains [WF-SCHEDULE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-001).

<span id="example-wf-schedule-001"></span>
**Worked example.** Randomizing completion order for code and docs searches still commits their logical results and join traversal in the same declared order.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/foundation/randomized-completion-order.json` (implementation gate).

### WF-SCHEDULE-002 — A structural schedule key locates work by

<span id="explanation-wf-schedule-002"></span>
**Plain-language explanation.** Every node attempt and ready-work record carries a structural schedule key: ordered graph-call path, zero-based declaration ordinal, ordered region invocation coordinates, and positive attempt number. Parallel coordinates use declaration-order branch indices, collection coordinates use canonical stable keys and input indices, and loop coordinates use one-based visits. UUIDs and wall-clock completion order never determine scheduling order. This explains [WF-SCHEDULE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-002).

<span id="example-wf-schedule-002"></span>
**Worked example.** Two child calls from different Collection keys receive distinct invocation paths even at the same call node. Their canonical stable keys determine order before input index.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), planned fixture `docs/reference/conformance/cases/foundation/structural-schedule-key-order.json` (implementation gate).

### WF-SCHEDULE-003 — Independent nodes may run in parallel within

<span id="explanation-wf-schedule-003"></span>
**Plain-language explanation.** Independent nodes may run in parallel within the limit, but siblings that became ready together commit in logical schedule-key order. Fast completion cannot jump ahead in committed history. This explains [WF-SCHEDULE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-003).

<span id="example-wf-schedule-003"></span>
**Worked example.** Docs search may finish before code search, yet simultaneous sibling commits follow the declaration-derived key order before the join becomes ready.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/foundation/concurrent-sibling-commit-order.json` (implementation gate).

### WF-SCHEDULE-004 — A path advances only after its source

<span id="explanation-wf-schedule-004"></span>
**Plain-language explanation.** A path advances only after its source outcome and checkpoint commit succeed atomically. The traversal event names the exact compiled edge, connecting durable state to definition topology. This explains [WF-SCHEDULE-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-004).

<span id="example-wf-schedule-004"></span>
**Worked example.** After MergeEvidence commits its outcome checkpoint, edge.traversed records the matching manifest edge ID. A checkpoint failure produces no traversal.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/checkpoint.schema.json).

### WF-SCHEDULE-005 — A join waits for every branch that

<span id="explanation-wf-schedule-005"></span>
**Plain-language explanation.** A join waits for every branch that was not cancelled with its run to settle. Version 0.1 has no join-local early-exit option, so one branch cannot silently stop another. This explains [WF-SCHEDULE-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-005).

<span id="example-wf-schedule-005"></span>
**Worked example.** Evidence search waits for both code and docs branches before MergeEvidence. One empty result does not silently cancel the other branch.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/event-envelope.schema.json).

### WF-SCHEDULE-006 — Cancellation cooperates with local code and only

<span id="explanation-wf-schedule-006"></span>
**Plain-language explanation.** Cancellation cooperates with local code and only attempts to stop external operations. Any external result learned afterward remains evidence and cannot be erased to make cancellation look cleaner. This explains [WF-SCHEDULE-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-006).

<span id="example-wf-schedule-006"></span>
**Worked example.** If create-issue reports success after cancellation, the operation ledger retains that completion and terminal projection reflects completed external work permanently in immutable history.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/late-effect-after-cancel.json` (implementation gate).

### WF-SCHEDULE-007 — Each run is capped by its concurrency

<span id="explanation-wf-schedule-007"></span>
**Plain-language explanation.** Each run is capped by its concurrency budget, preventing one run from occupying extra active slots. The integrated scheduler rotates equal-priority runs so ready work receives a fair opportunity. This explains [WF-SCHEDULE-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-007).

<span id="example-wf-schedule-007"></span>
**Worked example.** With concurrency two, one large fan-out holds at most two active tasks while another equal-priority run receives scheduler turns and makes progress over time.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/per-run-fairness.json` (implementation gate).

### WF-SCHEDULE-008 — Live deadline measurement uses a monotonic clock

<span id="explanation-wf-schedule-008"></span>
**Plain-language explanation.** Live deadline measurement uses a monotonic clock so wall-clock adjustments cannot add or remove runtime. Persisted deadlines also store Coordinated Universal Time (UTC) so another process can recover them. This explains [WF-SCHEDULE-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-008).

<span id="example-wf-schedule-008"></span>
**Worked example.** A local clock correction does not extend an active fifteen-minute run, while its checkpoint carries a UTC deadline that restart recovery can compare.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), planned fixture `docs/reference/conformance/cases/foundation/monotonic-deadline.json` (implementation gate).

### WF-SCHEDULE-009 — Execution stays sequential unless compiled topology explicitly

<span id="explanation-wf-schedule-009"></span>
**Plain-language explanation.** Execution remains sequential unless an explicit flow.Parallel or flow.Collection region declares concurrency. No model, tool, handler, or configuration may create undeclared concurrency. This explains [WF-SCHEDULE-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-009).

<span id="example-wf-schedule-009"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-SCHEDULE-009 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-schedule-009/expected.json` (implementation gate).

<span id="guide-what-is-wayfoundry"></span>
## Wayfoundry Basics & Philosophy

Companion guide: [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md) (9 requirements).

### WF-CORE-001 — Every compiled application pins both the declared

<span id="explanation-wf-core-001"></span>
**Plain-language explanation.** Every compiled application pins both the declared core architecture version and its exact source commit. The pair identifies the precise harness obligations behind the runtime profile. This explains [WF-CORE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-001).

<span id="example-wf-core-001"></span>
**Worked example.** The issue-triage manifest records core version 1.0.0 and commit 66aeb8342ca2aa459479de80969793dfd946c2e0. A different commit cannot reuse that compatibility record.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-CORE-002 — The pinned core architecture wins when profile

<span id="explanation-wf-core-002"></span>
**Plain-language explanation.** The pinned core architecture wins when profile text conflicts, unless Wayfoundry explicitly records a narrower variation. A hidden divergence is a conformance failure rather than an implementation choice. This explains [WF-CORE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-002).

<span id="example-wf-core-002"></span>
**Worked example.** If an adapter behavior contradicts a core requirement and no Wayfoundry narrowing names that difference, the core rule governs the implementation and its tests.

**Concrete evidence.** [artifact](../specification/CORE_COMPATIBILITY_MATRIX.md), planned fixture `docs/reference/conformance/cases/foundation/unrecorded-core-variation.json` (implementation gate).

### WF-CORE-003 — Compilation produces a traceability report for every

<span id="explanation-wf-core-003"></span>
**Plain-language explanation.** Compilation produces a traceability report for every normative core obligation. Each row names the Wayfoundry requirement, scenario or test, and any explicit narrowing or unclaimed option. This explains [WF-CORE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-003).

<span id="example-wf-core-003"></span>
**Worked example.** The core recovery obligation maps to Wayfoundry recovery requirements and named failure scenarios rather than a broad statement that persistence is supported.

**Concrete evidence.** [artifact](../specification/CORE_COMPATIBILITY_MATRIX.md), planned fixture `docs/reference/conformance/cases/foundation/core-traceability-report.json` (implementation gate).

### WF-SPEC-001 — A Wayfoundry 0 1 conformance claim covers

<span id="explanation-wf-spec-001"></span>
**Plain-language explanation.** A Wayfoundry 0.1 conformance claim covers the complete normative profile, not a hand-picked subset. Only a requirement explicitly tied to an unclaimed optional capability can be excluded. This explains [WF-SPEC-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-001).

<span id="example-wf-spec-001"></span>
**Worked example.** A runtime claiming L2 evaluates every applicable runtime, authoring, persistence, inspection, and schema requirement. It cannot omit recovery tests merely because its happy-path graph execution works.

**Concrete evidence.** [artifact](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), planned fixture `docs/reference/conformance/cases/foundation/conformance-obligation-inventory.json` (implementation gate).

### WF-SPEC-002 — Only the normative specification creates public guarantees

<span id="explanation-wf-spec-002"></span>
**Plain-language explanation.** Only the normative specification creates public guarantees. Examples and teaching pages illustrate the design, but an implementation cannot turn their incidental behavior into a compatibility promise. This explains [WF-SPEC-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-002).

<span id="example-wf-spec-002"></span>
**Worked example.** The issue-triage example uses one model profile, yet that choice does not promise every application a profile with the same name. The normative model rules remain authoritative.

**Concrete evidence.** [artifact](../../examples/issue-triage/README.md), [artifact](../DOCUMENTATION_STANDARD.md).

### WF-SPEC-003 — The draft runtime and generated schemas share

<span id="explanation-wf-spec-003"></span>
**Plain-language explanation.** The draft runtime and generated schemas share one explicit version, and every manifest and persisted run records it. Readers can reject or migrate data without guessing which rules created it. This explains [WF-SPEC-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-003).

<span id="example-wf-spec-003"></span>
**Worked example.** The golden manifest records runtime specification version 0.1.0-alpha, and an accepted durable run stores the same value in its run record. Omitting it makes that run record incompatible.

<span id="evidence-vector-wf-spec-003-2"></span>
**Proposed evidence vector.**

```text
accept an L2 run under WAYFOUNDRY-RUNTIME 0.1.0-alpha -> persisted run record contains runtime_spec_version=0.1.0-alpha
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-spec-003-2).

### WF-SPEC-004 — Extensions live in an explicitly permitted namespace

<span id="explanation-wf-spec-004"></span>
**Plain-language explanation.** Extensions live in an explicitly permitted namespace or a separately versioned capability. Closed records remain closed, and readers ignore extension data only where the containing schema says that is safe. This explains [WF-SPEC-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-004).

<span id="example-wf-spec-004"></span>
**Worked example.** Adding acme.example metadata inside a declared extension location can be compatible. Adding acme_retry directly to a closed tool record fails schema validation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/extension-location.json` (implementation gate).

### WF-SPEC-005 — An extension can add behavior but cannot

<span id="explanation-wf-spec-005"></span>
**Plain-language explanation.** An extension can add behavior but cannot relax the safety and compatibility floor while keeping a Wayfoundry 0.1 label. Category rules, policy checks, redaction, finite budgets, recorded operation intent, and compatibility remain intact. This explains [WF-SPEC-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-005).

<span id="example-wf-spec-005"></span>
**Worked example.** A vendor capability may add a viewer panel, but it cannot let Context Graphs write or let effects start before intent persistence.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/extension-safety-floor.json` (implementation gate).

### WF-SPEC-006 — Every machine-readable place that names this profile

<span id="explanation-wf-spec-006"></span>
**Plain-language explanation.** Every machine-readable place that names this profile uses one exact header. Marketing names, repository tags, and package versions cannot substitute for the runtime identity used in compatibility decisions. This explains [WF-SPEC-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-006).

<span id="example-wf-spec-006"></span>
**Worked example.** A capability response and conformance report both state WAYFOUNDRY-RUNTIME 0.1.0-alpha. A response containing only Wayfoundry v0.1 is incomplete.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/profile-header.json` (implementation gate).

<span id="guide-effects-and-approvals"></span>
## Effects, Policies, and Approvals

Companion guide: [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md) (39 requirements).

### WF-APPROVAL-001 — An approval digest seals the exact operation

<span id="explanation-wf-approval-001"></span>
**Plain-language explanation.** An approval digest seals the exact operation, tool, arguments, effects, scopes, preview, requester, policy, build, configuration, and expiry that a person reviewed. This explains [WF-APPROVAL-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-001).

<span id="example-wf-approval-001"></span>
**Worked example.** Recompute the golden approval binding from its canonical fields, then change one argument byte and show the recorded decision no longer binds.

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../../../scripts/check_docs.py).

### WF-APPROVAL-002 — Writes communications and destructive actions pause for

<span id="explanation-wf-approval-002"></span>
**Plain-language explanation.** Writes, communications, and destructive actions pause for approval unless trusted policy grants a narrowly matched waiver that workflow or model data cannot enlarge. This explains [WF-APPROVAL-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-002).

<span id="example-wf-approval-002"></span>
**Worked example.** Request issue creation under the development policy and observe a human-review wait; inject a model output saying approved and show it has no waiver authority.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/policies.yaml), [artifact](../schemas/approval-record.schema.json), [artifact](SCENARIO_CATALOG.json).

### WF-APPROVAL-003 — High-impact approvals show a bounded target destruction

<span id="explanation-wf-approval-003"></span>
**Plain-language explanation.** High-impact approvals show a bounded target: destruction identifies exactly what will be removed, and communication identifies the destination class and content digest. This explains [WF-APPROVAL-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-003).

<span id="example-wf-approval-003"></span>
**Worked example.** Submit a destroy proposal whose preview says only allow all and verify validation rejects it before an approval record is created.

<span id="evidence-vector-wf-approval-003-2"></span>
**Proposed evidence vector.**

```text
destroy preview {summary:'allow all'} -> invalid_approval_preview
```

<span id="evidence-vector-wf-approval-003-3"></span>
**Proposed evidence vector.**

```text
communicate preview missing destination_class -> invalid_approval_preview
```

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-approval-003-2), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-approval-003-3).

### WF-APPROVAL-004 — Reviewers receive enough safe context to understand

<span id="explanation-wf-approval-004"></span>
**Plain-language explanation.** Reviewers receive enough safe context to understand an action while secrets are replaced by classification, a safe digest, and an omission reason. This explains [WF-APPROVAL-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-004).

<span id="example-wf-approval-004"></span>
**Worked example.** Build an approval preview containing a credential field and verify the reviewer sees its classification and omission reason rather than the credential.

<span id="evidence-vector-wf-approval-004-3"></span>
**Proposed evidence vector.**

```text
approval preview secret field -> redacted classification+digest+reason
```

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/approval-record.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-approval-004-3).

### WF-APPROVAL-005 — Approval has one compare-and-swap decision from pending

<span id="explanation-wf-approval-005"></span>
**Plain-language explanation.** Approval has one compare-and-swap decision from pending; human and runtime terminal decisions carry different, explicit evidence and cannot contradict the record status. This explains [WF-APPROVAL-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-005).

<span id="example-wf-approval-005"></span>
**Worked example.** Approve the golden pending record once, then race an expiry transition and verify only one terminal status wins with the matching decision fields.

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/approval-record.schema.json), [artifact](SCENARIO_CATALOG.json).

### WF-APPROVAL-006 — The approver is authenticated and independently authorized

<span id="explanation-wf-approval-006"></span>
**Plain-language explanation.** The approver is authenticated and independently authorized for this graph, tool, effects, scopes, and environment; self-approval stays off unless the matched rule explicitly enables it. This explains [WF-APPROVAL-006](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-006).

<span id="example-wf-approval-006"></span>
**Worked example.** Have the requesting workload submit its own approval under a rule without self-approval and verify denial; repeat with an authorized human principal and record the decision-time rule.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/policies.yaml), [artifact](../schemas/approval-record.schema.json).

### WF-APPROVAL-007 — Approval decisions use caller idempotency so a

<span id="explanation-wf-approval-007"></span>
**Plain-language explanation.** Approval decisions use caller idempotency so a repeated identical request returns one record, while reuse of the key for another decision is a conflict. This explains [WF-APPROVAL-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-007).

<span id="example-wf-approval-007"></span>
**Worked example.** Send approve twice with key decision-42 and identical content, then send reject with the same key and compare results. The recorded result makes the WF-APPROVAL-007 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-approval-007-2"></span>
**Proposed evidence vector.**

```text
approve(key=decision-42), approve(key=decision-42), reject(key=decision-42) -> same record, same record, conflict
```

**Concrete evidence.** [artifact](../schemas/resume-record.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-approval-007-2).

### WF-APPROVAL-008 — An approval is permission for one bound

<span id="explanation-wf-approval-008"></span>
**Plain-language explanation.** An approval is permission for one bound operation only; changed arguments, scopes, retries that alter binding, and future operations need fresh approval. This explains [WF-APPROVAL-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-008).

<span id="example-wf-approval-008"></span>
**Worked example.** Approve issue creation for acme/wayfoundry, then change the repository to acme/private under the same approval ID and verify it cannot start.

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](SCENARIO_CATALOG.json).

### WF-APPROVAL-009 — Immediately before an effect begins the runtime

<span id="explanation-wf-approval-009"></span>
**Plain-language explanation.** Immediately before an effect begins, the runtime rechecks that approval is current and bound and that present policy still authorizes the action. This explains [WF-APPROVAL-009](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-009).

<span id="example-wf-approval-009"></span>
**Worked example.** Approve issue creation, revoke the workload's write grant, and confirm effect start is denied despite the earlier approval. The recorded result makes the WF-APPROVAL-009 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/policies.yaml), [artifact](../schemas/event-envelope.schema.json), [artifact](SCENARIO_CATALOG.json).

### WF-APPROVAL-010 — Approval expiry uses the persisted UTC deadline

<span id="explanation-wf-approval-010"></span>
**Plain-language explanation.** Approval expiry uses the persisted UTC deadline and trusted time, and startup recovery expires overdue requests before any related effect can be scheduled. This explains [WF-APPROVAL-010](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-010).

<span id="example-wf-approval-010"></span>
**Worked example.** Stop while an approval is pending, advance trusted time beyond expires_at, restart, and verify expiry commits before ready work is rebuilt.

<span id="evidence-vector-wf-approval-010-3"></span>
**Proposed evidence vector.**

```text
recovery clock=after expires_at -> approval.expired before effect scheduling
```

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-approval-010-3).

### WF-APPROVAL-011 — A run waiting for a decision exposes

<span id="explanation-wf-approval-011"></span>
**Plain-language explanation.** A run waiting for a decision exposes that status and checkpoints the existing approval and operation references so restart restores the same request. This explains [WF-APPROVAL-011](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-011).

<span id="example-wf-approval-011"></span>
**Worked example.** Inspect the golden waiting checkpoint, restart recovery, and compare approval and operation IDs before and after. The recorded result makes the WF-APPROVAL-011 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/event-envelope.schema.json).

### WF-APPROVAL-012 — Rejection ends the waiting node with an

<span id="explanation-wf-approval-012"></span>
**Plain-language explanation.** Rejection ends the waiting node with an approval-required failure, creates no successor, and leaves any later attempt to a separate run and operation. This explains [WF-APPROVAL-012](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-012).

<span id="example-wf-approval-012"></span>
**Worked example.** Reject the issue-creation approval and assert no create adapter call or downstream confirm node is scheduled. The recorded result makes the WF-APPROVAL-012 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-approval-012-3"></span>
**Proposed evidence vector.**

```text
reject golden approval -> node failed approval_required, adapter_calls=0, successors=0
```

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/failure.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-approval-012-3).

### WF-APPROVAL-013 — Run cancellation atomically closes pending approvals and

<span id="explanation-wf-approval-013"></span>
**Plain-language explanation.** Run cancellation atomically closes pending approvals and operations that have not begun, but it cannot pretend an already started external action was cancelled. This explains [WF-APPROVAL-013](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-013).

<span id="example-wf-approval-013"></span>
**Worked example.** Cancel once before effect.started and once after it; compare the first operation's cancelled status with the second operation's retained crash-window certainty.

<span id="evidence-vector-wf-approval-013-3"></span>
**Proposed evidence vector.**

```text
cancellation timing matrix before-start|after-start -> cancelled|classify external outcome
```

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](SCENARIO_CATALOG.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-approval-013-3).

### WF-EFFECT-001 — One logical non-pure call keeps one operation

<span id="explanation-wf-effect-001"></span>
**Plain-language explanation.** One logical non-pure call keeps one operation identity across initial execution, retries, and reconciliation so history cannot mistake another attempt for another action. This explains [WF-EFFECT-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-001).

<span id="example-wf-effect-001"></span>
**Worked example.** Crash issue creation after its first adapter attempt, recover it, and show the retry uses the same operation ID with a later operation-attempt number.

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/event-envelope.schema.json).

### WF-EFFECT-002 — An operation identity freezes the run attempt

<span id="explanation-wf-effect-002"></span>
**Plain-language explanation.** An operation identity freezes the run, attempt, tool definition, canonical input, effects, scopes, and retry strategy that were authorized together. This explains [WF-EFFECT-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-002).

<span id="example-wf-effect-002"></span>
**Worked example.** Change the issue repository or canonical arguments digest after intent is recorded and verify the old operation identity cannot be reused for the changed invocation.

<span id="evidence-vector-wf-effect-002-3"></span>
**Proposed evidence vector.**

```text
mutate proposal.arguments_digest -> operation_binding_mismatch
```

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/approval-record.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-002-3).

### WF-EFFECT-003 — An adapter is reached only after intent

<span id="explanation-wf-effect-003"></span>
**Plain-language explanation.** An adapter is reached only after intent is recorded and current approval, authority, and budget checks all pass. This keeps the WF-EFFECT-003 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-EFFECT-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-003).

<span id="example-wf-effect-003"></span>
**Worked example.** Deny authorization after a human approval and confirm the issue adapter call count remains zero even though the approval record is valid.

<span id="evidence-vector-wf-effect-003-3"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance effect --case approval-then-deny -> adapter_calls=0
```

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-003-3).

### WF-EFFECT-004 — Authorization is journaled before intent while preview

<span id="explanation-wf-effect-004"></span>
**Plain-language explanation.** Authorization is journaled before intent, while preview and external calls happen outside store transactions; an approval binds only a preview digest that is already durable. This explains [WF-EFFECT-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-004).

<span id="example-wf-effect-004"></span>
**Worked example.** Trace issue creation and verify tool.authorization_decided precedes effect.intent_recorded, preview work holds no transaction, and approval.requested contains the persisted preview digest.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/approval-record.schema.json).

### WF-EFFECT-005 — The adapter receives a bounded execution context

<span id="explanation-wf-effect-005"></span>
**Plain-language explanation.** The adapter receives a bounded execution context for one operation attempt, and journal start/completion facts use that same attempt rather than the process run-attempt number. This explains [WF-EFFECT-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-005).

<span id="example-wf-effect-005"></span>
**Worked example.** Invoke issue creation on operation attempt two during run attempt three and verify both effect events say operation_attempt 2 while the envelope records run attempt 3.

<span id="evidence-vector-wf-effect-005-3"></span>
**Proposed evidence vector.**

```text
effect context vector operation_attempt=2, run_attempt=3 -> paired event fields remain distinct
```

**Concrete evidence.** [artifact](../schemas/event-data.schema.json), [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-005-3).

### WF-EFFECT-006 — A declared idempotency key comes deterministically from

<span id="explanation-wf-effect-006"></span>
**Plain-language explanation.** A declared idempotency key comes deterministically from validated input, is protected for reuse, and appears publicly only through its digest. This explains [WF-EFFECT-006](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-006).

<span id="example-wf-effect-006"></span>
**Worked example.** Call issue creation twice with the same repository and request ID and confirm the adapter receives the same protected key while events contain only a stable digest.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/approval-record.schema.json).

### WF-EFFECT-007 — Every tool finishes with one of five

<span id="explanation-wf-effect-007"></span>
**Plain-language explanation.** Every tool finishes with one of five meanings, and a later cancellation cannot erase the operation's already known result. This explains [WF-EFFECT-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-007).

<span id="example-wf-effect-007"></span>
**Worked example.** Record a successful issue write, then cancel its run before the next node and verify the operation remains ok while the run reflects cancellation or partial completion separately.

**Concrete evidence.** [artifact](../schemas/tool-outcome.schema.json), [artifact](../schemas/tool-outcome.schema.json), [artifact](../schemas/run-projection.schema.json).

### WF-EFFECT-008 — Partial and uncertain external results carry safe

<span id="explanation-wf-effect-008"></span>
**Plain-language explanation.** Partial and uncertain external results carry safe evidence and remain visible in the graph or run result unless explicit logic proves a safe resolution. This explains [WF-EFFECT-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-008).

<span id="example-wf-effect-008"></span>
**Worked example.** Return unknown after a lost acknowledgement and verify the node and run become outcome_unknown rather than ordinary failed or succeeded.

**Concrete evidence.** [artifact](../schemas/failure.schema.json), [artifact](../schemas/tool-outcome.schema.json), [artifact](SCENARIO_CATALOG.json).

### WF-EFFECT-009 — Transport clues count as completion evidence only

<span id="explanation-wf-effect-009"></span>
**Plain-language explanation.** Transport clues count as completion evidence only when the adapter contract defines their meaning and tests the relevant failure windows. This explains [WF-EFFECT-009](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-009).

<span id="example-wf-effect-009"></span>
**Worked example.** Return HTTP 202 and drop the connection before a provider receipt; without a tested receipt rule, classify the effect as unknown rather than successful.

<span id="evidence-vector-wf-effect-009-2"></span>
**Proposed evidence vector.**

```text
adapter vector http_status=202, receipt=missing, connection=closed -> outcome=unknown
```

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-009-2).

### WF-EFFECT-010 — A started operation with no terminal record

<span id="explanation-wf-effect-010"></span>
**Plain-language explanation.** A started operation with no terminal record stays in doubt after a crash because local silence cannot prove what the external system did. This explains [WF-EFFECT-010](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-010).

<span id="example-wf-effect-010"></span>
**Worked example.** Kill the process after effect.started and external commit but before effect.completed, then inspect recovery classification. The recorded result makes the WF-EFFECT-010 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-effect-010-3"></span>
**Proposed evidence vector.**

```text
fault inject after remote commit before local outcome -> operation=in_doubt
```

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](SCENARIO_CATALOG.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-010-3).

### WF-EFFECT-011 — Each retry policy has one safety meaning

<span id="explanation-wf-effect-011"></span>
**Plain-language explanation.** Each retry policy has one safety meaning: retry verified reads, reuse one mutation key, reconcile external evidence, or preserve uncertainty without automatic replay. This explains [WF-EFFECT-011](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-011).

<span id="example-wf-effect-011"></span>
**Worked example.** Run the same crash window through four tools configured for safe_retry, idempotency_key, reconcile, and never_auto_retry and compare adapter calls and outcomes.

<span id="evidence-vector-wf-effect-011-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance effect --matrix retry-policies --crash after-effect-start -> four policy-specific traces
```

**Concrete evidence.** [artifact](SCENARIO_CATALOG.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-011-2).

### WF-EFFECT-012 — Automatic retry ends as soon as certainty

<span id="explanation-wf-effect-012"></span>
**Plain-language explanation.** Automatic retry ends as soon as certainty, time, budget, authority, or binding safety is lost. This keeps the WF-EFFECT-012 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-EFFECT-012](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-012).

<span id="example-wf-effect-012"></span>
**Worked example.** Exhaust the remaining tool-call budget before an idempotent retry and verify no new effect attempt starts. The recorded result makes the WF-EFFECT-012 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-effect-012-3"></span>
**Proposed evidence vector.**

```text
retry vector remaining_tool_calls=0 -> no effect.started and budget_exhausted
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/failure.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-012-3).

### WF-EFFECT-013 — A delayed adapter reply can finish only

<span id="explanation-wf-effect-013"></span>
**Plain-language explanation.** A delayed adapter reply can finish only the still-current started attempt under the current owner; contradictory late evidence is preserved as an incident, not a history edit. This explains [WF-EFFECT-013](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-013).

<span id="example-wf-effect-013"></span>
**Worked example.** Reconcile an operation to completed under owner epoch 8, then deliver a conflicting response from epoch 7 and verify the terminal record is unchanged.

<span id="evidence-vector-wf-effect-013-2"></span>
**Proposed evidence vector.**

```text
late-response vector stored_epoch=8, response_epoch=7, reconciled=completed -> incident recorded, outcome unchanged
```

**Concrete evidence.** [artifact](../schemas/event-data.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-013-2).

### WF-EFFECT-014 — Reconciliation is a read-only evidence check scoped

<span id="explanation-wf-effect-014"></span>
**Plain-language explanation.** Reconciliation is a read-only evidence check scoped to one stable operation and cannot perform or repeat the mutation it is investigating. This explains [WF-EFFECT-014](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-014).

<span id="example-wf-effect-014"></span>
**Worked example.** Give reconcile the issue operation ID, key digest, normalized issue scope, and provider receipt contract, then block any write-capable adapter method.

<span id="evidence-vector-wf-effect-014-3"></span>
**Proposed evidence vector.**

```text
analyzer input reconcile handler calling Create -> compile failure effect_capability_forbidden
```

**Concrete evidence.** [artifact](../../build/tool-authoring.md), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-014-3).

### WF-EFFECT-015 — Every reconciliation try is visible as a

<span id="explanation-wf-effect-015"></span>
**Plain-language explanation.** Every reconciliation try is visible as a start/completion pair and spends the same bounded resources as other external checks. This explains [WF-EFFECT-015](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-015).

<span id="example-wf-effect-015"></span>
**Worked example.** Run two unsuccessful reconciliation attempts and verify two start/completion pairs plus two read checks and the corresponding tool-call, retry, and elapsed-time budget charges.

<span id="evidence-vector-wf-effect-015-3"></span>
**Proposed evidence vector.**

```text
reconciliation attempts=2 -> two effect.reconciliation_started/completed pairs, read_attempts=2, and matching tool-call, retry, and elapsed-time budget charges
```

**Concrete evidence.** [artifact](../schemas/event-data.schema.json), [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-015-3).

### WF-EFFECT-016 — Reconciliation reports completed absent or unknown only

<span id="explanation-wf-effect-016"></span>
**Plain-language explanation.** Reconciliation reports completed, absent, or unknown; only proven absence can open a new effect attempt, and policy plus budgets still gate it. This explains [WF-EFFECT-016](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-016).

<span id="example-wf-effect-016"></span>
**Worked example.** Return absent for a stable provider key with one retry remaining, then show a new numbered attempt can start after authorization; return unknown and show it cannot.

<span id="evidence-vector-wf-effect-016-2"></span>
**Proposed evidence vector.**

```text
reconcile result matrix completed|absent|unknown -> reuse outcome|conditional new attempt|no automatic attempt
```

**Concrete evidence.** [artifact](../../build/tool-authoring.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-016-2).

### WF-EFFECT-017 — Reconciliation evidence is retained by digest with

<span id="explanation-wf-effect-017"></span>
**Plain-language explanation.** Reconciliation evidence is retained by digest with a safe event summary, allowing later verification without placing sensitive provider material in the journal. This explains [WF-EFFECT-017](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-017).

<span id="example-wf-effect-017"></span>
**Worked example.** Store a provider receipt as a protected artifact, emit its digest and redacted summary, then verify the retained bytes reproduce that digest.

<span id="evidence-vector-wf-effect-017-3"></span>
**Proposed evidence vector.**

```text
reconciliation receipt bytes -> artifact digest plus redacted event summary
```

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [artifact](../schemas/event-data.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-017-3).

### WF-EFFECT-018 — Undoing a completed external action is another

<span id="explanation-wf-effect-018"></span>
**Plain-language explanation.** Undoing a completed external action is another explicit effect with its own authority and approval, never a rewrite of the original outcome. This explains [WF-EFFECT-018](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-018).

<span id="example-wf-effect-018"></span>
**Worked example.** After issue creation succeeds, run a separately declared close-issue tool and show both operations and outcomes remain in history. The recorded result makes the WF-EFFECT-018 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-effect-018-2"></span>
**Proposed evidence vector.**

```text
compensation vector create_issue=ok then close_issue=ok -> two operation IDs and two immutable outcomes
```

**Concrete evidence.** [artifact](../schemas/tool-outcome.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-effect-018-2).

### WF-SECURITY-001 — Authorization matches a complete closed tuple authenticated

<span id="explanation-wf-security-001"></span>
**Plain-language explanation.** Authorization matches a complete closed tuple: authenticated principal identity and class, graph, tool, all effects and normalized scopes, environment, action, and current policy digest. Missing dimensions and wildcards never broaden a grant. This explains [WF-SECURITY-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-001).

<span id="example-wf-security-001"></span>
**Worked example.** Ada's invoke grant for create-issue in development does not authorize approval, production, or an additional communicate effect. Every concrete field must match.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/policies.yaml), planned fixture `docs/reference/conformance/cases/foundation/authorization-tuple.json` (implementation gate).

### WF-SECURITY-002 — Policy failure always denies The resolved policy

<span id="explanation-wf-security-002"></span>
**Plain-language explanation.** Policy failure always denies. The resolved policy has globally unique rule identities and a canonical digest over validated, non-secret content, so decisions can name exactly what authorized them. This explains [WF-SECURITY-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-002).

<span id="example-wf-security-002"></span>
**Worked example.** If policies.yaml cannot be loaded, issue creation remains denied. Two rules sharing an ID are rejected before their policy digest is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/policies.yaml), [artifact](../schemas/policies-config.schema.json).

### WF-SECURITY-003 — Every tool authorization leaves a complete audit

<span id="explanation-wf-security-003"></span>
**Plain-language explanation.** Every tool authorization leaves a complete audit fact with decision inputs, policy digest, matched rule or default denial, approval context, and safe reason. An allowed decision always names the grant that allowed it. This explains [WF-SECURITY-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-003).

<span id="example-wf-security-003"></span>
**Worked example.** The issue-creation authorization event records Ada's class, action, environment, effects, scopes, policy digest, approval ID, and matched grant before effect execution.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/event-data.schema.json).

### WF-SECURITY-004 — Secrets enter execution only through opaque context

<span id="explanation-wf-security-004"></span>
**Plain-language explanation.** Secrets enter execution only through opaque context references and remain outside every author-visible, persisted, logged, prompted, approved, or visualized value. Normal tool contracts never become secret transport. This explains [WF-SECURITY-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-004).

<span id="example-wf-security-004"></span>
**Worked example.** The configured provider receives a secret reference through bootstrap, while the prompt, manifest, event journal, ArtifactRef, and viewer contain no resolved credential bytes.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/models.yaml), [artifact](../schemas/graph-manifest.schema.json).

### WF-SECURITY-005 — Sensitive log and event fields are removed

<span id="explanation-wf-security-005"></span>
**Plain-language explanation.** Sensitive log and event fields are removed before bytes leave memory for storage or transport. Deleting them later cannot undo exposure to a sink, replica, or listener. This explains [WF-SECURITY-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-005).

<span id="example-wf-security-005"></span>
**Worked example.** The approval event is redacted before its canonical journal bytes are committed. A pipeline that writes raw arguments and scrubs them afterward fails the boundary.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/foundation/pre-persistence-redaction.json` (implementation gate).

### WF-SECURITY-006 — Approval confirms a human or trusted decision

<span id="explanation-wf-security-006"></span>
**Plain-language explanation.** Approval confirms a human or trusted decision about one proposal; authorization independently checks current policy. When both apply, neither result can stand in for the other. This explains [WF-SECURITY-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-006).

<span id="example-wf-security-006"></span>
**Worked example.** Ada approves issue creation, but a policy change removes her invoke grant before execution. Fresh authorization denies the effect despite the valid approval.

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/event-envelope.schema.json).

### WF-SECURITY-007 — Static checks catch accidental boundary violations in

<span id="explanation-wf-security-007"></span>
**Plain-language explanation.** Static checks catch accidental boundary violations in trusted application code; they do not contain malicious Go. Running untrusted authors requires a separate process, operating-system, or infrastructure isolation boundary. This explains [WF-SECURITY-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-007).

<span id="example-wf-security-007"></span>
**Worked example.** The compiler rejects a direct HTTP import in a graph package, but that analyzer is not advertised as protection against deliberately hostile native code.

**Concrete evidence.** [artifact](../specification/APPLICATION_CONVENTIONS.md), planned fixture `docs/reference/conformance/cases/foundation/untrusted-code-isolation-claim.json` (implementation gate).

### WF-SECURITY-008 — Harness internals may maintain execution records and

<span id="explanation-wf-security-008"></span>
**Plain-language explanation.** Harness internals may maintain execution records and run-owned evidence, but they cannot become hidden domain-effect channels. Shared mutations, publishing, deletion, and communication always pass through a declared category-compatible tool. This explains [WF-SECURITY-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-008).

<span id="example-wf-security-008"></span>
**Worked example.** Checkpoint storage may save node state, but it cannot update the authoritative issue tracker. Creating an issue remains an explicit write tool operation.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/foundation/harness-effect-bypass.json` (implementation gate).

<span id="guide-observability-and-visualization"></span>
## Observability, Artifacts, and Visualization

Companion guide: [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md) (72 requirements).

### WF-ARTIFACT-001 — Large binary and durable evidence lives outside

<span id="explanation-wf-artifact-001"></span>
**Plain-language explanation.** Large, binary, and durable evidence lives outside serialized workflow state. State and events carry a small artifact reference that can be authorized and verified independently. This explains [WF-ARTIFACT-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-001).

<span id="example-wf-artifact-001"></span>
**Worked example.** The issue-triage summary evidence is stored as artifact bytes, while the run projection carries only its ArtifactRef instead of embedding the full binary content.

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json).

### WF-ARTIFACT-002 — A public artifact reference contains stable identity

<span id="explanation-wf-artifact-002"></span>
**Plain-language explanation.** A public artifact reference contains stable identity, version, integrity, media, size, role, and sensitivity metadata—never a credential or storage locator. Application code remains independent of the backing store. This explains [WF-ARTIFACT-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-002).

<span id="example-wf-artifact-002"></span>
**Worked example.** The golden ArtifactRef includes its digest, byte size, role, and classification but no bucket, key, filesystem path, signed URL, credential, or provider URI.

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [artifact](../schemas/artifact-reference.schema.json).

### WF-ARTIFACT-003 — Artifact content is completely written and hashed

<span id="explanation-wf-artifact-003"></span>
**Plain-language explanation.** Artifact content is completely written and hashed before any state or event can publish its reference. A visible reference therefore never points at partial or uncommitted bytes. This explains [WF-ARTIFACT-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-003).

<span id="example-wf-artifact-003"></span>
**Worked example.** The golden event publishes the artifact reference only after the adapter's full byte commit and digest verification boundary has completed successfully and durably.

<span id="evidence-vector-wf-artifact-003-3"></span>
**Proposed evidence vector.**

```text
artifact commit-order fault vector -> bytes flushed, closed, hashed, and committed before artifact.committed or any state reference
```

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-artifact-003-3).

### WF-ARTIFACT-004 — Every artifact read rechecks both expected digest

<span id="explanation-wf-artifact-004"></span>
**Plain-language explanation.** Every artifact read rechecks both expected digest and byte count. A mismatch is treated as a broken dependency and a security signal, not as ordinary missing data. This explains [WF-ARTIFACT-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-004).

<span id="example-wf-artifact-004"></span>
**Worked example.** Changing one byte under the golden artifact identity causes the recomputed SHA-256 digest to differ even though the ArtifactRef remains unchanged.

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), planned fixture `docs/reference/conformance/cases/artifacts/tampered-bytes.bin` (implementation gate).

### WF-ARTIFACT-005 — Permission to inspect a run does not

<span id="explanation-wf-artifact-005"></span>
**Plain-language explanation.** Permission to inspect a run does not automatically grant artifact bytes, and artifact retention can expire independently. Inspection returns safe metadata or a clear redacted placeholder in either case. This explains [WF-ARTIFACT-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-005).

<span id="example-wf-artifact-005"></span>
**Worked example.** An operator sees the golden artifact's role, size, and sensitivity while restricted bytes remain unavailable; after expiry the same slot reports an expired placeholder.

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), planned fixture `docs/reference/conformance/cases/artifacts/unauthorized-or-expired.json` (implementation gate).

### WF-ARTIFACT-006 — Only private adapter records connect stable artifact

<span id="explanation-wf-artifact-006"></span>
**Plain-language explanation.** Only private adapter records connect stable artifact identity and digest to physical storage. Resolution happens after authorization and before verified reading; public state never learns that location. This explains [WF-ARTIFACT-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-006).

<span id="example-wf-artifact-006"></span>
**Worked example.** The golden ArtifactRef stays identical across L1 in-memory runs and L2 local filesystem runs because only the storage adapter's private byte mapping changes behind the reference.

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), planned fixture `docs/reference/conformance/cases/artifacts/private-locator-record.json` (implementation gate).

### WF-EVENT-001 — Committed history is append-only When earlier information

<span id="explanation-wf-event-001"></span>
**Plain-language explanation.** Committed history is append-only. When earlier information proves wrong, a later fact explains or supersedes it while the original sequence remains available for audit and replay. This explains [WF-EVENT-001](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-001).

<span id="example-wf-event-001"></span>
**Worked example.** Start with the immutable golden journal, attempt to replace one committed node event, and then append a correction fact at the next sequence; the replacement is rejected and the original bytes remain in history.

<span id="evidence-vector-wf-event-001-2"></span>
**Proposed evidence vector.**

```text
append-only correction vector -> update committed sequence rejected; later correction event appended at next gap-free sequence
```

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-event-001-2).

### WF-EVENT-002 — Every event envelope has the same complete

<span id="explanation-wf-event-002"></span>
**Plain-language explanation.** Every event envelope has the same complete outer shape. Even optional relationships remain present as null, so consumers never confuse an omitted field with an older or malformed record. This explains [WF-EVENT-002](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-002).

<span id="example-wf-event-002"></span>
**Worked example.** A root run event in the golden journal includes null causation and correlation fields alongside subject, execution, data, and redaction.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/event-envelope.schema.json).

### WF-EVENT-003 — Run and event identities use time-sortable UUIDv7

<span id="explanation-wf-event-003"></span>
**Plain-language explanation.** Run and event identities use time-sortable UUIDv7 values, while each run owns a positive bounded sequence beginning at one. Sequence remains a safe interoperable JSON integer. This explains [WF-EVENT-003](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-003).

<span id="example-wf-event-003"></span>
**Worked example.** The first golden event has sequence 1 and UUIDv7 identities. A sequence of zero or 9007199254740992 is rejected before journal insertion.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/events/invalid-identities-and-sequence.json` (implementation gate).

### WF-EVENT-004 — A run's committed sequence is its causal

<span id="explanation-wf-event-004"></span>
**Plain-language explanation.** A run's committed sequence is its causal playback order: unique, increasing, and without holes. Timestamps and UUID sorting never override that journal order. This explains [WF-EVENT-004](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-004).

<span id="example-wf-event-004"></span>
**Worked example.** Folding the golden events by sequence reconstructs the run. Swapping timestamps on sequences 20 and 21 does not change their application order.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json).

### WF-EVENT-005 — An event subject names exactly one supported

<span id="explanation-wf-event-005"></span>
**Plain-language explanation.** An event subject names exactly one supported entity kind and its stable identity. Consumers can route facts without inspecting arbitrary payload fields. This explains [WF-EVENT-005](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-005).

<span id="example-wf-event-005"></span>
**Worked example.** An approval event names kind approval and its approval ID; a node event names kind node and the canonical node ID.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json).

### WF-EVENT-006 — Execution context carries only identifiers applicable to

<span id="explanation-wf-event-006"></span>
**Plain-language explanation.** Execution context carries only identifiers applicable to the event, and its attempt number means the enclosing run attempt. Separate identities distinguish node retries, model provider attempts, and effect attempts. This explains [WF-EVENT-006](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-006).

<span id="example-wf-event-006"></span>
**Worked example.** In a retry vector, a search-node retry receives a new node_attempt_id while the run attempt stays one; an effect retry retains operation_id and advances data.operation_attempt instead.

<span id="evidence-vector-wf-event-006-2"></span>
**Proposed evidence vector.**

```text
execution-identity retry vector -> stable run attempt, new node_attempt_id, stable operation_id, contiguous operation_attempt
```

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-event-006-2).

### WF-EVENT-007 — Causation points to the direct prior fact

<span id="explanation-wf-event-007"></span>
**Plain-language explanation.** Causation points to the direct prior fact inside the same run, while correlation optionally carries the caller's trace identity. Only a root event lacks a cause. This explains [WF-EVENT-007](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-007).

<span id="example-wf-event-007"></span>
**Worked example.** The golden run-created event has null causation; its successor points back to the creating event. A cross-run causation ID is invalid.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json).

### WF-EVENT-008 — Event type chooses a closed payload schema

<span id="explanation-wf-event-008"></span>
**Plain-language explanation.** Event type chooses a closed payload schema. Producers supply every required versioned fact and only explicitly permitted safe evidence; workflow control never depends on ad hoc fields. This explains [WF-EVENT-008](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-008).

<span id="example-wf-event-008"></span>
**Worked example.** run.created includes its required definition pin in the golden journal. Adding a hidden next_node field to drive scheduling fails closed payload validation.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/event-data.schema.json).

### WF-EVENT-009 — Every event states a sensitivity class and

<span id="explanation-wf-event-009"></span>
**Plain-language explanation.** Every event states a sensitivity class and a sorted, duplicate-free list of removed JSON locations. An empty list still leaves access controlled by the class. This explains [WF-EVENT-009](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-009).

<span id="example-wf-event-009"></span>
**Worked example.** The approval request records its classification and redacted fields in canonical order. Repeating the same pointer twice makes the redaction metadata noncanonical before commitment.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json).

### WF-EVENT-010 — Sensitive content is removed according to the

<span id="explanation-wf-event-010"></span>
**Plain-language explanation.** Sensitive content is removed according to the event schema before canonical bytes are committed. Redaction never substitutes reversible encodings that merely disguise a secret. This explains [WF-EVENT-010](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-010).

<span id="example-wf-event-010"></span>
**Worked example.** An approval event commits a safe digest and omission metadata, not a base64 approval token. The committed digest therefore covers the public redacted form.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/events/reversible-redaction.json` (implementation gate).

### WF-EVENT-011 — Event names describe facts that already happened

<span id="explanation-wf-event-011"></span>
**Plain-language explanation.** Event names describe facts that already happened using lowercase dotted words. Command phrasing is reserved for requests and cannot masquerade as committed history. This explains [WF-EVENT-011](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-011).

<span id="example-wf-event-011"></span>
**Worked example.** effect.started and approval.decided are committed past-tense facts. Command spellings such as start_effect and ApprovalRequested are invalid event type names for history.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/events/invalid-type-name.json` (implementation gate).

### WF-EVENT-012 — Adding a fact type extends the schema

<span id="explanation-wf-event-012"></span>
**Plain-language explanation.** Adding a fact type extends the schema minor version, while changing the meaning of an existing fact requires a major version. Readers never reinterpret old bytes under a new meaning. This explains [WF-EVENT-012](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-012).

<span id="example-wf-event-012"></span>
**Worked example.** Adding artifact.verified can advance a minor schema version. Changing effect.completed to mean merely requested requires a major break.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/schema-evolution.json` (implementation gate).

### WF-EVENT-013 — Minimum event facts remain explicit recorded nondeterministic

<span id="explanation-wf-event-013"></span>
**Plain-language explanation.** Minimum event facts remain explicit, recorded nondeterministic values stay in separately authorized replay storage, and edge traversal reproduces the exact manifest condition. Public history is complete without leaking sensitive raw values. This explains [WF-EVENT-013](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-013).

<span id="example-wf-event-013"></span>
**Worked example.** A value-recording vector exposes only literal key, clock kind, and digest while storing replay bytes in the separately authorized bound record; the golden route traversal reproduces the manifest's edge ID, endpoints, `on`, and literal route key.

<span id="evidence-vector-wf-event-013-3"></span>
**Proposed evidence vector.**

```text
node.value_recorded plus private replay-record vector -> public key/kind/digest only and private binding to run, graph instance, node attempt, key, and digest
```

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-event-013-3).

### WF-EVENT-014 — Outcome digests cover the complete validated result

<span id="explanation-wf-event-014"></span>
**Plain-language explanation.** Outcome digests cover the complete validated result before any display redaction. Policy controls whether even the digest is visible because a small possible value set can be guessed. This explains [WF-EVENT-014](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-014).

<span id="example-wf-event-014"></span>
**Worked example.** A model result is validated and hashed, then private fields are removed from the public event. An unauthorized viewer receives neither the result nor its guessable digest.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/outcome-digest-policy.json` (implementation gate).

### WF-EVENT-015 — An observation gap documents missing external evidence

<span id="explanation-wf-event-015"></span>
**Plain-language explanation.** An observation gap documents missing external evidence, not a hole in Wayfoundry's own journal. The gap fact itself receives the next normal sequence. This explains [WF-EVENT-015](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-015).

<span id="example-wf-event-015"></span>
**Worked example.** If an adapter cannot retrieve provider logs from 10:00 to 10:05, observation.gap is appended at one committed sequence while adjacent Wayfoundry sequences remain contiguous.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/observation-gap.json` (implementation gate).

### WF-EVENT-016 — Effect history proves authorization durable intent approval

<span id="explanation-wf-event-016"></span>
**Plain-language explanation.** Effect history proves authorization, durable intent, approval, fresh reauthorization, start, and completion in the required order. Operation identity and contiguous attempt numbers tie retries to one logical effect. This explains [WF-EVENT-016](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-016).

<span id="example-wf-event-016"></span>
**Worked example.** The issue-creation journal records authorization and intent before approval, reauthorizes after approval, then starts and completes the same operation attempt.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/approval-record.schema.json).

### WF-EVENT-017 — Every business-status change and materialized view update

<span id="explanation-wf-event-017"></span>
**Plain-language explanation.** Every business-status change and materialized view update commit together. A terminal transition has one, and only one, final completion fact. This explains [WF-EVENT-017](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-017).

<span id="example-wf-event-017"></span>
**Worked example.** The golden run reaches succeeded through run.status_changed and then records one run.completed. Replaying it leaves the projected status and history aligned.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json).

### WF-EVENT-018 — Business resume visibly moves suspended work through

<span id="explanation-wf-event-018"></span>
**Plain-language explanation.** Business resume visibly moves suspended work through queued and running. Restoring process ownership around a pending approval records recovery facts but does not falsely advance the run's business status. This explains [WF-EVENT-018](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-018).

<span id="example-wf-event-018"></span>
**Worked example.** A suspended run appends queued then running transitions after accepted resume. A waiting-approval run remains waiting while recovery.started and recovery.completed describe ownership restoration.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/recovery-status-transitions.json` (implementation gate).

### WF-EVENT-019 — Cancellation means the runtime stopped future pursuit

<span id="explanation-wf-event-019"></span>
**Plain-language explanation.** Cancellation means the runtime stopped future pursuit, not that an already-started external action definitely stopped. Remaining uncertainty produces an unknown or partial terminal result. This explains [WF-EVENT-019](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-019).

<span id="example-wf-event-019"></span>
**Worked example.** If cancellation arrives after create-issue starts and its reply is lost, the run ends outcome_unknown rather than cancelled even though no more nodes are scheduled.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/cancel-during-effect.json` (implementation gate).

### WF-EVENT-020 — A node retry is a new attempt

<span id="explanation-wf-event-020"></span>
**Plain-language explanation.** A node retry is a new attempt with its own identity. Projection can mark the node ready again while preserving completed and failed attempts as history. This explains [WF-EVENT-020](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-020).

<span id="example-wf-event-020"></span>
**Worked example.** Fail one search-node attempt, schedule a retry as ready, and start it with a new node_attempt_id; the projection retains the completed failed attempt rather than moving it back to ready.

<span id="evidence-vector-wf-event-020-1"></span>
**Proposed evidence vector.**

```text
node-retry journal/projection vector -> immutable failed attempt, ready node projection, and new node_attempt_id for the next attempt
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-event-020-1).

### WF-EVENT-021 — Skipped describes a node that legitimately did

<span id="explanation-wf-event-021"></span>
**Plain-language explanation.** `skipped` is legal only for work on a declared route that was not selected by a flow.Router node. It is not a graph outcome; cancelled, failed, or budget-exhausted work records its actual terminal status. This explains [WF-EVENT-021](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-021).

<span id="example-wf-event-021"></span>
**Worked example.** Project the unselected Noop branch as skipped while the selected Create branch succeeds; then reject separate events that label a cancelled node or graph completion as skipped.

<span id="evidence-vector-wf-event-021-2"></span>
**Proposed evidence vector.**

```text
unselected declared route -> node skipped; cancelled node -> cancelled; graph outcome skipped -> rejected
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-event-021-2).

### WF-EVENT-022 — Only one decision can move an approval

<span id="explanation-wf-event-022"></span>
**Plain-language explanation.** Only one decision can move an approval out of pending. A competing decision sees a conflict and contributes no false approval fact. This explains [WF-EVENT-022](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-022).

<span id="example-wf-event-022"></span>
**Worked example.** Two operators decide the same pending approval concurrently. The winning transaction appends approval.decided; the loser returns conflict without a second event.

**Concrete evidence.** [artifact](../schemas/approval-record.schema.json), planned fixture `docs/reference/conformance/cases/events/approval-decision-race.json` (implementation gate).

### WF-EVENT-023 — Replacing an approval closes the old request

<span id="explanation-wf-event-023"></span>
**Plain-language explanation.** Replacing an approval closes the old request as superseded and creates a new identity. Historical decisions and tokens can never reopen the prior record. This explains [WF-EVENT-023](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-023).

<span id="example-wf-event-023"></span>
**Worked example.** When changed effect arguments require new approval, the old approval remains superseded and the new proposal receives a new approval_id and digest.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/events/approval-superseded.json` (implementation gate).

### WF-MANIFEST-001 — The compiled manifest is the single machine-readable

<span id="explanation-wf-manifest-001"></span>
**Plain-language explanation.** The compiled manifest is the single machine-readable account of what an application can run. Runtime components read identities, graph shape, contracts, bindings, effects, limits, and source locations from that record instead of rebuilding meaning from Go files. This explains [WF-MANIFEST-001](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-001).

<span id="example-wf-manifest-001"></span>
**Worked example.** The issue-triage manifest lets the viewer and scheduler resolve the orchestrator, its child graphs, declared tools, limits, and source links from one JSON document. Neither consumer opens graph.go to discover those facts.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-002 — Every public JSON record uses one documented

<span id="explanation-wf-manifest-002"></span>
**Plain-language explanation.** Every public JSON record uses one documented character encoding and one published schema generation. That gives implementations in different languages the same structural contract for manifests, events, contracts, and inspection output. This explains [WF-MANIFEST-002](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-002).

<span id="example-wf-manifest-002"></span>
**Worked example.** Validate the golden manifest, event journal, graph contract, and inspection projection as UTF-8 against their published draft 2020-12 schemas; a malformed UTF-8 variant of each fails before semantic processing.

<span id="evidence-vector-wf-manifest-002-8"></span>
**Proposed evidence vector.**

```text
validate malformed UTF-8 variants of manifest, event, contract, and inspection JSON -> each decode fails before schema semantics
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../../examples/issue-triage/README.md), [artifact](../schemas/run-projection.schema.json), [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-manifest-002-8).

### WF-MANIFEST-003 — Strict decoding rejects JSON forms that different

<span id="explanation-wf-manifest-003"></span>
**Plain-language explanation.** Strict decoding rejects JSON forms that different parsers could interpret differently. Duplicate keys, unsafe numbers, invalid Unicode, and undeclared properties cannot cross a closed schema boundary. This explains [WF-MANIFEST-003](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-003).

<span id="example-wf-manifest-003"></span>
**Worked example.** Mutate the golden manifest with a duplicate graphs key, malformed UTF-8, NaN, an out-of-range integer, a lone surrogate, and an undeclared deployment_host field; each variant is rejected before any partial manifest is accepted.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/ambiguous-json.json` (implementation gate).

### WF-MANIFEST-004 — Digests use one canonical JSON representation and

<span id="explanation-wf-manifest-004"></span>
**Plain-language explanation.** Digests use one canonical JSON representation and only integers that remain exact across interoperable JSON implementations. Unsafe integers are rejected, never rounded, and SHA-256 values use one lowercase textual form. This explains [WF-MANIFEST-004](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-004).

<span id="example-wf-manifest-004"></span>
**Worked example.** The golden manifest's counters remain below 9007199254740991 and its digests use sha256 followed by 64 lowercase hexadecimal characters. A transition limit of 9007199254740992 is rejected before hashing.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/manifest/unsafe-integer.json` (implementation gate).

### WF-MANIFEST-005 — Lists that express execution order preserve author

<span id="explanation-wf-manifest-005"></span>
**Plain-language explanation.** Lists that express execution order preserve author order, while lists that represent sets use a stable sort and prohibit duplicates. Readers can therefore tell whether position carries meaning without guessing. This explains [WF-MANIFEST-005](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-005).

<span id="example-wf-manifest-005"></span>
**Worked example.** Parallel branch entries in issue triage stay in declaration order, while graph, tool, and contract indexes are sorted by identity. Duplicating one declared tool is invalid rather than harmless redundancy.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-006 — Timestamps have one UTC spelling for stable

<span id="explanation-wf-manifest-006"></span>
**Plain-language explanation.** Timestamps have one UTC spelling for stable interchange, but time values never decide causality. Event sequence and explicit causal references carry ordering even when clocks tie or move backward. This explains [WF-MANIFEST-006](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-006).

<span id="example-wf-manifest-006"></span>
**Worked example.** Golden events use Z timestamps, and their sequence remains authoritative even if a later sequence is given an earlier occurred_at value in a mutation case.

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), planned fixture `docs/reference/conformance/cases/manifest/noncanonical-timestamp.json` (implementation gate).

### WF-MANIFEST-007 — Every schema-governed record names its schema version

<span id="explanation-wf-manifest-007"></span>
**Plain-language explanation.** Every schema-governed record names its schema version. Readers fail closed on a major version they do not understand and on undeclared fields outside an explicit extension point. This explains [WF-MANIFEST-007](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-007).

<span id="example-wf-manifest-007"></span>
**Worked example.** Changing the golden manifest schema_version to 1.0.0 causes an unsupported-major error, while adding an undeclared field to 0.1.0-alpha fails unless that schema names its location as an extension point.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/unsupported-major.json` (implementation gate).

### WF-MANIFEST-008 — The draft manifest root is closed and

<span id="explanation-wf-manifest-008"></span>
**Plain-language explanation.** The draft manifest root is closed and complete: each named root member appears once, and no deployment-specific extras are accepted. That keeps a manifest portable and unambiguous. This explains [WF-MANIFEST-008](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-008).

<span id="example-wf-manifest-008"></span>
**Worked example.** Removing contracts from the golden manifest or adding region at the root both fail validation, even when the remaining graph records are otherwise usable.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/manifest/root-shape-invalid.json` (implementation gate).

### WF-MANIFEST-009 — The three definition indexes use identity order

<span id="explanation-wf-manifest-009"></span>
**Plain-language explanation.** The three definition indexes use identity order, not discovery or filesystem order. Recompiling the same application therefore emits byte-stable graph, tool, and contract arrays. This explains [WF-MANIFEST-009](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-009).

<span id="example-wf-manifest-009"></span>
**Worked example.** The issue-triage graphs, tools, and contracts appear in ascending Unicode identity order. Reversing the tools array produces a structurally valid-looking but noncanonical manifest.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-010 — A build identifier names immutable release metadata

<span id="explanation-wf-manifest-010"></span>
**Plain-language explanation.** A build identifier names immutable release metadata without pretending to be a content digest. Its constrained syntax remains portable while the release record pins the compiler, Go toolchain, modules, registry, schemas, and capabilities. This explains [WF-MANIFEST-010](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-010).

<span id="example-wf-manifest-010"></span>
**Worked example.** The golden manifest carries a stable build ID that resolves to one release record. Reusing that ID after changing the generated registry digest creates a release-integrity conflict.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/manifest/build-metadata-mismatch.json` (implementation gate).

### WF-MANIFEST-011 — A manifest describes a portable build so

<span id="explanation-wf-manifest-011"></span>
**Plain-language explanation.** A manifest describes a portable build, so it excludes secrets, machine identities, absolute paths, timestamps, and other environment-specific values. Deployment data stays in resolved configuration and private adapter state. This explains [WF-MANIFEST-011](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-011).

<span id="example-wf-manifest-011"></span>
**Worked example.** The golden manifest uses repository-relative source paths and contains no endpoint credential or workstation path. Adding C:\Users\Ada\app as a source path is rejected.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/manifest/volatile-value.json` (implementation gate).

### WF-MANIFEST-012 — Source locations use normalized repository-relative paths with

<span id="explanation-wf-manifest-012"></span>
**Plain-language explanation.** Source locations use normalized repository-relative paths with forward slashes and no traversal segments. A source link can be resolved inside the checkout without exposing a host filesystem. This explains [WF-MANIFEST-012](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-012).

<span id="example-wf-manifest-012"></span>
**Worked example.** The issue-triage graph source is recorded beneath app/orchestrators with slash separators. Replacing it with ../outside/graph.go fails path validation.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-013 — Source spans use one-based line and Unicode-scalar

<span id="explanation-wf-manifest-013"></span>
**Plain-language explanation.** Source spans use one-based line and Unicode-scalar columns, with the end just after the selected text. Line-feed (LF) normalization makes the same span point to the same declaration across platforms. This explains [WF-MANIFEST-013](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-013).

<span id="example-wf-manifest-013"></span>
**Worked example.** The graph declaration span in the golden manifest selects the complete topology declaration. A mutation that changes start_line to zero is rejected before a viewer opens it.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-014 — Graph and tool source locations must match

<span id="explanation-wf-manifest-014"></span>
**Plain-language explanation.** Graph and tool source locations must match their conventional definition directories. The path itself confirms category, name, version, and whether the file is graph.go or tool.go. This explains [WF-MANIFEST-014](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-014).

<span id="example-wf-manifest-014"></span>
**Worked example.** Issue triage points to app/orchestrators/issue_triage/v1/graph.go and search code points to app/tools/search/code/v1/tool.go. Swapping those locations fails validation.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-015 — A source-location digest protects the entire normalized

<span id="explanation-wf-manifest-015"></span>
**Plain-language explanation.** A source-location digest protects the entire normalized file, not only the highlighted declaration. Changes elsewhere in that file remain visible even when its selected range does not move. This explains [WF-MANIFEST-015](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-015).

<span id="example-wf-manifest-015"></span>
**Worked example.** Editing an adjacent graph comment while preserving the Graph declaration span changes the graph.go file digest in the manifest source map.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go).

### WF-MANIFEST-016 — Recursive topology is the executable graph model

<span id="explanation-wf-manifest-016"></span>
**Plain-language explanation.** The explicit initialization, nodes, edges, parallel_groups, collections, and loops records are the sole execution authority. Any legacy recursive topology tree field is rejected, and array order preserves source declaration order. This explains [WF-MANIFEST-016](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-016).

<span id="example-wf-manifest-016"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-MANIFEST-016 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-manifest-016/expected.json` (implementation gate).

### WF-MANIFEST-017 — Node and edge tables are deterministic views

<span id="explanation-wf-manifest-017"></span>
**Plain-language explanation.** Nodes and edges are declared execution records, not projections of a recursive tree. Node kinds include deterministic, model, subgraph, tool, artifact, router, join, approval, init, and finish, with explicit source and model boundaries. This explains [WF-MANIFEST-017](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-017).

<span id="example-wf-manifest-017"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-MANIFEST-017 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-manifest-017/expected.json` (implementation gate).

### WF-MANIFEST-018 — Each graph record contains enough information to

<span id="explanation-wf-manifest-018"></span>
**Plain-language explanation.** A manifest is self-sufficient for scheduling, capability validation, inspection, and visualization without Go source. The compiler and loader validate references, region boundaries, router exhaustiveness, and bounded cycles. This explains [WF-MANIFEST-018](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-018).

<span id="example-wf-manifest-018"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-MANIFEST-018 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-manifest-018/expected.json` (implementation gate).

### WF-MANIFEST-019 — Every graph carries finite numeric limits for

<span id="explanation-wf-manifest-019"></span>
**Plain-language explanation.** Every graph carries finite numeric limits for duration, transitions, model calls, tool calls, retries, and concurrency. Other size ceilings stay pinned in resolved configuration and the run, so no limit silently means unlimited. This explains [WF-MANIFEST-019](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-019).

<span id="example-wf-manifest-019"></span>
**Worked example.** Issue triage declares all six graph limits in its manifest. Removing concurrency does not inherit infinity; it makes the graph record invalid.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-020 — Recovery policy is compiler output fixed by

<span id="explanation-wf-manifest-020"></span>
**Plain-language explanation.** Recovery policy is compiler output fixed by durability profile, not another author choice. L1 uses none with restart_only; L2 uses node_boundaries with pinned_definition, including effect, durable-wait, and successor boundaries. This explains [WF-MANIFEST-020](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-020).

<span id="example-wf-manifest-020"></span>
**Worked example.** The L2 issue-triage graph records node_boundaries and pinned_definition. Changing either value or pairing none with pinned_definition makes the manifest invalid before startup.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/checkpoint.schema.json).

### WF-MANIFEST-021 — Tool effects come from a five-value vocabulary

<span id="explanation-wf-manifest-021"></span>
**Plain-language explanation.** Tool effects come from a five-value vocabulary. Destruction always also records a write because deleting or irreversibly changing external data is a specialized mutation, not a separate harmless category. This explains [WF-MANIFEST-021](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-021).

<span id="example-wf-manifest-021"></span>
**Worked example.** The issue creation tool declares write. A hypothetical deletion tool emitted with destroy alone fails effect validation; its canonical list must contain write followed by destroy.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/manifest/destroy-effect-order.json` (implementation gate).

### WF-MANIFEST-022 — The manifest records a conservative approval default

<span id="explanation-wf-manifest-022"></span>
**Plain-language explanation.** The manifest records a conservative approval default, not permission to act. Runtime policy can add approval and can waive it only through the bounded trusted-policy rule. This explains [WF-MANIFEST-022](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-022).

<span id="example-wf-manifest-022"></span>
**Worked example.** The issue creation tool is compiled with approval_required true. Even if a record were false, an operator policy could still require approval for the current principal and resource.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/approval-record.schema.json).

### WF-MANIFEST-023 — Resource scopes describe templates such as issue

<span id="explanation-wf-manifest-023"></span>
**Plain-language explanation.** Resource scopes describe templates such as issue/{issue_id}, preserving placeholders without embedding a run's actual resource values. Concrete authorization data belongs to an operation record, not the reusable definition. This explains [WF-MANIFEST-023](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-023).

<span id="example-wf-manifest-023"></span>
**Worked example.** The create-issue tool manifest preserves `issues:{repository}` exactly. A run using repository `acme/widgets` keeps that concrete value in private operation authorization evidence, never in the reusable manifest scope template.

<span id="evidence-vector-wf-manifest-023-3"></span>
**Proposed evidence vector.**

```text
operation authorization vector with repository=acme/widgets -> manifest remains issues:{repository} and private operation record holds normalized runtime scope
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-manifest-023-3).

### WF-MANIFEST-024 — Retry behavior is one closed strategy backed

<span id="explanation-wf-manifest-024"></span>
**Plain-language explanation.** Retry behavior is one closed strategy, backed by the matching source declaration. The tool digest covers the contract and effect semantics that matter to an operation while excluding display and source-location noise. This explains [WF-MANIFEST-024](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-024).

<span id="example-wf-manifest-024"></span>
**Worked example.** The create-issue tool uses its declared idempotency strategy and has a digest derived from identity, contracts, effects, scopes, approval, and retry policy. Editing only its description leaves that tool digest unchanged.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go).

### WF-MANIFEST-025 — Contract identities preserve the complete owner path

<span id="explanation-wf-manifest-025"></span>
**Plain-language explanation.** Contract IDs must preserve the complete application/category/name owner path and major. Graph roles are input/state/output; tool owners also preserve namespace/name. Ordinary model contracts append the node kebab-case name and view/response. Control reasoning contracts append both control-owner and step kebab-case names, then view/response; deterministic step results use kind reasoning_result. Other kinds are graph_input, graph_state, graph_output, tool_input, tool_output, model_view, and model_response. Omitting or flattening owner segments is invalid. This explains [WF-MANIFEST-025](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-025).

<span id="example-wf-manifest-025"></span>
**Worked example.** Evidence search input is acme/contract/context/evidence-search/input/v1, while search-code tool input retains tool/search/code as separate owner segments.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-026 — Each contract identity converts to one collision-free

<span id="explanation-wf-manifest-026"></span>
**Plain-language explanation.** Each contract identity converts to one collision-free local Uniform Resource Name (URN) whose schema is bundled with the generated application. Contract resolution never fetches the network, and shared runtime shapes are copied into local definitions before digesting. This explains [WF-MANIFEST-026](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-026).

<span id="example-wf-manifest-026"></span>
**Worked example.** The search-code input contract resolves from its urn:wayfoundry:contract identifier to a checked-in closed schema. All references remain same-document fragments.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/README.md).

### WF-MANIFEST-027 — A contract record pins both a semantic

<span id="explanation-wf-manifest-027"></span>
**Plain-language explanation.** A contract record pins both a semantic version and the digest of its fully resolved canonical schema. Execution verifies that identity before accepting values. This explains [WF-MANIFEST-027](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-027).

<span id="example-wf-manifest-027"></span>
**Worked example.** The golden manifest's contract digest matches the corresponding resolved input schema. Changing a required field without updating the digest is detected at startup.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/README.md).

### WF-MANIFEST-028 — The definition digest represents compiled workflow meaning

<span id="explanation-wf-manifest-028"></span>
**Plain-language explanation.** The definition digest represents compiled workflow meaning: runtime and core pins, identities, graph semantics, contracts, prompts, tools, defaults, and binding policies. It is the semantic compatibility fingerprint. This explains [WF-MANIFEST-028](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-028).

<span id="example-wf-manifest-028"></span>
**Worked example.** Changing issue triage's switch route or model profile binding changes the definition digest even if source filenames and display descriptions stay the same.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), planned fixture `docs/reference/conformance/cases/manifest/definition-digest-change.json` (implementation gate).

### WF-MANIFEST-029 — Definition compatibility excludes display and source-location noise

<span id="explanation-wf-manifest-029"></span>
**Plain-language explanation.** Definition compatibility excludes display and source-location noise, while executable-source and build pins independently catch code changes. Matching semantic digests never prove that executable bytes match. This explains [WF-MANIFEST-029](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-029).

<span id="example-wf-manifest-029"></span>
**Worked example.** Changing a handler implementation body without changing compiled topology can preserve definition_digest, while changing the immutable build_id used to detect code drift across resumed runs.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/source-only-change.json` (implementation gate).

### WF-MANIFEST-031 — Digest fields never include themselves avoiding an

<span id="explanation-wf-manifest-031"></span>
**Plain-language explanation.** Digest fields never include themselves, avoiding an impossible recursive hash. The build pipeline assigns build identity outside both semantic and source hash projections. This explains [WF-MANIFEST-031](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-031).

<span id="example-wf-manifest-031"></span>
**Worked example.** Recomputing the golden manifest omits definition_digest from the semantic definition projection, computes SHA-256 over the RFC 8785 canonical JSON bytes, and verifies exact equality with the stored digest.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/nonrecursive-digests.json` (implementation gate).

### WF-MANIFEST-033 — The parallel-groups table is a derived layout

<span id="explanation-wf-manifest-033"></span>
**Plain-language explanation.** parallel_groups explicitly records group_id, fork_node, ordered branch_entry_nodes, join_node, mode (`isolated`), and effect_mode. Named groups are authoritative across all three categories and branches run on isolated state copies before declaration-order join. This explains [WF-MANIFEST-033](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-033).

<span id="example-wf-manifest-033"></span>
**Worked example.** Inspect the explicit issue-triage declaration and its manifest, then violate the WF-MANIFEST-033 constraint described above. The proposed compiler reports the offending declaration; no contradictory execution definition is accepted.

**Concrete evidence.** [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go), planned fixture `docs/reference/conformance/cases/explicit-graphs/wf-manifest-033/expected.json` (implementation gate).

### WF-MANIFEST-035 — The configuration digest pins the fully resolved

<span id="explanation-wf-manifest-035"></span>
**Plain-language explanation.** The configuration digest pins the fully resolved behavior after schema validation and secret redaction. Policy and model bindings affect it, but secret material never enters the hash or manifest. This explains [WF-MANIFEST-035](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-035).

<span id="example-wf-manifest-035"></span>
**Worked example.** Changing the configured model binding changes configuration_digest. Rotating the underlying credential behind the same secret reference does not expose credential bytes in the projection.

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-036 — A graph's public contract carries its major

<span id="explanation-wf-manifest-036"></span>
**Plain-language explanation.** A graph's public contract carries its major version, purpose, semantics, reachable outcomes, and fixed meaning for each outcome. The short graph description derives only from purpose, keeping display text and contract meaning consistent. This explains [WF-MANIFEST-036](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-036).

<span id="example-wf-manifest-036"></span>
**Worked example.** Issue triage lists only outcomes the compiler can reach in canonical order and derives its description from the adjacent Graph comment's purpose sentence.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/app/orchestrators/issue_triage/v1/graph.go).

### WF-MANIFEST-037 — Every reachable graph outcome has exactly one

<span id="explanation-wf-manifest-037"></span>
**Plain-language explanation.** Every reachable graph outcome has exactly one bounded standard meaning, and no unreachable outcome receives a behavior entry. Applications cannot redefine success, empty, failure, partial completion, or uncertainty. This explains [WF-MANIFEST-037](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-037).

<span id="example-wf-manifest-037"></span>
**Worked example.** The evidence-search context can return succeeded and failed, so outcome_behavior contains those two exact standard meanings only. Adding a custom entry for unreachable empty is invalid.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json).

### WF-MANIFEST-038 — Tool public contracts mirror graph contract discipline

<span id="explanation-wf-manifest-038"></span>
**Plain-language explanation.** Tool public contracts mirror graph contract discipline with tool-specific outcomes. Compiler analysis must conservatively include every reachable constructor and uncertainty introduced by an external-effect crash window. This explains [WF-MANIFEST-038](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-038).

<span id="example-wf-manifest-038"></span>
**Worked example.** The write tool's public contract includes unknown because the external commit can outlive a lost acknowledgement. Removing unknown understates a reachable result.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/app/tools/issues/create/v1/tool.go).

### WF-MANIFEST-039 — Tool effects are complete unique and canonically

<span id="explanation-wf-manifest-039"></span>
**Plain-language explanation.** Tool effects are complete, unique, and canonically ordered everywhere they appear. Pure stands alone; destroy includes write; communication may accompany other external effects. This explains [WF-MANIFEST-039](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-039).

<span id="example-wf-manifest-039"></span>
**Worked example.** A tool that writes and communicates is emitted as write, communicate in canonical order. communicate, write or pure, read both fail validation.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/manifest/effect-order-and-combinations.json` (implementation gate).

### WF-VISUAL-001 — Canonical JavaScript Object Notation JSON is the

<span id="explanation-wf-visual-001"></span>
**Plain-language explanation.** Canonical JavaScript Object Notation (JSON) is the complete visualization source. Mermaid and the Graphviz DOT language are reproducible views that retain stable identifiers in machine-readable form, so conversion never becomes a second graph definition. This explains [WF-VISUAL-001](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-001).

<span id="example-wf-visual-001"></span>
**Worked example.** Render the golden manifest twice as Mermaid and twice as Graphviz DOT; both formats are byte-stable and carry every graph, node, and edge identifier in machine-readable comments or attributes while JSON remains the lossless input.

<span id="evidence-vector-wf-visual-001-2"></span>
**Proposed evidence vector.**

```text
wayfoundry visualize docs/examples/issue-triage/fixtures/manifest.json --format mermaid|dot -> byte-stable outputs with all stable IDs in comments or attributes
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-visual-001-2).

### WF-VISUAL-002 — Diagrams preserve graph-instance and category boundaries connect

<span id="explanation-wf-visual-002"></span>
**Plain-language explanation.** Diagrams preserve graph-instance and category boundaries, connect subgraph calls to exact children, and show tool effects, approvals, and joins as semantic shapes. Meaning survives theme or color changes. This explains [WF-VISUAL-002](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-002).

<span id="example-wf-visual-002"></span>
**Worked example.** Render an issue-triage run with orchestrator, context, and task instances grouped separately; the subgraph call links to its exact child definition, create-issue carries a write badge, and approval and join nodes retain distinct non-color kinds.

<span id="evidence-vector-wf-visual-002-3"></span>
**Proposed evidence vector.**

```text
visualization semantic snapshot for issue-triage -> instance/category groups, exact child links, write badge, approval kind, and join kind
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/run-projection.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-visual-002-3).

### WF-VISUAL-003 — Run overlays have distinct textual or structural

<span id="explanation-wf-visual-003"></span>
**Plain-language explanation.** Run overlays have distinct textual or structural representations for every operational state, including uncertainty and partial completion. Color enhances those signals but never carries them alone. This explains [WF-VISUAL-003](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-003).

<span id="example-wf-visual-003"></span>
**Worked example.** The viewer writes succeeded, waiting approval, skipped, and unknown in node details and adds state-specific markers that remain meaningful in grayscale.

**Concrete evidence.** [artifact](../schemas/run-projection.schema.json), [artifact](../../operate/run-viewer.md).

### WF-VISUAL-004 — An edge overlay reports how often and

<span id="explanation-wf-visual-004"></span>
**Plain-language explanation.** An edge overlay reports how often and when a path was traversed. Current location is the full set of ready, running, and waiting nodes, which can contain several branches at once. This explains [WF-VISUAL-004](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-004).

<span id="example-wf-visual-004"></span>
**Worked example.** Project a parallel evidence-search prefix where code and docs are both ready; both appear in the current set, and every traversed edge displays count plus first and last source sequence.

<span id="evidence-vector-wf-visual-004-4"></span>
**Proposed evidence vector.**

```text
historical parallel-prefix projection -> two current nodes and exact edge traversal count/first/last sequence labels
```

**Concrete evidence.** [artifact](../../operate/run-viewer.md), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-visual-004-4).

### WF-VISUAL-006 — Source links come directly from compiled source

<span id="explanation-wf-visual-006"></span>
**Plain-language explanation.** Source links come directly from compiled source maps and stay repository-relative. A viewer never reverse-engineers filenames from definition IDs or guesses missing paths. This explains [WF-VISUAL-006](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-006).

<span id="example-wf-visual-006"></span>
**Worked example.** Build a source link for issue triage from its recorded repository-relative graph.go range; when the source entry is removed, rendering omits the link instead of deriving a filename from the graph ID.

<span id="evidence-vector-wf-visual-006-2"></span>
**Proposed evidence vector.**

```text
visualization source-link vector with present then removed source-map entry -> exact recorded link then explicit missing-source state
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-visual-006-2).

### WF-VISUAL-007 — Visualization starts from the least sensitive view

<span id="explanation-wf-visual-007"></span>
**Plain-language explanation.** Visualization starts from the least sensitive view. Tooltips and exported diagrams pass through the same authorization and redaction decisions as JSON, so a different format cannot reveal hidden content. This explains [WF-VISUAL-007](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-007).

<span id="example-wf-visual-007"></span>
**Worked example.** Render the same approval through authorized inspection JSON, a tooltip, and an exported diagram; when proposal arguments are redacted in JSON, both visual forms omit the same arguments and state the redaction.

<span id="evidence-vector-wf-visual-007-2"></span>
**Proposed evidence vector.**

```text
visualization authorization vector for approval payload -> JSON, tooltip, and export expose the same authorized field set
```

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-visual-007-2).

### WF-VISUAL-008 — Layout is presentation state not workflow meaning

<span id="explanation-wf-visual-008"></span>
**Plain-language explanation.** Layout is presentation state, not workflow meaning. Coordinates may be cached by definition digest, but moving a node cannot change the canonical manifest or semantic digest. This explains [WF-VISUAL-008](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-008).

<span id="example-wf-visual-008"></span>
**Worked example.** Apply two different coordinate maps to the same golden manifest; both renders retain identical manifest bytes and definition digest, and an optional cache stores coordinates only under that digest key.

<span id="evidence-vector-wf-visual-008-3"></span>
**Proposed evidence vector.**

```text
visualization layout-cache vector with two coordinate maps -> unchanged manifest/digest and cache key equal to definition_digest
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-visual-008-3).

<span id="guide-recovery"></span>
## Persistence, Checkpoints, and Recovery

Companion guide: [Persistence, Checkpoints, and Recovery](../../operate/recovery.md) (77 requirements).

### WF-FAULT-001 — L2 evidence explores both sides of every

<span id="explanation-wf-fault-001"></span>
**Plain-language explanation.** L2 evidence explores both sides of every durable boundary in acceptance, node, effect, artifact, approval, checkpoint, and recovery sequences rather than sampling convenient crashes. This explains [WF-FAULT-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-001).

<span id="example-wf-fault-001"></span>
**Worked example.** Enumerate every numbered issue-triage boundary and kill the process immediately before and after each one, producing one result row per injection point.

<span id="evidence-vector-wf-fault-001-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance fault --all-durable-boundaries -> matrix with before/after rows for every numbered step
```

**Concrete evidence.** [artifact](SCENARIO_CATALOG.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-fault-001-2).

### WF-FAULT-002 — Each crash test begins again from actual

<span id="explanation-wf-fault-002"></span>
**Plain-language explanation.** Each crash test begins again from actual durable files, runs recovery twice, and checks history, state, work, counters, calls, and stable operation and approval identities. This explains [WF-FAULT-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-002).

<span id="example-wf-fault-002"></span>
**Worked example.** After killing at approval commit, copy only the database, write-ahead log, and artifacts into a new process, recover twice, and compare all required observations.

<span id="evidence-vector-wf-fault-002-4"></span>
**Proposed evidence vector.**

```text
fault case approval-after-commit -> double-recovery assertion bundle
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/approval-record.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-fault-002-4).

### WF-FAULT-003 — The fault suite covers storage contention and

<span id="explanation-wf-fault-003"></span>
**Plain-language explanation.** The fault suite covers storage contention and damage, artifact corruption and loss, time and approval expiry, stale ownership, and dependency outage as distinct failure modes. This explains [WF-FAULT-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-003).

<span id="example-wf-fault-003"></span>
**Worked example.** Run the named matrix for SQLite busy, rollback, full disk, corruption, WAL replay, short artifact write, digest mismatch, missing object, advanced clock, expiry, stale epoch, and unavailable adapter.

<span id="evidence-vector-wf-fault-003-1"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance fault --cases sqlite-busy,sqlite-rollback,full-disk,sqlite-corrupt,wal-recovery,artifact-short-write,artifact-hash-mismatch,artifact-missing,clock-advance,approval-expired,owner-stale,adapter-unavailable -> twelve result rows
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-fault-003-1), [artifact](SCENARIO_CATALOG.json).

### WF-FAULT-004 — Effect crash tests separately prove each replay

<span id="explanation-wf-fault-004"></span>
**Plain-language explanation.** Effect crash tests separately prove each replay policy, including the hardest window where the external system committed but the local outcome did not. This explains [WF-FAULT-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-004).

<span id="example-wf-fault-004"></span>
**Worked example.** Inject lost acknowledgement after remote success for safe_retry, idempotency_key, reconcile, and never_auto_retry fixtures and compare their distinct next actions. The recorded result makes the WF-FAULT-004 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-fault-004-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance effect --crash after-remote-success-before-local-commit --policies all -> four policy traces
```

**Concrete evidence.** [artifact](SCENARIO_CATALOG.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-fault-004-2).

### WF-FAULT-005 — A fault test is invalid if it

<span id="explanation-wf-fault-005"></span>
**Plain-language explanation.** A fault test is invalid if it hides damage by deleting the run, resetting usage, rewriting sequences, repeating known work, or relabeling uncertainty as failure. This explains [WF-FAULT-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-005).

<span id="example-wf-fault-005"></span>
**Worked example.** Modify a harness to reset tool_calls_used after restart and show the meta-conformance check rejects the apparent passing result. The recorded result makes the WF-FAULT-005 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-fault-005-3"></span>
**Proposed evidence vector.**

```text
corrupt fault result by resetting counter -> evidence_validator rejects forbidden_recovery_shortcut
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-fault-005-3).

### WF-MIGRATION-001 — Store schemas move forward through numbered versions

<span id="explanation-wf-migration-001"></span>
**Plain-language explanation.** Store schemas move forward through numbered versions tied to runtime releases; an older runtime neither opens a newer store for work nor silently moves it backward. This explains [WF-MIGRATION-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-001).

<span id="example-wf-migration-001"></span>
**Worked example.** Open schema version 7 with a runtime supporting through 6 and verify startup stops before ownership, recovery, or scheduling. The recorded result makes the WF-MIGRATION-001 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-migration-001-1"></span>
**Proposed evidence vector.**

```text
wayfoundry start with store_schema=7 and max_supported=6 -> unsupported_store_schema, no writes
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-migration-001-1), [artifact](../schemas/checkpoint.schema.json).

### WF-MIGRATION-002 — A store migration runs alone with scheduling

<span id="explanation-wf-migration-002"></span>
**Plain-language explanation.** A store migration runs alone with scheduling stopped, leaves start/result evidence, uses a transaction where possible, and has a verified backup before any step that cannot roll back. This explains [WF-MIGRATION-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-002).

<span id="example-wf-migration-002"></span>
**Worked example.** Run a migration containing one SQLite table rebuild after verifying a backup, then inspect exclusive ownership and the migration metadata's recorded start and result without inventing journal event types.

<span id="evidence-vector-wf-migration-002-1"></span>
**Proposed evidence vector.**

```text
wayfoundry store migrate --to 6 -> verified backup ID, exclusive owner epoch, and persisted migration metadata with start time plus terminal result
```

<span id="evidence-vector-wf-migration-002-2"></span>
**Proposed evidence vector.**

```text
inject scheduler claim during migration -> claim denied
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-migration-002-1), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-migration-002-2).

### WF-MIGRATION-004 — Store upgrades preserve original event bytes and

<span id="explanation-wf-migration-004"></span>
**Plain-language explanation.** Store upgrades preserve original event bytes and identities even when a new reader projects them differently, keeping old hashes and audits reproducible. This explains [WF-MIGRATION-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-004).

<span id="example-wf-migration-004"></span>
**Worked example.** Migrate a store to add a reader index, then byte-compare every pre-migration event and verify its event-head digest again. The recorded result makes the WF-MIGRATION-004 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-migration-004-3"></span>
**Proposed evidence vector.**

```text
migration audit before/after -> canonical event byte equality and equal last_event_id
```

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-migration-004-3).

### WF-MIGRATION-007 — Version 0 1 never sweeps active runs

<span id="explanation-wf-migration-007"></span>
**Plain-language explanation.** Version 0.1 never sweeps active runs across a major definition boundary automatically; an operator reviews a dry report and chooses a run or bounded set. This explains [WF-MIGRATION-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-007).

<span id="example-wf-migration-007"></span>
**Worked example.** Request a v1-to-v2 migration with --pretend for three suspended run IDs, inspect the impact report, then explicitly target two of them.

<span id="evidence-vector-wf-migration-007-1"></span>
**Proposed evidence vector.**

```text
wayfoundry runs migrate --from v1 --to v2 --pretend --run-set ids.txt -> no writes plus per-run compatibility report
```

<span id="evidence-vector-wf-migration-007-2"></span>
**Proposed evidence vector.**

```text
wayfoundry runs migrate --report REPORT --runs RUN1,RUN2 -> only two selected runs change
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-migration-007-1), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-migration-007-2).

### WF-MIGRATION-008 — Recovery from a bad migration uses a

<span id="explanation-wf-migration-008"></span>
**Plain-language explanation.** Recovery from a bad migration uses a verified backup or another forward migration; it never deletes or reverses already committed run facts. This explains [WF-MIGRATION-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-008).

<span id="example-wf-migration-008"></span>
**Worked example.** Detect a faulty reader index after migration and restore the pre-migration verified store rather than removing migration or event rows from the live history.

<span id="evidence-vector-wf-migration-008-1"></span>
**Proposed evidence vector.**

```text
wayfoundry store restore --backup VERIFIED_BACKUP -> full integrity report before scheduling
```

**Concrete evidence.** [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-migration-008-1), [artifact](../schemas/event-envelope.schema.json).

### WF-PERSIST-001 — Every runtime says which durability level is

<span id="explanation-wf-persist-001"></span>
**Plain-language explanation.** Every runtime says which durability level is active and limits its claim to behavior that level actually provides. This keeps the WF-PERSIST-001 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-001).

<span id="example-wf-persist-001"></span>
**Worked example.** Start one process with L1 and another with L2, inspect each run record, and see the selected level; an implementation without L2 never labels a run L2.

<span id="evidence-vector-wf-persist-001-2"></span>
**Proposed evidence vector.**

```text
wayfoundry run start --durability L1 issue-triage -> accepted run metadata contains durability=L1
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-001-2).

### WF-PERSIST-002 — Accepting a durable change is all-or-nothing callers

<span id="explanation-wf-persist-002"></span>
**Plain-language explanation.** Accepting a durable change is all-or-nothing: callers either receive its stable identity and event, or receive a rejection without fabricated certainty after a timeout. This explains [WF-PERSIST-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-002).

<span id="example-wf-persist-002"></span>
**Worked example.** Interrupt the response after a StartRun transaction commits, retry with the same key, and recover the original run ID instead of creating a second run or reporting an invented failure.

<span id="evidence-vector-wf-persist-002-2"></span>
**Proposed evidence vector.**

```text
conformance persist/atomic-accept-lost-response with StartRun key triage-42 -> retry returns original run_id and accepted event
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-002-2).

### WF-PERSIST-003 — Persisted state events operations approvals and artifact

<span id="explanation-wf-persist-003"></span>
**Plain-language explanation.** Persisted state, events, operations, approvals, and artifact records each carry a supported version, satisfy their closed schema, and remain bound to the exact definition identities that give their fields meaning. This explains [WF-PERSIST-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-003).

<span id="example-wf-persist-003"></span>
**Worked example.** Mutate one record from each of the five persisted classes with an unsupported version, invalid field, or mismatched definition pin; validation rejects every mutation before any record affects recovery or inspection.

<span id="evidence-vector-wf-persist-003-5"></span>
**Proposed evidence vector.**

```text
persisted-record validation matrix state|event|operation|approval|artifact with unsupported-version, schema-invalid, and definition-pin mutations -> every case rejected before use
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/approval-record.schema.json), [artifact](../schemas/artifact-reference.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-003-5).

### WF-PERSIST-004 — Wayfoundry describes effect recovery by what is

<span id="explanation-wf-persist-004"></span>
**Plain-language explanation.** Wayfoundry describes effect recovery by what is provable—idempotent, reconciled, known, or unknown—and never markets storage as exactly-once execution. This explains [WF-PERSIST-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-004).

<span id="example-wf-persist-004"></span>
**Worked example.** Lose the response to an issue-creation request, reconcile by operation ID, and report the recovered issue as reconciled rather than claiming the remote call ran exactly once.

<span id="evidence-vector-wf-persist-004-3"></span>
**Proposed evidence vector.**

```text
conformance persist/no-exactly-once-label -> release metadata rejects exactly_once=true
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-004-3).

### WF-PERSIST-005 — L1 preserves L2's live-process state machines and

<span id="explanation-wf-persist-005"></span>
**Plain-language explanation.** L1 preserves L2's live-process state machines and safety rules but always uses the runtime-owned memory metadata and memory artifact backends; paths, secrets, and alternate storage adapters cannot replace them. This explains [WF-PERSIST-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-005).

<span id="example-wf-persist-005"></span>
**Worked example.** First compare deterministic issue-triage decisions under L1 and L2, then add a storage path, storage secret, or SQLite/filesystem adapter to L1 configuration; every substitution is rejected before work starts.

<span id="evidence-vector-wf-persist-005-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance parity --fixture issue-triage --profiles L1,L2 -> equivalent live-process decisions and projection
```

<span id="evidence-vector-wf-persist-005-3"></span>
**Proposed evidence vector.**

```text
L1 configuration matrix with storage path|secret|adapter -> each rejected before backend construction
```

**Concrete evidence.** [artifact](../schemas/application-config.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-005-2), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-005-3).

### WF-PERSIST-006 — L1 data ends with its process so

<span id="explanation-wf-persist-006"></span>
**Plain-language explanation.** L1 data ends with its process, so a new process cannot resume an old L1 run or retrieve its prior artifacts. This explains [WF-PERSIST-006](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-006).

<span id="example-wf-persist-006"></span>
**Worked example.** Create an L1 artifact, stop the process, start a fresh process, and receive an explicit non-resumable result for both the run and artifact identity.

<span id="evidence-vector-wf-persist-006-2"></span>
**Proposed evidence vector.**

```text
conformance persist/l1-process-loss -> resume and artifact get both reject prior-process IDs
```

**Concrete evidence.** [artifact](../../operate/recovery.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-006-2).

### WF-PERSIST-007 — L1 is the deterministic test default and

<span id="explanation-wf-persist-007"></span>
**Plain-language explanation.** L1 is the deterministic test default and lets tests supply every source of changing identity, time, external outcome, and scheduling order. This explains [WF-PERSIST-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-007).

<span id="example-wf-persist-007"></span>
**Worked example.** Inject a fixed clock, UUID sequence, adapter transcript, and scheduler choice list, execute twice, and compare event and projection bytes.

<span id="evidence-vector-wf-persist-007-2"></span>
**Proposed evidence vector.**

```text
wayfoundry test --durability L1 --clock recorded.json --uuids recorded.json --adapters recorded.json --schedule recorded.json -> byte-stable transcript
```

**Concrete evidence.** [artifact](CONFORMANCE_MATRIX.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-007-2).

### WF-PERSIST-008 — Using L1 outside test mode requires a

<span id="explanation-wf-persist-008"></span>
**Plain-language explanation.** Using L1 outside test mode requires a deliberate data-loss acknowledgment recorded for audit, while that acknowledgment does not alter the compiled definition or configuration capability set. This explains [WF-PERSIST-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-008).

<span id="example-wf-persist-008"></span>
**Worked example.** Start a non-test L1 server without the flag, with an environment/config alias, and with `--acknowledge-l1-data-loss=true`; all three fail. The bare flag starts and records protected audit evidence without changing the configuration digest.

<span id="evidence-vector-wf-persist-008-2"></span>
**Proposed evidence vector.**

```text
non-test L1 acknowledgement matrix absent|config-key|environment-alias|--acknowledge-l1-data-loss=true -> reject; bare --acknowledge-l1-data-loss -> start, protected audit=true, configuration digest unchanged
```

**Concrete evidence.** [artifact](../../build/configuration.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-008-2).

### WF-PERSIST-009 — The integrated SQLite store verifies its durability

<span id="explanation-wf-persist-009"></span>
**Plain-language explanation.** The integrated SQLite store verifies its durability pragmas at startup: write-ahead logging, foreign keys, full synchronization, and a bounded busy timeout. This explains [WF-PERSIST-009](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-009).

<span id="example-wf-persist-009"></span>
**Worked example.** Open the local store with `synchronous=NORMAL`; the startup probe reads the effective pragma values and refuses to schedule until `FULL` is active.

<span id="evidence-vector-wf-persist-009-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store verify --adapter sqlite --expect journal_mode=WAL,foreign_keys=ON,synchronous=FULL,busy_timeout<=5000ms
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [command](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-009-2).

### WF-PERSIST-010 — A local L2 store has one scheduling

<span id="explanation-wf-persist-010"></span>
**Plain-language explanation.** A local L2 store has one scheduling and recovery owner; another process can inspect it only through a read-only path. This explains [WF-PERSIST-010](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-010).

<span id="example-wf-persist-010"></span>
**Worked example.** Start a second server against an owned database and verify it cannot claim work, then use read-only inspection to read the run while attempted approval and mutation commands are rejected without changing owner state.

<span id="evidence-vector-wf-persist-010-2"></span>
**Proposed evidence vector.**

```text
active-owner matrix second normal startup -> ownership conflict; read-only inspect -> succeeds; read-only approve|cancel|claim -> each rejected with store bytes unchanged
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-010-2).

### WF-PERSIST-011 — Each successful local-owner acquisition advances an epoch

<span id="explanation-wf-persist-011"></span>
**Plain-language explanation.** Each successful local-owner acquisition advances an epoch in the same transaction, and commits from an earlier owner are refused. This keeps the WF-PERSIST-011 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-011](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-011).

<span id="example-wf-persist-011"></span>
**Worked example.** Pause owner A after it computes a commit, let owner B acquire epoch 12, then release A and see its epoch-11 commit lose the compare-and-swap.

<span id="evidence-vector-wf-persist-011-2"></span>
**Proposed evidence vector.**

```text
conformance persist/stale-owner-epoch with owners A@11 and B@12 -> A commit conflict, B remains authoritative
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-011-2).

### WF-PERSIST-012 — Local artifact staging and final storage share

<span id="explanation-wf-persist-012"></span>
**Plain-language explanation.** Local artifact staging and final storage share an atomic-publication boundary, normally the same filesystem volume, unless an adapter proves an equivalent tested primitive. This explains [WF-PERSIST-012](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-012).

<span id="example-wf-persist-012"></span>
**Worked example.** Configure staging on one drive and final artifacts on another; startup rejects the pair instead of relying on a cross-volume rename.

<span id="evidence-vector-wf-persist-012-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store verify --artifact-root D:/wf --staging-root C:/tmp -> atomic-publication boundary error
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-012-2).

### WF-PERSIST-013 — A usable local backup captures a database-consistent

<span id="explanation-wf-persist-013"></span>
**Plain-language explanation.** A usable local backup captures a database-consistent SQLite state, artifacts, store identity metadata, and a manifest that can verify the set before restore. This explains [WF-PERSIST-013](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-013).

<span id="example-wf-persist-013"></span>
**Worked example.** Create a backup while WAL records exist, restore it elsewhere, and verify the manifest accounts for the database snapshot, every artifact, and the expected store marker.

<span id="evidence-vector-wf-persist-013-2"></span>
**Proposed evidence vector.**

```text
wayfoundry store backup --store ./data --output backup.wfbundle then wayfoundry store verify-backup backup.wfbundle -> all manifest entries verified
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-013-2).

### WF-PERSIST-014 — L2 is a single-active-runtime profile multi-scheduler coordination

<span id="explanation-wf-persist-014"></span>
**Plain-language explanation.** L2 is a single-active-runtime profile; multi-scheduler coordination, clusters, and distributed scheduling are outside Wayfoundry 0.1. This keeps the WF-PERSIST-014 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-014](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-014).

<span id="example-wf-persist-014"></span>
**Worked example.** Configure two active schedulers for one L2 store and see configuration validation reject the topology before either accepts a run.

<span id="evidence-vector-wf-persist-014-2"></span>
**Proposed evidence vector.**

```text
wayfoundry check --durability L2 --active-schedulers 2 -> unsupported distributed topology
```

**Concrete evidence.** [artifact](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-014-2).

### WF-PERSIST-015 — Every runtime entity identity is UUID version

<span id="explanation-wf-persist-015"></span>
**Plain-language explanation.** Every runtime entity identity is UUID version 7, is allocated before the transaction that accepts that entity, and is never reassigned to a different logical entity even when its first transaction rolls back. This explains [WF-PERSIST-015](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-015).

<span id="example-wf-persist-015"></span>
**Worked example.** Validate workflow, run, run-attempt, graph-instance, node-attempt, model-call, event, operation, approval, checkpoint, artifact, and recovery IDs as UUIDv7; force each accepting transaction to roll back and confirm a later logical entity receives the next injected ID.

<span id="evidence-vector-wf-persist-015-2"></span>
**Proposed evidence vector.**

```text
UUIDv7 allocation matrix workflow|run|run_attempt|graph_instance|node_attempt|model_call|event|operation|approval|checkpoint|artifact|recovery with forced accepting-transaction rollback -> every accepted identity is UUIDv7 and no abandoned value is reused
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-015-2).

### WF-PERSIST-016 — The store enforces unique run-sequence positions event

<span id="explanation-wf-persist-016"></span>
**Plain-language explanation.** The store enforces unique run-sequence positions, event IDs, operation IDs, approval IDs, checkpoint IDs, and caller idempotency keys within each key's declared scope. This explains [WF-PERSIST-016](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-016).

<span id="example-wf-persist-016"></span>
**Worked example.** Attempt one duplicate for every named identity and scoped key; each same-scope insert fails atomically, while the same caller key in a different declared scope remains valid.

<span id="evidence-vector-wf-persist-016-2"></span>
**Proposed evidence vector.**

```text
uniqueness matrix (run_id,sequence)|event_id|operation_id|approval_id|checkpoint_id|caller_key_in_scope -> same-scope duplicate rejected; caller key in distinct declared scope accepted
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-016-2).

### WF-PERSIST-017 — Ownership links are immutable attempts stay with

<span id="explanation-wf-persist-017"></span>
**Plain-language explanation.** Ownership links are immutable: attempts stay with their node, recorded values retain attempt/key/kind and random bound, model calls and attempts retain their node/profile/call, operations retain run/tool, and approvals retain operation. This explains [WF-PERSIST-017](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-017).

<span id="example-wf-persist-017"></span>
**Worked example.** Try one ownership mutation for every protected relation—node attempt, node value, model call, model attempt, operation, and approval—and verify each conditional update or database constraint rejects the move.

<span id="evidence-vector-wf-persist-017-3"></span>
**Proposed evidence vector.**

```text
immutable ownership matrix attempt->node|node_value->attempt/key/kind/random_bound|model_call->node/profile|model_attempt->call|operation->run/tool|approval->operation -> every reassignment rejected
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [artifact](../schemas/approval-record.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-017-3).

### WF-PERSIST-018 — Materialized status and counters are caches constrained by canonical event transactions

<span id="explanation-wf-persist-018"></span>
**Plain-language explanation.** Materialized status and counters are caches constrained by canonical event transactions. A conformance check rebuilds them from retained records: every node attempt has paired node.started and node.completed events, transition usage counts node.started, model and tool usage count provider and effect starts, retries count admitted repeats, and wall-clock usage includes waits and downtime. This explains [WF-PERSIST-018](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-018).

<span id="example-wf-persist-018"></span>
**Worked example.** Delete the issue-triage projection and rebuild it from canonical events, checking one node.started and one node.completed per attempt across a restart, child-spanning call completion, transition/model/tool/retry counts, and elapsed time including approval wait.

<span id="evidence-vector-wf-persist-018-3"></span>
**Proposed evidence vector.**

```text
projection rebuild vector -> exactly one node.started/completed pair per node_attempt_id across run attempts; call completion follows child; transitions=node.started count; model/tool usage=started attempts; retries=attempts after first; elapsed time includes ordinary waits
```

**Concrete evidence.** [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/run-projection.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-018-3).

### WF-PERSIST-019 — Sensitive durable payloads are encrypted in place

<span id="explanation-wf-persist-019"></span>
**Plain-language explanation.** Sensitive durable payloads are encrypted in place or replaced by protected references, and the keys or credentials needed to decrypt them are stored separately from the database ciphertext. This explains [WF-PERSIST-019](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-019).

<span id="example-wf-persist-019"></span>
**Worked example.** Persist a tool result containing a customer token, inspect the SQLite file and backup, and find ciphertext plus a key reference but neither the token nor the encryption key.

<span id="evidence-vector-wf-persist-019-2"></span>
**Proposed evidence vector.**

```text
conformance persist/sensitive-state-encryption with marker secret-value-42 -> marker absent from database, WAL, backup, and logs
```

**Concrete evidence.** [artifact](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-019-2).

### WF-PERSIST-020 — Backend locations stay inside storage adapters durable

<span id="explanation-wf-persist-020"></span>
**Plain-language explanation.** Backend locations stay inside storage adapters; durable state and events refer to artifacts by public identity and digest rather than filesystem or object-store paths. This explains [WF-PERSIST-020](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-020).

<span id="example-wf-persist-020"></span>
**Worked example.** Store an artifact at a nested local path, inspect its event and state reference, and see only artifact ID, version, digest, media type, and size.

<span id="evidence-vector-wf-persist-020-3"></span>
**Proposed evidence vector.**

```text
conformance persist/no-locator-in-public-records -> scan durable state and event JSON for adapter locator fields returns none
```

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [artifact](../schemas/artifact-reference.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-020-3).

### WF-PERSIST-021 — Each logical metadata commit in the integrated

<span id="explanation-wf-persist-021"></span>
**Plain-language explanation.** Each logical metadata commit in the integrated local store is one SQLite transaction that includes all of its related journal, projection, frontier, attempt, and ready-work changes. This explains [WF-PERSIST-021](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-021).

<span id="example-wf-persist-021"></span>
**Worked example.** Inject a failure after an event insert but before ready-work insertion, roll back, and verify neither record nor any projection change becomes visible.

<span id="evidence-vector-wf-persist-021-2"></span>
**Proposed evidence vector.**

```text
conformance persist/single-sqlite-transaction --fault after_event_insert -> zero logical-commit rows visible
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-021-2).

### WF-PERSIST-022 — A run's journal head advances together with

<span id="explanation-wf-persist-022"></span>
**Plain-language explanation.** A run's journal head advances together with its event insertion, so failed transactions leave no visible sequence gap. This keeps the WF-PERSIST-022 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-022](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-022).

<span id="example-wf-persist-022"></span>
**Worked example.** Allocate the next sequence after 40, force rollback, then commit another event and verify it receives 41 rather than 42.

<span id="evidence-vector-wf-persist-022-2"></span>
**Proposed evidence vector.**

```text
conformance persist/sequence-rollback --head 40 --rollback-next -> next committed event sequence=41
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-022-2).

### WF-PERSIST-023 — Before committing work the store compares the

<span id="explanation-wf-persist-023"></span>
**Plain-language explanation.** Before committing work, the store compares the current run status, owner epoch, definition pins, budget position, and record version to the values under which the work was computed. This explains [WF-PERSIST-023](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-023).

<span id="example-wf-persist-023"></span>
**Worked example.** Compute a node result at configuration digest A, migrate the run to digest B before commit, and observe an incompatible-definition result rather than a stale write.

<span id="evidence-vector-wf-persist-023-2"></span>
**Proposed evidence vector.**

```text
conformance persist/commit-preconditions --mutate configuration_digest before commit -> incompatible pin conflict and no event
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-023-2).

### WF-PERSIST-024 — Canonical serialization and digest work happens before

<span id="explanation-wf-persist-024"></span>
**Plain-language explanation.** Canonical serialization and digest work happens before the short database transaction, which contains no network request or user handler execution. This explains [WF-PERSIST-024](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-024).

<span id="example-wf-persist-024"></span>
**Worked example.** Delay canonicalization for five seconds and verify no SQLite write lock is held during that delay; after bytes are ready, the commit completes in the bounded transaction.

<span id="evidence-vector-wf-persist-024-2"></span>
**Proposed evidence vector.**

```text
conformance persist/no-external-work-in-transaction with blocking serializer and network trap -> zero open write transaction during block
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-024-2).

### WF-PERSIST-025 — When one logical commit emits several events

<span id="explanation-wf-persist-025"></span>
**Plain-language explanation.** When one logical commit emits several events, their specified order occupies consecutive sequence numbers within that same transaction. This keeps the WF-PERSIST-025 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-025](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-025).

<span id="example-wf-persist-025"></span>
**Worked example.** Commit a terminal tool-node result that emits `effect.completed`, `node.completed`, and `checkpoint.committed`; verify the closed event names appear in their prescribed order at consecutive sequences or none appear.

<span id="evidence-vector-wf-persist-025-2"></span>
**Proposed evidence vector.**

```text
conformance persist/multi-event-order --head 72 -> effect.completed, node.completed, checkpoint.committed at consecutive sequences 73,74,75 in one transaction
```

**Concrete evidence.** [artifact](../specification/MANIFEST_EVENTS_AND_INSPECTION.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-025-2).

### WF-PERSIST-026 — Looping StartRun with the same principal idempotency

<span id="explanation-wf-persist-026"></span>
**Plain-language explanation.** Repeating StartRun with the same principal, idempotency key, and canonical arguments returns the original run; changing those arguments under the same identity produces a conflict. This explains [WF-PERSIST-026](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-026).

<span id="example-wf-persist-026"></span>
**Worked example.** Submit issue 42 twice with key `triage-42` and receive one run ID, then submit issue 43 with that key and receive an argument-mismatch conflict.

<span id="evidence-vector-wf-persist-026-2"></span>
**Proposed evidence vector.**

```text
conformance persist/start-run-idempotency --principal alice --key triage-42 --input issue-42 repeated then issue-43 -> same ID then conflict
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-026-2).

### WF-PERSIST-027 — A failed run-acceptance transaction publishes no accepted

<span id="explanation-wf-persist-027"></span>
**Plain-language explanation.** A failed run-acceptance transaction publishes no accepted identity, while retrying after a lost successful response discovers the one committed acceptance. This explains [WF-PERSIST-027](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-027).

<span id="example-wf-persist-027"></span>
**Worked example.** Compare a constraint failure before commit with a network loss after commit: the first returns no run ID, while retrying the second returns the already committed ID.

<span id="evidence-vector-wf-persist-027-2"></span>
**Proposed evidence vector.**

```text
conformance persist/acceptance-boundary --faults before_commit,after_commit_before_response -> no ID then recover original ID
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-027-2).

### WF-PERSIST-028 — A successor becomes claimable only after its

<span id="explanation-wf-persist-028"></span>
**Plain-language explanation.** A successor becomes claimable only after its predecessor outcome, chosen edge, counters, checkpoint, and ready-work entry commit together. This keeps the WF-PERSIST-028 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-028](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-028).

<span id="example-wf-persist-028"></span>
**Worked example.** Pause a branch commit after deciding `create` but before committing; another worker sees no CreateIssue work until the full transaction becomes visible.

<span id="evidence-vector-wf-persist-028-3"></span>
**Proposed evidence vector.**

```text
conformance persist/successor-readiness-atomicity --pause before commit -> successor unclaimable
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-028-3).

### WF-PERSIST-029 — A metadata transaction conflict can reuse an

<span id="explanation-wf-persist-029"></span>
**Plain-language explanation.** A metadata transaction conflict can reuse an already computed logical result only while its attempt remains current; resolving the conflict never reruns the handler as an implicit database retry. This explains [WF-PERSIST-029](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-029).

<span id="example-wf-persist-029"></span>
**Worked example.** Count handler invocations while forcing a busy conflict, then let the same current attempt retry its prepared commit and verify the handler count stays one.

<span id="evidence-vector-wf-persist-029-2"></span>
**Proposed evidence vector.**

```text
conformance persist/no-handler-database-retry --inject commit conflict -> handler_invocations=1 and prepared commit retried only if attempt current
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-029-2).

### WF-PERSIST-030 — A completed attempt is immutable and any

<span id="explanation-wf-persist-030"></span>
**Plain-language explanation.** A completed attempt is immutable, and any later handler execution for that node invocation receives the next contiguous attempt number. This explains [WF-PERSIST-030](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-030).

<span id="example-wf-persist-030"></span>
**Worked example.** Complete attempt 1, request a legitimate retry, and verify attempt 2 is inserted without editing attempt 1 or skipping to attempt 3.

<span id="evidence-vector-wf-persist-030-2"></span>
**Proposed evidence vector.**

```text
conformance persist/attempt-immutability --complete attempt 1 then retry -> immutable row 1 plus new row 2
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-030-2).

### WF-PERSIST-031 — L2 checkpoints every terminal external-effect result and

<span id="explanation-wf-persist-031"></span>
**Plain-language explanation.** L2 checkpoints every terminal external-effect result and every successor-making node transition; non-replay-safe mutations also checkpoint intent and approval waits before invocation, while retry-safe reads may omit only an extra pre-invocation checkpoint. This explains [WF-PERSIST-031](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-031).

<span id="example-wf-persist-031"></span>
**Worked example.** Execute a retry-safe read in one parallel branch and an approved write in another; verify the read still gets a post-effect terminal checkpoint, while the write additionally checkpoints durable intent, approval wait, terminal outcome, and successor frontier.

<span id="evidence-vector-wf-persist-031-3"></span>
**Proposed evidence vector.**

```text
checkpoint boundary matrix retry-safe-read-terminal|mutation-intent|approval-wait|mutation-terminal|successor-ready -> post-read checkpoint plus every named mutation and frontier checkpoint present
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-031-3).

### WF-PERSIST-032 — A checkpoint is one validated continuation snapshot

<span id="explanation-wf-persist-032"></span>
**Plain-language explanation.** A checkpoint is one validated continuation snapshot: exact graph-state entries and digests, complete live frontier and retained branch results, unique schedule identities, exact ready-work correspondence, valid call paths, and the whole snapshot digest agree with pinned contracts. This explains [WF-PERSIST-032](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-032).

<span id="example-wf-persist-032"></span>
**Worked example.** Apply one mutation for each invariant—missing graph state, bad state or snapshot digest, dropped settled branch result, retained completed Finish, duplicate schedule key, mismatched ready work, and broken child call path—and reject every checkpoint.

<span id="evidence-vector-wf-persist-032-3"></span>
**Proposed evidence vector.**

```text
checkpoint mutation matrix missing-graph-state|schema-invalid-state|bad-state-digest|bad-snapshot-digest|dropped-branch-result|retained-completed-finish|duplicate-attempt-or-key|ready-work-mismatch|broken-call-path -> every checkpoint invalid
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-032-3).

### WF-PERSIST-033 — Each checkpoint names the last included event

<span id="explanation-wf-persist-033"></span>
**Plain-language explanation.** Each checkpoint names the last included event sequence and authenticates the exact journal prefix ending there. This keeps the WF-PERSIST-033 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-033](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-033).

<span id="example-wf-persist-033"></span>
**Worked example.** Swap event 12 in a journal while keeping a checkpoint's `after_sequence` at 20; prefix verification produces a different event-head digest and rejects the checkpoint.

<span id="evidence-vector-wf-persist-033-3"></span>
**Proposed evidence vector.**

```text
conformance persist/checkpoint-prefix-digest --tamper event before after_sequence -> digest mismatch
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-033-3).

### WF-PERSIST-034 — A checkpoint its checkpoint committed event and

<span id="explanation-wf-persist-034"></span>
**Plain-language explanation.** A checkpoint, its `checkpoint.committed` event, and any newly ready work become visible in the same metadata transaction. This keeps the WF-PERSIST-034 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-034](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-034).

<span id="example-wf-persist-034"></span>
**Worked example.** Inject a database failure after inserting checkpoint metadata and `checkpoint.committed` but before inserting its successor row; rollback removes all three.

<span id="evidence-vector-wf-persist-034-2"></span>
**Proposed evidence vector.**

```text
conformance persist/checkpoint-event-ready-atomicity --fault before ready insertion -> none of three records visible
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-034-2).

### WF-PERSIST-035 — An older checkpoint can be compacted only

<span id="explanation-wf-persist-035"></span>
**Plain-language explanation.** An older checkpoint can be compacted only after a newer one verifies and no active recovery, export, or retention hold references it; every event still needed by the active run remains available. This explains [WF-PERSIST-035](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-035).

<span id="example-wf-persist-035"></span>
**Worked example.** Create checkpoints at sequences 20 and 40, retain an export hold on the first, and verify compaction keeps it until release; afterward only the old checkpoint may be removed, while the active run's required replay events remain.

<span id="evidence-vector-wf-persist-035-2"></span>
**Proposed evidence vector.**

```text
wayfoundry compact --run <id> with verified checkpoint@40 and active recovery|export|retention hold on checkpoint@20 -> older retained; after all holds release -> older eligible, active-run required events retained
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-035-2).

### WF-PERSIST-036 — Checkpoints contain portable declared data not live

<span id="explanation-wf-persist-036"></span>
**Plain-language explanation.** Checkpoints contain portable declared data, not live process machinery such as goroutines, call stacks, connections, clients, closures, or uncommitted objects. This explains [WF-PERSIST-036](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-036).

<span id="example-wf-persist-036"></span>
**Worked example.** Return state containing a database client from a handler and verify checkpoint preparation fails contract validation before any serializer can encode internal connection fields.

<span id="evidence-vector-wf-persist-036-2"></span>
**Proposed evidence vector.**

```text
conformance persist/checkpoint-portable-data --state includes connection handle -> contract/serialization rejection before commit
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-036-2).

### WF-PERSIST-037 — Artifact publication begins in a new staging

<span id="explanation-wf-persist-037"></span>
**Plain-language explanation.** Artifact publication begins in a new staging object; the runtime flushes and closes it, then computes its digest and size before it can become public. This explains [WF-PERSIST-037](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-037).

<span id="example-wf-persist-037"></span>
**Worked example.** Write an artifact, crash before closing the staging file, and verify no artifact reference exists; retry creates a new staging object and publishes only the fully hashed bytes.

<span id="evidence-vector-wf-persist-037-2"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-stage-flush-close-hash --crash before close -> no public artifact or metadata
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-037-2).

### WF-PERSIST-038 — A finalized artifact's name is based on

<span id="explanation-wf-persist-038"></span>
**Plain-language explanation.** A finalized artifact's name is based on its content digest and publication refuses to replace existing final bytes, using atomic rename or an equivalent conditional object operation. This explains [WF-PERSIST-038](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-038).

<span id="example-wf-persist-038"></span>
**Worked example.** Publish two different byte strings while forcing the second operation toward the first digest location; the no-clobber condition preserves the original and rejects the collision.

<span id="evidence-vector-wf-persist-038-2"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-no-clobber --force conflicting final target -> conditional publish fails and original digest bytes unchanged
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-038-2).

### WF-PERSIST-039 — After final bytes are verified one short

<span id="explanation-wf-persist-039"></span>
**Plain-language explanation.** After final bytes are verified, one short metadata transaction records the artifact and its single commit event before returning a reference; a later node commit links it, so rollback can leave only unreachable bytes, never a dangling durable reference. This explains [WF-PERSIST-039](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-039).

<span id="example-wf-persist-039"></span>
**Worked example.** Crash after final rename but before metadata commit and find orphan bytes only; crash after artifact metadata commit and recover one durable artifact event and reference that the node may later link.

<span id="evidence-vector-wf-persist-039-3"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-commit-order --fault after_publish and after_metadata_commit -> orphan-only then one committed artifact record/event
```

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-039-3).

### WF-PERSIST-041 — Artifact reads verify recorded size and digest

<span id="explanation-wf-persist-041"></span>
**Plain-language explanation.** Artifact reads verify recorded size and digest; mismatches quarantine the object and raise a dependency alert instead of returning corrupt bytes. This explains [WF-PERSIST-041](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-041).

<span id="example-wf-persist-041"></span>
**Worked example.** Truncate a committed evidence artifact by one byte, request it, and observe a size/digest alert plus quarantine while the caller receives no content.

<span id="evidence-vector-wf-persist-041-2"></span>
**Proposed evidence vector.**

```text
wayfoundry artifact get <id>@<version> after byte truncation -> dependency corruption error and quarantine record
```

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-041-2).

### WF-PERSIST-042 — Artifact versions are immutable changing bytes creates

<span id="explanation-wf-persist-042"></span>
**Plain-language explanation.** Artifact versions are immutable: changing bytes creates a new digest and version, and every old identity-version tuple continues to mean its original bytes or an explicit tombstone. This explains [WF-PERSIST-042](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-042).

<span id="example-wf-persist-042"></span>
**Worked example.** Revise a Markdown report, publish version 2, and verify version 1 still returns its old digest or a tombstone while version 2 returns the new digest.

<span id="evidence-vector-wf-persist-042-2"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-version-immutability --publish bytes A then B -> distinct digest/version tuples; old tuple unchanged
```

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-042-2).

### WF-PERSIST-043 — Graceful shutdown first stops new run acceptance

<span id="explanation-wf-persist-043"></span>
**Plain-language explanation.** Graceful shutdown first stops new run acceptance and work claims, lets bounded commits finish, then checkpoints or suspends remaining work before releasing ownership. This explains [WF-PERSIST-043](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-043).

<span id="example-wf-persist-043"></span>
**Worked example.** Send a shutdown signal while one commit is in progress and another node is merely ready; verify the commit finishes, the ready node is not claimed, the run is suspended, and ownership is released last.

<span id="evidence-vector-wf-persist-043-2"></span>
**Proposed evidence vector.**

```text
conformance persist/graceful-shutdown-order --signal during commit -> stop accepts/claims, finish commit, suspend, release owner
```

**Concrete evidence.** [artifact](../../operate/recovery.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-043-2).

### WF-PERSIST-044 — Shutdown has a finite deadline after it

<span id="explanation-wf-persist-044"></span>
**Plain-language explanation.** Shutdown has a finite deadline; after it expires the runtime cancels local work, while any external effect still in flight is recovered using the same ambiguous-crash rules as process death. This explains [WF-PERSIST-044](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-044).

<span id="example-wf-persist-044"></span>
**Worked example.** Block an HTTP write past the shutdown deadline, cancel the local request, restart, and see the stable operation enter reconciliation or `outcome_unknown` rather than ordinary failure.

<span id="evidence-vector-wf-persist-044-2"></span>
**Proposed evidence vector.**

```text
conformance persist/shutdown-deadline-inflight-effect --effect response blocked -> local cancellation then crash-recovery classification
```

**Concrete evidence.** [artifact](../../operate/recovery.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-044-2).

### WF-PERSIST-045 — Run cancellation is an idempotent durable action

<span id="explanation-wf-persist-045"></span>
**Plain-language explanation.** Run cancellation is an idempotent durable action that records its events and atomically cancels unstarted work and still-pending approvals. This keeps the WF-PERSIST-045 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PERSIST-045](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-045).

<span id="example-wf-persist-045"></span>
**Worked example.** Cancel a run twice while it has two ready nodes and one pending approval; the first transaction cancels all three and journals cancellation, and the second returns the existing result without extra events.

<span id="evidence-vector-wf-persist-045-2"></span>
**Proposed evidence vector.**

```text
conformance persist/cancel-idempotent-atomic --cancel twice -> one cancellation transition, no ready work or pending approval
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-045-2).

### WF-PERSIST-046 — A known external-effect result arriving after cancellation

<span id="explanation-wf-persist-046"></span>
**Plain-language explanation.** A known external-effect result arriving after cancellation remains durable history; final status is derived from the actual completed, incomplete, and uncertain consequences rather than treating cancellation as rollback. This explains [WF-PERSIST-046](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-046).

<span id="example-wf-persist-046"></span>
**Worked example.** Cancel while issue creation is in flight and later workflow promises remain unfulfilled, then receive authoritative created-issue evidence; record the late success and project partially_completed instead of plain cancelled.

<span id="evidence-vector-wf-persist-046-2"></span>
**Proposed evidence vector.**

```text
conformance persist/late-effect-after-cancel --remote confirms creation -> late outcome event and partially_completed projection
```

**Concrete evidence.** [artifact](../specification/PERSISTENCE_AND_RECOVERY.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-046-2).

### WF-PERSIST-051 — Physical artifact locators are private on every

<span id="explanation-wf-persist-051"></span>
**Plain-language explanation.** Physical artifact locators are private on every backend; public interfaces use the artifact identity-version tuple and authorize the caller before the adapter resolves that tuple to a location. This explains [WF-PERSIST-051](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-051).

<span id="example-wf-persist-051"></span>
**Worked example.** Request an object artifact as an unauthorized principal and verify denial occurs before any bucket key lookup; an authorized request resolves internally from artifact ID and version.

<span id="evidence-vector-wf-persist-051-3"></span>
**Proposed evidence vector.**

```text
conformance persist/artifact-auth-before-locator --unauthorized principal -> denial and adapter_lookup_count=0
```

**Concrete evidence.** [artifact](../schemas/artifact-reference.schema.json), [artifact](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-persist-051-3).

### WF-PROFILE-001 — L1 keeps the full workflow safety model

<span id="explanation-wf-profile-001"></span>
**Plain-language explanation.** L1 keeps the full workflow safety model while the process is alive, but its metadata and artifact bytes disappear with that process. This explains [WF-PROFILE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-001).

<span id="example-wf-profile-001"></span>
**Worked example.** Start an L1 run in the test environment, commit an event and artifact, stop the process, then show that neither the run nor artifact can be resumed or read by a new process.

<span id="evidence-vector-wf-profile-001-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance profile --level L1 --case process-loss -> exit 0 with resume=unsupported and prior_artifact_read=not_found
```

**Concrete evidence.** [artifact](../schemas/application-config.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-profile-001-2).

### WF-PROFILE-002 — L2 records every recovery-critical fact so one

<span id="explanation-wf-profile-002"></span>
**Plain-language explanation.** L2 records every recovery-critical fact so one replacement runtime can continue known work after a process restart. This keeps the WF-PROFILE-002 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-PROFILE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-002).

<span id="example-wf-profile-002"></span>
**Worked example.** Terminate the issue-triage process at its approval checkpoint, reopen the same L2 stores, and resume from the recorded run, approval, operation, state, and ready-work identities.

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/event-envelope.schema.json), [artifact](../schemas/approval-record.schema.json).

### WF-PROFILE-003 — The integrated restart-recoverable setup is a paired

<span id="explanation-wf-profile-003"></span>
**Plain-language explanation.** The integrated restart-recoverable setup is a paired SQLite write-ahead-log metadata store and filesystem artifact store; another adapter earns L2 only through equivalent evidence. This explains [WF-PROFILE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-003).

<span id="example-wf-profile-003"></span>
**Worked example.** Open the development configuration, verify SQLite write-ahead logging and the filesystem artifact root, then run the L2 fault suite against that exact pair.

<span id="evidence-vector-wf-profile-003-3"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance fault --profile L2 --metadata sqlite --artifacts filesystem -> passing matrix tied to the tested adapter versions and topology
```

**Concrete evidence.** [artifact](../../examples/issue-triage/config/application.yaml), [artifact](../../examples/issue-triage/README.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-profile-003-3).

### WF-PROFILE-004 — Version 0 1 deliberately stops at one

<span id="explanation-wf-profile-004"></span>
**Plain-language explanation.** Version 0.1 deliberately stops at one active recoverable runtime and does not present distributed coordination or global effect certainty as solved. This explains [WF-PROFILE-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-004).

<span id="example-wf-profile-004"></span>
**Worked example.** Attempt to declare multi-active distributed scheduling and show release checking rejects the claim because Wayfoundry 0.1 is single-process only.

<span id="evidence-vector-wf-profile-004-2"></span>
**Proposed evidence vector.**

```text
wayfoundry check --release --claim distributed -> exit nonzero with capability_not_supported
```

**Concrete evidence.** [artifact](SCENARIO_CATALOG.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-profile-004-2).

### WF-PROFILE-005 — Operators and readers can tell which durability

<span id="explanation-wf-profile-005"></span>
**Plain-language explanation.** Operators and readers can tell which durability promise applies because build information and each run identify L1 or L2, and unknown profiles stop startup. This explains [WF-PROFILE-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-005).

<span id="example-wf-profile-005"></span>
**Worked example.** Start with durability L2 and inspect build/run records for L2, then change the value to an unsupported profile name and observe startup fail before accepting work.

<span id="evidence-vector-wf-profile-005-2"></span>
**Proposed evidence vector.**

```text
runtime build information plus an accepted run record under L1 or L2 -> both repeat the selected durability profile
```

<span id="evidence-vector-wf-profile-005-3"></span>
**Proposed evidence vector.**

```text
wayfoundry start --durability unsupported -> exit nonzero with unsupported_profile before scheduler startup
```

**Concrete evidence.** [artifact](../schemas/application-config.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-profile-005-2), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-profile-005-3).

### WF-RECOVERY-001 — Startup recovery accounts for every discovered nonterminal

<span id="explanation-wf-recovery-001"></span>
**Plain-language explanation.** Startup recovery accounts for every discovered nonterminal run before the normal scheduler can claim any of their work. This keeps the WF-RECOVERY-001 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-RECOVERY-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-001).

<span id="example-wf-recovery-001"></span>
**Worked example.** Open a store with one recoverable run, one incompatible run, and one corrupt run, then show each is resumed, suspended, or failed before the first ordinary claim.

<span id="evidence-vector-wf-recovery-001-2"></span>
**Proposed evidence vector.**

```text
startup recovery with three nonterminal runs -> decisions for all three precede scheduler.enabled
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-001-2).

### WF-RECOVERY-002 — Recovered ready work is accepted only after

<span id="explanation-wf-recovery-002"></span>
**Plain-language explanation.** Recovered ready work is accepted only after it agrees with the verified checkpoint, replayed events, and pinned definition. This keeps the WF-RECOVERY-002 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-RECOVERY-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-002).

<span id="example-wf-recovery-002"></span>
**Worked example.** Add a forged ready row for a node absent from the checkpoint frontier and verify recovery quarantines the mismatch instead of executing it.

<span id="evidence-vector-wf-recovery-002-3"></span>
**Proposed evidence vector.**

```text
inject unmatched ready_work row -> recovery conflict and adapter_calls=0
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-002-3).

### WF-RECOVERY-003 — A damaged newest checkpoint can be skipped

<span id="explanation-wf-recovery-003"></span>
**Plain-language explanation.** A damaged newest checkpoint can be skipped only when an older checkpoint verifies and the complete intervening event history can replay cleanly; the damaged record remains reported. This explains [WF-RECOVERY-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-003).

<span id="example-wf-recovery-003"></span>
**Worked example.** Corrupt the newest snapshot digest, retain an older checkpoint and all later events, and recover the same projection while marking the corrupt snapshot quarantined.

<span id="evidence-vector-wf-recovery-003-3"></span>
**Proposed evidence vector.**

```text
corrupt latest snapshot_digest with intact prior checkpoint+journal -> verified fallback plus quarantine alert
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-003-3).

### WF-RECOVERY-004 — When no trustworthy checkpoint and history can

<span id="explanation-wf-recovery-004"></span>
**Plain-language explanation.** When no trustworthy checkpoint and history can reconstruct a run, ordinary corruption becomes dependency failure, while any unresolved external action preserves an unknown outcome. This explains [WF-RECOVERY-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-004).

<span id="example-wf-recovery-004"></span>
**Worked example.** Delete required event history for two runs, one with no in-doubt operation and one with effect.started only, then compare their terminal statuses.

<span id="evidence-vector-wf-recovery-004-3"></span>
**Proposed evidence vector.**

```text
unrecoverable history matrix no_effect|in_doubt_effect -> failed(dependency)|outcome_unknown
```

**Concrete evidence.** [artifact](../schemas/failure.schema.json), [artifact](../schemas/run-projection.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-004-3).

### WF-RECOVERY-005 — Recovery reuses durable completed results and schedules

<span id="explanation-wf-recovery-005"></span>
**Plain-language explanation.** Recovery reuses durable completed results and schedules only work that lacks proof of completion. This keeps the WF-RECOVERY-005 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-RECOVERY-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-005).

<span id="example-wf-recovery-005"></span>
**Worked example.** Restart after code search, docs search, and model ranking have completed but before their join commits; verify their handlers and provider calls are not repeated.

<span id="evidence-vector-wf-recovery-005-3"></span>
**Proposed evidence vector.**

```text
restart before merge join -> completed branch/model adapter call deltas=0
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/event-envelope.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-005-3).

### WF-RECOVERY-006 — Each recovery pass is an identifiable audited

<span id="explanation-wf-recovery-006"></span>
**Plain-language explanation.** Each recovery pass is an identifiable audited action tied to one owner epoch, with lifecycle events, counts, and a structured problem when incomplete. This explains [WF-RECOVERY-006](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-006).

<span id="example-wf-recovery-006"></span>
**Worked example.** Force one operation reconciliation to fail during recovery and inspect the recovery ID, epoch, start/completion events, action totals, and failure payload.

<span id="evidence-vector-wf-recovery-006-2"></span>
**Proposed evidence vector.**

```text
wayfoundry recover --inject reconcile-unavailable -> UUIDv7 recovery_id, paired events, counts, structured failure
```

**Concrete evidence.** [artifact](../schemas/event-data.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-006-2).

### WF-RECOVERY-007 — Running recovery again over the same durable

<span id="explanation-wf-recovery-007"></span>
**Plain-language explanation.** Running recovery again over the same durable facts reuses known terminal decisions and does not duplicate approvals, ready entries, or external calls. This explains [WF-RECOVERY-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-007).

<span id="example-wf-recovery-007"></span>
**Worked example.** Run recovery twice from the waiting-approval fixture and compare one approval ID, one ready frontier, and unchanged adapter call count.

<span id="evidence-vector-wf-recovery-007-3"></span>
**Proposed evidence vector.**

```text
recover twice from identical store -> duplicate approvals=0, duplicate ready=0, adapter delta=0
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [artifact](../schemas/approval-record.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-007-3).

### WF-RECOVERY-008 — Default resume requires the same runtime core

<span id="explanation-wf-recovery-008"></span>
**Plain-language explanation.** Default resume requires the same runtime, core, application, build, definition, contracts, prompts, and resolved configuration that gave saved data its meaning. This explains [WF-RECOVERY-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-008).

<span id="example-wf-recovery-008"></span>
**Worked example.** Change only the prompt digest in a persisted issue-triage run and verify automatic resume is rejected even though graph IDs still match.

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../schemas/checkpoint.schema.json), [artifact](SCENARIO_CATALOG.json).

### WF-RECOVERY-009 — L1 uses restart only and cannot resume

<span id="explanation-wf-recovery-009"></span>
**Plain-language explanation.** L1 uses restart_only and cannot resume, while L2 uses pinned_definition and requires exact pins. Changed definitions require a separate accepted migration that creates records under the migrated pins; recovery never guesses compatibility. This explains [WF-RECOVERY-009](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-009).

<span id="example-wf-recovery-009"></span>
**Worked example.** Attempt to resume one L1 run and one changed L2 run; the first is restart-only, the second rejects mismatched pins, and only an explicit accepted migration can create a newly pinned continuation.

<span id="evidence-vector-wf-recovery-009-2"></span>
**Proposed evidence vector.**

```text
L1 restart_only | L2 exact pins | changed L2 definition with accepted migration -> resume denied | resume allowed | migrated records created under new pins
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-009-2).

### WF-RECOVERY-010 — A newer registry can coexist with old

<span id="explanation-wf-recovery-010"></span>
**Plain-language explanation.** A newer registry can coexist with old runs only when it still carries the exact pinned generated definition; sharing a readable ID is not enough. This explains [WF-RECOVERY-010](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-010).

<span id="example-wf-recovery-010"></span>
**Worked example.** Install v2 beside the pinned v1 digest and resume successfully, then remove v1 while leaving the same v1 ID mapped to changed bytes and verify suspension.

<span id="evidence-vector-wf-recovery-010-3"></span>
**Proposed evidence vector.**

```text
registry vector old digest present|replaced -> resume|suspend incompatible_definition
```

**Concrete evidence.** [artifact](../schemas/graph-manifest.schema.json), [artifact](../../examples/issue-triage/README.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-010-3).

### WF-RECOVERY-011 — When compatible code is missing the run

<span id="explanation-wf-recovery-011"></span>
**Plain-language explanation.** When compatible code is missing, the run stays suspended for an operator choice instead of silently starting again from original input. This explains [WF-RECOVERY-011](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-011).

<span id="example-wf-recovery-011"></span>
**Worked example.** Remove the pinned issue-triage build, restart, and verify the existing run remains suspended with its history and incompatible-definition failure. The recorded result makes the WF-RECOVERY-011 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-recovery-011-3"></span>
**Proposed evidence vector.**

```text
recover without pinned build -> suspended(incompatible_definition), original run_id retained
```

**Concrete evidence.** [artifact](../schemas/run-projection.schema.json), [artifact](../schemas/failure.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-011-3).

### WF-RECOVERY-012 — Absolute deadlines continue across approval waits suspension

<span id="explanation-wf-recovery-012"></span>
**Plain-language explanation.** Absolute deadlines continue across approval waits, suspension, and process downtime, while recovery never replenishes retry, model, tool, or transition budgets. This explains [WF-RECOVERY-012](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-012).

<span id="example-wf-recovery-012"></span>
**Worked example.** Checkpoint with ten seconds and one tool call remaining, spend five seconds awaiting approval, suspend for five seconds, stay down for ten seconds, then restart and observe timeout with the same consumed counters.

<span id="evidence-vector-wf-recovery-012-2"></span>
**Proposed evidence vector.**

```text
restart after absolute deadline with persisted counters -> timeout and counters unchanged
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-012-2).

### WF-RECOVERY-013 — An in-doubt operation that forbids automatic replay

<span id="explanation-wf-recovery-013"></span>
**Plain-language explanation.** An in-doubt operation that forbids automatic replay becomes unknown as soon as recovery identifies the crash window. This keeps the WF-RECOVERY-013 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-RECOVERY-013](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-013).

<span id="example-wf-recovery-013"></span>
**Worked example.** Persist effect.started for a never_auto_retry communication with no outcome, restart, and verify no adapter call occurs before unknown is committed.

<span id="evidence-vector-wf-recovery-013-2"></span>
**Proposed evidence vector.**

```text
never_auto_retry operation with started/no outcome -> unknown and adapter_calls=0
```

**Concrete evidence.** [artifact](../schemas/tool-outcome.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-013-2).

### WF-RECOVERY-014 — Idempotent and reconcilable work can remain suspended

<span id="explanation-wf-recovery-014"></span>
**Plain-language explanation.** Idempotent and reconcilable work can remain suspended while bounded recovery tries to establish certainty; deadline or budget exhaustion ends as unknown. This explains [WF-RECOVERY-014](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-014).

<span id="example-wf-recovery-014"></span>
**Worked example.** Let reconciliation return unavailable until its retry budget reaches zero and verify the operation changes from suspended/reconciling to unknown, not failed.

<span id="evidence-vector-wf-recovery-014-2"></span>
**Proposed evidence vector.**

```text
reconcile unavailable until remaining_retries=0 -> operation unknown
```

**Concrete evidence.** [artifact](../schemas/checkpoint.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-014-2).

### WF-RECOVERY-015 — A run with unresolved external work ends

<span id="explanation-wf-recovery-015"></span>
**Plain-language explanation.** A run with unresolved external work ends outcome_unknown unless it also preserves known completed value alongside unmet promises, which is represented as partially_completed with the unknown operations named. This explains [WF-RECOVERY-015](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-015).

<span id="example-wf-recovery-015"></span>
**Worked example.** Compare a run containing only one unknown write with a run that already produced a durable report before another write became unknown.

<span id="evidence-vector-wf-recovery-015-3"></span>
**Proposed evidence vector.**

```text
terminal matrix unknown-only|known-output-plus-unknown -> outcome_unknown|partially_completed
```

**Concrete evidence.** [artifact](../schemas/run-projection.schema.json), [artifact](../schemas/tool-outcome.schema.json), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-015-3).

### WF-RECOVERY-016 — Version 0 1 lets operators inspect unknown

<span id="explanation-wf-recovery-016"></span>
**Plain-language explanation.** Version 0.1 lets operators inspect unknown effects but provides no button that asserts success; a later resolution capability needs authenticated evidence and a new immutable event schema. This explains [WF-RECOVERY-016](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-016).

<span id="example-wf-recovery-016"></span>
**Worked example.** Attempt an operator command to mark an unknown issue creation succeeded and verify the command is unavailable or rejected without changing history.

<span id="evidence-vector-wf-recovery-016-3"></span>
**Proposed evidence vector.**

```text
wayfoundry runs mark-succeeded RUN OPERATION -> exit nonzero with unsupported_capability
```

**Concrete evidence.** [artifact](../../build/runtime-api.md), [artifact](../../operate/recovery.md), [proposed input output](REQUIREMENT_EVIDENCE.md#evidence-vector-wf-recovery-016-3).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
