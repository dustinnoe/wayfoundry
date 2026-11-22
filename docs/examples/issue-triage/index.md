---
title: Issue-triage walkthrough
summary: A complete evidence-search and issue-creation workflow with governed effects, durable approval, recovery, and an inspectable artifact.
status: explained
audience: newcomers and application authors
normative: false
requirements: ["WF-CATEGORY-001", "WF-CATEGORY-002", "WF-CATEGORY-003", "WF-TOOL-009", "WF-MANIFEST-018", "WF-EVENT-016", "WF-EFFECT-001", "WF-APPROVAL-001", "WF-RECOVERY-001"]
---

# Issue-triage walkthrough

> **Explanatory, non-normative.** This golden example illustrates the governing specifications; it does not add requirements. The runtime and APIs described here are proposed and not yet implemented.

## What is the example?

The example accepts a bounded repository problem report, searches code and documentation in parallel, ranks the merged evidence with a configured model, and decides whether an issue should be created. If creation is selected, a Task Graph invokes the governed write tool. The runtime records the exact effect intent, obtains operation-bound approval, survives the approval wait through a checkpoint, resumes the same logical operation, and commits a confidential summary artifact before finishing.

The proposed source and generated fixtures form one inspectable pair:

- [Proposed source tree](source/README.md)
- [Compiled manifest](fixtures/manifest.json)
- [Completed event journal](fixtures/events.json)
- [Run projection](fixtures/run-projection.json)
- [Waiting and terminal checkpoints](fixtures/checkpoints.json)
- [Approval record](fixtures/approval-record.json)
- [Artifact reference](fixtures/artifact-reference.json)
- [Safe public failure](fixtures/failure.json)

## How does the graph flow?

```mermaid
flowchart LR
    R[Orchestrator: receive_issue] --> G[Call Context: evidence_search]
    G --> B[build_query]
    B --> C[read tool: search/code]
    B --> D[read tool: search/docs]
    C --> J[merge_evidence]
    D --> J
    J --> M[model: evidence_ranker]
    M --> P[project_evidence]
    P --> X{Orchestrator: decide_resolution}
    X -- create_issue --> T[Call Task: resolve_issue]
    T --> V[validate_request]
    V --> W[tool.Call: issues/create]
    W --> A[Runtime approval wait]
    A -- approved + resumed --> E[Execute/reconcile effect]
    E --> F[confirm_result]
    X -- empty/default --> CMT[commit_summary artifact]
    F --> CMT
    CMT --> S[finish: summarize]
```

*Figure: The issue-triage orchestrator calls a read-only Context Graph, routes the result into a write-capable Task Graph when needed, waits for effect approval, and converges on an artifact-backed summary.*

The approval wait is deliberately not a graph node. `CreateIssue` calls the declared write tool through `tool.Call`; the runtime then applies the durable effect protocol and policy. A `flow.Approve` workflow gate would be a different approval and would not replace this per-effect authorization.

## Why is it organized this way?

Each category has one job:

| Category | Definition | Responsibility |
| --- | --- | --- |
| Orchestrator | `acme/orchestrator/issue-triage/v1` | Calls children, routes their typed outcomes, commits the summary, and finishes. It never invokes a domain tool. |
| Context Graph | `acme/context/evidence-search/v1` | Performs bounded reads, deterministically joins parallel results, calls the declared ranking model, and returns evidence. It cannot bind the write tool. |
| Task Graph | `acme/task/resolve-issue/v1` | Validates one issue-creation request and owns the governed write outcome. It cannot call sibling graphs. |

That separation keeps evidence, reasoning, routing, authority, and mutation visible as different stages. A viewer can derive the possible topology from the manifest and overlay actual edge traversals from the journal without interpreting arbitrary Go control flow.

## What does convention provide?

The semantic paths remove explicit registration code:

