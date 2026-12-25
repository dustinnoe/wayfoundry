---
title: Upgrading in Production
summary: Safe production upgrade runbook covering side-by-side major graph versions, active-run draining, manifest checks, SQLite/PostgreSQL backups, and CLI/SDK upgrades.
status: validated
audience: operators, maintainers, and release engineers
normative: false
requirements: ["WF-RECOVERY-008", "WF-RECOVERY-009", "WF-RECOVERY-010", "WF-MIGRATION-001", "WF-PERSIST-013"]
---

# Upgrading in Production

<div class="wf-prologue" markdown="1">

Upgrading a live workflow engine safely requires protecting in-flight and paused runs (`waiting_approval`, `suspended`, `queued`) while introducing new schemas, steps, or CLI/SDK releases.

After reading this guide, you will know:

- Which edits keep `graph_definition_digest` stable versus which edits require a side-by-side major version (`--major 2`).
- How to roll out a breaking workflow change without stranding paused `v1` runs.
- How to back up and verify `L2` SQLite (`runtime.db` + WAL + `artifacts/`) before deploying.
- How to upgrade the `wayfoundry` CLI and Go SDK module cleanly across releases.

</div>

!!! info "Explanatory, non-normative"
    This guide is a practical operational runbook. Official normative compatibility and migration rules live in [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-RECOVERY-008`–`011`, `WF-MIGRATION-001`–`008`) and [Versioning & Drain](../reference/versioning-and-drain.md).

---

## 1. Compatibility Rules: What Breaks In-Flight Runs?

Wayfoundry computes a per-graph `graph_definition_digest` and `graph_configuration_digest` for each workflow graph's transitive closure (its contracts, nodes, edges, prompt templates, child graphs, declared tools, and effective limits):

| Change Type | Digest Impact | Effect on Paused `L2`/`L3` Runs |
| --- | --- | --- |
| Inline comments, whitespace, Go doc comments | Unchanged | Resumes cleanly on the exact same `run_id`. |
| Handler-body-only logic edits in `nodes.go` (unchanged contracts, topology, scopes, and prompts) | Unchanged (`graph_definition_digest` hashes semantic structure, contracts, prompts, and bindings — not imperative Go body ASTs) | Resumes cleanly using the new handler code for remaining steps (already-completed steps do not re-execute; keep state/output semantics backward-compatible). |
| Adding a new `--major 2` graph, adding `v2`-only rules in `config/policies.yaml`, or editing an unrelated graph | Unchanged for `v1` | Paused `v1` runs resume, inspect, and export cleanly alongside `v2`. |
| Editing `config/policies.yaml` grants or approval rules that match `v1` | Changes `v1`'s `graph_configuration_digest` | `wayfoundry resume` fails closed with exit code `4` (`INCOMPATIBLE_DEFINITION`) and transitions paused `v1` runs to `suspended` so runs never resume silently under changed security rules. |
| Editing `v1` contracts, nodes, edges, prompts, or `limits` | Changes `graph_definition_digest` / `graph_configuration_digest` | `wayfoundry resume` fails closed with exit code `4` (`INCOMPATIBLE_DEFINITION`) and transitions the run to `suspended`. |

---

## 2. Zero-Downtime Rollout with Side-by-Side Major Versions

When changing a graph's `Input`, `State`, `Output`, step topology, or prompt semantics while runs may be paused in `waiting_approval` or `suspended`:

1. **Generate the next major version side by side** without modifying `v1`:

=== "Bash"

    ```bash
    wayfoundry generate graph orchestrator triage --major 2 --repo ./my-app
    ```

=== "PowerShell"

    ```powershell
    wayfoundry generate graph orchestrator triage --major 2 --repo ./my-app
    ```

2. **Implement and test `v2`**, then recompile and run the full release gate:

=== "Bash"

    ```bash
    go -C ./my-app test -v ./...
    wayfoundry compile --repo ./my-app --build-id release-2026-12-24
    wayfoundry check --repo ./my-app --release
    wayfoundry doctor --repo ./my-app
    ```

=== "PowerShell"

    ```powershell
    go -C ./my-app test -v ./...
    wayfoundry compile --repo ./my-app --build-id release-2026-12-24
    wayfoundry check --repo ./my-app --release
    wayfoundry doctor --repo ./my-app
    ```

3. **Route new callers to `v2`** while leaving `v1` compiled into the application so existing paused `v1` runs finish cleanly via `wayfoundry approvals approve --resume` or `wayfoundry resume`.
4. **Verify zero active `v1` runs remain** before retiring `v1`:

=== "Bash"

    ```bash
    wayfoundry runs list --repo ./my-app --graph acme/orchestrator/triage/v1 --active --format table
    ```

=== "PowerShell"

    ```powershell
    wayfoundry runs list --repo ./my-app --graph acme/orchestrator/triage/v1 --active --format table
    ```

5. **Export any compliance audit bundles** for `v1` runs (`wayfoundry export <RUN_ID> --out ./archive/<RUN_ID>.zip --include-artifacts`), remove any `v1`-only grants and approval rules from `config/policies.yaml` (note that `wayfoundry check --release` **fails with exit code `2` (`WF-SECURITY-002`)** if orphaned policies reference removed graph or tool IDs), then quarantine `v1` safely with `wayfoundry destroy app/orchestrators/triage/v1 --repo ./my-app --pretend` followed by `--yes` and `wayfoundry compile`.

---

## 3. Pre-Deploy Backup, Store Health, and Rollback

Before deploying a new binary or CLI release against an `L2` SQLite repository:

1. **Check store and manifest health:**

=== "Bash"

    ```bash
    wayfoundry doctor --repo ./my-app --environment production
    ```

=== "PowerShell"

    ```powershell
    wayfoundry doctor --repo ./my-app --environment production
    ```

`wayfoundry doctor` verifies configuration loading, secret reference availability, generated manifest freshness, and L2 SQLite `runtime.db` integrity (`PRAGMA quick_check`) and `schema_version` compatibility.

2. **Back up `runtime.db` (including `-wal` and `-shm`) and `var/wayfoundry/artifacts/` together** while no writer holds the L2 owner lock (or using SQLite's online backup API). Never restore an older `runtime.db` with a newer or partial `artifacts/` tree without verifying artifact SHA-256 digests.
3. **Never downgrade a store schema:** Wayfoundry enforces forward schema safety (`WF-MIGRATION-001`) and refuses to open a database whose `store_meta.schema_version` is newer than the binary supports (exiting with compatibility code `4`). To roll back across a store schema upgrade, restore your pre-upgrade backup.
4. **Recovering accidentally suspended (`INCOMPATIBLE_DEFINITION`) runs via rollback:** If an accidental edit to `config/policies.yaml` or a graph definition caused startup recovery to mark active runs `suspended` (`INCOMPATIBLE_DEFINITION`), roll back the accidental change, re-run `wayfoundry compile` (restoring the matching `graph_definition_digest` and `graph_configuration_digest`), and resume each suspended run cleanly with `wayfoundry resume <RUN_ID>` (or `wayfoundry approvals approve <APPROVAL_ID> --resume` if it was awaiting approval).

---

## 4. Upgrading the Wayfoundry CLI and Go SDK

When upgrading from one Wayfoundry release to another (for example, `v0.1.0-alpha.3` to `v1.0.0-beta.1`):

1. Review `CHANGELOG.md` and the GitHub Release notes for any scaffold or config changes.
2. Download and verify the new `wayfoundry` (and `wayfoundry-ui`) release archive against `checksums.txt`.
3. Update the Go SDK dependency in your application's `go.mod`:

=== "Bash"

    ```bash
    go -C ./my-app get github.com/dustinnoe/wayfoundry/wayfoundry@<NEW_TAG>
    go -C ./my-app mod tidy
    ```

=== "PowerShell"

    ```powershell
    go -C ./my-app get github.com/dustinnoe/wayfoundry/wayfoundry@<NEW_TAG>
    go -C ./my-app mod tidy
    ```

4. Recompile generated files and verify tests and release checks pass:

=== "Bash"

    ```bash
    wayfoundry compile --repo ./my-app
    go -C ./my-app test -v ./...
    wayfoundry check --repo ./my-app --release
    wayfoundry doctor --repo ./my-app
    ```

=== "PowerShell"

    ```powershell
    wayfoundry compile --repo ./my-app
    go -C ./my-app test -v ./...
    wayfoundry check --repo ./my-app --release
    wayfoundry doctor --repo ./my-app
    ```

5. Deploy the updated application binary. Existing compatible paused runs in `runtime.db` resume cleanly without re-executing completed steps.

---

## 5. Specification Reference and Next Steps

- **Normative specifications:** [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-RECOVERY-008`–`011`, `WF-MIGRATION-001`–`008`), [Versioning & Drain](../reference/versioning-and-drain.md).
- **Continue reading:** Learn how to run recurring unattended workflows in [Scheduled & Batch Workflows](scheduled-and-batch.md).
