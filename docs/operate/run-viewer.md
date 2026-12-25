---
title: Interactive Run Viewer (WayFoundry-UI)
summary: Inspect compiled Wayfoundry graphs and recorded multi-graph runs in your browser using WayFoundry-UI, a standalone offline binary driven purely by canonical manifest, event, and projection JSON files.
status: validated
audience: operator
normative: false
requirements: ["WF-MANIFEST-016", "WF-MANIFEST-018", "WF-EVENT-013", "WF-INSPECT-001", "WF-INSPECT-002", "WF-INSPECT-003", "WF-INSPECT-004", "WF-VISUAL-001", "WF-VISUAL-002", "WF-VISUAL-003", "WF-VISUAL-004", "WF-VISUAL-006", "WF-VISUAL-007"]
---

# Interactive Run Viewer (WayFoundry-UI)

<div class="wf-prologue" markdown="1">

**WayFoundry-UI** (`wayfoundry-ui/` in this monorepo) is the standalone inspection interface for Wayfoundry graphs and graph runs. It builds and ships independently of the Wayfoundry compiler and runtime as a single Go binary with an embedded web interface, rendering complete multi-graph runs purely from canonical JSON files without executing application source.

After reading this guide, you will know:

- How to build and launch `wayfoundry-ui` against either its built-in Issue Triage demo bundle or your own exported JSON run bundle.
- Which canonical JSON files connect `wayfoundry` (producer) and `wayfoundry-ui` (consumer).
- How WayFoundry-UI independently verifies a run projection against the raw event journal before drawing a single node.
- Why the viewer runs 100% offline and what happens if a fixture or run bundle is corrupted or inconsistent.

</div>

