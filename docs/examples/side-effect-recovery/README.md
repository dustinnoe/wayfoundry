---
title: Failure During External Side Effects
summary: Proof-point Scenario B demonstrating uncertain external outcomes after process crashes and how Wayfoundry's reconciliation and idempotency keys recover safely without unsafe duplicate mutations.
status: explained
audience: engineers and platform operators
normative: false
---

# Proof Point B: Failure During External Side Effects

<div class="wf-prologue" markdown="1">

A durable workflow engine cannot wrap an arbitrary third-party API and its own SQLite database inside one atomic transaction. If a worker process crashes **after** an external service commits a mutation but **before** Wayfoundry records the result locally, a naive retry would double-charge a customer or send duplicate messages.

This self-contained, zero-LLM tutorial (**Scenario B**) demonstrates how Wayfoundry makes that failure boundary explicit and safe using two governed tools in one readable `Task` graph (`payco/task/dispatch-payout/v1`):

- **`ledger/transfer` (`tool.Reconcile`)** — If execution crashes after the ledger commits, startup recovery invokes a read-only `Reconcile` lookup to establish the true external outcome **without re-running the write**.
- **`ledger/notify` (`tool.Idempotency`)** — If execution crashes after sending a receipt, recovery replays the request with the **exact same persisted `idempotency_key`** so the remote target deduplicates safely.

</div>

!!! info "Explanatory, non-normative"
    This tutorial demonstrates crash-resilient side effects and reusable targets in plain English. Official normative rules live in [Persistence and Recovery](../../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-EFFECT-*`, `WF-RECOVERY-*`), [Authoring API](../../reference/specification/AUTHORING_API.md), and [Application Conventions](../../reference/specification/APPLICATION_CONVENTIONS.md).

---

## 1. Clean Separation of Concerns

Notice that `app/tasks/dispatch_payout/v1/graph.go` stays strictly structural — no retry loops, backoff math, or crash-recovery branches leak into the workflow graph:

```go
var Graph = flow.Task[Input, State, Output](
	flow.Uses(transfertool.V1, notifytool.V1),
	flow.Chain(SubmitTransfer, SendReceipt, flow.Finish(ConfirmPayout)),
)
```

Instead, external-system capabilities and reliability contracts are declared cleanly once on a shared target profile and specialized per tool:

- `app/targets/ledger/target.go` defines the shared PayCo Ledger target (`tool.StrongConsistency()`, `tool.SupportsIdempotencyKeys(tool.Retention(24*time.Hour))`).
- `app/tools/ledger/transfer/v1/tool.go` reuses `ledger.Target`, inherits `StrongConsistency()`, overrides `tool.NoIdempotencyKeys()`, and binds `tool.VerifyWith(Reconcile)`.
- `app/tools/ledger/notify/v1/tool.go` reuses `ledger.Target`, inherits 24-hour idempotency key retention, overrides `tool.EventualConsistency(15*time.Second, tool.MaxProbes(3))`, and binds `tool.IdempotencyKey(...)`.
- `config/policies.yaml` grants scoped `write` authority strictly to `account:acme/treasury`.

---

## 2. Step 1: Compile and Check

From the repository root:

=== "Bash"

    ```bash
    ./wayfoundry compile --repo docs/examples/side-effect-recovery
    ./wayfoundry check --repo docs/examples/side-effect-recovery
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe compile --repo docs/examples/side-effect-recovery
    .\wayfoundry.exe check --repo docs/examples/side-effect-recovery
    ```

---

## 3. Step 2: Run the Crash-Recovery Proof Tests

Execute the L2 SQLite fault-injection tests, which inject a process crash right at `after_adapter_before_commit` (after the external system has already mutated, before Wayfoundry persists the outcome):

=== "Bash"

    ```bash
    go -C docs/examples/side-effect-recovery test -v ./...
    ```

=== "PowerShell"

    ```powershell
    go -C docs/examples/side-effect-recovery test -v ./...
    ```

Observe both verified guarantees:

1. **`TestScenarioB_CrashAfterExternalTransferReconcilesWithoutDuplicate`**
   - Process 1 posts `PAY-CRASH-01` to the external ledger, then crashes before local commit.
   - Process 2 restarts, runs read-only `Reconcile()`, observes `LEDGER-PAY-CRASH-01-1` already settled, and completes the workflow with **`1` unique transfer, `1` write call, and `1` reconciliation** — zero duplicate writes.
2. **`TestScenarioB_CrashAfterNotifyDeduplicatesByIdempotencyKey`**
   - Process 1 completes the transfer, sends the receipt, and crashes right before committing the receipt outcome.
   - Process 2 resumes **without re-running the transfer**, replays the receipt with the identical persisted `idempotency_key`, and finishes with **`1` unique receipt across `2` idempotent attempts**.

---

## 4. Step 3: Run from the CLI & Export an Offline Bundle

You can also run the task graph directly from the CLI and export its canonical execution bundle for offline inspection in `wayfoundry-ui`:

=== "Bash"

    ```bash
    ./wayfoundry run payco/task/dispatch-payout/v1 \
      --repo docs/examples/side-effect-recovery \
      --input input.json \
      --wait

    ./wayfoundry export <RUN_ID> \
      --repo docs/examples/side-effect-recovery \
      --out ./payout-bundle.zip

    ./wayfoundry-ui/wayfoundry-ui serve --bundle ./payout-bundle.zip
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry.exe run payco/task/dispatch-payout/v1 `
      --repo docs/examples/side-effect-recovery `
      --input input.json `
      --wait

    .\wayfoundry.exe export <RUN_ID> `
      --repo docs/examples/side-effect-recovery `
      --out .\payout-bundle.zip

    .\wayfoundry-ui\wayfoundry-ui.exe serve --bundle .\payout-bundle.zip
    ```

Open `http://127.0.0.1:8080` to inspect the graph topology, the **Approvals & Effects** panel (showing `reconcile` and `idempotency_key` policies and scopes), and every expandable governance event in the timeline.
