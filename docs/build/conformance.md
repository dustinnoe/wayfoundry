---
title: Testing & Conformance
summary: How Wayfoundry verifies applications and runtime builds through release gates, negative testing, L1/L2 durability proofs, and crash fault injection.
status: validated
audience: runtime implementers, adapter authors, reviewers, and deployers
normative: false
requirements: ["WF-CONFORMANCE-001", "WF-CONFORMANCE-002", "WF-CONFORMANCE-004", "WF-CONFORMANCE-008", "WF-CONFORMANCE-009", "WF-CONFORMANCE-010"]
---

# Testing & Conformance

<div class="wf-prologue" markdown="1">

This guide explains how Wayfoundry proves that an application — and the runtime + storage setup executing it — actually upholds the guarantees in the specification, rather than merely working on a single happy-path demo.

After reading this guide, you will know:

- How to test graphs, tools, and golden manifest snapshots during everyday development.
- What `wayfoundry check --release` and `wayfoundry conformance` verify before shipping.
- The exact difference between an **`L1`** conformance claim and an **`L2`** conformance claim.
- Why negative tests and crash fault injection at every durable commit boundary are mandatory for durability proof.
- What blocks or invalidates a conformance claim.

</div>

!!! info "Explanatory, non-normative"
    This guide explains testing and conformance in plain English. Official normative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-CONFORMANCE-*`), [Core Compatibility Matrix](../reference/specification/CORE_COMPATIBILITY_MATRIX.md), [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-FAULT-*`, `WF-PROFILE-*`), and the [Conformance Overview](../reference/conformance/index.md).

---

## 1. Everyday Testing vs. Runtime Conformance

Wayfoundry distinguishes two complementary layers of verification:

1. **Application tests (for workflow authors):** Your `graph_test.go`, `tool_test.go`, golden manifest checks, and `wayfoundry check --release` verify that *your* graphs, contracts, routes, tools, and committed `internal/wayfoundrygen/` files are complete and up to date.
2. **Runtime conformance (for runtime builds and deployments):** Proves that a specific Go binary, toolchain patch level, configuration digest, and storage backend uphold every normative `WF-*` requirement across happy paths, deliberate rule violations, and injected crashes.

Reliability is a property of the **whole deployed system** — a bug-free scheduler paired with a misconfigured SQLite store or stale generated registry cannot honestly promise crash recovery.

---

## 2. Two Claimable Durability Levels (`L1` and `L2`)

Version `0.1.0-alpha` defines two single-node conformance levels:

| Level | Storage Pair | What It Proves | What It Never Claims |
| --- | --- | --- | --- |
| **`L1`** (in-memory) | Built-in process-local memory store | Static compilation, contract validation, graph category isolation, policy & approval gates while alive, deterministic scheduling, safe errors, and inspection. | Crash recovery or cross-restart persistence (all runs vanish on exit). |
| **`L2`** (restart-recoverable) | Local SQLite (WAL mode) + local staged artifact filesystem | Everything in `L1`, **plus** single-process restart recovery, owner epoch fencing, staged artifact integrity, and crash-fault survival at every named commit boundary. | Multi-active distributed clustering (not part of single-node `0.1`). |

A deployment publishes a **capability statement** declaring the exact profile identity, Go version, pinned core commit, schema versions, `definition_digest`, `configuration_digest`, adapter topology, and durability level actually verified.

---

## 3. Running Release and Conformance Checks

### 3.1 Verify Your Application Before Shipping

Run your Go unit tests alongside Wayfoundry's release check:

=== "Bash"

    ```bash
    go test -v ./...
    wayfoundry check --release
    wayfoundry conformance
    ```

=== "PowerShell"

    ```powershell
    go test -v ./...
    wayfoundry check --release
    wayfoundry conformance
    ```

For deterministic unit tests in `graph_test.go` and `tool_test.go`, use `github.com/dustinnoe/wayfoundry/wayfoundry/flowtest`:

```go
// Unit-test a graph step with deterministic clock, tool stubs, and artifacts:
ctx := flowtest.NewNodeContext(
	flowtest.WithFixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
	flowtest.WithToolStub(mytool.V1, func(in mytool.Input) tool.Outcome[mytool.Output] {
		return tool.OK(mytool.Output{Result: in.Query})
	}),
)

// Unit-test an adapter-backed tool directly with a fake adapter:
tctx := flowtest.NewToolContext(flowtest.WithAdapter(&fakeAdapter{}))
```

`wayfoundry check --release` runs a strict release gate:

- Compiles your application statically offline and confirms zero errors (promoting semantic warnings to blocking errors in release mode).
- Regenerates `internal/wayfoundrygen/` in memory and verifies every committed generated file matches byte-for-byte (exit code `4` if stale).
- Verifies that required `graph_test.go` and `tool_test.go` files exist and are not skipped, golden snapshots in `testdata/wayfoundry/golden/` are fresh, and no development-only placeholder scopes (`{replace_me}`) remain.

### 3.2 Deterministic Independent Compilation

Compiling identical normalized source and configuration in two separate clean directories produces byte-identical `manifest.gen.json` and identical `definition_digest` hashes — local filesystem walk order or timestamps never influence compiled output.

---

## 4. Negative Testing and Crash Fault Injection

A happy-path demo proves very little about safety. Full conformance exercises two harder classes of tests:

1. **Negative (deliberate-failure) tests:** Mutating valid applications to verify that the compiler and runtime reject forbidden Context Graph writes, dangling edges, missing router defaults, unbounded loops, stale resumes, secret-redaction leaks, and out-of-order parallel completions.
2. **Durable-boundary fault injection (required for `L2`):** Intentionally killing the process **both immediately before and immediately after** every durable commit boundary:
   - Run start intent append & event commit
   - Node completion & checkpoint commit
   - Ready-work queue update
   - Staged artifact write & hash verification
   - Approval proposal & decision commit
   - External effect start & acknowledgement handling

Each crash test restarts from the actual SQLite database, WAL files, and artifact directory, runs recovery **twice** to prove idempotency, and checks history, state, counters, and stable operation/approval IDs.

---

## 5. What Blocks or Invalidates a Conformance Claim?

A conformance claim is blocked — or automatically invalidated — if:

- Any normative requirement lacks an acceptance or failure test scenario.
- Committed generated files in `internal/wayfoundrygen/` drifted out of sync with Go source or config.
- Any `L2` storage setup fails SQLite busy/rollback, corruption, owner epoch fencing, or staged artifact integrity tests.
- Evidence comes from a different build, configuration digest, Go toolchain, or adapter set than the deployment making the claim.
- A single-node `0.1` deployment attempts to claim multi-active distributed scheduling.

---

## 6. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-CONFORMANCE-*`), [Core Compatibility Matrix](../reference/specification/CORE_COMPATIBILITY_MATRIX.md), and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-FAULT-*`, `WF-PROFILE-*`).
- **Conformance artifacts:** [Conformance Overview](../reference/conformance/index.md), [Requirement Coverage Matrix](../reference/conformance/COVERAGE_MATRIX.md), [Requirement Evidence Catalog](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-conformance), and [Requirement Assertion Catalog](../reference/conformance/REQUIREMENT_CASES.md).
- **Continue reading:** Move to the **Running & Operating** guides starting with [Effects, Policies, and Approvals](../operate/effects-and-approvals.md).
