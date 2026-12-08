---
title: Observability, Artifacts, and Visualization
summary: How Wayfoundry's compiled manifest, append-only event journal, causal links, content-addressed artifacts, and run projections make every workflow transparent.
status: validated
audience: operators, visualization builders, workflow authors, and reviewers
normative: false
requirements: ["WF-MANIFEST-001", "WF-EVENT-001", "WF-INSPECT-001", "WF-VISUAL-003", "WF-SECURITY-005"]
---

# Observability, Artifacts, and Visualization

<div class="wf-prologue" markdown="1">

This guide explains how Wayfoundry gives operators, developers, and dashboards a crystal-clear, tamper-evident view of every workflow — without scraping messy log files or parsing Go source code at runtime.

After reading this guide, you will know:

- How the **Manifest**, **Event Journal**, and **Run Projection** work together as one coherent observability model.
- Why append-only, gap-free sequences and **causal links** (`causation_event_id`) matter when tracing parallel runs.
- How run-owned artifacts (`ArtifactRef`) keep large or sensitive evidence safe and decoupled from storage backends.
- How redaction, authorization, and explicit `observation.gap` markers prevent misleading dashboards.
- What any Wayfoundry visualization tool or run viewer displays.

</div>

!!! info "Explanatory, non-normative"
    This guide explains observability and visualization in plain English. Official normative rules live in [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-MANIFEST-*`, `WF-EVENT-*`, `WF-INSPECT-*`, `WF-VISUAL-*`), [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-ARTIFACT-*`, `WF-SECURITY-*`), and the [Manifest & Event JSON Schemas](../reference/schemas/index.md).

---

## 1. The Observability Triad

A static flowchart alone cannot tell you which branch run `#42` actually took. Plain text logs alone cannot show you the branches that were *not* taken. A mutable status column in a database overwrites history every time a step finishes.

Wayfoundry solves all three problems by combining three structured records:

| Record | What It Answers | Mutability |
| --- | --- | --- |
| **1. Compiled Manifest (`manifest.gen.json`)** | What *can* happen? (Every graph, node, edge, loop, tool, effect, scope, contract, and Go source file/line.) | Immutable per `definition_digest`. |
| **2. Event Journal (`events`)** | What *did* happen? (Every lifecycle transition, attempt, tool call, model usage, approval, and artifact commit.) | **Append-only**; gap-free sequences `1, 2, 3, ...` |
| **3. Run Projection (`run-projection`)** | What is happening *right now*? (Current status, visited nodes, traversed edges, pending approvals, outcomes.) | Purely derived from the Event Journal — never a conflicting source of truth. |

---

## 2. Append-Only Events and Causal Ordering

You do not need to litter your Go handlers with manual `log.Printf("step finished")` calls. The Wayfoundry runtime automatically emits structured, schema-validated event envelopes for every lifecycle boundary (`run.created`, `node.started`, `node.completed`, `edge.traversed`, `model.completed`, `tool.authorization_decided`, `approval.requested`, `approval.decided`, `artifact.committed`, `run.completed`, and more).

### 2.1 Immutable History

Committed events are strictly **append-only**. If an earlier fact is superseded or corrected later, Wayfoundry appends a new event at the next sequence number rather than mutating or deleting history.

### 2.2 Correlation and Causal Links

Every event carries shared correlation identifiers — `run_id`, `graph_id`, `graph_instance_id`, `node_id`, `attempt_id`, `operation_id`, `model_call_id`, `approval_id` — using the **exact same IDs** as the manifest.

Crucially, events also carry **`causation_event_id`** so viewers and debuggers can trace exact cause-and-effect chains across overlapping `flow.Parallel` and `flow.Collection` branches instead of guessing from wall-clock timestamps.

---

## 3. Run-Owned Artifacts (`ArtifactRef`)

Large JSON reports, binaries, and durable audit payloads live outside serialized `State` as **content-addressed artifacts**. State and events carry only a compact, storage-neutral `ArtifactRef`:

- Contains stable `artifact_id`, `version`, SHA-256 `digest`, `size_bytes`, `media_type`, `logical_role`, and `sensitivity_classification`.
- **Never** exposes filesystem paths, S3 buckets, presigned URLs, or credentials — private adapter mappings resolve physical storage only after authorization checks pass.
- Permission to inspect a run does **not** automatically grant permission to download restricted artifact bytes; unauthorized or expired artifacts render safe metadata or explicit redacted placeholders.

---

## 4. Privacy, Redaction, and Honest Observation Gaps

- **Automatic secret scrubbing:** Credentials and sensitive fields are redacted before entering events, projections, or CLI output — preserving field structure, classification, and omission reason without leaking secret bytes.
- **No silent holes:** If external telemetry was lost or older history was trimmed by retention rules, Wayfoundry emits an explicit **`observation.gap`** event (occupying a normal gap-free sequence number) or marks the projection incomplete so operators never mistake missing history for "nothing happened."
- **Explicit unavailable model usage:** If an AI provider does not report token counts or cost, `model.completed` marks `usage.source: "unavailable"` with `null` counts instead of fabricating `0`.

---

## 5. Designing Readable Workflow Visualizations

Because the manifest and event journal share exact IDs and source locations, any visualization tool (including [WayFoundry-UI](run-viewer.md)) follows these principles:

1. **Draw the whole blueprint:** Render every node and edge from `manifest.gen.json` so untaken branches stay visible alongside the path actually taken.
2. **Never rely on color alone:** Show visited, running, waiting, retried, failed, and uncertain states using both clear text labels and color.
3. **Keep loops readable:** Draw `flow.Loop` feedback edges in dedicated return lanes with explicit visit counts.
4. **Link back to Go source:** Let reviewers click any node to inspect its Go file and line numbers, retry attempts, tool/model calls, approvals, and linked artifacts.
5. **Verify before drawing:** Check `definition_digest` and event sequences before overlaying a run onto a manifest so a mismatched build never draws a misleading diagram.

---

## 6. What Can Fail?

- **Duplicate or lagging stream messages:** Live viewers deduplicate safely using `(event_id, sequence)`.
- **Mismatched manifest version:** Loading an older run against a newer manifest fails the `definition_digest` check instead of misaligning nodes.
- **Timestamp-only sorting:** Sorting parallel events purely by clock timestamps can look scrambled — always follow `sequence` and `causation_event_id`.
- **Uncertain external effects:** A tool that timed out mid-write stays honestly marked `outcome_unknown` in both events and visual overlays.

---

## 7. Specification Reference and Next Steps

- **Normative specifications:** [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) (`WF-MANIFEST-*`, `WF-EVENT-*`, `WF-INSPECT-*`, `WF-VISUAL-*`), [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-ARTIFACT-*`, `WF-SECURITY-*`), and the [Artifact Reference](../reference/schemas/artifact-reference.schema.json) & [Event Envelope](../reference/schemas/event-envelope.schema.json) schemas.
- **Requirement evidence:** [Observability, Artifacts, and Visualization requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-observability-and-visualization) in the Requirement Evidence Catalog.
- **See it live:** Open a complete recorded multi-graph run in the [Interactive Run Viewer](run-viewer.md).
