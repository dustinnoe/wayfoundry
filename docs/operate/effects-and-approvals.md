---
title: Effects and approvals
summary: How Wayfoundry distinguishes reads from domain change and binds human decisions to the exact protected operation.
status: validated
audience: workflow authors, approvers, security reviewers, and operators
normative: false
requirements: ["WF-TOOL-002", "WF-TOOL-009", "WF-SECURITY-001", "WF-SECURITY-006", "WF-EFFECT-001", "WF-EFFECT-010", "WF-APPROVAL-001", "WF-APPROVAL-009", "WF-AUTHOR-027", "WF-AUTHOR-038"]
---

# Effects and approvals

> **Explanatory, non-normative.** Wayfoundry is a proposed, unimplemented design. If this page and the specification differ, the specification wins.

## What is it?

An **effect** describes a tool’s possible impact using only the canonical classes `pure`, `read`, `write`, `communicate`, and `destroy`. The matching constructors are `tool.Pure`, `tool.Read`, `tool.Write`, `tool.Communicate`, and `tool.Destroy`. The `destroy` class covers destructive operations and also implies `write`. An **approval** is an authenticated decision about one proposed protected operation before that operation executes.

Approval is not a tool result. “Approved” means the proposal may proceed under the recorded policy and context; it does not mean the remote action later succeeded.

## Why does it exist?

Model output and retrieved content are untrusted. A prompt instruction such as “ask before deleting” cannot enforce permission. Effect declarations let the runtime reject incompatible graph bindings during compilation and repeat authority, scope, and approval checks immediately before a call.

Binding approval to the exact proposal prevents a harmless-looking request from being approved and then changed into a different target or message before execution.

## What do I write or configure?

Tool authors declare contract, effect, resource scope, and replay/outcome behavior. Graph authors list tool dependencies and can place an explicit `flow.Approve` workflow wait in topology. That workflow wait does not replace a protected tool operation's own approval. Policy configuration maps trusted principals, graph/tool identity, effect, resource scope, and environment to allow, deny, or approval-required decisions. `write`, `communicate`, and `destroy` require approval by default unless a narrowly matched trusted policy waiver applies.

The approval proposal carries enough identity to review the intended operation: tool and operation identity, material arguments or their protected digest, target scope, requesting principal/run, and relevant policy/manifest version. A `destroy` proposal includes a bounded target preview; a `communicate` proposal identifies its destination class and content digest. The approval record adds approver identity, decision, timestamp, and any expiry.

## What does Wayfoundry guarantee?

The same guarded invocation boundary applies whether deterministic Go or a model selects a tool. Unknown effects, missing authority, scope mismatch, and absent required approval fail closed. Context Graphs remain read-only, and Orchestrators do not gain domain-tool access through configuration.

An accepted approval resumes the intended waiting run and proposal. If material arguments, target scope, identity, or policy-relevant version changes, the operation is validated and authorized again rather than borrowing the earlier decision. Privileged effects leave correlated audit evidence without exposing secrets or unrestricted private state.

## What can fail?

- Policy can deny the proposal before an approval is created.
- An approval can be rejected, expire, or be superseded.
- An unauthenticated, unauthorized, stale, or duplicate resume can be rejected.
- The application can restart while waiting; recoverable deployments retain the wait and its identity.
- The protected tool can still fail, partially complete, time out, or return an unknown outcome after approval.
- Cancellation can race with a remote effect; cancellation does not prove the remote action was rolled back.
- A visualization can show that approval was granted while the later effect remains unresolved.

## Where is it specified?

