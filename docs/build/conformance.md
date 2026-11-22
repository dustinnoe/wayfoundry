---
title: Conformance
summary: How an implementation proves the behavior and durability level it actually provides.
status: validated
audience: runtime implementers, adapter authors, reviewers, and deployers
normative: false
requirements: ["WF-CONFORMANCE-001", "WF-CONFORMANCE-002", "WF-CONFORMANCE-004", "WF-CONFORMANCE-008", "WF-CONFORMANCE-009", "WF-CONFORMANCE-010"]
---

# Conformance

> **Explanatory, non-normative.** Wayfoundry is a proposed, unimplemented design. The specification and machine-readable scenario catalog govern conformance; this page explains how to use them.

## What is it?

Conformance is evidence that a particular Wayfoundry build, configuration, adapter set, and deployment topology behaves as the specification says. It is more specific than “uses Wayfoundry” and more demanding than validating a few JavaScript Object Notation (JSON) files.

Wayfoundry defines two claimable levels in this draft. L1 is process-local: its fixed in-memory metadata and artifact backends disappear when the process exits. L2 is restart-recoverable: its paired metadata and artifact stores preserve the durable boundaries needed for compatible recovery. L3 distributed execution is future work and has no claim in version 0.1.

## Why does it exist?

Durability depends on the real system, not only the runtime package. A correct scheduler paired with an unsafe adapter, a different storage topology, or an untested deployment cannot inherit a recovery claim. Conformance makes the evidence follow the exact build and environment that earned it.

It also keeps compact conventions honest. Positive scenarios show supported behavior, while negative and fault-injection scenarios prove that forbidden or ambiguous cases fail closed.

## What do I write or configure?

The deployment declares its actual profile, runtime and core versions, build and configuration digests, adapter identities, storage class, and supported capabilities. The proposed release command is:

```text
wayfoundry check --release
```

That check compiles the application, validates schemas and fixtures, runs affected positive and negative scenarios, detects generated drift, and produces evidence tied to the tested build. L2 additionally uses **fault injection**—deliberately interrupting the process or a durable operation at a named boundary—to run the required process-death, lost-acknowledgement, ownership, checkpoint, artifact-ordering, and storage-identity tests against the configured persistence topology.

When a graph, tool, contract, policy, adapter, compiler rule, or persistence behavior changes, the release evidence includes the scenarios for every affected boundary. The scenario catalog supplies stable scenario identifiers and requirement references so automation can select and report them consistently.

## What does Wayfoundry guarantee?

A valid claim identifies what was tested, at which level, with which immutable inputs, and in which **environment class**, the declared kind of operational setting whose relevant storage and execution properties match the tested deployment. Evidence from another build or materially different configuration does not silently carry forward. A narrower deployment can report fewer capabilities, but configuration cannot expand the compiled application or claim a stronger durability level.

L1 evidence covers deterministic compilation and execution within one process, contracts, category restrictions, effects, approvals while the process lives, inspection, and safe failures. It does not claim recovery after process exit. L2 evidence adds restart recovery and the specified durable-boundary fault tests. The draft rejects an L3 claim because it has no lease, fencing, queue, multi-worker, and distributed fault-injection contract.

## What can fail?

- A requirement can lack a positive, negative, or failure scenario.
- A fixture can fail its schema or cross-record semantic checks.
- Generated code, manifests, schemas, or digests can drift from source.
- A declared capability can be absent from the tested deployment.
- L2 storage can fail identity, atomicity, encryption, ownership, or process-death tests.
- Evidence can name a different build, configuration, adapter, or topology from the deployment being claimed.
- A change can affect an architecture boundary without running its required scenarios.
- A deployment can attempt to claim L3 even though version 0.1 does not specify or test it.

Any of these conditions blocks the affected claim. Passing a smaller level remains possible only when that level's own evidence is complete.

## Where is it specified?

