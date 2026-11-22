---
title: Proposed issue-triage source fixture
summary: A non-executable canonical source tree paired with the issue-triage manifest and run fixtures.
status: explained
audience: runtime implementers and graph authors
normative: false
requirements: ["WF-CONVENTION-004", "WF-CONVENTION-007", "WF-FILE-001", "WF-FILE-011", "WF-DSL-003", "WF-AUTHOR-069", "WF-GENERATOR-007", "WF-MANIFEST-018"]
---

# Proposed issue-triage source fixture

> **Explanatory, non-normative.** This golden source illustrates the governing specifications; it does not add requirements. The runtime and public packages are proposed and not yet implemented.

Status: **proposed and unimplemented**. This tree is an inspectable source/manifest pairing, not a Go module and not compilable runtime code. Package imports are deliberately omitted so the example does not choose a module path before the Wayfoundry repository implements and versions `flow`, `tool`, `storage`, runtime support, and generated bindings. This applies to `cmd/issue-triage/main.go` as well as the semantic application packages.

The conventional layout supplies all meaning needed to derive the stable IDs in `../fixtures/manifest.json`:

- `app/orchestrators/issue_triage/v1/` → `acme/orchestrator/issue-triage/v1`
- `app/contexts/evidence_search/v1/` → `acme/context/evidence-search/v1`
- `app/tasks/resolve_issue/v1/` → `acme/task/resolve-issue/v1`
- `app/tools/search/{code,docs}/v1/` and `app/tools/issues/create/v1/` → the corresponding tool IDs

The example exercises a parallel pure/read group, deterministic join, configured model profile, switch branch, authenticated approval, idempotent write, artifact commit, structured failure, and resume from a definition-pinned checkpoint. The completed golden path is in [`../fixtures/events.json`](../fixtures/events.json); failure, unknown-outcome, stale-resume, and incompatible-definition paths are defined in the [conformance scenario catalog](../../../reference/conformance/SCENARIO_CATALOG.json).

The illustrative compiler output is pinned by `definition_digest`, `source_digest`, `prompt_digest`, `configuration_digest`, and `build_id` in the [paired manifest](../fixtures/manifest.json). Those values are generated output, not hand-authored configuration. Changing source, prompts, or configuration requires regenerating the manifest and fixtures rather than editing generated output by hand.

The authored declaration files use only the closed `flow` and `tool` vocabulary. Graph and tool IDs never appear in authored application source: the compiler derives them from `config/application.yaml` and the semantic path, then embeds them in generated binding and registry files. Each handler has its own `node_<name>.go`, the model prompt is adjacent to its model handler, and the only configuration roots are `application.yaml`, `models.yaml`, `policies.yaml`, and an optional environment overlay.

Each non-pure tool owns one narrow `Adapter` interface beside its contract. Matching concrete tool implementations are visible under `internal/adapters/<namespace>/<name>/v1/`, and the model implementation is under `internal/modelproviders/configured_provider/`. Configuration keys use the exact semantic tool suffix (`issues/create/v1`, `search/code/v1`, or `search/docs/v1`) or provider key (`configured_provider`); there is no free-form implementation selector. `cmd/issue-triage/main.go` resolves the generated build-pinned `BindingConfig`, passes each exact immutable record to its key-specific typed factory, and supplies only the opaque resulting receipts to `Registry`. These files remain illustrative and omit imports for the same module-namespace reason as the graph files; their package paths and structural interface assertions show the intended compile-time binding without service location, `init`, reflection, or graph access to provider clients.