- [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-TOOL-*`, `WF-SECURITY-*`, and graph-category rules.
- [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): `WF-EFFECT-*` and `WF-APPROVAL-*` for operation records, durable waits, and resume behavior.
- [Tool outcome schema](../reference/schemas/tool-outcome.schema.json) and [event envelope schema](../reference/schemas/event-envelope.schema.json).

### How does the normal path work?

1. A graph constructs a typed tool input.
2. The runtime validates input, caller category, declared dependency, principal authority, effect, and scope.
3. Policy allows, denies, or requests approval.
4. For approval, the runtime durably records the proposal and emits a waiting event before presenting it.
5. The application authenticates the responder and submits the decision against the waiting identity.
6. On acceptance, the runtime rechecks the operation and calls the tool with a stable logical operation identifier (ID).
7. The tool maps provider behavior to a typed outcome; the runtime records effect certainty and audit evidence.

### Terms used here

| Term | Meaning |
| --- | --- |
| Protected operation | An intended tool call for which policy requires approval. |
| Material argument | An input value whose change could alter authority, scope, recipient, content, or effect. |
| Fail closed | Refuse an operation when required identity, effect, policy, or authority is unknown. |
| Approval wait | A durable paused state associated with one proposal and run. |
| Audit evidence | Access-controlled records showing who authorized what resource operation and its known outcome. |

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-APPROVAL-001 — An approval digest seals the exact operation

<span id="explanation-wf-approval-001"></span>
**Plain-language explanation.** An approval digest seals the exact operation, tool, arguments, effects, scopes, preview, requester, policy, build, configuration, and expiry that a person reviewed. This explains [WF-APPROVAL-001](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-001).

<span id="example-wf-approval-001"></span>
**Worked example.** Recompute the golden approval binding from its canonical fields, then change one argument byte and show the recorded decision no longer binds.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../../scripts/check_docs.py).

#### WF-APPROVAL-002 — Writes communications and destructive actions pause for

<span id="explanation-wf-approval-002"></span>
**Plain-language explanation.** Writes, communications, and destructive actions pause for approval unless trusted policy grants a narrowly matched waiver that workflow or model data cannot enlarge. This explains [WF-APPROVAL-002](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-002).

<span id="example-wf-approval-002"></span>
**Worked example.** Request issue creation under the development policy and observe a human-review wait; inject a model output saying approved and show it has no waiver authority.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/policies.yaml), [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json).

#### WF-APPROVAL-003 — High-impact approvals show a bounded target destruction

<span id="explanation-wf-approval-003"></span>
**Plain-language explanation.** High-impact approvals show a bounded target: destruction identifies exactly what will be removed, and communication identifies the destination class and content digest. This explains [WF-APPROVAL-003](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-003).

<span id="example-wf-approval-003"></span>
**Worked example.** Submit a destroy proposal whose preview says only allow all and verify validation rejects it before an approval record is created.

<span id="evidence-vector-wf-approval-003-2"></span>
**Proposed evidence vector.**

```text
destroy preview {summary:'allow all'} -> invalid_approval_preview
```

<span id="evidence-vector-wf-approval-003-3"></span>
**Proposed evidence vector.**

```text
communicate preview missing destination_class -> invalid_approval_preview
```

**Concrete evidence.** [artifact](../reference/schemas/approval-record.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-003-2), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-003-3).

#### WF-APPROVAL-004 — Reviewers receive enough safe context to understand

<span id="explanation-wf-approval-004"></span>
**Plain-language explanation.** Reviewers receive enough safe context to understand an action while secrets are replaced by classification, a safe digest, and an omission reason. This explains [WF-APPROVAL-004](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-004).

<span id="example-wf-approval-004"></span>
**Worked example.** Build an approval preview containing a credential field and verify the reviewer sees its classification and omission reason rather than the credential.

<span id="evidence-vector-wf-approval-004-3"></span>
**Proposed evidence vector.**

```text
approval preview secret field -> redacted classification+digest+reason
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../reference/schemas/approval-record.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-004-3).

#### WF-APPROVAL-005 — Approval has one compare-and-swap decision from pending

<span id="explanation-wf-approval-005"></span>
**Plain-language explanation.** Approval has one compare-and-swap decision from pending; human and runtime terminal decisions carry different, explicit evidence and cannot contradict the record status. This explains [WF-APPROVAL-005](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-005).

<span id="example-wf-approval-005"></span>
**Worked example.** Approve the golden pending record once, then race an expiry transition and verify only one terminal status wins with the matching decision fields.

**Concrete evidence.** [artifact](../reference/schemas/approval-record.schema.json), [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json).

#### WF-APPROVAL-006 — The approver is authenticated and independently authorized

