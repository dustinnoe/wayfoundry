---
title: Scheduled & Batch Workflows
summary: Patterns for running recurring cron pipelines and multi-window batch jobs with idempotency keys, unattended trusted_waiver policies, and L2/L3 execution.
status: validated
audience: operators, security engineers, and backend developers
normative: false
requirements: ["WF-API-002", "WF-SECURITY-002", "WF-APPROVAL-002", "WF-PROFILE-005"]
---

# Scheduled & Batch Workflows

<div class="wf-prologue" markdown="1">

Wayfoundry focuses on deterministic, governed workflow execution rather than embedding a built-in cron daemon. Pairing an external scheduler (cron, systemd timers, Windows Task Scheduler, GitHub Actions, or Kubernetes `CronJob`) with Wayfoundry's idempotency keys and policy waivers gives you auditable, duplicate-free scheduled pipelines.

After reading this guide, you will know:

- How to trigger recurring windows safely using `--idempotency-key` and `--fixed-clock`.
- How to authorize unattended service writes with `decision: trusted_waiver` in `config/policies.yaml`.
- When to use `L2` synchronous/queued CLI runs versus `L3` PostgreSQL multi-worker draining (`wayfoundry worker`).
- How to archive verifiable offline audit bundles for each scheduled run.

</div>

!!! info "Explanatory, non-normative"
    This guide describes recommended scheduling and batch patterns. Official normative rules live in [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-API-002`, `WF-SECURITY-*`) and [Distributed Multi-Worker Execution (L3)](distributed-l3.md).

---

## 1. Deduplicating Scheduled Windows with `--idempotency-key`

!!! note "Pure/Model Graphs vs. Custom Go Tool Adapters"
    Use `wayfoundry run` directly for applications whose graphs use pure Go logic, built-in model providers, or adapter-free tools. If your application declares custom Go `type Adapter interface` tools (e.g., HTTP or database clients wired in `cmd/<app>/main.go` via `wayfoundrygen.Registry`), schedule your compiled application binary (`./bin/<app>`) passing the same `IdempotencyKey` and `Principal` to `rt.StartRun(...)`.

External schedulers occasionally fire twice for the same time window (retries, leader elections, or manual reruns). Pass a deterministic per-window `--idempotency-key` to `wayfoundry run` (or your compiled `cmd/<app>` binary) so duplicate triggers return the original `run_id` instead of starting duplicate work:

=== "Bash"

    ```bash
    WINDOW="2026-12-24T12:00:00Z"
    wayfoundry run secops/orchestrator/threat-hunt/v1 \
      --repo ./threat-hunt \
      --principal service:hunt-scheduler \
      --principal-class service \
      --idempotency-key "threat-hunt-${WINDOW}" \
      --input ./window-input.json \
      --wait
    ```

=== "PowerShell"

    ```powershell
    $window = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:00:00Z")
    .\wayfoundry.exe run secops/orchestrator/threat-hunt/v1 `
      --repo .\threat-hunt `
      --principal service:hunt-scheduler `
      --principal-class service `
      --idempotency-key "threat-hunt-$window" `
      --input .\window-input.json `
      --wait
    ```

- **Same key + same input:** Returns the existing run without creating a duplicate.
- **Same key + different input:** Fails closed with `IDEMPOTENCY_CONFLICT` (exit code `2`) so accidental payload mismatches never silently overwrite a window.

---

## 2. Unattended Service Writes with `decision: trusted_waiver`

By default, mutating tools (`write`, `communicate`, `destroy`) pause for human approval (`waiting_approval`). For narrowly scoped automated pipelines (such as writing a scheduled threat-hunt report), configure an explicit `trusted_waiver` rule in `config/policies.yaml` bound to a dedicated `service` principal class:

```yaml
schema_version: "0.1.0-alpha"
authorization:
  default: deny
  grants:
    - rule_id: scheduler_write_report
      principal_class: service
      graphs: [secops/task/publish-findings/v1]
      tools: [secops/tool/reports/write/v1]
      effects: [write]
      scopes: [reports:daily/*]
      environments: [production]
      actions: [invoke]
approval:
  default: required
  rules:
    - rule_id: scheduler_automated_report_waiver
      requester_principal_class: service
      graph: secops/task/publish-findings/v1
      tool: secops/tool/reports/write/v1
      effects: [write]
      scope: reports:daily/*
      environment: production
      action: invoke
      definition: current
      decision: trusted_waiver
      validity: 10m
      self_approval: false
```

Key rules for `trusted_waiver`:

- Omit `decider_principal_classes` and set `self_approval: false`.
- Keep the `scope` narrow (e.g., `reports:daily/*`) so only the intended target is waived while destructive or out-of-scope operations remain fail-closed.
- Human operator principals can continue using a separate `decision: authenticated_human` rule on the same graph.
- Every waived operation records `"approval": "waived"`, `"waiver_rule_id"`, and `"policy_digest"` on its `effect.started` event (and `waiver_rule_id` in `operations.json`) for end-to-end auditability.

---

## 3. Choosing Between `L2` Batch Runs and `L3` Workers

| Deployment Mode | How Batch Runs Execute | Best For |
| --- | --- | --- |
| **`L2` SQLite (single host)** | Run compiled Go binary (`cmd/<app>`) or `wayfoundry run --wait` from cron / Task Scheduler. For high-throughput multi-window batches, invoke your compiled Go binary (`runtime.Open` + loop of `StartRun`) to avoid per-invocation CLI compile overhead. | Single-host cron hunts, local CI pipelines, and scheduled reports. |
| **`L3` PostgreSQL (multi-worker)** | Enqueue runs without `--wait` (returning `status: queued` immediately) and run one or more `wayfoundry worker` processes to lease and execute queued runs concurrently. | High-volume fan-out batches, multi-host resilience, and horizontal scaling. |

Note that `wayfoundry worker` requires an `L3` PostgreSQL backend (`WF-PROFILE-005`) and exits with code `4` if invoked against an `L2` SQLite repository. On `L2`, runs submitted without `--wait` remain `queued` until executed via `wayfoundry resume <RUN_ID>` (or cancelled via `wayfoundry cancel <RUN_ID>`).

---

## 4. Auditing Scheduled Runs

Every scheduled execution records its caller principal, idempotency key, canonical event stream, and SHA-256-verified artifacts. Export a self-contained zip archive at the end of each batch window for long-term compliance storage:

=== "Bash"

    ```bash
    wayfoundry export <RUN_ID> \
      --repo ./threat-hunt \
      --out "./audit/hunt-${WINDOW}.zip" \
      --include-artifacts
    ```

=== "PowerShell"

    ```powershell
    wayfoundry export <RUN_ID> `
      --repo .\threat-hunt `
      --out ".\audit\hunt-$window.zip" `
      --include-artifacts
    ```

Inspect exported bundles offline at any time with `wayfoundry-ui serve --bundle ./audit/hunt-${WINDOW}.zip`.

---

## 5. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-API-002`, `WF-SECURITY-*`), [Distributed Multi-Worker Execution (L3)](distributed-l3.md).
- **Continue reading:** Plan safe live deployments in [Upgrading in Production](upgrading-in-production.md).