!!! info "Explanatory, non-normative"
    This guide explains WayFoundry-UI and its visual inspection model. Official normative rules live in [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-MANIFEST-016`, `WF-MANIFEST-018`, `WF-EVENT-013`, `WF-INSPECT-001`–`004`, `WF-VISUAL-001`–`004`, `WF-VISUAL-006`, `WF-VISUAL-007`).

---

## 1. Launch WayFoundry-UI Locally

Because `wayfoundry-ui/` is an independent Go module with zero Go dependency on `wayfoundry/`, you can build and run it directly on its own:

=== "Bash"

    ```bash
    cd wayfoundry-ui
    go build -o wayfoundry-ui ./cmd/wayfoundry-ui
    ./wayfoundry-ui serve --demo
    ```

=== "PowerShell"

    ```powershell
    cd wayfoundry-ui
    go build -o wayfoundry-ui.exe ./cmd/wayfoundry-ui
    .\wayfoundry-ui.exe serve --demo
    ```

Then open `http://127.0.0.1:8080` in your browser.

In `--demo` mode, WayFoundry-UI serves an embedded recorded run from the [End-to-End Issue Triage](../examples/issue-triage/README.md) application (Orchestrator, Context Graph, Task Graph, parallel read tools, and a pending human approval gate). Click any graph, node, router, child call, or timeline event to inspect its Go source location, attempts, tool effects, approval status, and safe-failure rendering.

To inspect a live Wayfoundry `L2` SQLite database directly (opened strictly read-only with `?mode=ro` and `PRAGMA query_only = ON`), pass `--repo` or `--db`:

=== "Bash"

    ```bash
    ./wayfoundry-ui serve --repo ../docs/examples/issue-triage
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry-ui.exe serve --repo ..\docs\examples\issue-triage
    ```

While the UI is running, you can **drag and drop** any downloaded run bundle (`.zip`, `.tar.gz`, `.tgz`, unzipped bundle folder, or canonical JSON files) directly onto the browser window — or click **Open bundle…** — to load and inspect the recorded run automatically. You can also use the **Database or app directory** bar (or the **Browse…** directory picker) in the browser to dynamically switch between different Wayfoundry SQLite databases, JSON bundles, and recorded runs at runtime without restarting the server.

To inspect a static directory or archive (`.zip` / `.tar.gz`) of exported canonical JSON files (`manifest.json`, `events.json`, `run-projection.json`, `approvals.json`, `operations.json`, `tool-outcomes.json`, plus optional `failure.json`), pass `--bundle`:

=== "Bash"

    ```bash
    ./wayfoundry-ui serve --bundle ./issue-triage-bundle.zip --addr 127.0.0.1:8080
    ```

=== "PowerShell"

    ```powershell
    .\wayfoundry-ui.exe serve --bundle .\issue-triage-bundle.zip --addr 127.0.0.1:8080
    ```

### Offline Independent Inspection (Proof Point C)

Export a self-contained canonical execution bundle from any `L2` Wayfoundry application with a single command — no live database, runtime process, or Go toolchain is needed by the reviewer:

=== "Bash"

    ```bash
    # Export as a directory, .zip, or .tar.gz archive
    ./wayfoundry export <RUN_ID> --repo docs/examples/issue-triage --out ./issue-triage-bundle.zip

    # Move the bundle anywhere and inspect completely offline
    ./wayfoundry-ui serve --bundle ./issue-triage-bundle.zip
    ```

=== "PowerShell"

    ```powershell
    # Export as a directory, .zip, or .tar.gz archive
    .\wayfoundry.exe export <RUN_ID> --repo docs/examples/issue-triage --out .\issue-triage-bundle.zip

    # Move the bundle anywhere and inspect completely offline
    .\wayfoundry-ui.exe serve --bundle .\issue-triage-bundle.zip
    ```

Inside the browser UI you can:

- Click any **timeline event** to expand its structured governance payload (`matched_rule_id`, principal, `policy_digest`, `binding_digest`, retry delays, reconciliation status, failure cause, and raw JSON).
- Review the **Approvals & Effects** panel showing proposed previews, `arguments_digest`, `binding_digest`, requester vs. approver identity, external operations, **external target profiles and per-tool overrides** (consistency model, settle windows, idempotency retention), idempotency keys, and reconciliation outcomes.
- Inspect **tool node governance metadata** (`resource_scopes`, `retry_policy`, external `target` consistency/overrides, `approval_required`, `tool_definition_digest`) and **double-click any `subgraph` node** (or click its drill-down badge) to jump directly into the child graph with breadcrumb return navigation.

---

## 2. What Powers the Viewer?

WayFoundry-UI embeds its web assets directly in the Go binary (`go:embed`), listens on loopback (`127.0.0.1`) by default, and makes **zero external network calls**. Its read-only HTTP API (`/api/v1/*`) serves canonical JSON documents conforming to Wayfoundry's `0.1.0-alpha` schemas:

| File | Endpoint | Role in WayFoundry-UI |
| --- | --- | --- |
| **`manifest.json`** | `GET /api/v1/manifest` | Supplies the blueprint of all graphs, every node kind, tool effects, router branches, edges, and exact repository-relative Go file/line locations. |
| **`events.json`** | `GET /api/v1/events` | Supplies the immutable, gap-free sequence of everything that occurred during the run (`1, 2, 3, ...`). |
| **`run-projection.json`** | `GET /api/v1/run-projection` | Supplies the materialized state summary (statuses, visited nodes, traversal counts, approvals, and artifacts) — cross-checked against `events.json`. |
| **`approvals.json`** *(optional)* | `GET /api/v1/approvals` | Supplies full action-bound approval proposals, previews, `binding_digest`, matched policy rules, and requester vs. approver decisions. |
| **`operations.json`** *(optional)* | `GET /api/v1/operations` | Supplies durable external tool operation records, scopes, retry policies, idempotency keys, and attempt counts. |
| **`tool-outcomes.json`** *(optional)* | `GET /api/v1/tool-outcomes` | Supplies recorded tool outcome statuses, retry eligibility, and safe failure payloads linked to each operation. |
| **`failure.json`** *(optional)* | `GET /api/v1/failure` | Supplies a redacted structured failure payload so operators can see how safe failures render without leaking credentials or raw HTML. |

---

## 3. Independent Verification Before Drawing

A trustworthy viewer never blindly trusts a cached summary. Before rendering a single shape, WayFoundry-UI performs strict client-side verification:

- Confirms schema versions (`0.1.0-alpha`), pinned core commit (`66aeb8342ca2aa459479de80969793dfd946c2e0`), unique IDs, valid graph/node/edge references, and gap-free event sequence numbers (`1, 2, 3, ...`).
- **Independently recalculates** node visit counts, node statuses, edge traversal counts, pending approvals, active graph instances, and run status straight from `events.json`, confirming they agree 100% with `run-projection.json`.
- Renders every node kind and status using both explicit text badges and color (accessible without relying on color alone), draws loop return arrows cleanly, and links every step back to its compiled Go source file and line numbers.

---

## 4. What Can Fail?

If any JSON file is missing a required field, references an unknown node or edge, contains duplicate or out-of-order sequence numbers, mismatches `definition_digest`, or disagrees between `events.json` and `run-projection.json`, WayFoundry-UI stops immediately and displays a clear, safe load error — never guessing topology or injecting raw unescaped HTML.

---

## 5. Specification Reference and Next Steps

- **WayFoundry-UI source & CLI reference:** See `wayfoundry-ui/README.md` in the monorepo root.
- **Normative specification:** [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md).
- **Hands-on walkthrough:** Build, compile, approve, and run the Issue Triage application locally in [End-to-End Issue Triage](../examples/issue-triage/README.md).