<span id="explanation-wf-approval-006"></span>
**Plain-language explanation.** The approver is authenticated and independently authorized for this graph, tool, effects, scopes, and environment; self-approval stays off unless the matched rule explicitly enables it. This explains [WF-APPROVAL-006](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-006).

<span id="example-wf-approval-006"></span>
**Worked example.** Have the requesting workload submit its own approval under a rule without self-approval and verify denial; repeat with an authorized human principal and record the decision-time rule.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/policies.yaml), [artifact](../examples/issue-triage/fixtures/approval-record.json).

#### WF-APPROVAL-007 — Approval decisions use caller idempotency so a

<span id="explanation-wf-approval-007"></span>
**Plain-language explanation.** Approval decisions use caller idempotency so a repeated identical request returns one record, while reuse of the key for another decision is a conflict. This explains [WF-APPROVAL-007](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-007).

<span id="example-wf-approval-007"></span>
**Worked example.** Send approve twice with key decision-42 and identical content, then send reject with the same key and compare results. The recorded result makes the WF-APPROVAL-007 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-approval-007-2"></span>
**Proposed evidence vector.**

```text
approve(key=decision-42), approve(key=decision-42), reject(key=decision-42) -> same record, same record, conflict
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/resume-record.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-007-2).

#### WF-APPROVAL-008 — An approval is permission for one bound

<span id="explanation-wf-approval-008"></span>
**Plain-language explanation.** An approval is permission for one bound operation only; changed arguments, scopes, retries that alter binding, and future operations need fresh approval. This explains [WF-APPROVAL-008](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-008).

<span id="example-wf-approval-008"></span>
**Worked example.** Approve issue creation for acme/wayfoundry, then change the repository to acme/private under the same approval ID and verify it cannot start.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json).

#### WF-APPROVAL-009 — Immediately before an effect begins the runtime

<span id="explanation-wf-approval-009"></span>
**Plain-language explanation.** Immediately before an effect begins, the runtime rechecks that approval is current and bound and that present policy still authorizes the action. This explains [WF-APPROVAL-009](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-009).

<span id="example-wf-approval-009"></span>
**Worked example.** Approve issue creation, revoke the workload's write grant, and confirm effect start is denied despite the earlier approval. The recorded result makes the WF-APPROVAL-009 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/policies.yaml), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json).

#### WF-APPROVAL-010 — Approval expiry uses the persisted UTC deadline

<span id="explanation-wf-approval-010"></span>
**Plain-language explanation.** Approval expiry uses the persisted UTC deadline and trusted time, and startup recovery expires overdue requests before any related effect can be scheduled. This explains [WF-APPROVAL-010](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-010).

<span id="example-wf-approval-010"></span>
**Worked example.** Stop while an approval is pending, advance trusted time beyond expires_at, restart, and verify expiry commits before ready work is rebuilt.

<span id="evidence-vector-wf-approval-010-3"></span>
**Proposed evidence vector.**

```text
recovery clock=after expires_at -> approval.expired before effect scheduling
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-010-3).

#### WF-APPROVAL-011 — A run waiting for a decision exposes

<span id="explanation-wf-approval-011"></span>
**Plain-language explanation.** A run waiting for a decision exposes that status and checkpoints the existing approval and operation references so restart restores the same request. This explains [WF-APPROVAL-011](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-011).

<span id="example-wf-approval-011"></span>
**Worked example.** Inspect the golden waiting checkpoint, restart recovery, and compare approval and operation IDs before and after. The recorded result makes the WF-APPROVAL-011 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-APPROVAL-012 — Rejection ends the waiting node with an

<span id="explanation-wf-approval-012"></span>
**Plain-language explanation.** Rejection ends the waiting node with an approval-required failure, creates no successor, and leaves any later attempt to a separate run and operation. This explains [WF-APPROVAL-012](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-012).

<span id="example-wf-approval-012"></span>
**Worked example.** Reject the issue-creation approval and assert no create adapter call or downstream confirm node is scheduled. The recorded result makes the WF-APPROVAL-012 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-approval-012-3"></span>
**Proposed evidence vector.**

