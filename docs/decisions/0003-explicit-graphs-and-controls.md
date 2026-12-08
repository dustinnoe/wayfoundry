---
title: Unified explicit graphs and Rails-like conventions
status: explained
audience: workflow author and runtime implementer
normative: false
requirements: ["WF-FLOW-001", "WF-FLOW-003", "WF-FLOW-004", "WF-FLOW-006"]
---

# Unified explicit graphs and Rails-like conventions

> **Explanatory, non-normative.** The draft specification is the official rulebook.

## What did we choose?

We kept Wayfoundry small and consistent by using **one graph language** across all three graph categories (`Orchestrator`, `Task`, and `ContextGraph`):

- **Short, clear syntax:** Straight-line graphs use `flow.Chain(...)`. Branching, parallel, and looping graphs use `flow.Edges(...)` with `flow.Router`, `flow.Parallel(...).Join(...)`, `flow.Collection`, and bounded `flow.Loop`. Nodes are discovered automatically from your arrows and regions so you do not repeat yourself.
- **Simple child calls:** Calling a child graph uses `flow.Call(mapper, child.V1)` with an optional `.Reduce(fn)` function to fold the child's output into your `State`.
- **Three-file default folder:** Every graph starts with just `graph.go`, `contract.go`, and `nodes.go` (you can split large handlers into `node_<name>.go` later).
- **Everyday Go structs:** Contracts support `int`, `time.Time`, and `time.Duration`, let `State` embed `Input`, apply safe default max lengths, and treat doc comments as plain prose (not part of the workflow fingerprint).
- **Simple startup and storage:** Apps wire adapters with plain `wayfoundrygen.Registry(adapters, providers)`, and version 0.1 focuses on single-node `L1` (in-memory) and `L2` (SQLite + local files) storage.

## Why?

An earlier draft added a separate control language just for Orchestrators (with `Decider`, `Ingress`, `Batch`, `Barrier`, mandatory `reducer_*.go` files, and nested program blocks). That forced authors to learn two different graph languages and spread simple workflows across dozens of tiny files.

Unifying all three categories on one small set of building blocks keeps Wayfoundry simple enough for one person to hold in their head — faithful to the Rails philosophy in [decision 0001](0001-rails-lessons-for-wayfoundry.md) — while keeping every safety rule intact.

## What are the consequences?

- The manifest's `initialization`, `nodes`, `edges`, `parallel_groups`, `collections`, and `loops` arrays are the single source of truth — no recursive topology tree and no separate control schema.
- Safety boundaries stay strong: Orchestrators still cannot bind domain tools, Context Graphs stay read-only, child state stays private, and every cycle requires a finite `flow.Loop` limit.

## Where is it specified?

- [Explicit graph execution](../reference/specification/GRAPH_EXECUTION.md): unified graph rules (`WF-FLOW-001`–`WF-FLOW-006`).
- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): three-file folder layout and Go contract rules.
- [Issue triage](../examples/issue-triage/README.md): complete working example covering branching, parallelism, approvals, and recovery.
