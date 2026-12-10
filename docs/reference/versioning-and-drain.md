# Per-Graph Version Compatibility Pinning & Upgrade/Drain Rules

WayFoundry enforces **pinned-definition execution** for durable (`L2`) runs without coupling unrelated graphs inside the same application repository.

## 1. What Is Pinned per Run

When a run starts for `root_graph_id`, WayFoundry computes and pins two scoped digests on `RunRecord` (and per-graph `definition_pins` inside every `Checkpoint`):

1. **`graph_definition_digest`** — SHA-256 over the RFC 8785 canonical semantic projection of the graph's **transitive closure**:
   - `root_graph_id` and every transitively called subgraph (`declared_graphs`)
   - Every tool declared by any graph in that closure (`declared_tools`)
   - Every JSON Schema contract referenced by those graphs, nodes, or tools (`input`, `state`, `output`, model `view`/`response`)
   - Excluding doc comments, labels, `build_id`, and Go source line/column ranges (doc-only edits remain invariant).
2. **`graph_configuration_digest`** — SHA-256 over the resolved configuration scoped to the graph's transitive closure:
   - `environment`, `durability`, resolved `limits`, and `storage`
   - Only `config/models.yaml` profiles (and their `model_providers` and `disabled_model_profiles`) referenced by graphs in the closure
   - Only `config/policies.yaml` authorization grants and approval rules matching `(environment, graph ∈ closure, tool ∈ closure)`, plus `require_approval_for` entries intersecting reachable tool effects.

## 2. Compatibility & Upgrade / Drain Rules

| Change | Effect on Paused / In-Flight Runs of Untouched Graphs | Effect on Paused / In-Flight Runs of Modified Graph |
| --- | --- | --- |
| Add a new graph or new tool | **Compatible** — resumes cleanly | N/A |
| Edit an unrelated graph, tool, contract, model profile, or policy rule | **Compatible** — resumes cleanly | **Suspended (`INCOMPATIBLE_DEFINITION`)** |
| Edit Go comments, formatting, or edge labels on the active graph | **Compatible** — resumes cleanly | **Compatible** — resumes cleanly |
| Edit topology, contracts, tools, model profiles, limits, or policies targeting the active graph | **Compatible** — resumes cleanly | **Suspended (`INCOMPATIBLE_DEFINITION`)** |

### Safe Upgrade Workflow

1. **Non-breaking / side-by-side upgrades (Recommended):** Introduce a new major version (`v2` under `app/<category>/<name>/v2/`) alongside `v1`. Existing paused `v1` runs keep draining on `v1` with zero interruption while new traffic targets `v2`.
2. **In-place edits to an active major version:** Drain or cancel paused runs for that graph (and any parent orchestrators that call it) before deploying. Any un-drained run automatically transitions to `suspended` (`INCOMPATIBLE_DEFINITION`) during startup recovery or resume and will not execute against mismatched definitions or policies.