```text
reject golden approval -> node failed approval_required, adapter_calls=0, successors=0
```

**Concrete evidence.** [artifact](../reference/schemas/approval-record.schema.json), [artifact](../reference/schemas/failure.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-012-3).

#### WF-APPROVAL-013 — Run cancellation atomically closes pending approvals and

<span id="explanation-wf-approval-013"></span>
**Plain-language explanation.** Run cancellation atomically closes pending approvals and operations that have not begun, but it cannot pretend an already started external action was cancelled. This explains [WF-APPROVAL-013](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-013).

<span id="example-wf-approval-013"></span>
**Worked example.** Cancel once before effect.started and once after it; compare the first operation's cancelled status with the second operation's retained crash-window certainty.

<span id="evidence-vector-wf-approval-013-3"></span>
**Proposed evidence vector.**

```text
cancellation timing matrix before-start|after-start -> cancelled|classify external outcome
```

**Concrete evidence.** [artifact](../reference/schemas/approval-record.schema.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-013-3).

#### WF-APPROVAL-014 — Any material change to what is being

<span id="explanation-wf-approval-014"></span>
**Plain-language explanation.** Any material change to what is being approved retires the old request and creates a new approval identity rather than editing consent in place. This explains [WF-APPROVAL-014](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-014).

<span id="example-wf-approval-014"></span>
**Worked example.** Change the issue body after approval.requested and verify the first record becomes superseded and a new approval ID binds the new argument digest.

<span id="evidence-vector-wf-approval-014-3"></span>
**Proposed evidence vector.**

```text
mutate bound preview -> old status=superseded and new approval_id
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../reference/schemas/approval-record.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-014-3).

#### WF-APPROVAL-015 — Approval request and decision evidence remains available

<span id="explanation-wf-approval-015"></span>
**Plain-language explanation.** Approval request and decision evidence remains available for at least as long as the operation it justified, even if ordinary run events expire sooner. This explains [WF-APPROVAL-015](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-015).

<span id="example-wf-approval-015"></span>
**Worked example.** Apply a retention policy that compacts normal events after 30 days but keeps operation evidence for 90 days and verify its approval evidence is still queryable on day 60.

<span id="evidence-vector-wf-approval-015-2"></span>
**Proposed evidence vector.**

```text
retention sweep event_retention=30d, operation_retention=90d at day 60 -> approval retained
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-approval-015-2).

#### WF-EFFECT-001 — One logical non-pure call keeps one operation

<span id="explanation-wf-effect-001"></span>
**Plain-language explanation.** One logical non-pure call keeps one operation identity across initial execution, retries, and reconciliation so history cannot mistake another attempt for another action. This explains [WF-EFFECT-001](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-001).

<span id="example-wf-effect-001"></span>
**Worked example.** Crash issue creation after its first adapter attempt, recover it, and show the retry uses the same operation ID with a later operation-attempt number.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-EFFECT-002 — An operation identity freezes the run attempt

<span id="explanation-wf-effect-002"></span>
**Plain-language explanation.** An operation identity freezes the run, attempt, tool definition, canonical input, effects, scopes, and retry strategy that were authorized together. This explains [WF-EFFECT-002](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-002).

<span id="example-wf-effect-002"></span>
**Worked example.** Change the issue repository or tool digest after intent is recorded and verify the old operation cannot be reused for the changed invocation.

<span id="evidence-vector-wf-effect-002-3"></span>
**Proposed evidence vector.**