- [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-CONFORMANCE-*` defines claims, evidence, release checks, and change impact.
- [Core compatibility matrix](../reference/specification/CORE_COMPATIBILITY_MATRIX.md) maps the pinned harness architecture to Wayfoundry requirements and scenarios.
- [Conformance reference](../reference/conformance/index.md) links the scenario catalog, matrices, fixture registry, golden source, and review record.
- [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): `WF-FAULT-*`, `WF-PROFILE-*`, and the L2 fault boundaries.

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-CONFORMANCE-001 — A release declares the exact runtime Go

<span id="explanation-wf-conformance-001"></span>
**Plain-language explanation.** A release declares the exact runtime, Go patch, pinned core, supported data schemas, and durability profiles it actually supports. Consumers do not infer compatibility from a binary name alone. This explains [WF-CONFORMANCE-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-001).

<span id="example-wf-conformance-001"></span>
**Worked example.** The build-info response names WAYFOUNDRY-RUNTIME 0.1.0-draft, Go 1.27 patch level, core version and commit, schema versions, and L1 or L2 claims.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/release-build-info.json` (implementation gate).

#### WF-CONFORMANCE-002 — The conformance suite exercises supported applications and

<span id="explanation-wf-conformance-002"></span>
**Plain-language explanation.** The conformance suite exercises supported applications and deliberate failures across graph shape, category boundaries, contracts, policy, effects, recovery, redaction, inspection, and determinism. A happy-path demo is not sufficient. This explains [WF-CONFORMANCE-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-002).

<span id="example-wf-conformance-002"></span>
**Worked example.** Issue triage is the positive golden application, while mutations cover forbidden Context writes, dangling edges, stale resumes, redaction leaks, and randomized completion order.

**Concrete evidence.** [artifact](../reference/conformance/SCENARIO_CATALOG.json), [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-CONFORMANCE-003 — Compiling identical normalized source and configuration in

<span id="explanation-wf-conformance-003"></span>
**Plain-language explanation.** Compiling identical normalized source and configuration in independent clean environments yields identical canonical manifest bytes and definition digest. Local discovery order and machine state cannot affect output. This explains [WF-CONFORMANCE-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-003).

<span id="example-wf-conformance-003"></span>
**Worked example.** Two clean compilations of the issue-triage source compare manifest.json byte for byte and obtain the same definition digest despite different temporary directories.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/foundation/independent-compilation.json` (implementation gate).

#### WF-CONFORMANCE-004 — Durability evidence injects failure at every named

<span id="explanation-wf-conformance-004"></span>
**Plain-language explanation.** Durability evidence injects failure at every named commit and crash boundary, not only a few representative points. Recovery behavior must remain correct at each boundary the persistence design exposes. This explains [WF-CONFORMANCE-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-004).

<span id="example-wf-conformance-004"></span>
**Worked example.** The suite kills the process before and after intent append, event commit, checkpoint commit, ready-work update, effect start, and acknowledgement handling.

**Concrete evidence.** [artifact](../reference/specification/PERSISTENCE_AND_RECOVERY.md), planned fixture `docs/reference/conformance/cases/foundation/durable-boundary-fault-matrix.json` (implementation gate).

#### WF-CONFORMANCE-005 — A build runs only artifacts compatible with

<span id="explanation-wf-conformance-005"></span>
**Plain-language explanation.** A build runs only artifacts compatible with its schema readers, runtime profile, core commit, generated registry, and resolved contracts. Any unsupported or mismatched pin stops before execution. This explains [WF-CONFORMANCE-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-005).

<span id="example-wf-conformance-005"></span>
**Worked example.** Changing the golden manifest contract digest while leaving the registry schema unchanged causes startup refusal, even when the graph topology still parses.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/foundation/unsupported-build-pin.json` (implementation gate).

#### WF-CONFORMANCE-006 — Minor runtime releases may learn backward-compatible readers

<span id="explanation-wf-conformance-006"></span>
**Plain-language explanation.** Minor runtime releases may learn backward-compatible readers and optional capabilities, but existing manifest, event, checkpoint, approval, and operation bytes keep their original meaning and cannot be silently reinterpreted. This explains [WF-CONFORMANCE-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-006).

<span id="example-wf-conformance-006"></span>
**Worked example.** A minor reader may accept a new optional extension location. It cannot change approval.decided from a final decision into a provisional request.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/minor-release-semantics.json` (implementation gate).

#### WF-CONFORMANCE-007 — Generated Go and schemas are committed build

<span id="explanation-wf-conformance-007"></span>
**Plain-language explanation.** Generated Go and schemas are committed build artifacts. The check command regenerates in memory and fails on any difference, preventing stale source-derived output from reaching release. This explains [WF-CONFORMANCE-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-007).

<span id="example-wf-conformance-007"></span>
**Worked example.** Editing graph.go without updating registry.gen.go makes wayfoundry check fail and print the stale generated paths without rewriting them.

<span id="evidence-vector-wf-conformance-007-2"></span>
**Proposed evidence vector.**

```text
wayfoundry check --release -> exit 4 when committed generated output is stale
```

**Concrete evidence.** [artifact](../examples/issue-triage/source/internal/wayfoundrygen/registry.gen.go), [proposed input output](conformance.md#evidence-vector-wf-conformance-007-2).

#### WF-CONFORMANCE-008 — Each deployed instance publishes what its configured

<span id="explanation-wf-conformance-008"></span>
**Plain-language explanation.** Each deployed instance publishes what its configured stores and adapters actually provide, with exact profile, durability, bindings, digests, toolchain, and unsupported capabilities. Framework potential is not a deployment claim. This explains [WF-CONFORMANCE-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-008).

<span id="example-wf-conformance-008"></span>
**Worked example.** A local L1 deployment names memory stores and its exact generated binding keys; it cannot advertise PostgreSQL recovery merely because the runtime has an adapter package.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/deployment-capability-statement.json` (implementation gate).

#### WF-CONFORMANCE-009 — A safety or durability claim points to

<span id="explanation-wf-conformance-009"></span>
**Plain-language explanation.** A safety or durability claim points to immutable test results, fault cases, build provenance, schema and manifest versions, configuration digest, adapter topology, and environment class. Material changes require fresh evidence. This explains [WF-CONFORMANCE-009](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-009).

<span id="example-wf-conformance-009"></span>
**Worked example.** Replacing SQLite with PostgreSQL invalidates the previous L2 evidence bundle until the same boundary and fault scenarios pass on the new adapter topology.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/conformance-evidence-bundle.json` (implementation gate).

#### WF-CONFORMANCE-010 — Changes to contracts capabilities effects policy replay

<span id="explanation-wf-conformance-010"></span>
**Plain-language explanation.** Changes to contracts, capabilities, effects, policy, replay, recovery, or terminal behavior carry focused tests for every affected allowed and denied path and relevant outcome or crash window. Release checking treats missing tests as an incomplete change. This explains [WF-CONFORMANCE-010](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-010).

<span id="example-wf-conformance-010"></span>
**Worked example.** Adding reconciliation to create-issue includes contract tests, authorization allow and deny cases, success, failure, unknown, retry, and death-after-commit scenarios before the changed runtime is released.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/foundation/change-impact-test-plan.json` (implementation gate).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
