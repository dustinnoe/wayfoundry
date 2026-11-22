---
title: Run viewer
status: validated
audience: operator
normative: false
requirements: ["WF-MANIFEST-016", "WF-MANIFEST-018", "WF-EVENT-013", "WF-INSPECT-001", "WF-INSPECT-002", "WF-INSPECT-003", "WF-INSPECT-004", "WF-VISUAL-001", "WF-VISUAL-002", "WF-VISUAL-003", "WF-VISUAL-004", "WF-VISUAL-006", "WF-VISUAL-007"]
---

# Run viewer

> **Explanatory, non-normative.** Wayfoundry is a proposed, unimplemented design. The [manifest, event, and inspection specification](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) defines the exact behavior in `WF-MANIFEST-016`, `WF-MANIFEST-018`, `WF-EVENT-013`, `WF-INSPECT-001` through `WF-INSPECT-004`, `WF-VISUAL-001` through `WF-VISUAL-004`, `WF-VISUAL-006`, and `WF-VISUAL-007`.

## What is it?

The run viewer is a static demonstration of Wayfoundry's inspection model. A **graph manifest** is the versioned description of what a workflow can do. An **event journal** is the ordered, append-only record of what one run did. A **current projection** is a rebuildable summary derived from that journal, such as the run status, visited nodes, traversed edges, and waiting approvals.

A **graph instance** is one execution of a graph definition inside a run; a child graph call creates another instance. The **pinned core identity** is the exact architecture version and source commit that govern the fixtures: `AI-HARNESS-ARCH 1.0.0` at `66aeb8342ca2aa459479de80969793dfd946c2e0`. The viewer reads these records from versioned JavaScript Object Notation (JSON) fixtures.

[Open the full-page run viewer](../assets/viewer/index.html)

<iframe
  src="../assets/viewer/index.html"
  title="Wayfoundry issue-triage run viewer"
  style="width: 100%; min-height: 760px; border: 1px solid #d8e3ea; border-radius: 0.75rem;"
  loading="lazy">
</iframe>

## Why does it exist?

A viewer should not need to interpret arbitrary Go. The manifest already describes every possible node and edge, while events carry the stable identities of what ran. Combining those records answers three separate questions:

- What could happen?
- What has happened?
- What is happening now?

## What do I write or configure?

Nothing for this fixture. The viewer loads exactly `manifest.json`, `events.json`, `run-projection.json`, and `failure.json` under the issue-triage example. It does not accept alternate filenames, field aliases, remote input, or Go source.

The page is fully local and static: its Hypertext Markup Language (HTML), style sheet, script, and fixtures are bundled with this documentation, and it makes no external network requests. Open it through `zensical serve` or another local Hypertext Transfer Protocol (HTTP) server. It fetches only the four same-origin fixture files named above. Direct `file://` use is unsupported because the browser cannot fetch the local JSON fixtures in that mode.

## What does Wayfoundry guarantee?

The proposed contract connects source, topology, events, and projections with the same stable graph and node identifiers (IDs). Before rendering, the demonstration checks the exact `0.1.0-draft` manifest, event-envelope, and projection fields; the pinned core identity; required arrays; unique graph, node, edge, tool, event, and run identities; manifest cross-links; and one gap-free run journal.

It also rebuilds the claims that the viewer displays. It accepts node-attempt counts, statuses, and times only when they agree with node events. It checks edge traversal records, counts, and first and last sequences against edge events. It derives run attempts, final and current status, active graph instances and nodes, waiting approvals, and the observed sequence from the same journal. A structural reference alone is not enough. The standalone failure value follows the versioned failure schema and is checked for its bounded safe shape.

After validation, the viewer groups nodes by graph, prints each node's kind and recorded status, shows tool effects, uses manifest source locations, labels switch routes, and marks traversed edges with counts and first/last event sequences. A separate safe-failure panel shows the paired fixture's code, kind, safe message, and retryability. A recorded failure also shows its operation and node references when present. Text carries the meaning that color reinforces. Sequence and causal references establish order; browser timestamps do not.

## What can fail?

The viewer validates all four fixtures before it renders any run data. A missing canonical field, unsupported version, duplicate or dangling identity, mixed or out-of-order journal, or projection claim unsupported by events produces a load error instead of a guessed ID, name, category, array, event order, count, or status. The error contains a bounded fixture path and reason and never inserts fixture content as HTML. A production inspector would also represent redacted values, retention gaps, and event-capture gaps explicitly.

## Where is it specified?

See the [manifest, event, and inspection specification](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md) and the [issue-triage fixture walkthrough](../examples/issue-triage/index.md).