```text
mutate proposal.tool_definition_digest -> operation_binding_mismatch
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../reference/schemas/approval-record.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-002-3).

#### WF-EFFECT-003 — An adapter is reached only after intent

<span id="explanation-wf-effect-003"></span>
**Plain-language explanation.** An adapter is reached only after intent is recorded and current approval, authority, and budget checks all pass. This keeps the WF-EFFECT-003 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-EFFECT-003](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-003).

<span id="example-wf-effect-003"></span>
**Worked example.** Deny authorization after a human approval and confirm the issue adapter call count remains zero even though the approval record is valid.

<span id="evidence-vector-wf-effect-003-3"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance effect --case approval-then-deny -> adapter_calls=0
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/adapter.go), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-003-3).

#### WF-EFFECT-004 — Authorization is journaled before intent while preview

<span id="explanation-wf-effect-004"></span>
**Plain-language explanation.** Authorization is journaled before intent, while preview and external calls happen outside store transactions; an approval binds only a preview digest that is already durable. This explains [WF-EFFECT-004](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-004).

<span id="example-wf-effect-004"></span>
**Worked example.** Trace issue creation and verify tool.authorization_decided precedes effect.intent_recorded, preview work holds no transaction, and approval.requested contains the persisted preview digest.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/approval-record.json).

#### WF-EFFECT-005 — The adapter receives a bounded execution context

<span id="explanation-wf-effect-005"></span>
**Plain-language explanation.** The adapter receives a bounded execution context for one operation attempt, and journal start/completion facts use that same attempt rather than the process run-attempt number. This explains [WF-EFFECT-005](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-005).

<span id="example-wf-effect-005"></span>
**Worked example.** Invoke issue creation on operation attempt two during run attempt three and verify both effect events say operation_attempt 2 while the envelope records run attempt 3.

<span id="evidence-vector-wf-effect-005-3"></span>
**Proposed evidence vector.**

```text
effect context vector operation_attempt=2, run_attempt=3 -> paired event fields remain distinct
```

**Concrete evidence.** [artifact](../reference/schemas/event-data.schema.json), [artifact](../reference/schemas/event-envelope.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-005-3).

#### WF-EFFECT-006 — A declared idempotency key comes deterministically from

<span id="explanation-wf-effect-006"></span>
**Plain-language explanation.** A declared idempotency key comes deterministically from validated input, is protected for reuse, and appears publicly only through its digest. This explains [WF-EFFECT-006](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-006).

<span id="example-wf-effect-006"></span>
**Worked example.** Call issue creation twice with the same repository and request ID and confirm the adapter receives the same protected key while events contain only a stable digest.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/approval-record.json).

#### WF-EFFECT-007 — Every tool finishes with one of five

<span id="explanation-wf-effect-007"></span>
**Plain-language explanation.** Every tool finishes with one of five meanings, and a later cancellation cannot erase the operation's already known result. This explains [WF-EFFECT-007](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-007).

<span id="example-wf-effect-007"></span>
**Worked example.** Record a successful issue write, then cancel its run before the next node and verify the operation remains ok while the run reflects cancellation or partial completion separately.

**Concrete evidence.** [artifact](../reference/schemas/tool-outcome.schema.json), [artifact](../examples/issue-triage/fixtures/tool-outcome-create.json), [artifact](../reference/schemas/run-projection.schema.json).

#### WF-EFFECT-008 — Partial and uncertain external results carry safe

<span id="explanation-wf-effect-008"></span>
**Plain-language explanation.** Partial and uncertain external results carry safe evidence and remain visible in the graph or run result unless explicit logic proves a safe resolution. This explains [WF-EFFECT-008](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-008).

<span id="example-wf-effect-008"></span>
**Worked example.** Return unknown after a lost acknowledgement and verify the node and run become outcome_unknown rather than ordinary failed or succeeded.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/failure.json), [artifact](../reference/schemas/tool-outcome.schema.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json).

#### WF-EFFECT-009 — Transport clues count as completion evidence only

<span id="explanation-wf-effect-009"></span>
**Plain-language explanation.** Transport clues count as completion evidence only when the adapter contract defines their meaning and tests the relevant failure windows. This explains [WF-EFFECT-009](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-009).

<span id="example-wf-effect-009"></span>
**Worked example.** Return HTTP 202 and drop the connection before a provider receipt; without a tested receipt rule, classify the effect as unknown rather than successful.

<span id="evidence-vector-wf-effect-009-2"></span>
**Proposed evidence vector.**

```text
adapter vector http_status=202, receipt=missing, connection=closed -> outcome=unknown
```

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/adapter.go), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-009-2).

#### WF-EFFECT-010 — A started operation with no terminal record

<span id="explanation-wf-effect-010"></span>
**Plain-language explanation.** A started operation with no terminal record stays in doubt after a crash because local silence cannot prove what the external system did. This explains [WF-EFFECT-010](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-010).

<span id="example-wf-effect-010"></span>
**Worked example.** Kill the process after effect.started and external commit but before effect.completed, then inspect recovery classification. The recorded result makes the WF-EFFECT-010 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-effect-010-3"></span>
**Proposed evidence vector.**

```text
fault inject after remote commit before local outcome -> operation=in_doubt
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../reference/conformance/SCENARIO_CATALOG.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-010-3).

