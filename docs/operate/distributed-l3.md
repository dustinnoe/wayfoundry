---
title: Distributed Multi-Worker Execution (L3)
summary: Operating WayFoundry across multiple concurrent workers backed by PostgreSQL with per-run leases, heartbeats, owner_epoch fencing, and offline inspection exports.
status: validated
audience: deployers and operators
normative: false
---

# Distributed Multi-Worker Execution (`L3`)

<div class="wf-prologue" markdown="1">

This guide explains how to operate Wayfoundry `L3` across multiple concurrent workers backed by PostgreSQL while preserving action-bound approvals, effect idempotency, branch-level checkpoints, and split-brain fencing.

After reading this guide, you will know:

- How `L3` per-run leases, background heartbeats, and monotonic `owner_epoch` fencing prevent split-brain execution across multiple workers.
- How to configure PostgreSQL metadata and content-addressed artifact storage using opaque `secret://env/...` DSN references.
- How to launch worker replicas with `wayfoundry worker` or the embedded `Runtime.RunWorker` API.
- How approvals, crash recovery, and offline `wayfoundry export` audit bundles work in a multi-worker deployment.

</div>

!!! info "Explanatory, non-normative"
    This guide explains `L3` distributed operation in plain English. Official normative persistence and recovery rules live in [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) and the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md).

---

## 1. How `L3` Works

| Guarantee | Single-Node `L2` (SQLite) | Multi-Worker `L3` (PostgreSQL) |
| --- | --- | --- |
| **Writer coordination** | OS advisory lock + store-wide `owner_epoch` | Per-run row leases (`lease_owner`, `lease_expires_at`) + per-run monotonic `owner_epoch` |
| **Work claiming** | Single active process | Multiple concurrent workers claiming via `SELECT ... FOR UPDATE SKIP LOCKED` |
| **Split-brain fencing** | Exclusive file lock + epoch check | Background lease heartbeats + transactional `owner_epoch` check on every mutation; stale workers receive `ErrStaleOwnerEpoch` and cancel immediately |
| **Crash recovery** | Cluster-wide `RecoverAll` at startup | Per-run recovery triggered automatically when a live worker claims an expired `running` lease |
| **Artifact storage** | Local content-addressed filesystem | Content-addressed PostgreSQL `artifact_blobs` table (default, zero extra infrastructure) or shared `filesystem` |

## 2. Configure `L3` in `config/application.yaml` (or `config/environments/production.yaml`)

Credentials must always use an opaque `secret://env/<VAR>` reference (`WF-CONFIG-004`). Plaintext PostgreSQL connection strings in YAML are rejected at load time.

```yaml
schema_version: "0.1.0-alpha"
application_id: acme
runtime_spec_version: "0.1.0-alpha"
durability: L3
storage:
  metadata:
    kind: postgres
    dsn_secret: secret://env/WAYFOUNDRY_POSTGRES_DSN
    schema: public
    max_open_conns: 16
    lease_ttl: 30s
    heartbeat_interval: 10s
    poll_interval: 500ms
  artifacts:
    kind: postgres
```

### Lease & Heartbeat Tuning

- `lease_ttl` (default `30s`): How long a worker owns a claimed run without renewing before another worker may take over and recover it.
- `heartbeat_interval` (default `lease_ttl / 3`, must be strictly less than `lease_ttl`): How often an active worker extends `lease_expires_at`. If a renewal detects `ErrStaleOwnerEpoch`, the worker cancels its in-flight run context immediately.
- `poll_interval` (default `500ms`): Delay between empty `ClaimNextRun` polls.

## 3. Run Multiple Workers

Export the PostgreSQL DSN in each worker process environment and start one or more worker replicas:

=== "Bash"

    ```bash
    export WAYFOUNDRY_POSTGRES_DSN="postgres://wayfoundry:secret@db.internal:5432/wayfoundry?sslmode=require"

    # Start worker replicas (CLI or your compiled service binary calling rt.RunWorker)
    wayfoundry worker --repo . --environment production --worker-id worker-a --concurrency 4
    wayfoundry worker --repo . --environment production --worker-id worker-b --concurrency 4
    ```

=== "PowerShell"

    ```powershell
    $env:WAYFOUNDRY_POSTGRES_DSN = "postgres://wayfoundry:secret@db.internal:5432/wayfoundry?sslmode=require"

    # Start worker replicas (CLI or your compiled service binary calling rt.RunWorker)
    wayfoundry worker --repo . --environment production --worker-id worker-a --concurrency 4
    wayfoundry worker --repo . --environment production --worker-id worker-b --concurrency 4
    ```

In Go services using the embedded runtime API:

```go
rt, err := runtime.Open(runtime.OpenOptions{
    RepoRoot:    repoRoot,
    Environment: "production",
    WorkerID:    os.Getenv("POD_NAME"),
    Registry:    reg,
})
if err != nil {
    log.Fatal(err)
}
defer rt.Shutdown(context.Background())

if err := rt.RunWorker(ctx, runtime.WorkerOptions{MaxConcurrentRuns: 4}); err != nil && !errors.Is(err, context.Canceled) {
    log.Fatal(err)
}
```

## 4. Approvals & Asynchronous Execution Across Workers

- `StartRun(..., Wait: false)` persists the run as `queued` and returns immediately; any available worker claims and executes it.
- When a run pauses in `waiting_approval`, the executing worker commits its checkpoint (including any settled `Parallel` / `Collection` branches) and releases its lease.
- Any API node can accept `DecideApproval(..., ResumeNow: false)`: the approval CAS commits atomically and re-queues the run (`waiting_approval -> queued`) so any worker in the fleet claims and completes it.

## 5. Offline Inspection & Audit Export

`wayfoundry export` opens the `L3` PostgreSQL store strictly read-only and produces a portable, self-contained bundle that can be inspected offline with `wayfoundry-ui --bundle`:

=== "Bash"

    ```bash
    wayfoundry export <RUN_ID> --repo . --environment production --out ./audit-run.zip
    wayfoundry-ui serve --bundle ./audit-run.zip
    ```

=== "PowerShell"

    ```powershell
    wayfoundry export <RUN_ID> --repo . --environment production --out .\audit-run.zip
    wayfoundry-ui serve --bundle .\audit-run.zip
    ```