```text
app/
  orchestrators/issue_triage/v1/
    contract.go
    graph.go
    node_receive_issue.go
    node_gather_evidence.go
    node_merge_evidence.go
    node_decide_resolution.go
    node_skip_resolution.go
    node_resolve_issue.go
    node_merge_resolution.go
    node_commit_summary.go
    node_summarize.go
  contexts/evidence_search/v1/
    contract.go
    graph.go
    node_build_query.go
    node_search_code.go
    node_search_docs.go
    node_merge_evidence.go
    node_rank_evidence.go
    prompt_rank_evidence.md.tmpl
    node_project_evidence.go
  tasks/resolve_issue/v1/
    contract.go
    graph.go
    node_validate_request.go
    node_create_issue.go
    node_confirm_result.go
  tools/search/code/v1/{contract.go,adapter.go,tool.go}
  tools/search/docs/v1/{contract.go,adapter.go,tool.go}
  tools/issues/create/v1/{contract.go,adapter.go,tool.go}
config/
  application.yaml
  models.yaml
  policies.yaml
  environments/development.yaml
internal/adapters/{search/code,search/docs,issues/create}/v1/adapter.go
internal/modelproviders/configured_provider/provider.go
internal/wayfoundrygen/{registry.gen.go,bindings/.../binding.gen.go}
cmd/issue-triage/main.go
```

With `application_id: acme`, those paths derive every stable graph and tool ID. `graph.go`, `tool.go`, adjacent `node_<name>.go` files, and `prompt_<node>.md.tmpl` have fixed meanings. Each non-pure tool owns its narrow `Adapter` interface; the matching `internal/adapters` package implements it, while `internal/modelproviders/configured_provider` implements the exact provider key used by the model profile. Configuration keys preserve the tool path segments, such as `search/code/v1`, rather than flattening them. Generated `BindingConfig` passes each matching immutable record to one typed factory and Registry accepts only the resulting key/build/configuration-bound receipt. Generated bindings and registry code are derived output; authored source remains the authority.

## What are the important declarations?

The Context Graph declares both read tools and the `evidence_ranker` model. Its topology is `BuildQuery`, then `flow.Par(SearchCode, SearchDocs).Join(MergeEvidence)`, then `RankEvidence`, then `flow.Finish(ProjectEvidence)`. The manifest carries the matching explicit parallel group so visualization and effect-safety checks do not infer concurrency from flat edges.

The Orchestrator uses `flow.Call(GatherEvidence, evidencesearch.V1).Merge(MergeEvidence)`, switches on `DecideResolution`, and calls `resolveissue.V1` only on the `create_issue` branch. All branches converge on `CommitSummary` and `flow.Finish(Summarize)`.

The Task Graph declares `createissue.V1` and sequences `ValidateRequest`, `CreateIssue`, and `flow.Finish(ConfirmResult)`. `CreateIssue` uses `tool.Call(ctx, createissue.V1, input)`. The tool is a `tool.Write`, declares scope `issues:{repository}`, and derives a stable idempotency key from repository plus request ID.

## How is authority enforced?

`config/policies.yaml` denies by default. The two search tools are granted to the issue-triage operator within the configured repository. The issue-creation tool requires an authenticated human decision.

For the write operation, the runtime records this order durably:

1. `tool.authorization_decided`
2. `effect.intent_recorded` with canonical arguments and logical operation ID
3. `approval.requested`, bound to that operation
4. a `waiting_approval` run state and checkpoint at sequence 62
5. authenticated `approval.decided`
6. resumed `running` state
7. `effect.started` and `effect.completed`

Changing material arguments, tool identity, scope, policy identity, or the operation invalidates reuse of the approval. Credentials and adapter locators never enter graph input, state, events, or the public artifact reference.

## How does the golden run unfold?

The 88-event journal is gap-free and ends in `succeeded`. Its 14 checkpoints cover every transition that actually makes work claimable, the completed code-search effect whose sibling branch is still running, the approval wait before the non-replay-safe write, and the final transition:

1. The run and Orchestrator start; `receive_issue` completes.
2. `evidence_search` schedules code and documentation searches as one explicit parallel group. Each read receives an authorization decision and durable effect record.
3. Both results traverse to the join. `evidence_ranker` makes one structured model call, then the Context Graph returns its bounded output.
4. `decide_resolution` selects `create_issue`; the Orchestrator calls `resolve_issue`.
5. The Task validates the request. Runtime process 1 records the issue-create effect intent, requests approval, sets the run to `waiting_approval`, and commits checkpoint event 62. That process then stops; a process crash/stop is not a domain fact and emits no fabricated event after the durable boundary.
6. Runtime process 2 starts later, loads checkpoint 62, and records ownership restoration as `recovery.started` and `recovery.completed` at events 63 and 64 without changing the waiting business status. It then authenticates the approval response against journal head 64 and resumes the same pinned run as attempt 2. The effect keeps the same logical operation ID; it is not blindly reissued as a new operation.
7. The write completes, the Task confirms the result, and the Orchestrator continues.
8. `artifact.CommitJSON` commits the confidential `issue_triage_summary`. Only after `artifact.committed` is durable does `commit_summary` complete and schedule `summarize`.
9. The Orchestrator completes, terminal checkpoint event 87 is committed, and `run.completed` is event 88.