#### WF-EFFECT-011 — Each retry policy has one safety meaning

<span id="explanation-wf-effect-011"></span>
**Plain-language explanation.** Each retry policy has one safety meaning: retry verified reads, reuse one mutation key, reconcile external evidence, or preserve uncertainty without automatic replay. This explains [WF-EFFECT-011](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-011).

<span id="example-wf-effect-011"></span>
**Worked example.** Run the same crash window through four tools configured for safe_retry, idempotency_key, reconcile, and never_auto_retry and compare adapter calls and outcomes.

<span id="evidence-vector-wf-effect-011-2"></span>
**Proposed evidence vector.**

```text
wayfoundry conformance effect --matrix retry-policies --crash after-effect-start -> four policy-specific traces
```

**Concrete evidence.** [artifact](../reference/conformance/SCENARIO_CATALOG.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-011-2).

#### WF-EFFECT-012 — Automatic retry ends as soon as certainty

<span id="explanation-wf-effect-012"></span>
**Plain-language explanation.** Automatic retry ends as soon as certainty, time, budget, authority, or binding safety is lost. This keeps the WF-EFFECT-012 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-EFFECT-012](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-012).

<span id="example-wf-effect-012"></span>
**Worked example.** Exhaust the remaining tool-call budget before an idempotent retry and verify no new effect attempt starts. The recorded result makes the WF-EFFECT-012 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-effect-012-3"></span>
**Proposed evidence vector.**

```text
retry vector remaining_tool_calls=0 -> no effect.started and budget_exhausted
```

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/checkpoints.json), [artifact](../reference/schemas/failure.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-012-3).

#### WF-EFFECT-013 — A delayed adapter reply can finish only

<span id="explanation-wf-effect-013"></span>
**Plain-language explanation.** A delayed adapter reply can finish only the still-current started attempt under the current owner; contradictory late evidence is preserved as an incident, not a history edit. This explains [WF-EFFECT-013](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-013).

<span id="example-wf-effect-013"></span>
**Worked example.** Reconcile an operation to completed under owner epoch 8, then deliver a conflicting response from epoch 7 and verify the terminal record is unchanged.

<span id="evidence-vector-wf-effect-013-2"></span>
**Proposed evidence vector.**

```text
late-response vector stored_epoch=8, response_epoch=7, reconciled=completed -> incident recorded, outcome unchanged
```

**Concrete evidence.** [artifact](../reference/schemas/event-data.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-013-2).

#### WF-EFFECT-014 — Reconciliation is a read-only evidence check scoped

<span id="explanation-wf-effect-014"></span>
**Plain-language explanation.** Reconciliation is a read-only evidence check scoped to one stable operation and cannot perform or repeat the mutation it is investigating. This explains [WF-EFFECT-014](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-014).

<span id="example-wf-effect-014"></span>
**Worked example.** Give reconcile the issue operation ID, key digest, normalized issue scope, and provider receipt contract, then block any write-capable adapter method.

<span id="evidence-vector-wf-effect-014-3"></span>
**Proposed evidence vector.**

```text
analyzer input reconcile handler calling Create -> compile failure effect_capability_forbidden
```

**Concrete evidence.** [artifact](../build/tool-authoring.md), [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/adapter.go), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-014-3).

#### WF-EFFECT-015 — Every reconciliation try is visible as a

<span id="explanation-wf-effect-015"></span>
**Plain-language explanation.** Every reconciliation try is visible as a start/completion pair and spends the same bounded resources as other external checks. This explains [WF-EFFECT-015](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-015).

