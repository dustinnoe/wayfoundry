---
title: Wayfoundry
status: explained
audience: newcomer
normative: false
requirements: []
---

# Wayfoundry

> **Explanatory, non-normative.** The [runtime specification](reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) is authoritative.

Wayfoundry is a proposed Go runtime for workflows that need to be easy to read, safe to resume, and simple to inspect.

A workflow is written as a small graph. The graph says what may happen and how steps connect. Normal Go functions say what each step does. Wayfoundry then produces a manifest that tools can inspect without executing the application.

```mermaid
flowchart LR
    A[Readable Go graph] --> B[Wayfoundry compiler]
    B --> C[Canonical manifest]
    C --> D[Durable runtime]
    D --> E[Event journal]
    C --> F[Visualization]
    E --> F
```

*Figure: One readable Go declaration compiles into an inspectable manifest. The runtime records execution in an event journal, and visualization combines the manifest with that journal instead of parsing application source.*

The graph declaration is the source of truth. The manifest describes what can happen. The event journal records what did happen. A run projection reports what is happening now.

## Why this project exists

Workflow systems often make a trade: compact code is difficult to inspect, while inspectable configuration is repetitive. Wayfoundry aims to avoid that trade by giving filenames, directories, and a small Go vocabulary precise meaning.

The idea comes from a central Ruby on Rails lesson: a framework can remove repeated decisions when it chooses coherent conventions and makes those conventions visible. Wayfoundry pursues that result through Go source analysis and generated manifests rather than Ruby-style runtime magic.

## Choose a reading path

- Start with [Wayfoundry in plain language](learn/what-is-wayfoundry.md).
- Follow [the life of a run](learn/lifecycle.md).
- Build the proposed [first graph](build/first-graph.md) and [first tool](build/first-tool.md).
- Learn how callers use the proposed [runtime API](build/runtime-api.md) and how deployments prove [conformance](build/conformance.md).
- Walk through the complete [issue-triage example](examples/issue-triage/index.md).
- Inspect a recorded run in the [run viewer](assets/viewer/index.html).
- Read the exact [normative specification](reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md).

## Current status

This site describes version `0.1.0-draft`. No runtime has been implemented and no conformance level is claimed. Proposed APIs are design fixtures intended to remove ambiguity before implementation starts.
