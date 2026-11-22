---
title: Contract schemas
status: draft
normative: true
---

# Contract schemas

These JSON Schema 2020-12 documents define the machine-readable Wayfoundry `0.1.0-draft` record surface. Their canonical `$id` base is `https://wayfoundry.dev/schemas/v0.1/`. Implementations must validate public and reconstructed persisted values before use.

| Schema | Purpose |
| --- | --- |
| [common.schema.json](common.schema.json) | Shared IDs, statuses, effects, timestamps, principals, and definition pins. |
| [graph-manifest.schema.json](graph-manifest.schema.json) | Aggregate application manifest with authoritative recursive graph topology and derived node, edge, parallel, tool, contract, and source projections. |
| [event-envelope.schema.json](event-envelope.schema.json) | Immutable, per-run ordered observation event. |
| [event-data.schema.json](event-data.schema.json) | Closed payload shapes selected by each event envelope's type. |
| [run-projection.schema.json](run-projection.schema.json) | Rebuildable inspection view of current and historical execution. |
| [checkpoint.schema.json](checkpoint.schema.json) | Definition-pinned recovery boundary with state and effect journal. |
| [tool-outcome.schema.json](tool-outcome.schema.json) | Confirmed, empty, partial, failed, or uncertain tool result. |
| [failure.schema.json](failure.schema.json) | Transport-safe structured failure without secrets or stack traces. |
| [artifact-reference.schema.json](artifact-reference.schema.json) | Immutable, credential-free committed artifact reference. |
| [approval-record.schema.json](approval-record.schema.json) | Approval request and decision bound to exact operation arguments. |
| [resume-record.schema.json](resume-record.schema.json) | Authenticated checkpoint resume attempt with stale/duplicate protection. |
| [application-config.schema.json](application-config.schema.json) | Closed application identity, durability, limits, adapter assembly, and L2-only persistent storage configuration; L1 omits storage and selects the built-in in-memory pair. |
| [models-config.schema.json](models-config.schema.json) | Closed named model-provider profiles and finite call ceilings. |
| [policies-config.schema.json](policies-config.schema.json) | Default-deny authorization and default-required approval policy. |
| [environment-config.schema.json](environment-config.schema.json) | Narrow environment overlay fields; identity and topology cannot be overlaid. |

Validation loads every schema into one 2020-12 registry so relative references resolve against each document's `$id`. The deterministic fixture-to-schema registry is [fixture-validation.json](../conformance/fixture-validation.json); `document` validates the whole JSON value and `array-items` validates each array member independently.

Schema validation is necessary but not sufficient. Cross-record invariants—unique manifest IDs, edge referential integrity, per-run sequence ownership, checkpoint graph-state/contract binding, counter reconstruction, capability closure, proposal digest equality, and definition compatibility—are exercised by the [scenario catalog](../conformance/SCENARIO_CATALOG.json) and release checker.