<span id="example-wf-effect-015"></span>
**Worked example.** Run two unsuccessful reconciliation attempts and verify two start/completion pairs plus two read checks and the corresponding tool-call, retry, and elapsed-time budget charges.

<span id="evidence-vector-wf-effect-015-3"></span>
**Proposed evidence vector.**

```text
reconciliation attempts=2 -> two effect.reconciliation_started/completed pairs, read_attempts=2, and matching tool-call, retry, and elapsed-time budget charges
```

**Concrete evidence.** [artifact](../reference/schemas/event-data.schema.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-015-3).

#### WF-EFFECT-016 — Reconciliation reports completed absent or unknown only

<span id="explanation-wf-effect-016"></span>
**Plain-language explanation.** Reconciliation reports completed, absent, or unknown; only proven absence can open a new effect attempt, and policy plus budgets still gate it. This explains [WF-EFFECT-016](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-016).

<span id="example-wf-effect-016"></span>
**Worked example.** Return absent for a stable provider key with one retry remaining, then show a new numbered attempt can start after authorization; return unknown and show it cannot.

<span id="evidence-vector-wf-effect-016-2"></span>
**Proposed evidence vector.**

```text
reconcile result matrix completed|absent|unknown -> reuse outcome|conditional new attempt|no automatic attempt
```

**Concrete evidence.** [artifact](../build/tool-authoring.md), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-016-2).

#### WF-EFFECT-017 — Reconciliation evidence is retained by digest with

<span id="explanation-wf-effect-017"></span>
**Plain-language explanation.** Reconciliation evidence is retained by digest with a safe event summary, allowing later verification without placing sensitive provider material in the journal. This explains [WF-EFFECT-017](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-017).

<span id="example-wf-effect-017"></span>
**Worked example.** Store a provider receipt as a protected artifact, emit its digest and redacted summary, then verify the retained bytes reproduce that digest.

<span id="evidence-vector-wf-effect-017-3"></span>
**Proposed evidence vector.**

```text
reconciliation receipt bytes -> artifact digest plus redacted event summary
```

**Concrete evidence.** [artifact](../reference/schemas/artifact-reference.schema.json), [artifact](../reference/schemas/event-data.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-017-3).

#### WF-EFFECT-018 — Undoing a completed external action is another

<span id="explanation-wf-effect-018"></span>
**Plain-language explanation.** Undoing a completed external action is another explicit effect with its own authority and approval, never a rewrite of the original outcome. This explains [WF-EFFECT-018](../reference/specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-018).

<span id="example-wf-effect-018"></span>
**Worked example.** After issue creation succeeds, run a separately declared close-issue tool and show both operations and outcomes remain in history. The recorded result makes the WF-EFFECT-018 distinction visible without relying on an unstated runtime choice.

<span id="evidence-vector-wf-effect-018-2"></span>
**Proposed evidence vector.**

```text
compensation vector create_issue=ok then close_issue=ok -> two operation IDs and two immutable outcomes
```

**Concrete evidence.** [artifact](../reference/schemas/tool-outcome.schema.json), [proposed input output](effects-and-approvals.md#evidence-vector-wf-effect-018-2).

#### WF-SECURITY-001 — Authorization matches a complete closed tuple authenticated

<span id="explanation-wf-security-001"></span>
**Plain-language explanation.** Authorization matches a complete closed tuple: authenticated principal identity and class, graph, tool, all effects and normalized scopes, environment, action, and current policy digest. Missing dimensions and wildcards never broaden a grant. This explains [WF-SECURITY-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-001).

<span id="example-wf-security-001"></span>
**Worked example.** Ada's invoke grant for create-issue in development does not authorize approval, production, or an additional communicate effect. Every concrete field must match.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/policies.yaml), planned fixture `docs/reference/conformance/cases/foundation/authorization-tuple.json` (implementation gate).

#### WF-SECURITY-002 — Policy failure always denies The resolved policy

<span id="explanation-wf-security-002"></span>
**Plain-language explanation.** Policy failure always denies. The resolved policy has globally unique rule identities and a canonical digest over validated, non-secret content, so decisions can name exactly what authorized them. This explains [WF-SECURITY-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-002).

<span id="example-wf-security-002"></span>
**Worked example.** If policies.yaml cannot be loaded, issue creation remains denied. Two rules sharing an ID are rejected before their policy digest is accepted.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/policies.yaml), [artifact](../reference/schemas/policies-config.schema.json).