The [projection](fixtures/run-projection.json) records all 13 traversed edges, all 15 complete node attempts, both run attempts, graph instances, the approval, tool outcomes, the locator-free artifact reference, and `observed_through_sequence: 88`. It therefore shows both where the run is and how it arrived there.

## What happens on restart or failure?

The waiting checkpoint pins definition and build identity, graph positions, one contract-bound state for each graph instance (including the waiting Task), the closed scheduler frontier, effect journal, approval, reconstructed counters, and `after_sequence: 62`. The scheduler records structural ordering keys, the running parent call and waiting tool attempt, and exact input-state digests. Earlier parallel checkpoints retain the completed code-search result while documentation search is still running, then retain both isolated branch results and the ready join; recovery never reruns a completed branch. The golden walkthrough intentionally stops process 1 immediately after the waiting commit and restores ownership in process 2; the absence of a synthetic crash event is expected, while the two observed recovery facts remain explicit. Each state names the exact manifest contract and digest it must satisfy. The approval command is accepted only against expected journal sequence 64 and compatible identities. A stale resume, missing child or branch state, duplicate schedule key, unresolved ready-work input, counter mismatch, or definition/configuration mismatch is rejected instead of guessing.

The create tool’s stable logical operation and idempotency key let a restarted worker continue or reconcile the same effect. If the external system committed but the runtime cannot prove the result, the public outcome is `unknown`; it does not report a safe retry or a confirmed failure. This successful 88-event journal contains no failure event. The standalone [failure fixture](fixtures/failure.json) is a paired negative fixture showing the bounded, non-secret public failure shape used when failure is known; it is not an event from the successful run.

Artifact publication has its own durable boundary. If storage fails, no artifact reference enters state. On success, the journal records `artifact.committed` before node completion. The public `artifact.Ref` contains immutable ID, version, digest, media type, size, role, classification, and provenance, but no URI, adapter locator, credential, or token.

## What can inspection prove?

Before a run, the compiled manifest supplies the closed recursive topology for every combinator, plus deterministic node, edge, and parallel layout projections, graph categories, public contracts, child calls, declared tools and models, effects, limits, source ranges, and source/prompt/configuration digests. During and after a run, the ordered journal supplies current status, attempts, approvals, operations, checkpoints, artifacts, and actual edge traversals, including the selected route key for a switch case.

This lets an inspector answer concrete questions without executing application code:

- Which branches were possible, and which edges actually ran?
- Which two reads ran in parallel, and where did they join?
- Which model profile produced the ranked evidence?
- Which exact operation waited for approval?
- Did the write complete, fail, or remain outcome-unknown?
- Which checkpoint can resume the run, and what identities does it pin?
- Was the summary artifact committed before its reference entered state?
- Which source file and line range declared each graph, node, and tool?

## Where is it specified?

- [Wayfoundry Runtime Specification](../../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): categories, contracts, tools, models, artifacts, effects, limits, and security.
- [Authoring API](../../reference/specification/AUTHORING_API.md): the closed graph, tool, model, artifact, and child-call forms used by the source fixture.
- [Application Conventions](../../reference/specification/APPLICATION_CONVENTIONS.md): semantic paths, names, compilation, configuration, and generation.
- [Manifest, Events, and Inspection](../../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): compiled topology, source links, event envelopes, projections, and visualization.
- [Persistence and Recovery](../../reference/specification/PERSISTENCE_AND_RECOVERY.md): checkpoints, durable operations, approvals, retries, reconciliation, and resume compatibility.
- [Conformance scenarios](../../reference/conformance/index.md): positive and negative acceptance cases exercised around the golden fixtures.

## Review checklist

- Can a reader explain why each graph has its category?
- Is parallel execution explicit in both source and manifest?
- Are the model and every tool declared before use?
- Is the write owned by the Task rather than the Orchestrator or Context Graph?
- Does the operation-bound approval bind the exact persisted effect intent?
- Can restart continue the same logical operation without blind duplication?
- Can inspection distinguish empty, failed, partial, and outcome-unknown results?
- Is the artifact locator-free, committed before publication, and linked to its creator?
- Do projected edge traversals correspond exactly to journal events?