#### WF-SECURITY-003 — Every tool authorization leaves a complete audit

<span id="explanation-wf-security-003"></span>
**Plain-language explanation.** Every tool authorization leaves a complete audit fact with decision inputs, policy digest, matched rule or default denial, approval context, and safe reason. An allowed decision always names the grant that allowed it. This explains [WF-SECURITY-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-003).

<span id="example-wf-security-003"></span>
**Worked example.** The issue-creation authorization event records Ada's class, action, environment, effects, scopes, policy digest, approval ID, and matched grant before effect execution.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../reference/schemas/event-data.schema.json).

#### WF-SECURITY-004 — Secrets enter execution only through opaque context

<span id="explanation-wf-security-004"></span>
**Plain-language explanation.** Secrets enter execution only through opaque context references and remain outside every author-visible, persisted, logged, prompted, approved, or visualized value. Normal tool contracts never become secret transport. This explains [WF-SECURITY-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-004).

<span id="example-wf-security-004"></span>
**Worked example.** The configured provider receives a secret reference through bootstrap, while the prompt, manifest, event journal, ArtifactRef, and viewer contain no resolved credential bytes.

**Concrete evidence.** [artifact](../examples/issue-triage/source/config/models.yaml), [artifact](../examples/issue-triage/fixtures/manifest.json).

#### WF-SECURITY-005 — Sensitive log and event fields are removed

<span id="explanation-wf-security-005"></span>
**Plain-language explanation.** Sensitive log and event fields are removed before bytes leave memory for storage or transport. Deleting them later cannot undo exposure to a sink, replica, or listener. This explains [WF-SECURITY-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-005).

<span id="example-wf-security-005"></span>
**Worked example.** The approval event is redacted before its canonical journal bytes are committed. A pipeline that writes raw arguments and scrubs them afterward fails the boundary.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), planned fixture `docs/reference/conformance/cases/foundation/pre-persistence-redaction.json` (implementation gate).

#### WF-SECURITY-006 — Approval confirms a human or trusted decision

<span id="explanation-wf-security-006"></span>
**Plain-language explanation.** Approval confirms a human or trusted decision about one proposal; authorization independently checks current policy. When both apply, neither result can stand in for the other. This explains [WF-SECURITY-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-006).

<span id="example-wf-security-006"></span>
**Worked example.** Ada approves issue creation, but a policy change removes her invoke grant before execution. Fresh authorization denies the effect despite the valid approval.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../examples/issue-triage/fixtures/events.json).

#### WF-SECURITY-007 — Static checks catch accidental boundary violations in

<span id="explanation-wf-security-007"></span>
**Plain-language explanation.** Static checks catch accidental boundary violations in trusted application code; they do not contain malicious Go. Running untrusted authors requires a separate process, operating-system, or infrastructure isolation boundary. This explains [WF-SECURITY-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-007).

<span id="example-wf-security-007"></span>
**Worked example.** The compiler rejects a direct HTTP import in a graph package, but that analyzer is not advertised as protection against deliberately hostile native code.

**Concrete evidence.** [artifact](../reference/specification/APPLICATION_CONVENTIONS.md), planned fixture `docs/reference/conformance/cases/foundation/untrusted-code-isolation-claim.json` (implementation gate).

#### WF-SECURITY-008 — Harness internals may maintain execution records and

<span id="explanation-wf-security-008"></span>
**Plain-language explanation.** Harness internals may maintain execution records and run-owned evidence, but they cannot become hidden domain-effect channels. Shared mutations, publishing, deletion, and communication always pass through a declared category-compatible tool. This explains [WF-SECURITY-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-008).

<span id="example-wf-security-008"></span>
**Worked example.** Checkpoint storage may save node state, but it cannot update the authoritative issue tracker. Creating an issue remains an explicit write tool operation.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/foundation/harness-effect-bypass.json` (implementation gate).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
