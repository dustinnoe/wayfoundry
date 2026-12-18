---
title: Requirement assertion catalog
status: alpha
normative: false
---

# Requirement assertion catalog

!!! info "Explanatory, non-normative"

    This page makes the requirement-scoped conformance cases searchable. The linked specification text remains authoritative.

Each assertion states the setup, action, observation, and expected result for one normative requirement. The same records are available in [`SCENARIO_CATALOG.json`](SCENARIO_CATALOG.json).

<span id="wf-assert-api-001"></span>
## WF-ASSERT-API-001: WF-API-001

**Requirement.** [WF-API-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-001)  
**Guide.** [Runtime API Guide](../../build/runtime-api.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-api-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-api-001)  
**Case.** `WF-SCENARIO-EVIDENCE-API-001` · `failure` · `L1`

**Given:** A compiled public interface with the CancelRun operation removed while the other seven operations remain.

**When:** The conformance client enumerates the transport-neutral runtime operations.

**Observe:** The interface exposes seven operations and has no callable cancellation boundary.

**Expect:** Validation rejects the interface with PUBLIC_OPERATION_MISSING and identifies CancelRun.

<span id="wf-assert-api-002"></span>
## WF-ASSERT-API-002: WF-API-002

**Requirement.** [WF-API-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-002)  
**Guide.** [Runtime API Guide](../../build/runtime-api.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-api-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-api-002)  
**Case.** `WF-SCENARIO-EVIDENCE-API-002` · `failure` · `L1`

**Given:** Two authenticated StartRun mutations reuse one idempotency key with different canonical issue identifiers.

**When:** The second mutation reaches the public acceptance boundary.

**Observe:** The stored key resolves to canonical arguments different from the second request.

**Expect:** The second mutation returns conflict and creates no additional workflow or run.

<span id="wf-assert-api-003"></span>
## WF-ASSERT-API-003: WF-API-003

**Requirement.** [WF-API-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-003)  
**Guide.** [Runtime API Guide](../../build/runtime-api.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-api-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-api-003)  
**Case.** `WF-SCENARIO-EVIDENCE-API-003` · `failure` · `L1`

**Given:** An authorized StartRun request for the issue-triage graph whose input omits the required issue_id field.

**When:** StartRun performs its checks before accepting the run.

**Observe:** Input contract validation fails before workflow and run identifiers are committed.

**Expect:** StartRun returns CONTRACT_VALIDATION_FAILED and accepts no workflow or run.

<span id="wf-assert-api-004"></span>
## WF-ASSERT-API-004: WF-API-004

**Requirement.** [WF-API-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-004)  
**Guide.** [Runtime API Guide](../../build/runtime-api.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-api-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-api-004)  
**Case.** `WF-SCENARIO-EVIDENCE-API-004` · `failure` · `L2`

**Given:** A StartRun intent and event commit successfully, but the transport loses the response before delivery.

**When:** The caller observes the failed transport at the acceptance boundary.

**Observe:** The transport cannot prove rejection even though durable inspection can find the committed intent.

**Expect:** The boundary reports acceptance_unknown rather than success or proven rejection.

<span id="wf-assert-api-005"></span>
## WF-ASSERT-API-005: WF-API-005

**Requirement.** [WF-API-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-005)  
**Guide.** [Runtime API Guide](../../build/runtime-api.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-api-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-api-005)  
**Case.** `WF-SCENARIO-EVIDENCE-API-005` · `acceptance` · `L1`

**Given:** A retained issue-triage journal through sequence 42 and a consumer cursor after sequence 41.

**When:** The consumer resumes StreamEvents with the saved run identifier and sequence.

**Observe:** The response begins with sequence 42 and labels the current stream boundary separately.

**Expect:** The response distinguishes current_end from retention_lost with no ambiguous empty result.

<span id="wf-assert-api-006"></span>
## WF-ASSERT-API-006: WF-API-006

**Requirement.** [WF-API-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-006)  
**Guide.** [Runtime API Guide](../../build/runtime-api.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-api-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-api-006)  
**Case.** `WF-SCENARIO-EVIDENCE-API-006` · `failure` · `L1`

**Given:** A public conflict failure record with its retry_hint field removed.

**When:** The transport validates the failure before returning it to the caller.

**Observe:** The response still has an HTTP status but lacks required transport-independent retry guidance.

**Expect:** Contract validation rejects the response because all five public failure fields are required.

<span id="wf-assert-api-007"></span>
## WF-ASSERT-API-007: WF-API-007

**Requirement.** [WF-API-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-api-007)  
**Guide.** [Runtime API Guide](../../build/runtime-api.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-api-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-api-007)  
**Case.** `WF-SCENARIO-EVIDENCE-API-007` · `failure` · `L1`

**Given:** A StartRun response mutated to include a live NodeContext object beside its public identifiers.

**When:** The response crosses the process and language interface contract.

**Observe:** The added value is a runtime-native execution object rather than a versioned contract record.

**Expect:** Validation rejects the response with PUBLIC_RUNTIME_OBJECT_FORBIDDEN before it reaches the caller.

<span id="wf-assert-approval-001"></span>
## WF-ASSERT-APPROVAL-001: WF-APPROVAL-001

**Requirement.** [WF-APPROVAL-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-001)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-001)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-001` · `failure` · `L1`

**Given:** A persisted approval and decision repeat one canonical binding digest.

**When:** Any bound field is changed before resume and the digest is recomputed.

**Observe:** The proposal, decision, and event digest comparison no longer agrees.

**Expect:** Resume returns stale or conflict and the effect is not started.

<span id="wf-assert-approval-002"></span>
## WF-ASSERT-APPROVAL-002: WF-APPROVAL-002

**Requirement.** [WF-APPROVAL-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-002)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-002)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-002` · `failure` · `L1`

**Given:** A write has no trusted waiver matching principal, action, resource, environment, definition, and validity window.

**When:** Graph state or model output attempts to skip approval.

**Observe:** Policy evaluation ignores the untrusted value and emits an approval request.

**Expect:** The run waits and no adapter call occurs.

<span id="wf-assert-approval-003"></span>
## WF-ASSERT-APPROVAL-003: WF-APPROVAL-003

**Requirement.** [WF-APPROVAL-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-003)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-003)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-003` · `failure` · `L1`

**Given:** A destroy or communicate operation has an unbounded or incomplete preview.

**When:** The runtime validates the preview before requesting approval.

**Observe:** The required bounded target or destination/content digest is absent.

**Expect:** No approval is published and the operation fails closed.

<span id="wf-assert-approval-004"></span>
## WF-ASSERT-APPROVAL-004: WF-APPROVAL-004

**Requirement.** [WF-APPROVAL-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-004)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-004)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-004` · `acceptance` · `L1`

**Given:** An approval input mixes actionable facts with sensitive values.

**When:** Redaction policy creates the persisted reviewer view. The action is evaluated under the exact WF-APPROVAL-004 rule.

**Observe:** The action, scope, and consequences remain understandable, while each omitted sensitive value is accounted for safely.

**Expect:** No secret appears in approval records, events, or inspection output.

<span id="wf-assert-approval-005"></span>
## WF-ASSERT-APPROVAL-005: WF-APPROVAL-005

**Requirement.** [WF-APPROVAL-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-005)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-005)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-005` · `failure` · `L1`

**Given:** Two actors concurrently try to move one pending approval to different terminal statuses.

**When:** Both issue compare-and-swap decisions against the same record version.

**Observe:** One transition commits; the other sees conflict, and the winner's source/principal fields match its status class.

**Expect:** The record never contains two decisions or a mismatched status and binding.

<span id="wf-assert-approval-006"></span>
## WF-ASSERT-APPROVAL-006: WF-APPROVAL-006

**Requirement.** [WF-APPROVAL-006](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-006)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-006)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-006` · `failure` · `L1`

**Given:** A deciding principal is unauthenticated, has the wrong class or grant, or is the requester without an explicit self-approval rule.

**When:** The approval decision is authorized against current policy.

**Observe:** No matching approve grant and rule evidence can be recorded.

**Expect:** The decision is not committed; the approval remains pending until a valid principal decides it or a defined runtime terminal transition occurs.

<span id="wf-assert-approval-007"></span>
## WF-ASSERT-APPROVAL-007: WF-APPROVAL-007

**Requirement.** [WF-APPROVAL-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-007)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-007)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-007` · `acceptance` · `L1`

**Given:** A client has a stable decision idempotency key for one approval.

**When:** It repeats an identical decision and then submits a different decision under that key.

**Observe:** The duplicate returns the original identity without another event; the changed decision reports conflict.

**Expect:** Only one terminal decision is durable. The result preserves the safety boundary described by WF-APPROVAL-007.

<span id="wf-assert-approval-008"></span>
## WF-ASSERT-APPROVAL-008: WF-APPROVAL-008

**Requirement.** [WF-APPROVAL-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-008)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-008)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-008` · `failure` · `L1`

**Given:** An approved record is bound to one operation and normalized resource scope.

**When:** Another operation or changed scope presents that approval.

**Observe:** Operation and binding identities do not match the approved record.

**Expect:** The effect is blocked and a fresh approval is required.

<span id="wf-assert-approval-009"></span>
## WF-ASSERT-APPROVAL-009: WF-APPROVAL-009

**Requirement.** [WF-APPROVAL-009](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-009)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-009)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-009` · `failure` · `L1`

**Given:** A valid approval exists but authorization policy has changed to deny the operation.

**When:** The runtime performs its effect-start checks. The action is evaluated under the exact WF-APPROVAL-009 rule.

**Observe:** The fresh authorization decision is denial and no effect.started event appears.

**Expect:** Approval does not override the later denial. The result preserves the safety boundary described by WF-APPROVAL-009.

<span id="wf-assert-approval-010"></span>
## WF-ASSERT-APPROVAL-010: WF-APPROVAL-010

**Requirement.** [WF-APPROVAL-010](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-010)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-010)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-010` · `acceptance` · `L2`

**Given:** A checkpoint retains a pending approval whose persisted UTC deadline has passed during downtime.

**When:** Recovery classifies approvals using its trusted clock. The action is evaluated under the exact WF-APPROVAL-010 rule.

**Observe:** A runtime-sourced expiry decision is committed before any effect work becomes claimable.

**Expect:** The expired approval can never start the operation.

<span id="wf-assert-approval-011"></span>
## WF-ASSERT-APPROVAL-011: WF-APPROVAL-011

**Requirement.** [WF-APPROVAL-011](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-011)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-011)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-011` · `acceptance` · `L2`

**Given:** A run and node are waiting_approval at a committed checkpoint.

**When:** The process restarts and recovers that checkpoint. The action is evaluated under the exact WF-APPROVAL-011 rule.

**Observe:** The same approval and operation references remain pending with no duplicate request event.

**Expect:** Inspection continues to show waiting_approval until one terminal decision occurs.

<span id="wf-assert-approval-012"></span>
## WF-ASSERT-APPROVAL-012: WF-APPROVAL-012

**Requirement.** [WF-APPROVAL-012](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-012)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-012)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-012` · `failure` · `L1`

**Given:** A node is suspended on a pending write approval.

**When:** An authorized principal rejects the request. The action is evaluated under the exact WF-APPROVAL-012 rule.

**Observe:** The approval becomes rejected, the node records approval_required, and no successor or effect start appears.

**Expect:** The rejected operation cannot be continued through a graph branch.

<span id="wf-assert-approval-013"></span>
## WF-ASSERT-APPROVAL-013: WF-APPROVAL-013

**Requirement.** [WF-APPROVAL-013](../specification/PERSISTENCE_AND_RECOVERY.md#wf-approval-013)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-approval-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-approval-013)  
**Case.** `WF-SCENARIO-EVIDENCE-APPROVAL-013` · `acceptance` · `L1`

**Given:** A run has one pending approval and another operation already marked started.

**When:** A durable cancellation commits. The action is evaluated under the exact WF-APPROVAL-013 rule.

**Observe:** Pending approval and unstarted work become cancelled while the started operation remains subject to completion or unknown classification.

**Expect:** Cancellation never erases possible external work. The result preserves the safety boundary described by WF-APPROVAL-013.

<span id="wf-assert-artifact-001"></span>
## WF-ASSERT-ARTIFACT-001: WF-ARTIFACT-001

**Requirement.** [WF-ARTIFACT-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-001)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-artifact-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-artifact-001)  
**Case.** `WF-SCENARIO-EVIDENCE-ARTIFACT-001` · `failure` · `L1`

**Given:** A node attempts to place a two-megabyte binary report directly into state.

**When:** State validation applies the inline and serialized-size limits.

**Observe:** The value exceeds the inline threshold and is durable evidence.

**Expect:** The write is rejected until bytes are committed as an artifact.

<span id="wf-assert-artifact-002"></span>
## WF-ASSERT-ARTIFACT-002: WF-ARTIFACT-002

**Requirement.** [WF-ARTIFACT-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-002)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-artifact-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-artifact-002)  
**Case.** `WF-SCENARIO-EVIDENCE-ARTIFACT-002` · `failure` · `L1`

**Given:** An ArtifactRef includes a signed object-store URL beside its digest.

**When:** The closed public artifact schema validates the reference.

**Observe:** A time-limited credential and provider locator cross the application boundary.

**Expect:** Validation rejects the reference and does not expose the URL.

<span id="wf-assert-artifact-003"></span>
## WF-ASSERT-ARTIFACT-003: WF-ARTIFACT-003

**Requirement.** [WF-ARTIFACT-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-003)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-artifact-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-artifact-003)  
**Case.** `WF-SCENARIO-EVIDENCE-ARTIFACT-003` · `failure` · `L2`

**Given:** A transaction attempts to append artifact.committed before byte storage commit succeeds.

**When:** The artifact and journal commit-order guard validates the operation.

**Observe:** The proposed public reference has no durable verified content behind it.

**Expect:** Event publication is blocked until hashing and byte commit finish.

<span id="wf-assert-artifact-004"></span>
## WF-ASSERT-ARTIFACT-004: WF-ARTIFACT-004

**Requirement.** [WF-ARTIFACT-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-004)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-artifact-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-artifact-004)  
**Case.** `WF-SCENARIO-EVIDENCE-ARTIFACT-004` · `failure` · `L2`

**Given:** Stored artifact bytes no longer match the reference digest after tampering.

**When:** An authorized caller reads the artifact through its adapter.

**Observe:** Recomputed digest differs from the immutable expected digest.

**Expect:** The read returns dependency failure and emits a security alert.

<span id="wf-assert-artifact-005"></span>
## WF-ASSERT-ARTIFACT-005: WF-ARTIFACT-005

**Requirement.** [WF-ARTIFACT-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-005)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-artifact-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-artifact-005)  
**Case.** `WF-SCENARIO-EVIDENCE-ARTIFACT-005` · `acceptance` · `L1`

**Given:** A caller may inspect the run but is unauthorized for confidential artifact bytes.

**When:** Inspection resolves the artifact reference under independent authorization.

**Observe:** Safe metadata is permitted while byte content is denied.

**Expect:** The response carries a redacted placeholder and no content locator.

<span id="wf-assert-artifact-006"></span>
## WF-ASSERT-ARTIFACT-006: WF-ARTIFACT-006

**Requirement.** [WF-ARTIFACT-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-artifact-006)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-artifact-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-artifact-006)  
**Case.** `WF-SCENARIO-EVIDENCE-ARTIFACT-006` · `failure` · `L2`

**Given:** An event payload adds the object-store bucket and key for an artifact.

**When:** Public event validation checks the locator-free ArtifactRef boundary.

**Observe:** Private adapter persistence details have leaked into canonical run history.

**Expect:** The event is rejected before the locator can be committed.

<span id="wf-assert-author-001"></span>
## WF-ASSERT-AUTHOR-001: WF-AUTHOR-001

**Requirement.** [WF-AUTHOR-001](../specification/AUTHORING_API.md#wf-author-001)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-001)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-001` · `acceptance` · `L1`

**Given:** Identical conventional source is placed under two valid Go module paths.

**When:** Each copy is checked and generated. The action is evaluated under the exact WF-AUTHOR-001 rule.

**Observe:** Definition identities, generated bindings, reflection calls, and init registrations are compared.

**Expect:** Semantic output matches and no forbidden discovery mechanism is required.

<span id="wf-assert-author-002"></span>
## WF-ASSERT-AUTHOR-002: WF-AUTHOR-002

**Requirement.** [WF-AUTHOR-002](../specification/AUTHORING_API.md#wf-author-002)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-002)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-002` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-002, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Argument, node/edge builders, graph/tool references, outcome and reasoning-program representations are closed. Application code must not implement, serialize, or persist runtime representations.

<span id="wf-assert-author-003"></span>
## WF-ASSERT-AUTHOR-003: WF-AUTHOR-003

**Requirement.** [WF-AUTHOR-003](../specification/AUTHORING_API.md#wf-author-003)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-003)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-003` · `failure` · `L1`

**Given:** A topology call receives an arbitrary string and user-defined value through any slots.

**When:** The Wayfoundry static grammar validates arguments. The action is evaluated under the exact WF-AUTHOR-003 rule.

**Observe:** Go type-check result, Wayfoundry diagnostics, and generated files are captured.

**Expect:** Static checking rejects both values and generation does not begin.

<span id="wf-assert-author-004"></span>
## WF-ASSERT-AUTHOR-004: WF-AUTHOR-004

**Requirement.** [WF-AUTHOR-004](../specification/AUTHORING_API.md#wf-author-004)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-004)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-004` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-004, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Graph constructors accept optional Uses, Models, Limits, and Init in any order alongside flow.Edges or flow.Chain and explicit regions while inheriting finite defaults.

<span id="wf-assert-author-005"></span>
## WF-ASSERT-AUTHOR-005: WF-AUTHOR-005

**Requirement.** [WF-AUTHOR-005](../specification/AUTHORING_API.md#wf-author-005)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-005)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-005` · `failure` · `L1`

**Given:** A Graph declaration has a purpose sentence but no observable-semantics sentence.

**When:** Comment normalization builds semantic metadata. The action is evaluated under the exact WF-AUTHOR-005 rule.

**Observe:** Parsed fields, digest input, and public contract are captured.

**Expect:** Compilation fails for incomplete semantic documentation rather than inventing semantics.

<span id="wf-assert-author-006"></span>
## WF-ASSERT-AUTHOR-006: WF-AUTHOR-006

**Requirement.** [WF-AUTHOR-006](../specification/AUTHORING_API.md#wf-author-006)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-006)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-006` · `acceptance` · `L1`

**Given:** A graph has reachable Finish and an unhandled child outcome_unknown path.

**When:** Closed-world outcome analysis completes. The action is evaluated under the exact WF-AUTHOR-006 rule.

**Observe:** Reachable constructors, handling proofs, and emitted possible_outcomes are compared.

**Expect:** The manifest conservatively includes failed, succeeded, and outcome_unknown.

<span id="wf-assert-author-007"></span>
## WF-ASSERT-AUTHOR-007: WF-AUTHOR-007

**Requirement.** [WF-AUTHOR-007](../specification/AUTHORING_API.md#wf-author-007)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-007)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-007` · `failure` · `L1`

**Given:** Uses repeats one tool reference and Models repeats one resolved profile name.

**When:** Declaration sets are resolved and canonicalized. The action is evaluated under the exact WF-AUTHOR-007 rule.

**Observe:** Resolved IDs, duplicate diagnostics, and manifest binding order are inspected.

**Expect:** Both duplicates are rejected and no runtime priority is inferred from source order.

<span id="wf-assert-author-008"></span>
## WF-ASSERT-AUTHOR-008: WF-AUTHOR-008

**Requirement.** [WF-AUTHOR-008](../specification/AUTHORING_API.md#wf-author-008)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-008)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-008` · `failure` · `L1`

**Given:** A graph limit exceeds its inherited ceiling while another limit is zero.

**When:** Effective limits are resolved. The action is evaluated under the exact WF-AUTHOR-008 rule.

**Observe:** Each requested, inherited, and effective value is recorded.

**Expect:** The widening request fails and zero is treated as no override, not unlimited.

<span id="wf-assert-author-009"></span>
## WF-ASSERT-AUTHOR-009: WF-AUTHOR-009

**Requirement.** [WF-AUTHOR-009](../specification/AUTHORING_API.md#wf-author-009)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-009)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-009` · `failure` · `L1`

**Given:** A task directory uses the context constructor with a non-package State type.

**When:** Constructor identity and type arguments are validated. The action is evaluated under the exact WF-AUTHOR-009 rule.

**Observe:** Derived category and expected/actual contract types are captured.

**Expect:** Both mismatches prevent graph generation. The result preserves the safety boundary described by WF-AUTHOR-009.

<span id="wf-assert-author-010"></span>
## WF-ASSERT-AUTHOR-010: WF-AUTHOR-010

**Requirement.** [WF-AUTHOR-010](../specification/AUTHORING_API.md#wf-author-010)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-010)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-010` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-010, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Graph declarations use only approved static forms, direct handler references, and same-file scalar constants while rejecting computed or dynamically assembled builders.

<span id="wf-assert-author-011"></span>
## WF-ASSERT-AUTHOR-011: WF-AUTHOR-011

**Requirement.** [WF-AUTHOR-011](../specification/AUTHORING_API.md#wf-author-011)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-011)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-011` · `failure` · `L1`

**Given:** A join handler is used as an ordinary sequence element.

**When:** The compiler resolves handler role signatures. The action is evaluated under the exact WF-AUTHOR-011 rule.

**Observe:** Expected role, actual parameters, and node generation are inspected.

**Expect:** An ordinary Task/Context node has signature `func(flow.NodeContext, State) (State, error)`. Initializers, routers, joins, items, approvals, call mappers, reducers, reasoning steps and finish handlers must use their specialized signatures. An orchestrator has no ordinary state-transforming work nodes after initialization; its reducers own state updates.

<span id="wf-assert-author-012"></span>
## WF-ASSERT-AUTHOR-012: WF-AUTHOR-012

**Requirement.** [WF-AUTHOR-012](../specification/AUTHORING_API.md#wf-author-012)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-012)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-012` · `failure` · `L1`

**Given:** An exported handler referenced by Graph is declared in a nonconventional helper file.

**When:** Handler identity is derived. The action is evaluated under the exact WF-AUTHOR-012 rule.

**Observe:** File, symbol, proposed node ID, and diagnostics are captured.

**Expect:** Work handler references are direct exported functions in nodes.go or optional node_<lower_snake>.go files with deterministic identities derived from symbol names.

<span id="wf-assert-author-013"></span>
## WF-ASSERT-AUTHOR-013: WF-AUTHOR-013

**Requirement.** [WF-AUTHOR-013](../specification/AUTHORING_API.md#wf-author-013)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-013)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-013` · `failure` · `L1`

**Given:** A node has a committed artifact and then returns modified state with a non-nil structured error.

**When:** The attempt completes. The action is evaluated under the exact WF-AUTHOR-013 rule.

**Observe:** State checkpoints, artifact facts, failure class, and successor readiness are inspected.

**Expect:** Returned state is discarded, the artifact fact remains, and the closed failure interpretation is used.

<span id="wf-assert-author-014"></span>
## WF-ASSERT-AUTHOR-014: WF-AUTHOR-014

**Requirement.** [WF-AUTHOR-014](../specification/AUTHORING_API.md#wf-author-014)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-014)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-014` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-014, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Nodes must declare each work node exactly once. Edges must contain one StartAt and all transitions explicitly. A non-success propagates unless an explicit outcome edge or region semantics handles it. Declaration order does not imply execution.

<span id="wf-assert-author-015"></span>
## WF-ASSERT-AUTHOR-015: WF-AUTHOR-015

**Requirement.** [WF-AUTHOR-015](../specification/AUTHORING_API.md#wf-author-015)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-015)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-015` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-015, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Finish must be terminal and explicitly project State to public Output. Every successfully reachable path ends at Finish; output is never inferred.

<span id="wf-assert-author-016"></span>
## WF-ASSERT-AUTHOR-016: WF-AUTHOR-016

**Requirement.** [WF-AUTHOR-016](../specification/AUTHORING_API.md#wf-author-016)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-016)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-016` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-016, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** A local Router declaration must appear only in a Task or Context Graph and have unique literal Route edges plus exactly one Default edge. A route selects its matching edge; an unmatched route selects Default.

<span id="wf-assert-author-017"></span>
## WF-ASSERT-AUTHOR-017: WF-AUTHOR-017

**Requirement.** [WF-AUTHOR-017](../specification/AUTHORING_API.md#wf-author-017)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-017)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-017)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-017` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-017, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Router handlers in all three graph categories remain deterministic and effect-free, and any router error fails the enclosing graph instance.

<span id="wf-assert-author-018"></span>
## WF-ASSERT-AUTHOR-018: WF-AUTHOR-018

**Requirement.** [WF-AUTHOR-018](../specification/AUTHORING_API.md#wf-author-018)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-018)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-018)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-018` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-018, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Parallel regions declare a fork, at least two ordered isolated branches, and one join whose declaration-order results preserve sealed partial and unknown certainty.

<span id="wf-assert-author-019"></span>
## WF-ASSERT-AUTHOR-019: WF-AUTHOR-019

**Requirement.** [WF-AUTHOR-019](../specification/AUTHORING_API.md#wf-author-019)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-019)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-019)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-019` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-019, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** A region with potentially mutating concurrent branches must declare IndependentEffects and pass runtime disjoint-scope proof. Failure to establish disjointness denies the group before the conflicting effect begins.

<span id="wf-assert-author-020"></span>
## WF-ASSERT-AUTHOR-020: WF-AUTHOR-020

**Requirement.** [WF-AUTHOR-020](../specification/AUTHORING_API.md#wf-author-020)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-020)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-020)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-020` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-020, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Collection selector, item, key, and join handlers must be direct references. The selector returns a bounded deterministic collection; every key is nonempty, stable and unique before item work starts.

<span id="wf-assert-author-021"></span>
## WF-ASSERT-AUTHOR-021: WF-AUTHOR-021

**Requirement.** [WF-AUTHOR-021](../specification/AUTHORING_API.md#wf-author-021)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-021)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-021)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-021` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-021, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Collection items must use isolated state and stable item identity. Join order is selector order; empty collections still execute the join. Effectful item execution requires IndependentEffects and runtime disjointness proof.

<span id="wf-assert-author-022"></span>
## WF-ASSERT-AUTHOR-022: WF-AUTHOR-022

**Requirement.** [WF-AUTHOR-022](../specification/AUTHORING_API.md#wf-author-022)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-022)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-022)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-022` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-022, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Explicit edges form cycles only through bounded Loop headers while deterministic Router nodes select declared routes from committed state.

<span id="wf-assert-author-023"></span>
## WF-ASSERT-AUTHOR-023: WF-AUTHOR-023

**Requirement.** [WF-AUTHOR-023](../specification/AUTHORING_API.md#wf-author-023)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-023)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-023)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-023` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-023, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** MaxVisits must be specified once with a direct integer literal or allowed constant in 1..256. Header admission beyond the maximum fails with budget_exhausted; inherited transition/time budgets may stop execution sooner.

<span id="wf-assert-author-024"></span>
## WF-ASSERT-AUTHOR-024: WF-AUTHOR-024

**Requirement.** [WF-AUTHOR-024](../specification/AUTHORING_API.md#wf-author-024)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-024)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-024)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-024` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-024, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Call mapper and child reference must be direct and typed; the mapper is deterministic and receives only parent State. Each call must attach one Reduce declaration. The child reference is generated, exact-major, and category-compatible; reducer execution follows WF-FLOW-006 through WF-FLOW-009.

<span id="wf-assert-author-025"></span>
## WF-ASSERT-AUTHOR-025: WF-AUTHOR-025

**Requirement.** [WF-AUTHOR-025](../specification/AUTHORING_API.md#wf-author-025)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-025)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-025)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-025` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-025, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Only succeeded child execution invokes an optional Reduce handler with validated Output, while non-success outcomes propagate or route without leaking child-private state.

<span id="wf-assert-author-026"></span>
## WF-ASSERT-AUTHOR-026: WF-AUTHOR-026

**Requirement.** [WF-AUTHOR-026](../specification/AUTHORING_API.md#wf-author-026)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-026)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-026)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-026` · `acceptance` · `L2`

**Given:** An approval request is durably committed before process death.

**When:** The run resumes and receives a decision. The action is evaluated under the exact WF-AUTHOR-026 rule.

**Observe:** Approval-handler calls and request identities are compared across attempts.

**Expect:** The handler ran once and resume uses the exact committed request.

<span id="wf-assert-author-027"></span>
## WF-ASSERT-AUTHOR-027: WF-AUTHOR-027

**Requirement.** [WF-AUTHOR-027](../specification/AUTHORING_API.md#wf-author-027)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-027)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-027)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-027` · `acceptance` · `L1`

**Given:** A workflow approval is granted before a separately protected write.

**When:** Execution leaves the approval node and reaches the tool operation.

**Observe:** State digests and later authorization/approval decisions are traced.

**Expect:** Approval preserves state and the write still passes its own security boundaries.

<span id="wf-assert-author-028"></span>
## WF-ASSERT-AUTHOR-028: WF-AUTHOR-028

**Requirement.** [WF-AUTHOR-028](../specification/AUTHORING_API.md#wf-author-028)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-028)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-028)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-028` · `acceptance` · `L1`

**Given:** Four otherwise identical finish handlers use each documented return form.

**When:** Each handler completes. The action is evaluated under the exact WF-AUTHOR-028 rule.

**Observe:** Output presence, failure kind, terminal status, and successor count are recorded.

**Expect:** Each form maps to its defined terminal result and no successor is scheduled.

<span id="wf-assert-author-029"></span>
## WF-ASSERT-AUTHOR-029: WF-AUTHOR-029

**Requirement.** [WF-AUTHOR-029](../specification/AUTHORING_API.md#wf-author-029)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-029)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-029)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-029` · `failure` · `L1`

**Given:** Output embeds a runtime store and aliases a private mutable state object.

**When:** Public contract and return-value analysis run. The action is evaluated under the exact WF-AUTHOR-029 rule.

**Observe:** Forbidden field paths and alias diagnostics are captured.

**Expect:** Compilation rejects both leaks before output schema generation.

<span id="wf-assert-author-030"></span>
## WF-ASSERT-AUTHOR-030: WF-AUTHOR-030

**Requirement.** [WF-AUTHOR-030](../specification/AUTHORING_API.md#wf-author-030)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-030)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-030)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-030` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-030, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Each admitted node attempt consumes a transition and children share the parent resource envelope, while edges and generated initialization are not charged separately.

<span id="wf-assert-author-031"></span>
## WF-ASSERT-AUTHOR-031: WF-AUTHOR-031

**Requirement.** [WF-AUTHOR-031](../specification/AUTHORING_API.md#wf-author-031)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-031)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-031)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-031` · `acceptance` · `L1`

**Given:** One approval waits and resumes, followed by a node that retries once.

**When:** Transition accounting is projected. The action is evaluated under the exact WF-AUTHOR-031 rule.

**Observe:** Attempt identities and budget charges are matched. The evidence is retained for evaluating WF-AUTHOR-031 directly.

**Expect:** The approval carries one charge and the two node attempts carry two additional charges.

<span id="wf-assert-author-032"></span>
## WF-ASSERT-AUTHOR-032: WF-AUTHOR-032

**Requirement.** [WF-AUTHOR-032](../specification/AUTHORING_API.md#wf-author-032)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-032)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-032)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-032` · `failure` · `L1`

**Given:** A communicate tool reorders its options and has no preview.

**When:** The direct constructor chain is parsed. The action is evaluated under the exact WF-AUTHOR-032 rule.

**Observe:** Option positions, preview count, and comment metadata are captured.

**Expect:** Compilation rejects both structural defects without reordering options automatically.

<span id="wf-assert-author-033"></span>
## WF-ASSERT-AUTHOR-033: WF-AUTHOR-033

**Requirement.** [WF-AUTHOR-033](../specification/AUTHORING_API.md#wf-author-033)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-033)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-033)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-033` · `acceptance` · `L1`

**Given:** A write tool has statically reachable OK and Fail constructors.

**When:** Closed-world possible-outcome analysis runs. The action is evaluated under the exact WF-AUTHOR-033 rule.

**Observe:** Reachable constructors, effect class, and emitted status set are compared.

**Expect:** The set includes ok, failed, and unknown in canonical order.

<span id="wf-assert-author-034"></span>
## WF-ASSERT-AUTHOR-034: WF-AUTHOR-034

**Requirement.** [WF-AUTHOR-034](../specification/AUTHORING_API.md#wf-author-034)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-034)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-034)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-034` · `failure` · `L1`

**Given:** A tool adds pure through Also to a communicate constructor.

**When:** The compiler resolves its full effect set. The action is evaluated under the exact WF-AUTHOR-034 rule.

**Observe:** Base, additional, and canonical effects are recorded. The evidence is retained for evaluating WF-AUTHOR-034 directly.

**Expect:** Compilation rejects the impossible mixed pure effect set.

<span id="wf-assert-author-035"></span>
## WF-ASSERT-AUTHOR-035: WF-AUTHOR-035

**Requirement.** [WF-AUTHOR-035](../specification/AUTHORING_API.md#wf-author-035)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-035)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-035)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-035` · `acceptance` · `L1`

**Given:** A tool declares the same valid scope template twice.

**When:** Compilation canonicalizes templates and runtime expands input. The action is evaluated under the exact WF-AUTHOR-035 rule.

**Observe:** Manifest templates and values entering authorization, approval, and effect start are compared.

**Expect:** One source-ordered template remains and every boundary uses one normalized scope.

<span id="wf-assert-author-036"></span>
## WF-ASSERT-AUTHOR-036: WF-AUTHOR-036

**Requirement.** [WF-AUTHOR-036](../specification/AUTHORING_API.md#wf-author-036)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-036)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-036)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-036` · `acceptance` · `L1`

**Given:** A read and a write tool omit explicit retry options.

**When:** Their manifest records are generated. The action is evaluated under the exact WF-AUTHOR-036 rule.

**Observe:** Resolved retry policies are compared with effects. The evidence is retained for evaluating WF-AUTHOR-036 directly.

**Expect:** Read resolves safe_retry and write resolves never_auto_retry. The result preserves the safety boundary described by WF-AUTHOR-036.

<span id="wf-assert-author-037"></span>
## WF-ASSERT-AUTHOR-037: WF-AUTHOR-037

**Requirement.** [WF-AUTHOR-037](../specification/AUTHORING_API.md#wf-author-037)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-037)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-037)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-037` · `failure` · `L1`

**Given:** An authorized destroy operation has a preview that violates its bounded contract.

**When:** The runtime runs and validates preview after committing intent.

**Observe:** Intent, preview, approval, adapter-context, and effect-start events are traced.

**Expect:** The attempt fails after intent with no approval request or effect invocation.

<span id="wf-assert-author-038"></span>
## WF-ASSERT-AUTHOR-038: WF-AUTHOR-038

**Requirement.** [WF-AUTHOR-038](../specification/AUTHORING_API.md#wf-author-038)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-038)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-038)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-038` · `failure` · `L1`

**Given:** A graph node invokes a tool's Run function directly.

**When:** Tool call-boundary analysis runs. The action is evaluated under the exact WF-AUTHOR-038 rule.

**Observe:** Invocation target and missing runtime boundaries are reported.

**Expect:** Compilation rejects the direct call and emits no tool operation node for it.

<span id="wf-assert-author-039"></span>
## WF-ASSERT-AUTHOR-039: WF-AUTHOR-039

**Requirement.** [WF-AUTHOR-039](../specification/AUTHORING_API.md#wf-author-039)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-039)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-039)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-039` · `failure` · `L1`

**Given:** A core helper returns a runtime route chosen from input.

**When:** Compiler dataflow checks topology influence. The action is evaluated under the exact WF-AUTHOR-039 rule.

**Observe:** Return types and caller control use are traced.

**Expect:** The helper is rejected because only compiled graph logic can interpret results into routes.

<span id="wf-assert-author-040"></span>
## WF-ASSERT-AUTHOR-040: WF-AUTHOR-040

**Requirement.** [WF-AUTHOR-040](../specification/AUTHORING_API.md#wf-author-040)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-040)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-040)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-040` · `failure` · `L1`

**Given:** A tool constructs an invalid partial result lacking output.

**When:** The runtime validates outcome shape at the operation boundary.

**Observe:** Operation-result commits and successor scheduling are inspected. The evidence is retained for evaluating WF-AUTHOR-040 directly.

**Expect:** No invalid outcome commits and no successor is scheduled from it.

<span id="wf-assert-author-041"></span>
## WF-ASSERT-AUTHOR-041: WF-AUTHOR-041

**Requirement.** [WF-AUTHOR-041](../specification/AUTHORING_API.md#wf-author-041)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-041)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-041)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-041` · `acceptance` · `L1`

**Given:** One valid outcome exists for each of the five statuses.

**When:** Output, Failure, Err, and Status are read. The action is evaluated under the exact WF-AUTHOR-041 rule.

**Observe:** Presence booleans and preserved structured statuses are recorded.

**Expect:** The accessor matrix matches each status and Err is nil only for ok.

<span id="wf-assert-author-042"></span>
## WF-ASSERT-AUTHOR-042: WF-AUTHOR-042

**Requirement.** [WF-AUTHOR-042](../specification/AUTHORING_API.md#wf-author-042)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-042)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-042)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-042` · `failure` · `L1`

**Given:** A failure record has an invalid code, excessive details, and a cause cycle.

**When:** Failure construction validates its closed schema. The action is evaluated under the exact WF-AUTHOR-042 rule.

**Observe:** Field diagnostics and persisted failure data are inspected.

**Expect:** Construction fails before persistence and no unsafe payload is emitted.

<span id="wf-assert-author-043"></span>
## WF-ASSERT-AUTHOR-043: WF-AUTHOR-043

**Requirement.** [WF-AUTHOR-043](../specification/AUTHORING_API.md#wf-author-043)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-043)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-043)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-043` · `failure` · `L1`

**Given:** A reconcile handler invokes the proposed mutation again.

**When:** Effect and call analysis inspects the handler. The action is evaluated under the exact WF-AUTHOR-043 rule.

**Observe:** Reachable adapter methods and declared reconciliation result are captured.

**Expect:** Compilation rejects reconciliation that performs or retries the effect.

<span id="wf-assert-author-044"></span>
## WF-ASSERT-AUTHOR-044: WF-AUTHOR-044

**Requirement.** [WF-AUTHOR-044](../specification/AUTHORING_API.md#wf-author-044)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-044)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-044)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-044` · `failure` · `L1`

**Given:** Reconciliation proves the operation absent but the retry budget is exhausted.

**When:** The result and evidence commit and the scheduler decides next work.

**Observe:** Commit order, retry count, and terminal status are recorded.

**Expect:** The evidence commits first and no retry is scheduled without remaining budget.

<span id="wf-assert-author-045"></span>
## WF-ASSERT-AUTHOR-045: WF-AUTHOR-045

**Requirement.** [WF-AUTHOR-045](../specification/AUTHORING_API.md#wf-author-045)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-045)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-045)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-045` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-045, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Static checking rejects dynamic connectivity, unknown constructors, hidden concurrency, arbitrary builder variables, closures, computed identities, and incomplete chains.

<span id="wf-assert-author-046"></span>
## WF-ASSERT-AUTHOR-046: WF-AUTHOR-046

**Requirement.** [WF-AUTHOR-046](../specification/AUTHORING_API.md#wf-author-046)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-046)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-046)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-046` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-046, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Checking rejects ambiguous successors, missing router defaults, unjoined groups, unkeyed collections, unbounded cycles, nonterminal Finish, undeclared bindings, and incompatible effects.

<span id="wf-assert-author-047"></span>
## WF-ASSERT-AUTHOR-047: WF-AUTHOR-047

**Requirement.** [WF-AUTHOR-047](../specification/AUTHORING_API.md#wf-author-047)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-047)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-047)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-047` · `failure` · `L1`

**Given:** A public DTO includes a tool context, generated reference, and function.

**When:** Public contract analysis traverses all fields. The action is evaluated under the exact WF-AUTHOR-047 rule.

**Observe:** Forbidden type paths and schema generation are inspected.

**Expect:** Every runtime-native field is rejected and no public schema is emitted.

<span id="wf-assert-author-048"></span>
## WF-ASSERT-AUTHOR-048: WF-AUTHOR-048

**Requirement.** [WF-AUTHOR-048](../specification/AUTHORING_API.md#wf-author-048)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-048)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-048)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-048` · `failure` · `L1`

**Given:** A core helper reaches generated runtime internals through an interface call whose target is not provable.

**When:** Closed-world dependency and control-flow analysis runs. The action is evaluated under the exact WF-AUTHOR-048 rule.

**Observe:** Unresolved call edges and imports are reported. The evidence is retained for evaluating WF-AUTHOR-048 directly.

**Expect:** Compilation fails closed instead of assuming the upward dependency is safe.

<span id="wf-assert-author-049"></span>
## WF-ASSERT-AUTHOR-049: WF-AUTHOR-049

**Requirement.** [WF-AUTHOR-049](../specification/AUTHORING_API.md#wf-author-049)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-049)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-049)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-049` · `failure` · `L1`

**Given:** A manifest public_contract adds custom_notes and behavior for an outcome not in possible_outcomes.

**When:** Manifest schema and semantic validation run. The action is evaluated under the exact WF-AUTHOR-049 rule.

**Observe:** Object properties and status-to-behavior correspondence are captured. The evidence is retained for evaluating WF-AUTHOR-049 directly.

**Expect:** The extra field and impossible behavior are rejected.

<span id="wf-assert-author-050"></span>
## WF-ASSERT-AUTHOR-050: WF-AUTHOR-050

**Requirement.** [WF-AUTHOR-050](../specification/AUTHORING_API.md#wf-author-050)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-050)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-050)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-050` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-AUTHOR-050, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** The compiler derives the manifest statically with explicit initialization first and canonical declaration-order node and edge ordinals.

<span id="wf-assert-author-051"></span>
## WF-ASSERT-AUTHOR-051: WF-AUTHOR-051

**Requirement.** [WF-AUTHOR-051](../specification/AUTHORING_API.md#wf-author-051)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-051)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-051)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-051` · `failure` · `L1`

**Given:** Application code fabricates a tool reference with copied ID but different contract digest.

**When:** Compilation and registry assembly validate the reference. The action is evaluated under the exact WF-AUTHOR-051 rule.

**Observe:** Bound metadata and accept-work status are captured. The evidence is retained for evaluating WF-AUTHOR-051 directly.

**Expect:** The fabricated reference cannot be constructed or accepted.

<span id="wf-assert-author-052"></span>
## WF-ASSERT-AUTHOR-052: WF-AUTHOR-052

**Requirement.** [WF-AUTHOR-052](../specification/AUTHORING_API.md#wf-author-052)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-052)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-052)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-052` · `failure` · `L1`

**Given:** A model call uses a computed profile and arbitrary map response type.

**When:** Model invocation syntax and types are analyzed. The action is evaluated under the exact WF-AUTHOR-052 rule.

**Observe:** Context capability, profile source, and generic types are reported.

**Expect:** model.Structured accepts only the current model-node context, a literal profile declared in flow.Models, and schema-supported view and response contracts.

<span id="wf-assert-author-053"></span>
## WF-ASSERT-AUTHOR-053: WF-AUTHOR-053

**Requirement.** [WF-AUTHOR-053](../specification/AUTHORING_API.md#wf-author-053)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-053)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-053)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-053` · `failure` · `L1`

**Given:** One named model node invokes two profiles and reads the clock.

**When:** Reachable calls inside the handler are classified. The action is evaluated under the exact WF-AUTHOR-053 rule.

**Observe:** Model-call count and forbidden capabilities are captured. The evidence is retained for evaluating WF-AUTHOR-053 directly.

**Expect:** Each model node performs a single direct model.Structured call without side-effect capabilities, and additional model work uses another named node.

<span id="wf-assert-author-054"></span>
## WF-ASSERT-AUTHOR-054: WF-AUTHOR-054

**Requirement.** [WF-AUTHOR-054](../specification/AUTHORING_API.md#wf-author-054)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-054)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-054)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-054` · `failure` · `L1`

**Given:** A model node attempts to supply its prompt path and the template references an unbounded view field.

**When:** Prompt derivation and variable bounds are checked. The action is evaluated under the exact WF-AUTHOR-054 rule.

**Observe:** Derived path, supplied argument, and variable schema are inspected.

**Expect:** Compilation rejects both the path override and unbounded variable.

<span id="wf-assert-author-055"></span>
## WF-ASSERT-AUTHOR-055: WF-AUTHOR-055

**Requirement.** [WF-AUTHOR-055](../specification/AUTHORING_API.md#wf-author-055)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-055)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-055)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-055` · `failure` · `L1`

**Given:** Provider structured JSON omits a required response field.

**When:** The runtime validates and decodes it against the generated O schema.

**Observe:** Failure kind and presence of a returned typed value are recorded.

**Expect:** A validation or dependency failure is returned with no partial O value.

<span id="wf-assert-author-056"></span>
## WF-ASSERT-AUTHOR-056: WF-AUTHOR-056

**Requirement.** [WF-AUTHOR-056](../specification/AUTHORING_API.md#wf-author-056)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-056)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-056)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-056` · `failure` · `L1`

**Given:** A graph node imports a provider client and reads its credential.

**When:** Dependency and secret-boundary analysis run. The action is evaluated under the exact WF-AUTHOR-056 rule.

**Observe:** Direct SDK calls, credential flow, and generated provider bindings are inspected.

**Expect:** Compilation rejects the node before work can bypass the runtime provider boundary.

<span id="wf-assert-author-057"></span>
## WF-ASSERT-AUTHOR-057: WF-AUTHOR-057

**Requirement.** [WF-AUTHOR-057](../specification/AUTHORING_API.md#wf-author-057)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-057)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-057)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-057` · `acceptance` · `L1`

**Given:** A compiled model node completes one provider attempt without content capture.

**When:** Manifest and event evidence are cross-validated. The action is evaluated under the exact WF-AUTHOR-057 rule.

**Observe:** All identities, digests, attempt fields, usage, latency, outcome, and content fields are compared.

**Expect:** Closed evidence matches across records and no full prompt or response body is present.

<span id="wf-assert-author-058"></span>
## WF-ASSERT-AUTHOR-058: WF-AUTHOR-058

**Requirement.** [WF-AUTHOR-058](../specification/AUTHORING_API.md#wf-author-058)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-058)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-058)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-058` · `failure` · `L1`

**Given:** An explicit Init is incorrectly placed inside Nodes instead of before the Nodes declaration.

**When:** Topology placement is checked. The action is evaluated under the exact WF-AUTHOR-058 rule.

**Observe:** Init occurrence and enclosing construct are reported. The evidence is retained for evaluating WF-AUTHOR-058 directly.

**Expect:** `flow.Init` may appear exactly once before `Nodes`. Its direct handler receives validated public `Input` and returns complete initial `State`; validation and ordinary node failure rules apply. Its conventional name supplies its ID and its generated success edge targets the declared `StartAt` work node.

<span id="wf-assert-author-059"></span>
## WF-ASSERT-AUTHOR-059: WF-AUTHOR-059

**Requirement.** [WF-AUTHOR-059](../specification/AUTHORING_API.md#wf-author-059)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-059)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-059)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-059` · `failure` · `L1`

**Given:** State renames one required Input field and adds another required field whose zero value is invalid.

**When:** Generated initialization proof compares contract schemas. The action is evaluated under the exact WF-AUTHOR-059 rule.

**Observe:** Field mappings and remaining-field validation are captured. The evidence is retained for evaluating WF-AUTHOR-059 directly.

**Expect:** No generated mapping is produced and compilation requests explicit Init.

<span id="wf-assert-author-060"></span>
## WF-ASSERT-AUTHOR-060: WF-AUTHOR-060

**Requirement.** [WF-AUTHOR-060](../specification/AUTHORING_API.md#wf-author-060)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-060)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-060)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-060` · `acceptance` · `L1`

**Given:** Input and State satisfy the exact generated-mapping proof.

**When:** Compilation, inspection, and one run occur. The action is evaluated under the exact WF-AUTHOR-060 rule.

**Observe:** Registry mapping, digest, node ordinals, reflection calls, and transitions are captured.

**Expect:** The exact map is inspectable and digest-covered, with no executable node, transition, reflection, or user-code call.

<span id="wf-assert-author-061"></span>
## WF-ASSERT-AUTHOR-061: WF-AUTHOR-061

**Requirement.** [WF-AUTHOR-061](../specification/AUTHORING_API.md#wf-author-061)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-061)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-061)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-061` · `acceptance` · `L2`

**Given:** An explicit initializer completed and committed State before process death.

**When:** The run resumes. The action is evaluated under the exact WF-AUTHOR-061 rule.

**Observe:** Initializer attempts, restored state digest, and next-node start are recorded.

**Expect:** Committed State is restored and the completed initializer is not invoked again.

<span id="wf-assert-author-062"></span>
## WF-ASSERT-AUTHOR-062: WF-AUTHOR-062

**Requirement.** [WF-AUTHOR-062](../specification/AUTHORING_API.md#wf-author-062)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-062)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-062)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-062` · `failure` · `L1`

**Given:** An artifact byte commit omits media type and a read requests more than its remaining byte budget.

**When:** Artifact arguments are validated. The action is evaluated under the exact WF-AUTHOR-062 rule.

**Observe:** Adapter calls and field diagnostics are captured. The evidence is retained for evaluating WF-AUTHOR-062 directly.

**Expect:** Both calls fail validation and the artifact adapter is not invoked.

<span id="wf-assert-author-063"></span>
## WF-ASSERT-AUTHOR-063: WF-AUTHOR-063

**Requirement.** [WF-AUTHOR-063](../specification/AUTHORING_API.md#wf-author-063)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-063)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-063)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-063` · `failure` · `L2`

**Given:** Artifact bytes reach the adapter but metadata/version commit does not complete.

**When:** The process dies and the run recovers. The action is evaluated under the exact WF-AUTHOR-063 rule.

**Observe:** Adapter evidence, committed versions, returned references, and state/events are inspected.

**Expect:** No reference is visible before reconciliation and durable version commit.

<span id="wf-assert-author-064"></span>
## WF-ASSERT-AUTHOR-064: WF-AUTHOR-064

**Requirement.** [WF-AUTHOR-064](../specification/AUTHORING_API.md#wf-author-064)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-064)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-064)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-064` · `failure` · `L1`

**Given:** An artifact adapter reports a committed object whose byte size exceeds the interoperable JSON integer bound.

**When:** The runtime verifies the commit before creating its public reference.

**Observe:** Commit status, version and size checks, returned references, and serialized public fields are inspected.

**Expect:** The commit fails, no reference is returned, and no private locator enters public data.

<span id="wf-assert-author-065"></span>
## WF-ASSERT-AUTHOR-065: WF-AUTHOR-065

**Requirement.** [WF-AUTHOR-065](../specification/AUTHORING_API.md#wf-author-065)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-065)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-065)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-065` · `failure` · `L1`

**Given:** Authorized artifact metadata points to bytes whose digest does not match the reference.

**When:** ReadJSON retrieves and verifies the content. The action is evaluated under the exact WF-AUTHOR-065 rule.

**Observe:** Authorization tuple, byte count, digest comparison, decode call, and returned value are recorded.

**Expect:** Verification fails before decoding and no partial value is returned.

<span id="wf-assert-author-066"></span>
## WF-ASSERT-AUTHOR-066: WF-AUTHOR-066

**Requirement.** [WF-AUTHOR-066](../specification/AUTHORING_API.md#wf-author-066)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-066)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-066)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-066` · `failure` · `L1`

**Given:** A tool handler and a finish handler each attempt an artifact commit.

**When:** Capability and reachable-call analysis run. The action is evaluated under the exact WF-AUTHOR-066 rule.

**Observe:** Invoker types and manifest node kinds are inspected.

**Expect:** Both calls are rejected and no hidden artifact node is generated.

<span id="wf-assert-author-067"></span>
## WF-ASSERT-AUTHOR-067: WF-AUTHOR-067

**Requirement.** [WF-AUTHOR-067](../specification/AUTHORING_API.md#wf-author-067)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-067)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-067)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-067` · `failure` · `L1`

**Given:** A tool outcome attaches an uncommitted artifact reference with a signed storage URL.

**When:** WithArtifacts validates commit evidence and public metadata. The action is evaluated under the exact WF-AUTHOR-067 rule.

**Observe:** Artifact version record, locator fields, and operation-result commit are inspected.

**Expect:** The attachment fails and the unsafe outcome does not commit.

<span id="wf-assert-author-068"></span>
## WF-ASSERT-AUTHOR-068: WF-AUTHOR-068

**Requirement.** [WF-AUTHOR-068](../specification/AUTHORING_API.md#wf-author-068)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-068)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-068)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-068` · `acceptance` · `L2`

**Given:** The same canonical artifact is committed using local filesystem and object-store adapters.

**When:** Each process restarts and reads its reference. The action is evaluated under the exact WF-AUTHOR-068 rule.

**Observe:** Public fields, locator leakage, and recovered bytes are compared.

**Expect:** Both L2 backends honor the same public contract and recover bytes without exposing private locators.

<span id="wf-assert-author-069"></span>
## WF-ASSERT-AUTHOR-069: WF-AUTHOR-069

**Requirement.** [WF-AUTHOR-069](../specification/AUTHORING_API.md#wf-author-069)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-069)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-069)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-069` · `failure` · `L1`

**Given:** A Pure tool declares and acquires an Adapter interface.

**When:** Tool structure and capability use are checked. The action is evaluated under the exact WF-AUTHOR-069 rule.

**Observe:** Adapter files, acquisition calls, and generated bindings are inspected.

**Expect:** Compilation rejects the pure tool and generates no adapter binding for it.

<span id="wf-assert-author-070"></span>
## WF-ASSERT-AUTHOR-070: WF-AUTHOR-070

**Requirement.** [WF-AUTHOR-070](../specification/AUTHORING_API.md#wf-author-070)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-070)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-070)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-070` · `failure` · `L1`

**Given:** An adapter method accepts a runtime registry and returns a raw provider error plus route.

**When:** Application adapter interfaces are analyzed. The action is evaluated under the exact WF-AUTHOR-070 rule.

**Observe:** Parameter and return types are enumerated. The evidence is retained for evaluating WF-AUTHOR-070 directly.

**Expect:** The interface is rejected before generated binding or invocation.

<span id="wf-assert-author-071"></span>
## WF-ASSERT-AUTHOR-071: WF-AUTHOR-071

**Requirement.** [WF-AUTHOR-071](../specification/AUTHORING_API.md#wf-author-071)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-author-071)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-author-071)  
**Case.** `WF-SCENARIO-EVIDENCE-AUTHOR-071` · `failure` · `L1`

**Given:** A read adapter reports outcome_unknown and Run maps it through an unapproved helper.

**When:** Certainty/effect compatibility and outcome dataflow are analyzed.

**Observe:** AdapterError certainty and visible constructors are recorded. The evidence is retained for evaluating WF-AUTHOR-071 directly.

**Expect:** Compilation rejects both the invalid uncertainty and non-closed mapping.

<span id="wf-assert-category-001"></span>
## WF-ASSERT-CATEGORY-001: WF-CATEGORY-001

**Requirement.** [WF-CATEGORY-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-001)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-category-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-category-001)  
**Case.** `WF-SCENARIO-EVIDENCE-CATEGORY-001` · `failure` · `L1`

**Given:** An orchestrator declares and invokes a write tool.

**When:** Capability analysis follows its node call graph. The action is evaluated under the exact WF-CATEGORY-001 rule.

**Observe:** The tool binding and invocation site are reported.

**Expect:** Compilation rejects both direct tool use and any tool-effect node in the orchestrator.

<span id="wf-assert-category-002"></span>
## WF-ASSERT-CATEGORY-002: WF-CATEGORY-002

**Requirement.** [WF-CATEGORY-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-002)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-category-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-category-002)  
**Case.** `WF-SCENARIO-EVIDENCE-CATEGORY-002` · `failure` · `L1`

**Given:** A context graph calls a task and declares a write tool.

**When:** Child and effect capability checks run. The action is evaluated under the exact WF-CATEGORY-002 rule.

**Observe:** Both prohibited edges are captured. The evidence is retained for evaluating WF-CATEGORY-002 directly.

**Expect:** The graph is rejected before registry generation. The result preserves the safety boundary described by WF-CATEGORY-002.

<span id="wf-assert-category-003"></span>
## WF-ASSERT-CATEGORY-003: WF-CATEGORY-003

**Requirement.** [WF-CATEGORY-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-003)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-category-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-category-003)  
**Case.** `WF-SCENARIO-EVIDENCE-CATEGORY-003` · `failure` · `L1`

**Given:** A task references another task through flow.Call.

**When:** Category compatibility is checked. The action is evaluated under the exact WF-CATEGORY-003 rule.

**Observe:** Caller and child category metadata are inspected. The evidence is retained for evaluating WF-CATEGORY-003 directly.

**Expect:** The direct task-to-task call is rejected with guidance to coordinate through an orchestrator.

<span id="wf-assert-category-004"></span>
## WF-ASSERT-CATEGORY-004: WF-CATEGORY-004

**Requirement.** [WF-CATEGORY-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-004)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-category-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-category-004)  
**Case.** `WF-SCENARIO-EVIDENCE-CATEGORY-004` · `failure` · `L1`

**Given:** A call attempts to select a child from a runtime string.

**When:** Static call binding and type mapping are analyzed.

**Observe:** Child reference type and major identity are captured.

**Expect:** Compilation fails because no exact generated major reference or typed mapping exists.

<span id="wf-assert-category-005"></span>
## WF-ASSERT-CATEGORY-005: WF-CATEGORY-005

**Requirement.** [WF-CATEGORY-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-005)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-category-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-category-005)  
**Case.** `WF-SCENARIO-EVIDENCE-CATEGORY-005` · `acceptance` · `L1`

**Given:** A parent has three model calls remaining and the child declaration asks for a ceiling of ten.

**When:** The child execution envelope is resolved. The action is evaluated under the exact WF-CATEGORY-005 rule.

**Observe:** Parent remainder, child request, and effective child budget are compared.

**Expect:** The child receives three model calls and cannot widen the inherited remainder.

<span id="wf-assert-category-006"></span>
## WF-ASSERT-CATEGORY-006: WF-CATEGORY-006

**Requirement.** [WF-CATEGORY-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-category-006)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-category-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-category-006)  
**Case.** `WF-SCENARIO-EVIDENCE-CATEGORY-006` · `failure` · `L1`

**Given:** A called child graph terminates with a structured validation failure.

**When:** Control returns to the parent call node. The action is evaluated under the exact WF-CATEGORY-006 rule.

**Observe:** Merge invocation, parent route, and terminal statuses are recorded.

**Expect:** The success reducer is skipped and the failure remains visible to or propagates from the parent.

<span id="wf-assert-cli-001"></span>
## WF-ASSERT-CLI-001: WF-CLI-001

**Requirement.** [WF-CLI-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-001)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-cli-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-cli-001)  
**Case.** `WF-SCENARIO-EVIDENCE-CLI-001` · `failure` · `L1`

**Given:** A read-only manifest command emits terminal color-control codes around its JSON output.

**When:** A conformance client parses standard output as canonical JSON.

**Observe:** Terminal decoration makes the byte stream invalid JSON.

**Expect:** Command-line-interface conformance fails until decoration is removed from JSON mode.

<span id="wf-assert-cli-002"></span>
## WF-ASSERT-CLI-002: WF-CLI-002

**Requirement.** [WF-CLI-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-002)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-cli-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-cli-002)  
**Case.** `WF-SCENARIO-EVIDENCE-CLI-002` · `failure` · `L1`

**Given:** A resume command detects a definition compatibility mismatch.

**When:** The command maps its structured failure to process exit status.

**Observe:** The failure belongs to compatibility rather than usage or dependency availability.

**Expect:** The process exits with code four and preserves structured diagnostics.

<span id="wf-assert-cli-003"></span>
## WF-ASSERT-CLI-003: WF-CLI-003

**Requirement.** [WF-CLI-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-003)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-cli-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-cli-003)  
**Case.** `WF-SCENARIO-EVIDENCE-CLI-003` · `failure` · `L1`

**Given:** Standard input is not a terminal and a destroy command omits --yes.

**When:** The CLI evaluates confirmation before planning destructive work.

**Observe:** No interactive confirmation can be safely obtained in this process.

**Expect:** The command exits two without prompting or changing files.

<span id="wf-assert-cli-004"></span>
## WF-ASSERT-CLI-004: WF-CLI-004

**Requirement.** [WF-CLI-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-004)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-cli-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-cli-004)  
**Case.** `WF-SCENARIO-EVIDENCE-CLI-004` · `failure` · `L1`

**Given:** Compilation fails after staging a new manifest but before staging all schemas.

**When:** The atomic generated-output transaction aborts before replacing the complete destination set.

**Observe:** The destination still contains the complete previous generated set.

**Expect:** No mixed old-and-new output becomes visible and no network request occurs.

<span id="wf-assert-cli-005"></span>
## WF-ASSERT-CLI-005: WF-CLI-005

**Requirement.** [WF-CLI-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-005)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-cli-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-cli-005)  
**Case.** `WF-SCENARIO-EVIDENCE-CLI-005` · `failure` · `L1`

**Given:** A JSON-mode command writes a warning before its JSON on standard output.

**When:** Automation parses stdout and separately captures diagnostics from stderr.

**Observe:** The warning corrupts canonical machine output even though no secret leaked.

**Expect:** CLI conformance fails until the warning moves to standard error.

<span id="wf-assert-cli-006"></span>
## WF-ASSERT-CLI-006: WF-CLI-006

**Requirement.** [WF-CLI-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-cli-006)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-cli-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-cli-006)  
**Case.** `WF-SCENARIO-EVIDENCE-CLI-006` · `acceptance` · `L1`

**Given:** A run request is accepted and later reaches failed status.

**When:** One caller uses default mode and another equivalent caller uses --wait.

**Observe:** Default mode exits after acceptance while wait mode observes terminal failure.

**Expect:** Default mode exits zero and wait mode exits six.

<span id="wf-assert-compiler-001"></span>
## WF-ASSERT-COMPILER-001: WF-COMPILER-001

**Requirement.** [WF-COMPILER-001](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-001)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-001)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-001` · `acceptance` · `L1`

**Given:** Application code would panic and write a sentinel if executed.

**When:** wayfoundry compile parses and type-checks the repository. The action is evaluated under the exact WF-COMPILER-001 rule.

**Observe:** Process result, diagnostics, and sentinel path are inspected.

**Expect:** Static diagnostics are produced and the sentinel remains absent, proving application code did not run.

<span id="wf-assert-compiler-002"></span>
## WF-ASSERT-COMPILER-002: WF-COMPILER-002

**Requirement.** [WF-COMPILER-002](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-002)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-002)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-002` · `failure` · `L1`

**Given:** Different semantic directories contain a missing required file and a type error.

**When:** A complete repository compilation runs. The action is evaluated under the exact WF-COMPILER-002 rule.

**Observe:** Visited directories, diagnostics, and write plan are captured.

**Expect:** Both defects are reported in one canonical set and generation does not proceed from a partial model.

<span id="wf-assert-compiler-003"></span>
## WF-ASSERT-COMPILER-003: WF-COMPILER-003

**Requirement.** [WF-COMPILER-003](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-003)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-003)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-003` · `failure` · `L1`

**Given:** A graph independently violates reachability, loop bounds, route completeness, and model declaration.

**When:** Semantic validation runs before generation. The action is evaluated under the exact WF-COMPILER-003 rule.

**Observe:** The complete diagnostic set and generated-directory digest are captured.

**Expect:** Every defect is reported and the generated directory remains byte-for-byte unchanged.

<span id="wf-assert-compiler-004"></span>
## WF-ASSERT-COMPILER-004: WF-COMPILER-004

**Requirement.** [WF-COMPILER-004](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-004)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-004)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-004` · `failure` · `L1`

**Given:** A graph package uses reflection, blank-import registration, init, and a mutable topology function.

**When:** The compiler analyzes declarations, imports, and calls. The action is evaluated under the exact WF-COMPILER-004 rule.

**Observe:** One source-located diagnostic per mechanism is captured. The evidence is retained for evaluating WF-COMPILER-004 directly.

**Expect:** No dynamic registration path contributes to the definition model.

<span id="wf-assert-compiler-005"></span>
## WF-ASSERT-COMPILER-005: WF-COMPILER-005

**Requirement.** [WF-COMPILER-005](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-005)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-005)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-005` · `failure` · `L1`

**Given:** A graph's local helper reaches a concrete adapter and a sibling graph package.

**When:** Package and call graphs are proven against allowed layers.

**Observe:** The full dependency paths are included in diagnostics.

**Expect:** Both forbidden edges fail even though the direct graph function did not import them itself.

<span id="wf-assert-compiler-006"></span>
## WF-ASSERT-COMPILER-006: WF-COMPILER-006

**Requirement.** [WF-COMPILER-006](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-006)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-006)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-006` · `acceptance` · `L1`

**Given:** One repository has errors deliberately arranged out of lexical discovery order.

**When:** Supported operating-system runners compile it. The action is evaluated under the exact WF-COMPILER-006 rule.

**Observe:** Machine-readable diagnostic arrays are compared byte-for-byte. The evidence is retained for evaluating WF-COMPILER-006 directly.

**Expect:** Both arrays match the canonical path-offset-requirement-message order. The result preserves the safety boundary described by WF-COMPILER-006.

<span id="wf-assert-compiler-007"></span>
## WF-ASSERT-COMPILER-007: WF-COMPILER-007

**Requirement.** [WF-COMPILER-007](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-007)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-007)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-007` · `acceptance` · `L1`

**Given:** Two semantically equivalent sources differ only by a compiler warning trigger.

**When:** Both are compiled normally and the warned source is release-checked.

**Observe:** Definition digests and release result are compared. The evidence is retained for evaluating WF-COMPILER-007 directly.

**Expect:** Normal digests match, while release checking reports the warning as an error.

<span id="wf-assert-compiler-008"></span>
## WF-ASSERT-COMPILER-008: WF-COMPILER-008

**Requirement.** [WF-COMPILER-008](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-008)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-008)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-008` · `failure` · `L1`

**Given:** The locked graph references a dependency absent from the isolated module cache.

**When:** Compilation runs with network calls monitored. The action is evaluated under the exact WF-COMPILER-008 rule.

**Observe:** The dependency diagnostic and network trace are captured.

**Expect:** Compilation fails deterministically and the network trace remains empty.

<span id="wf-assert-compiler-009"></span>
## WF-ASSERT-COMPILER-009: WF-COMPILER-009

**Requirement.** [WF-COMPILER-009](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-009)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-009)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-009` · `acceptance` · `L1`

**Given:** Source variants differ by encoding-normalizable layout, ordinary comments, required documentation, and literals.

**When:** Canonical semantic digests are computed. The action is evaluated under the exact WF-COMPILER-009 rule.

**Observe:** Each variant's digest is compared with the baseline.

**Expect:** Only required-description and literal edits alter semantic identity.

<span id="wf-assert-compiler-010"></span>
## WF-ASSERT-COMPILER-010: WF-COMPILER-010

**Requirement.** [WF-COMPILER-010](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-010)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-010)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-010` · `acceptance` · `L1`

**Given:** One revision changes only mtimes and another changes a resolved finite limit.

**When:** Definition digests are recomputed. The action is evaluated under the exact WF-COMPILER-010 rule.

**Observe:** Digest and canonical model differences are inspected. The evidence is retained for evaluating WF-COMPILER-010 directly.

**Expect:** Mtimes have no effect; the semantic limit change produces a new digest.

<span id="wf-assert-compiler-011"></span>
## WF-ASSERT-COMPILER-011: WF-COMPILER-011

**Requirement.** [WF-COMPILER-011](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-011)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-011)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-011` · `acceptance` · `L1`

**Given:** Separate revisions change only a prompt and only generated output.

**When:** All three definition-related digests are calculated. The action is evaluated under the exact WF-COMPILER-011 rule.

**Observe:** Digest changes are asserted by input domain. The evidence is retained for evaluating WF-COMPILER-011 directly.

**Expect:** The prompt revision affects prompt and definition digests only; generated output affects none of them.

<span id="wf-assert-compiler-012"></span>
## WF-ASSERT-COMPILER-012: WF-COMPILER-012

**Requirement.** [WF-COMPILER-012](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-012)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-012)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-012` · `failure` · `L1`

**Given:** Generated code embeds valid digests but the loaded manifest has a tampered definition digest.

**When:** Trusted bootstrap assembles the registry. The action is evaluated under the exact WF-COMPILER-012 rule.

**Observe:** Digest assertion and accept-work calls are traced. The evidence is retained for evaluating WF-COMPILER-012 directly.

**Expect:** Startup fails at digest comparison and accepts no work.

<span id="wf-assert-compiler-013"></span>
## WF-ASSERT-COMPILER-013: WF-COMPILER-013

**Requirement.** [WF-COMPILER-013](../specification/APPLICATION_CONVENTIONS.md#wf-compiler-013)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-compiler-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-compiler-013)  
**Case.** `WF-SCENARIO-EVIDENCE-COMPILER-013` · `failure` · `L1`

**Given:** A core function imports generated runtime code and returns a caller successor.

**When:** Dependency direction and return-value influence are proven. The action is evaluated under the exact WF-COMPILER-013 rule.

**Observe:** The upward import and topology dataflow are reported.

**Expect:** Compilation fails rather than trusting an unprovable topology boundary.

<span id="wf-assert-config-001"></span>
## WF-ASSERT-CONFIG-001: WF-CONFIG-001

**Requirement.** [WF-CONFIG-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-001)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-001)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-001` · `acceptance` · `L1`

**Given:** All five precedence layers provide different concurrency values.

**When:** Startup resolves the schema-declared application configuration for complete application startup.

**Observe:** The trusted process flag is the highest applicable valid value.

**Expect:** The resolved concurrency equals the trusted process flag value.

<span id="wf-assert-config-002"></span>
## WF-ASSERT-CONFIG-002: WF-CONFIG-002

**Requirement.** [WF-CONFIG-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-002)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-002)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-002` · `failure` · `L1`

**Given:** A production service starts without an environment flag or WAYFOUNDRY_ENV.

**When:** Bootstrap resolves the selected environment before loading overlays.

**Observe:** Only the local-development default remains, which production cannot accept.

**Expect:** Startup fails and no development configuration is loaded.

<span id="wf-assert-config-003"></span>
## WF-ASSERT-CONFIG-003: WF-CONFIG-003

**Requirement.** [WF-CONFIG-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-003)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-003)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-003` · `failure` · `L1`

**Given:** application.yaml uses a merge key to inject an implementation selector.

**When:** Strict YAML parsing and pre-merge schema validation process the document.

**Observe:** Both the merge construct and free-form selector violate the closed format.

**Expect:** Configuration fails before precedence or defaults are applied.

<span id="wf-assert-config-004"></span>
## WF-ASSERT-CONFIG-004: WF-CONFIG-004

**Requirement.** [WF-CONFIG-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-004)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-004)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-004` · `failure` · `L1`

**Given:** A model provider credential field contains a literal API key.

**When:** The typed model configuration schema validates sensitive fields.

**Observe:** The value is secret material rather than an opaque secret reference.

**Expect:** Startup rejects the configuration without echoing the key.

<span id="wf-assert-config-005"></span>
## WF-ASSERT-CONFIG-005: WF-CONFIG-005

**Requirement.** [WF-CONFIG-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-005)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-005)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-005` · `acceptance` · `L1`

**Given:** A validated model binding changes while its secret reference remains unchanged.

**When:** Startup hashes the complete canonical secret-redacted configuration for the new run.

**Observe:** The behavior-affecting binding changes but no secret bytes appear.

**Expect:** A new configuration digest is stored with subsequent builds and runs.

<span id="wf-assert-config-006"></span>
## WF-ASSERT-CONFIG-006: WF-CONFIG-006

**Requirement.** [WF-CONFIG-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-006)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-006)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-006` · `failure` · `L2`

**Given:** A suspended run pins one configuration digest and startup resolves another.

**When:** Resume compares the checkpoint and current resolved configuration pins.

**Observe:** Continuing would change runtime behavior for an existing run.

**Expect:** Resume fails compatibility validation unless the pinned resolved configuration is supplied.

<span id="wf-assert-config-007"></span>
## WF-ASSERT-CONFIG-007: WF-CONFIG-007

**Requirement.** [WF-CONFIG-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-007)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-007)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-007` · `failure` · `L1`

**Given:** An environment overlay adds a communicate effect to a compiled read tool.

**When:** Merged configuration is checked against manifest capabilities before runtime startup.

**Observe:** The overlay widens the tool beyond its source-declared complete effect set.

**Expect:** Startup rejects the widening configuration before any runtime client assembly.

<span id="wf-assert-config-008"></span>
## WF-ASSERT-CONFIG-008: WF-CONFIG-008

**Requirement.** [WF-CONFIG-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-008)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-008)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-008` · `failure` · `L1`

**Given:** An L1 application includes a configured SQLite storage block.

**When:** Merged application configuration validates against its selected durability profile before defaults resolve.

**Observe:** The process-local profile forbids every authored storage selection.

**Expect:** Startup rejects the field and does not open SQLite.

<span id="wf-assert-config-010"></span>
## WF-ASSERT-CONFIG-010: WF-CONFIG-010

**Requirement.** [WF-CONFIG-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-config-010)  
**Guide.** [Configuring Wayfoundry Applications](../../build/configuration.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-config-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-config-010)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFIG-010` · `failure` · `L2`

**Given:** A tool adapter receipt belongs to a different generated build configuration.

**When:** Bootstrap assembles the registry after durable store checks.

**Observe:** The receipt cannot prove binding to the current build and configuration pins.

**Expect:** Startup fails before accepting work or exposing any client.

<span id="wf-assert-conformance-001"></span>
## WF-ASSERT-CONFORMANCE-001: WF-CONFORMANCE-001

**Requirement.** [WF-CONFORMANCE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-001)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-001)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-001` · `failure` · `L1`

**Given:** A release statement omits its Go patch version and supported event schema.

**When:** Release checking validates required compatibility metadata before public release publication.

**Observe:** Consumers cannot reproduce the toolchain or determine event reader support.

**Expect:** The release cannot publish a complete conformance claim.

<span id="wf-assert-conformance-002"></span>
## WF-ASSERT-CONFORMANCE-002: WF-CONFORMANCE-002

**Requirement.** [WF-CONFORMANCE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-002)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-002)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-002` · `failure` · `L1`

**Given:** A test suite covers successful linear execution but no negative policy or recovery cases.

**When:** Release checking compares tests with the required conformance domains.

**Observe:** Several safety and determinism domains have no failure evidence.

**Expect:** The incomplete suite cannot establish runtime conformance for the release.

<span id="wf-assert-conformance-003"></span>
## WF-ASSERT-CONFORMANCE-003: WF-CONFORMANCE-003

**Requirement.** [WF-CONFORMANCE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-003)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-003)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-003` · `acceptance` · `L1`

**Given:** Two isolated builders receive identical normalized source and resolved configuration.

**When:** Each runs compilation with no shared generated output.

**Observe:** Canonical manifest bytes and semantic definition projections are identical.

**Expect:** Both builders emit the same manifest and definition digest.

<span id="wf-assert-conformance-004"></span>
## WF-ASSERT-CONFORMANCE-004: WF-CONFORMANCE-004

**Requirement.** [WF-CONFORMANCE-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-004)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-004)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-004` · `failure` · `L2`

**Given:** A release claims L2 but never injects death after effect intent commit.

**When:** Durability review maps tests to every specified durable boundary.

**Observe:** One crash window has no evidence for duplicate or uncertainty handling.

**Expect:** The L2 claim fails until that boundary is tested.

<span id="wf-assert-conformance-005"></span>
## WF-ASSERT-CONFORMANCE-005: WF-CONFORMANCE-005

**Requirement.** [WF-CONFORMANCE-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-005)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-005)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-005` · `failure` · `L1`

**Given:** A manifest contract digest differs from the generated registry's resolved schema digest.

**When:** Startup validates all immutable compatibility pins before beginning workflow execution.

**Observe:** The executable registry and manifest describe different contract bytes.

**Expect:** The build refuses to run the incompatible manifest at application startup.

<span id="wf-assert-conformance-006"></span>
## WF-ASSERT-CONFORMANCE-006: WF-CONFORMANCE-006

**Requirement.** [WF-CONFORMANCE-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-006)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-006)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-006` · `failure` · `L2`

**Given:** A minor release assigns a new meaning to an existing checkpoint field.

**When:** Compatibility tests replay an older persisted checkpoint under minor-version compatibility rules.

**Observe:** The same stored bytes produce behavior different from the original runtime.

**Expect:** The release is rejected as a silent semantic reinterpretation.

<span id="wf-assert-conformance-007"></span>
## WF-ASSERT-CONFORMANCE-007: WF-CONFORMANCE-007

**Requirement.** [WF-CONFORMANCE-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-007)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-007)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-007` · `failure` · `L1`

**Given:** Graph source changes while committed registry and schemas remain unchanged.

**When:** Release checking regenerates all output in memory for the pending release.

**Observe:** The deterministic generated bytes differ from committed build artifacts.

**Expect:** The command fails without modifying the working tree.

<span id="wf-assert-conformance-008"></span>
## WF-ASSERT-CONFORMANCE-008: WF-CONFORMANCE-008

**Requirement.** [WF-CONFORMANCE-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-008)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-008)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-008` · `failure` · `L1`

**Given:** An L1 instance advertises L2 recovery based only on linked framework code.

**When:** A client compares capabilities with the configured topology and adapter receipts.

**Observe:** The deployed memory stores cannot provide the claimed restart durability.

**Expect:** The capability statement is rejected as an inaccurate deployment claim.

<span id="wf-assert-conformance-009"></span>
## WF-ASSERT-CONFORMANCE-009: WF-CONFORMANCE-009

**Requirement.** [WF-CONFORMANCE-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-009)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-009)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-009` · `failure` · `L2`

**Given:** A deployment changes its metadata adapter but reuses the prior durability claim.

**When:** Claim verification compares immutable provenance and adapter topology.

**Observe:** The tested persistence path differs materially from the deployed path.

**Expect:** The claim expires until new fault evidence is produced.

<span id="wf-assert-conformance-010"></span>
## WF-ASSERT-CONFORMANCE-010: WF-CONFORMANCE-010

**Requirement.** [WF-CONFORMANCE-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-conformance-010)  
**Guide.** [Testing & Conformance](../../build/conformance.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-conformance-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-conformance-010)  
**Case.** `WF-SCENARIO-EVIDENCE-CONFORMANCE-010` · `failure` · `L2`

**Given:** A write-tool retry change adds success tests but no unknown or crash-window cases.

**When:** Release checking evaluates tests against the affected behavior inventory.

**Observe:** The changed replay rule lacks evidence for its highest-risk outcomes.

**Expect:** Release checking fails until all applicable paths are covered.

<span id="wf-assert-contract-001"></span>
## WF-ASSERT-CONTRACT-001: WF-CONTRACT-001

**Requirement.** [WF-CONTRACT-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-001)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-001)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-001` · `failure` · `L1`

**Given:** A graph Input is an unexported alias and one field has no JSON name.

**When:** Contract discovery generates schemas. The action is evaluated under the exact WF-CONTRACT-001 rule.

**Observe:** Type-shape and field-name diagnostics are captured. The evidence is retained for evaluating WF-CONTRACT-001 directly.

**Expect:** The contract is rejected and no schema or graph binding is emitted.

<span id="wf-assert-contract-002"></span>
## WF-ASSERT-CONTRACT-002: WF-CONTRACT-002

**Requirement.** [WF-CONTRACT-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-002)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-002)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-002` · `failure` · `L1`

**Given:** A public contract contains a recursive pointer cycle and an unbounded collection.

**When:** The compiler generates draft 2020-12 schemas. The action is evaluated under the exact WF-CONTRACT-002 rule.

**Observe:** Schema output and unsupported-type diagnostics are inspected. The evidence is retained for evaluating WF-CONTRACT-002 directly.

**Expect:** Generation fails with both causes and emits no partial schema.

<span id="wf-assert-contract-003"></span>
## WF-ASSERT-CONTRACT-003: WF-CONTRACT-003

**Requirement.** [WF-CONTRACT-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-003)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-003)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-003` · `failure` · `L1`

**Given:** Input JSON repeats a required key and includes one unknown property.

**When:** The start boundary decodes and validates the request.

**Observe:** Decoder diagnostics and accepted-run count are recorded. The evidence is retained for evaluating WF-CONTRACT-003 directly.

**Expect:** The payload is rejected for both strictness violations and no run is accepted.

<span id="wf-assert-contract-004"></span>
## WF-ASSERT-CONTRACT-004: WF-CONTRACT-004

**Requirement.** [WF-CONTRACT-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-004)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-004)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-004` · `failure` · `L1`

**Given:** A State struct contains a non-string-keyed map and a function field.

**When:** Contract type analysis runs. The action is evaluated under the exact WF-CONTRACT-004 rule.

**Observe:** Forbidden field paths and generated artifacts are captured.

**Expect:** Both fields are rejected and no contract schema is produced.

<span id="wf-assert-contract-005"></span>
## WF-ASSERT-CONTRACT-005: WF-CONTRACT-005

**Requirement.** [WF-CONTRACT-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-005)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-005)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-005` · `failure` · `L1`

**Given:** Two fields express requiredness inconsistently between type and tags.

**When:** The compiler derives the required array for JSON Schema.

**Observe:** Field-level optionality diagnostics are collected. The evidence is retained for evaluating WF-CONTRACT-005 directly.

**Expect:** The contract is rejected instead of selecting one conflicting interpretation.

<span id="wf-assert-contract-006"></span>
## WF-ASSERT-CONTRACT-006: WF-CONTRACT-006

**Requirement.** [WF-CONTRACT-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-006)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-006)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-006` · `failure` · `L1`

**Given:** A handler returns state outside a declared numeric bound.

**When:** The runtime validates the returned value before commit.

**Observe:** State commits, retry attempts, and successor starts are counted.

**Expect:** A validation failure is recorded with no commit, retry, or successor start.

<span id="wf-assert-contract-007"></span>
## WF-ASSERT-CONTRACT-007: WF-CONTRACT-007

**Requirement.** [WF-CONTRACT-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-007)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-007)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-007` · `failure` · `L1`

**Given:** A switch router is referenced as an ordinary sequence node.

**When:** Handler references are type-checked against topology roles. The action is evaluated under the exact WF-CONTRACT-007 rule.

**Observe:** Expected and actual semantic signatures are reported. The evidence is retained for evaluating WF-CONTRACT-007 directly.

**Expect:** Compilation rejects the substitution and emits no node for it.

<span id="wf-assert-contract-008"></span>
## WF-ASSERT-CONTRACT-008: WF-CONTRACT-008

**Requirement.** [WF-CONTRACT-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-008)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-008)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-008` · `failure` · `L1`

**Given:** Input and State fields do not map exactly and a successful branch lacks Finish.

**When:** Contract-boundary and path analysis run. The action is evaluated under the exact WF-CONTRACT-008 rule.

**Observe:** Initialization proof and terminal path diagnostics are captured.

**Expect:** Compilation requires an explicit Init and an explicit Finish for the affected path.

<span id="wf-assert-contract-009"></span>
## WF-ASSERT-CONTRACT-009: WF-CONTRACT-009

**Requirement.** [WF-CONTRACT-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-009)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-009)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-009` · `acceptance` · `L1`

**Given:** A compiled graph and tool have valid comments, paths, and statically known outcome constructors.

**When:** The manifest public contracts are emitted. The action is evaluated under the exact WF-CONTRACT-009 rule.

**Observe:** Every public field is traced to its authoritative source.

**Expect:** The records contain the complete derived contract with no independently authored duplicate fact.

<span id="wf-assert-contract-010"></span>
## WF-ASSERT-CONTRACT-010: WF-CONTRACT-010

**Requirement.** [WF-CONTRACT-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-contract-010)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-contract-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-contract-010)  
**Case.** `WF-SCENARIO-EVIDENCE-CONTRACT-010` · `failure` · `L1`

**Given:** A public Output struct contains a NodeContext field and an adapter-native client.

**When:** The compiler validates the public graph boundary. The action is evaluated under the exact WF-CONTRACT-010 rule.

**Observe:** Forbidden types and schema output are inspected. The evidence is retained for evaluating WF-CONTRACT-010 directly.

**Expect:** Both private execution values are rejected and no public schema is emitted.

<span id="wf-assert-convention-001"></span>
## WF-ASSERT-CONVENTION-001: WF-CONVENTION-001

**Requirement.** [WF-CONVENTION-001](../specification/APPLICATION_CONVENTIONS.md#wf-convention-001)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-001)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-001` · `failure` · `L1`

**Given:** A repository contains a valid task declaration below app/workflows instead of app/tasks.

**When:** The static compiler scans semantic source. The action is evaluated under the exact WF-CONVENTION-001 rule.

**Observe:** Diagnostics and the generated manifest are captured. The evidence is retained for evaluating WF-CONVENTION-001 directly.

**Expect:** The path error cites WF-CONVENTION-001 and the misplaced graph is absent from generated output.

<span id="wf-assert-convention-002"></span>
## WF-ASSERT-CONVENTION-002: WF-CONVENTION-002

**Requirement.** [WF-CONVENTION-002](../specification/APPLICATION_CONVENTIONS.md#wf-convention-002)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-002)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-002` · `failure` · `L2`

**Given:** A checkpoint names the original resolve-issue graph ID and source is moved to resolve_report.

**When:** The revised application compiles and attempts resume. The action is evaluated under the exact WF-CONVENTION-002 rule.

**Observe:** The old and new manifest IDs and resume result are compared.

**Expect:** The compiler emits the new ID and resume rejects the un-migrated persisted identity.

<span id="wf-assert-convention-003"></span>
## WF-ASSERT-CONVENTION-003: WF-CONVENTION-003

**Requirement.** [WF-CONVENTION-003](../specification/APPLICATION_CONVENTIONS.md#wf-convention-003)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-003)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-003` · `failure` · `L1`

**Given:** Application configuration contains proposed keys that remap graph filenames and generated output.

**When:** Configuration is validated before compilation. The action is evaluated under the exact WF-CONVENTION-003 rule.

**Observe:** Closed-schema diagnostics and filesystem writes are recorded. The evidence is retained for evaluating WF-CONVENTION-003 directly.

**Expect:** Both keys are rejected and nothing is written to the requested alternate locations.

<span id="wf-assert-convention-004"></span>
## WF-ASSERT-CONVENTION-004: WF-CONVENTION-004

**Requirement.** [WF-CONVENTION-004](../specification/APPLICATION_CONVENTIONS.md#wf-convention-004)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-004)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-004` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-CONVENTION-004, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Each graph package follows the three-file default layout (graph.go, contract.go, nodes.go) with optional node_<lower_snake>.go splits and conventional model prompts.

<span id="wf-assert-convention-005"></span>
## WF-ASSERT-CONVENTION-005: WF-CONVENTION-005

**Requirement.** [WF-CONVENTION-005](../specification/APPLICATION_CONVENTIONS.md#wf-convention-005)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-005)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-005` · `failure` · `L1`

**Given:** The fixture includes an effectful tool without an adapter interface and a pure tool with one.

**When:** wayfoundry check --release analyzes both packages. The action is evaluated under the exact WF-CONVENTION-005 rule.

**Observe:** Structural and release diagnostics are captured by tool ID.

**Expect:** Each invalid adapter shape is rejected and every tool without tool_test.go is reported.

<span id="wf-assert-convention-006"></span>
## WF-ASSERT-CONVENTION-006: WF-CONVENTION-006

**Requirement.** [WF-CONVENTION-006](../specification/APPLICATION_CONVENTIONS.md#wf-convention-006)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-006)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-006` · `failure` · `L1`

**Given:** A core scoring function reads an environment variable and the ambient clock.

**When:** The compiler proves core-package dependencies and calls. The action is evaluated under the exact WF-CONVENTION-006 rule.

**Observe:** Import and call-site diagnostics are inspected. The evidence is retained for evaluating WF-CONVENTION-006 directly.

**Expect:** Both ambient effects are rejected and no definition model is generated.

<span id="wf-assert-convention-007"></span>
## WF-ASSERT-CONVENTION-007: WF-CONVENTION-007

**Requirement.** [WF-CONVENTION-007](../specification/APPLICATION_CONVENTIONS.md#wf-convention-007)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-007)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-007` · `failure` · `L1`

**Given:** A v1 tool is paired with a v2 implementation path and its graph imports that concrete package.

**When:** Package layout and dependency edges are checked. The action is evaluated under the exact WF-CONVENTION-007 rule.

**Observe:** Path and forbidden-import diagnostics are captured. The evidence is retained for evaluating WF-CONVENTION-007 directly.

**Expect:** Both violations are rejected before registry generation. The result preserves the safety boundary described by WF-CONVENTION-007.

<span id="wf-assert-convention-008"></span>
## WF-ASSERT-CONVENTION-008: WF-CONVENTION-008

**Requirement.** [WF-CONVENTION-008](../specification/APPLICATION_CONVENTIONS.md#wf-convention-008)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-008)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-008` · `failure` · `L1`

**Given:** A conventional task path resolves through a symlink to an external directory.

**When:** The compiler resolves every semantic path against the physical repository root.

**Observe:** Resolved paths and manifest definitions are inspected. The evidence is retained for evaluating WF-CONVENTION-008 directly.

**Expect:** The compiler rejects the alias and the external definition is never included.

<span id="wf-assert-convention-009"></span>
## WF-ASSERT-CONVENTION-009: WF-CONVENTION-009

**Requirement.** [WF-CONVENTION-009](../specification/APPLICATION_CONVENTIONS.md#wf-convention-009)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-009)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-009` · `failure` · `L1`

**Given:** Configuration omits runtime_spec_version and contains runtime_version. This setup stays within the application profile covered by WF-CONVENTION-009.

**When:** The application schema validates the document. The action is evaluated under the exact WF-CONVENTION-009 rule.

**Observe:** Required-field and additional-property errors are recorded. The evidence is retained for evaluating WF-CONVENTION-009 directly.

**Expect:** Both defects are reported without guessing the intended key.

<span id="wf-assert-convention-010"></span>
## WF-ASSERT-CONVENTION-010: WF-CONVENTION-010

**Requirement.** [WF-CONVENTION-010](../specification/APPLICATION_CONVENTIONS.md#wf-convention-010)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-010)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-010` · `acceptance` · `L1`

**Given:** Two repositories share application_id acme and semantic source but use different Go module paths.

**When:** Both repositories compile. The action is evaluated under the exact WF-CONVENTION-010 rule.

**Observe:** Their canonical graph IDs are compared. The evidence is retained for evaluating WF-CONVENTION-010 directly.

**Expect:** The IDs have the same acme prefix and contain neither module path.

<span id="wf-assert-convention-011"></span>
## WF-ASSERT-CONVENTION-011: WF-CONVENTION-011

**Requirement.** [WF-CONVENTION-011](../specification/APPLICATION_CONVENTIONS.md#wf-convention-011)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-011)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-011` · `failure` · `L1`

**Given:** One application selects an unsupported runtime_spec_version and an unknown durability value.

**When:** Root configuration is validated. The action is evaluated under the exact WF-CONVENTION-011 rule.

**Observe:** Enum diagnostics and compiler invocation are captured. The evidence is retained for evaluating WF-CONVENTION-011 directly.

**Expect:** Both unsupported values are rejected before source compilation.

<span id="wf-assert-convention-012"></span>
## WF-ASSERT-CONVENTION-012: WF-CONVENTION-012

**Requirement.** [WF-CONVENTION-012](../specification/APPLICATION_CONVENTIONS.md#wf-convention-012)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-012)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-012` · `acceptance` · `L1`

**Given:** A conventional application has no output-location option. This setup stays within the application profile covered by WF-CONVENTION-012.

**When:** wayfoundry compile produces its artifact plan. The action is evaluated under the exact WF-CONVENTION-012 rule.

**Observe:** Every planned output path is collected. The evidence is retained for evaluating WF-CONVENTION-012 directly.

**Expect:** Every generated path begins internal/wayfoundrygen and no alternate output root is consulted.

<span id="wf-assert-convention-013"></span>
## WF-ASSERT-CONVENTION-013: WF-CONVENTION-013

**Requirement.** [WF-CONVENTION-013](../specification/APPLICATION_CONVENTIONS.md#wf-convention-013)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-013)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-013` · `failure` · `L1`

**Given:** A YAML document uses duplicate keys, an alias merge, and an implicitly typed timestamp.

**When:** The restricted YAML reader loads configuration. The action is evaluated under the exact WF-CONVENTION-013 rule.

**Observe:** Parser diagnostics are normalized and captured. The evidence is retained for evaluating WF-CONVENTION-013 directly.

**Expect:** All forbidden constructs are rejected rather than expanded or coerced.

<span id="wf-assert-convention-014"></span>
## WF-ASSERT-CONVENTION-014: WF-CONVENTION-014

**Requirement.** [WF-CONVENTION-014](../specification/APPLICATION_CONVENTIONS.md#wf-convention-014)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-014)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-014` · `failure` · `L2`

**Given:** Local L2 storage contains a drive-qualified backslash path and a parent-traversal artifact root.

**When:** Configuration and resolved-root containment are checked. The action is evaluated under the exact WF-CONVENTION-014 rule.

**Observe:** Field-specific path diagnostics are captured. The evidence is retained for evaluating WF-CONVENTION-014 directly.

**Expect:** Both nonportable paths are rejected before a storage backend opens.

<span id="wf-assert-convention-015"></span>
## WF-ASSERT-CONVENTION-015: WF-CONVENTION-015

**Requirement.** [WF-CONVENTION-015](../specification/APPLICATION_CONVENTIONS.md#wf-convention-015)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-015)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-015` · `failure` · `L1`

**Given:** A limits overlay contains 1.5h and 1h30m durations.

**When:** Typed configuration resolution parses durations. The action is evaluated under the exact WF-CONVENTION-015 rule.

**Observe:** Accepted values and diagnostics are compared. The evidence is retained for evaluating WF-CONVENTION-015 directly.

**Expect:** Only a positive integer followed by ms, s, m, or h is accepted.

<span id="wf-assert-convention-016"></span>
## WF-ASSERT-CONVENTION-016: WF-CONVENTION-016

**Requirement.** [WF-CONVENTION-016](../specification/APPLICATION_CONVENTIONS.md#wf-convention-016)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-016)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-016` · `failure` · `L1`

**Given:** An application base has explicit L2 storage and an overlay replaces durability with L1 without removing inherited storage.

**When:** The closed merge completes and the effective value is revalidated.

**Observe:** The merged object and validation error are captured.

**Expect:** The effective L1 configuration is rejected for containing storage; no defaulting hides the inherited field.

<span id="wf-assert-convention-017"></span>
## WF-ASSERT-CONVENTION-017: WF-CONVENTION-017

**Requirement.** [WF-CONVENTION-017](../specification/APPLICATION_CONVENTIONS.md#wf-convention-017)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-017)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-017)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-017` · `acceptance` · `L1`

**Given:** A repository defines preprod and production environment files.

**When:** Each is selected through the trusted environment selector.

**Observe:** The resolved environment name and production-mode flag are inspected.

**Expect:** preprod remains a custom environment and production mode appears only for the explicit production selection.

<span id="wf-assert-convention-018"></span>
## WF-ASSERT-CONVENTION-018: WF-CONVENTION-018

**Requirement.** [WF-CONVENTION-018](../specification/APPLICATION_CONVENTIONS.md#wf-convention-018)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-018)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-018)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-018` · `failure` · `L1`

**Given:** The process supplies one schema-declared override and one variable derived by an arbitrary naming convention.

**When:** Trusted overrides are resolved above YAML. The action is evaluated under the exact WF-CONVENTION-018 rule.

**Observe:** The final concurrency value and unknown-variable diagnostic are recorded.

**Expect:** The declared mapping wins and the undeclared variable has no effect.

<span id="wf-assert-convention-019"></span>
## WF-ASSERT-CONVENTION-019: WF-CONVENTION-019

**Requirement.** [WF-CONVENTION-019](../specification/APPLICATION_CONVENTIONS.md#wf-convention-019)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-019)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-019)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-019` · `failure` · `L1`

**Given:** A graph test suite omits the noop route and its declared low transition-budget case.

**When:** wayfoundry check --release evaluates required graph vectors. The action is evaluated under the exact WF-CONVENTION-019 rule.

**Observe:** Coverage diagnostics name route and budget dimensions. The evidence is retained for evaluating WF-CONVENTION-019 directly.

**Expect:** Release checking fails until both omitted behaviors have deterministic L1 tests.

<span id="wf-assert-convention-020"></span>
## WF-ASSERT-CONVENTION-020: WF-CONVENTION-020

**Requirement.** [WF-CONVENTION-020](../specification/APPLICATION_CONVENTIONS.md#wf-convention-020)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-020)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-020)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-020` · `failure` · `L1`

**Given:** A write-tool suite covers success but not Unknown or preview behavior.

**When:** The release checker compares tests with the tool declaration.

**Observe:** Missing outcome and approval-preview dimensions are reported. The evidence is retained for evaluating WF-CONVENTION-020 directly.

**Expect:** The release check fails with both specific omissions.

<span id="wf-assert-convention-021"></span>
## WF-ASSERT-CONVENTION-021: WF-CONVENTION-021

**Requirement.** [WF-CONVENTION-021](../specification/APPLICATION_CONVENTIONS.md#wf-convention-021)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-021)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-021)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-021` · `failure` · `L1`

**Given:** Committed golden topology differs from current canonical output.

**When:** Ordinary tests and then the explicit golden-update command run.

**Observe:** File digests and test results are compared after each command.

**Expect:** Ordinary tests report staleness without writing; only the explicit update changes the golden file.

<span id="wf-assert-convention-022"></span>
## WF-ASSERT-CONVENTION-022: WF-CONVENTION-022

**Requirement.** [WF-CONVENTION-022](../specification/APPLICATION_CONVENTIONS.md#wf-convention-022)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-022)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-022)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-022` · `failure` · `L1`

**Given:** A candidate release contains all six classes of release blocker.

**When:** wayfoundry check --release runs in a clean test harness.

**Observe:** The complete canonical diagnostic set is captured. The evidence is retained for evaluating WF-CONVENTION-022 directly.

**Expect:** Release checking fails and independently identifies each blocker rather than stopping at the first.

<span id="wf-assert-convention-023"></span>
## WF-ASSERT-CONVENTION-023: WF-CONVENTION-023

**Requirement.** [WF-CONVENTION-023](../specification/APPLICATION_CONVENTIONS.md#wf-convention-023)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-023)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-023)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-023` · `acceptance` · `L2`

**Given:** Run A is accepted before a source reload and run B after it.

**When:** Both runs advance through the changed node. The action is evaluated under the exact WF-CONVENTION-023 rule.

**Observe:** Their build and definition digests plus handler result are compared.

**Expect:** A stays bound to its accepted definition while B uses the new one; no run changes registry mid-flight.

<span id="wf-assert-convention-024"></span>
## WF-ASSERT-CONVENTION-024: WF-CONVENTION-024

**Requirement.** [WF-CONVENTION-024](../specification/APPLICATION_CONVENTIONS.md#wf-convention-024)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-convention-024)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-convention-024)  
**Case.** `WF-SCENARIO-EVIDENCE-CONVENTION-024` · `failure` · `L1`

**Given:** All precedence layers set concurrency and the highest layer also requests an undeclared model.

**When:** Configuration is fully resolved against the manifest. The action is evaluated under the exact WF-CONVENTION-024 rule.

**Observe:** The selected concurrency and capability diagnostic are captured.

**Expect:** Concurrency resolves to the trusted flag value, while the attempted model widening is rejected.

<span id="wf-assert-core-001"></span>
## WF-ASSERT-CORE-001: WF-CORE-001

**Requirement.** [WF-CORE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-001)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-core-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-core-001)  
**Case.** `WF-SCENARIO-EVIDENCE-CORE-001` · `failure` · `L1`

**Given:** A manifest records core version 1.0.0 but omits its source commit.

**When:** Startup validates the application's pinned architecture identity.

**Observe:** The declared version does not identify the exact normative source revision.

**Expect:** The build is rejected before any workflow runs.

<span id="wf-assert-core-002"></span>
## WF-ASSERT-CORE-002: WF-CORE-002

**Requirement.** [WF-CORE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-002)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-core-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-core-002)  
**Case.** `WF-SCENARIO-EVIDENCE-CORE-002` · `failure` · `L1`

**Given:** An implementation changes a core-required status meaning without recording a profile variation.

**When:** The core compatibility matrix checks the runtime behavior.

**Observe:** The behavior conflicts with the pinned core and has no explicit narrowing.

**Expect:** Conformance fails and the altered meaning is not accepted.

<span id="wf-assert-core-003"></span>
## WF-ASSERT-CORE-003: WF-CORE-003

**Requirement.** [WF-CORE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-core-003)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-core-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-core-003)  
**Case.** `WF-SCENARIO-EVIDENCE-CORE-003` · `failure` · `L1`

**Given:** A generated traceability report leaves one normative core obligation unmapped.

**When:** Release checking compares the report with the pinned core inventory.

**Observe:** No Wayfoundry requirement, test, narrowing, or optional exclusion explains the obligation.

**Expect:** The release fails traceability checking until the row is completed.

<span id="wf-assert-dsl-001"></span>
## WF-ASSERT-DSL-001: WF-DSL-001

**Requirement.** [WF-DSL-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-001)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-001)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-001` · `failure` · `L1`

**Given:** A package-level Graph uses an unrecognized flow.Pipeline constructor.

**When:** The declaration grammar is checked. The action is evaluated under the exact WF-DSL-001 rule.

**Observe:** Accepted constructor names and the emitted definitions are recorded.

**Expect:** The fourth constructor is rejected and no graph is generated from it.

<span id="wf-assert-dsl-002"></span>
## WF-ASSERT-DSL-002: WF-DSL-002

**Requirement.** [WF-DSL-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-002)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-002)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-002` · `failure` · `L1`

**Given:** A graph directory contains two category-constructor variables and none is named Graph.

**When:** Package declaration discovery runs. The action is evaluated under the exact WF-DSL-002 rule.

**Observe:** Declaration count and names are captured. The evidence is retained for evaluating WF-DSL-002 directly.

**Expect:** Compilation rejects the directory because it lacks exactly one canonical Graph declaration.

<span id="wf-assert-dsl-003"></span>
## WF-ASSERT-DSL-003: WF-DSL-003

**Requirement.** [WF-DSL-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-003)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-003)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-003` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-003, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** The compiler supports unified explicit Edges, Chain shorthand, Call with optional Reduce, Router, Approve, Finish, and Parallel, Collection, and Loop regions across all categories.

<span id="wf-assert-dsl-004"></span>
## WF-ASSERT-DSL-004: WF-DSL-004

**Requirement.** [WF-DSL-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-004)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-004)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-004` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-004, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Graph constructors accept optional Uses, Models, Limits, and Init in any order with flow.Edges or flow.Chain while rejecting duplicate option blocks.

<span id="wf-assert-dsl-005"></span>
## WF-ASSERT-DSL-005: WF-DSL-005

**Requirement.** [WF-DSL-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-005)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-005)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-005` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-005, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Declarations use direct handler references, approved constructors, composite literals, and same-file scalar constants while rejecting dynamic topology and reflection.

<span id="wf-assert-dsl-006"></span>
## WF-ASSERT-DSL-006: WF-DSL-006

**Requirement.** [WF-DSL-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-006)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-006)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-006` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-006, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Only declared edges determine sequencing. Nodes declaration order must not create edges. Each graph has exactly one StartAt, after generated or explicit initialization.

<span id="wf-assert-dsl-007"></span>
## WF-ASSERT-DSL-007: WF-DSL-007

**Requirement.** [WF-DSL-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-007)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-007)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-007` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-007, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Router nodes in all three graph categories require unique literal Route keys and one Default edge, and router errors fail execution.

<span id="wf-assert-dsl-008"></span>
## WF-ASSERT-DSL-008: WF-DSL-008

**Requirement.** [WF-DSL-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-008)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-008)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-008` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-008, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Parallel regions use isolated branch state, declaration-order join results, and imply their fork and join edges without repeating them in flow.Edges.

<span id="wf-assert-dsl-009"></span>
## WF-ASSERT-DSL-009: WF-DSL-009

**Requirement.** [WF-DSL-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-009)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-009)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-009` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-009, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Collection regions must declare a deterministic selector, stable scalar Key, finite Max, and Join. Validate all keys before starting any item; duplicate keys fail validation. An empty collection proceeds to its join.

<span id="wf-assert-dsl-010"></span>
## WF-ASSERT-DSL-010: WF-DSL-010

**Requirement.** [WF-DSL-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-010)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-010)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-010` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-010, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Loop declarations must name a header and MaxVisits in 1..256. The first header admission counts; retries do not. Counters are graph-instance-wide and cannot reset on another loop. Every cycle must cross a bounded header under WF-FLOW-012.

<span id="wf-assert-dsl-011"></span>
## WF-ASSERT-DSL-011: WF-DSL-011

**Requirement.** [WF-DSL-011](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-dsl-011)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-dsl-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-dsl-011)  
**Case.** `WF-SCENARIO-EVIDENCE-DSL-011` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-DSL-011, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Effectful Parallel and Collection regions declare IndependentEffects and prove disjoint resource scopes without waiving authorization or approval.

<span id="wf-assert-effect-001"></span>
## WF-ASSERT-EFFECT-001: WF-EFFECT-001

**Requirement.** [WF-EFFECT-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-001)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-001)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-001` · `acceptance` · `L2`

**Given:** A write-tool invocation has a durable intent and stable operation ID.

**When:** The process fails and recovery continues that invocation.

**Observe:** All started, completed, approval, and reconciliation records point to the original operation while attempt numbers advance.

**Expect:** No second logical operation is created for the retry.

<span id="wf-assert-effect-002"></span>
## WF-ASSERT-EFFECT-002: WF-EFFECT-002

**Requirement.** [WF-EFFECT-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-002)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-002)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-002` · `failure` · `L1`

**Given:** An operation is bound to canonical arguments, one tool digest, effects, scopes, and retry policy.

**When:** Execution presents a changed binding under the same operation ID.

**Observe:** The recomputed binding differs before adapter invocation. The evidence is retained for evaluating WF-EFFECT-002 directly.

**Expect:** The runtime rejects reuse and requires a new operation and authorization.

<span id="wf-assert-effect-003"></span>
## WF-ASSERT-EFFECT-003: WF-EFFECT-003

**Requirement.** [WF-EFFECT-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-003)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-003)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-003` · `failure` · `L1`

**Given:** A write operation has durable intent and an approval but its fresh authorization check denies the current principal or scope.

**When:** The scheduler tries to start the effect. The action is evaluated under the exact WF-EFFECT-003 rule.

**Observe:** Authorization denial is recorded and no effect.started or adapter call follows.

**Expect:** The operation stays uninvoked and terminates through the structured denial path.

<span id="wf-assert-effect-004"></span>
## WF-ASSERT-EFFECT-004: WF-EFFECT-004

**Requirement.** [WF-EFFECT-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-004)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-004)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-004` · `acceptance` · `L1`

**Given:** A write needs authorization and approval before its adapter runs.

**When:** The runtime prepares the operation and approval request.

**Observe:** Journal order is authorization, intent, then approval; transaction tracing shows preview and adapter code outside metadata transactions.

**Expect:** The approval references a previously persisted canonical preview digest.

<span id="wf-assert-effect-005"></span>
## WF-ASSERT-EFFECT-005: WF-EFFECT-005

**Requirement.** [WF-EFFECT-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-005)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-005)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-005` · `acceptance` · `L2`

**Given:** A recovered operation begins a later external attempt under a later run attempt.

**When:** The adapter call starts and returns a terminal outcome.

**Observe:** The adapter sees operation identity, positive attempt, deadline, effects, scopes, and only the declared idempotency value; paired events share the operation attempt.

**Expect:** Operation-attempt and run-attempt ordinals remain separately auditable. The result preserves the safety boundary described by WF-EFFECT-005.

<span id="wf-assert-effect-006"></span>
## WF-ASSERT-EFFECT-006: WF-EFFECT-006

**Requirement.** [WF-EFFECT-006](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-006)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-006)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-006` · `acceptance` · `L2`

**Given:** A write tool declares an idempotency derivation over validated repository and request fields.

**When:** The same logical operation is attempted before and after recovery.

**Observe:** The protected adapter key is identical and no raw key appears in the journal or inspection records.

**Expect:** Only the digest is externally observable, while reuse remains deterministic.

<span id="wf-assert-effect-007"></span>
## WF-ASSERT-EFFECT-007: WF-EFFECT-007

**Requirement.** [WF-EFFECT-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-007)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-007)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-007` · `acceptance` · `L1`

**Given:** An operation has committed an ok, empty, partial, failed, or unknown outcome.

**When:** The parent node or run is cancelled afterward.

**Observe:** The cancellation changes later workflow status without changing the stored tool outcome.

**Expect:** Inspection retains the complete original operation evidence. The result preserves the safety boundary described by WF-EFFECT-007.

<span id="wf-assert-effect-008"></span>
## WF-ASSERT-EFFECT-008: WF-EFFECT-008

**Requirement.** [WF-EFFECT-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-008)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-008)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-008` · `acceptance` · `L1`

**Given:** An adapter cannot prove whether its external mutation completed and returns safe uncertainty evidence.

**When:** No graph handler resolves the uncertainty with authoritative evidence.

**Observe:** The tool is unknown and the enclosing projection exposes outcome_unknown or partially_completed with the operation listed.

**Expect:** The result never collapses to ordinary success or failure.

<span id="wf-assert-effect-009"></span>
## WF-ASSERT-EFFECT-009: WF-EFFECT-009

**Requirement.** [WF-EFFECT-009](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-009)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-009)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-009` · `failure` · `L1`

**Given:** The remote transport reports a status or clean close but the adapter contract has no completion-evidence rule for it.

**When:** The runtime classifies the external result. The action is evaluated under the exact WF-EFFECT-009 rule.

**Observe:** Only transport metadata exists; there is no authoritative receipt or reconciliation result.

**Expect:** The runtime refuses to infer success. The result preserves the safety boundary described by WF-EFFECT-009.

<span id="wf-assert-effect-010"></span>
## WF-ASSERT-EFFECT-010: WF-EFFECT-010

**Requirement.** [WF-EFFECT-010](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-010)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-010)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-010` · `failure` · `L2`

**Given:** The journal contains effect.started and no committed terminal operation outcome.

**When:** Recovery opens the run after process death. The action is evaluated under the exact WF-EFFECT-010 rule.

**Observe:** The operation is classified in doubt regardless of whether the adapter call began locally.

**Expect:** Recovery applies the declared safety strategy instead of marking failed or freely retrying.

<span id="wf-assert-effect-011"></span>
## WF-ASSERT-EFFECT-011: WF-EFFECT-011

**Requirement.** [WF-EFFECT-011](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-011)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-011)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-011` · `acceptance` · `L2`

**Given:** Four operations share a crash point but declare the four different replay policies.

**When:** Recovery classifies and advances each operation. The action is evaluated under the exact WF-EFFECT-011 rule.

**Observe:** Read retry, stable-key repeat, read-only reconciliation, and immediate unknown behavior occur only for their matching declarations.

**Expect:** No mutation is blindly retried under the wrong policy.

<span id="wf-assert-effect-012"></span>
## WF-ASSERT-EFFECT-012: WF-EFFECT-012

**Requirement.** [WF-EFFECT-012](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-012)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-012)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-012` · `failure` · `L1`

**Given:** A retryable operation has reached unknown, deadline, budget, authorization, or binding stop conditions.

**When:** The scheduler considers another automatic attempt. The action is evaluated under the exact WF-EFFECT-012 rule.

**Observe:** No new operation attempt or adapter call is recorded.

**Expect:** The operation follows the corresponding terminal or suspended safe path.

<span id="wf-assert-effect-013"></span>
## WF-ASSERT-EFFECT-013: WF-EFFECT-013

**Requirement.** [WF-EFFECT-013](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-013)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-013)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-013` · `failure` · `L2`

**Given:** An operation already has a terminal reconciled outcome and a late response belongs to a stale owner epoch or attempt.

**When:** The runtime receives that response. The action is evaluated under the exact WF-EFFECT-013 rule.

**Observe:** Security and operations evidence captures the contradiction without updating the operation row or earlier events.

**Expect:** The terminal history remains immutable. The result preserves the safety boundary described by WF-EFFECT-013.

<span id="wf-assert-effect-014"></span>
## WF-ASSERT-EFFECT-014: WF-EFFECT-014

**Requirement.** [WF-EFFECT-014](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-014)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-014)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-014` · `failure` · `L1`

**Given:** A reconciliation handler receives stable operation evidence and attempts to invoke a mutation.

**When:** Static analysis and the runtime capability boundary evaluate the handler.

**Observe:** Only read-only reconciliation context is available. The evidence is retained for evaluating WF-EFFECT-014 directly.

**Expect:** The mutating call is rejected before execution. The result preserves the safety boundary described by WF-EFFECT-014.

<span id="wf-assert-effect-015"></span>
## WF-ASSERT-EFFECT-015: WF-EFFECT-015

**Requirement.** [WF-EFFECT-015](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-015)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-015)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-015` · `acceptance` · `L1`

**Given:** An in-doubt operation has budget for two reconciliation attempts.

**When:** Both attempts execute and return nonterminal evidence. The action is evaluated under the exact WF-EFFECT-015 rule.

**Observe:** The journal contains two correlated reconciliation pairs and reconstructed counters include both attempts and elapsed time.

**Expect:** Reconciliation is neither invisible nor free. The result preserves the safety boundary described by WF-EFFECT-015.

<span id="wf-assert-effect-016"></span>
## WF-ASSERT-EFFECT-016: WF-EFFECT-016

**Requirement.** [WF-EFFECT-016](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-016)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-016)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-016` · `acceptance` · `L1`

**Given:** A reconcile function returns one of the three closed results with validated evidence.

**When:** The runtime decides the operation's next state.

**Observe:** Completed restores the original outcome, absent reaches fresh policy and budget checks, and unknown preserves uncertainty.

**Expect:** Only the absent branch can lead to another effect attempt.

<span id="wf-assert-effect-017"></span>
## WF-ASSERT-EFFECT-017: WF-EFFECT-017

**Requirement.** [WF-EFFECT-017](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-017)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-017)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-017)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-017` · `acceptance` · `L1`

**Given:** A reconciliation response contains useful evidence and sensitive provider fields.

**When:** The runtime retains it under the effect-evidence policy.

**Observe:** Content-addressed protected evidence verifies against the digest while the event exposes only an authorized summary.

**Expect:** Auditors can verify evidence without leaking its private contents.

<span id="wf-assert-effect-018"></span>
## WF-ASSERT-EFFECT-018: WF-EFFECT-018

**Requirement.** [WF-EFFECT-018](../specification/PERSISTENCE_AND_RECOVERY.md#wf-effect-018)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-effect-018)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-effect-018)  
**Case.** `WF-SCENARIO-EVIDENCE-EFFECT-018` · `acceptance` · `L1`

**Given:** A completed write needs a compensating business action.

**When:** The graph invokes a declared compensation tool after fresh authorization and any required approval.

**Observe:** A new operation records the compensation while the original remains completed.

**Expect:** Inspection shows both facts and never describes the first operation as rolled back.

<span id="wf-assert-error-001"></span>
## WF-ASSERT-ERROR-001: WF-ERROR-001

**Requirement.** [WF-ERROR-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-001)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-error-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-error-001)  
**Case.** `WF-SCENARIO-EVIDENCE-ERROR-001` · `failure` · `L1`

**Given:** Cancellation occurs after a write starts and before its completion is known.

**When:** The runtime selects the terminal graph outcome and run reason.

**Observe:** Stopping further work does not establish whether the external write occurred.

**Expect:** The graph records outcome_unknown rather than treating cancellation as rollback.

<span id="wf-assert-error-002"></span>
## WF-ASSERT-ERROR-002: WF-ERROR-002

**Requirement.** [WF-ERROR-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-002)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-error-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-error-002)  
**Case.** `WF-SCENARIO-EVIDENCE-ERROR-002` · `failure` · `L1`

**Given:** A failure record uses unsupported kind network_error in public output.

**When:** The public failure schema validates the closed discriminator.

**Observe:** The producer invented a category outside the interoperable failure vocabulary.

**Expect:** Validation rejects the failure record before publication at the boundary.

<span id="wf-assert-error-003"></span>
## WF-ASSERT-ERROR-003: WF-ERROR-003

**Requirement.** [WF-ERROR-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-003)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-error-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-error-003)  
**Case.** `WF-SCENARIO-EVIDENCE-ERROR-003` · `failure` · `L1`

**Given:** A failure contains a seventeen-entry cause chain and its own conflicting node identity.

**When:** The closed failure schema and semantic validator inspect the value.

**Observe:** The cause depth exceeds the bound and duplicates execution ownership inconsistently.

**Expect:** Validation rejects the unsafe and contradictory failure at the containing record boundary.

<span id="wf-assert-error-004"></span>
## WF-ASSERT-ERROR-004: WF-ERROR-004

**Requirement.** [WF-ERROR-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-004)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-error-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-error-004)  
**Case.** `WF-SCENARIO-EVIDENCE-ERROR-004` · `failure` · `L1`

**Given:** An external write loses acknowledgement after a possible provider commit.

**When:** The runtime maps available evidence to a terminal outcome.

**Observe:** No completed response proves success and no evidence proves non-execution.

**Expect:** The result remains outcome_unknown rather than failed or succeeded.

<span id="wf-assert-error-005"></span>
## WF-ASSERT-ERROR-005: WF-ERROR-005

**Requirement.** [WF-ERROR-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-005)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-error-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-error-005)  
**Case.** `WF-SCENARIO-EVIDENCE-ERROR-005` · `failure` · `L1`

**Given:** An adapter marks every permanent failure transient without a tested policy.

**When:** Retry classification validation compares adapter behavior with runtime defaults.

**Observe:** The adapter broadens automatic retry beyond permitted failure kinds.

**Expect:** Conformance rejects the policy and schedules no unauthorized retry.

<span id="wf-assert-error-006"></span>
## WF-ASSERT-ERROR-006: WF-ERROR-006

**Requirement.** [WF-ERROR-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-error-006)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-error-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-error-006)  
**Case.** `WF-SCENARIO-EVIDENCE-ERROR-006` · `failure` · `L1`

**Given:** A handler panics while processing a confidential tool response.

**When:** The runtime converts the panic into a structured failure.

**Observe:** The failure kind is bug and diagnostics retain a correlation identity.

**Expect:** Unsafe response content is omitted from every emitted or retained diagnostic field.

<span id="wf-assert-event-001"></span>
## WF-ASSERT-EVENT-001: WF-EVENT-001

**Requirement.** [WF-EVENT-001](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-001)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-001)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-001` · `failure` · `L2`

**Given:** A store update attempts to replace the payload at committed sequence twelve.

**When:** The append-only journal validates the write transaction for the existing run.

**Observe:** The sequence already belongs to an immutable event with different canonical bytes.

**Expect:** The update is rejected and the original event remains unchanged.

<span id="wf-assert-event-002"></span>
## WF-ASSERT-EVENT-002: WF-EVENT-002

**Requirement.** [WF-EVENT-002](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-002)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-002)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-002` · `failure` · `L1`

**Given:** An otherwise valid event omits its causation_event_id field.

**When:** The closed event-envelope schema validates the record at the public boundary.

**Observe:** A required nullable envelope member is absent rather than explicitly null.

**Expect:** Validation rejects the envelope as structurally incomplete at the public boundary.

<span id="wf-assert-event-003"></span>
## WF-ASSERT-EVENT-003: WF-EVENT-003

**Requirement.** [WF-EVENT-003](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-003)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-003)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-003` · `failure` · `L1`

**Given:** A new run event carries sequence zero and a UUIDv4 event identifier.

**When:** The event store validates identity and sequence domains.

**Observe:** Neither the event identity version nor the first sequence is valid.

**Expect:** The append is rejected before allocating committed journal position.

<span id="wf-assert-event-004"></span>
## WF-ASSERT-EVENT-004: WF-EVENT-004

**Requirement.** [WF-EVENT-004](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-004)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-004)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-004` · `failure` · `L2`

**Given:** A journal attempts to commit sequence fourteen immediately after sequence twelve.

**When:** Atomic append checks the run's current committed head.

**Observe:** Sequence thirteen would be missing from otherwise ordered history.

**Expect:** The append fails with a sequence conflict and leaves no gap.

<span id="wf-assert-event-005"></span>
## WF-ASSERT-EVENT-005: WF-EVENT-005

**Requirement.** [WF-EVENT-005](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-005)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-005)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-005` · `failure` · `L1`

**Given:** An event subject uses unsupported kind database and includes an extra label.

**When:** The closed subject schema validates the envelope at the event boundary.

**Observe:** The subject kind and shape fall outside the published vocabulary.

**Expect:** Validation rejects the event rather than inventing a new entity kind.

<span id="wf-assert-event-006"></span>
## WF-ASSERT-EVENT-006: WF-EVENT-006

**Requirement.** [WF-EVENT-006](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-006)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-006)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-006` · `failure` · `L1`

**Given:** A node retry increments execution.attempt instead of changing node_attempt_id.

**When:** Event semantic validation compares retry facts within the same run attempt.

**Observe:** The envelope confuses run recovery with a node-level retry.

**Expect:** Validation rejects the inconsistent execution identity model before projection.

<span id="wf-assert-event-007"></span>
## WF-ASSERT-EVENT-007: WF-EVENT-007

**Requirement.** [WF-EVENT-007](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-007)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-007)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-007` · `failure` · `L1`

**Given:** A non-root event cites an event identifier from another run as its cause.

**When:** Journal validation resolves the direct causation reference inside committed run history.

**Observe:** The referenced event exists but belongs to a different run history.

**Expect:** The new event is rejected with no cross-run causal edge.

<span id="wf-assert-event-008"></span>
## WF-ASSERT-EVENT-008: WF-EVENT-008

**Requirement.** [WF-EVENT-008](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-008)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-008)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-008` · `failure` · `L1`

**Given:** A run.created payload omits definition_digest and adds next_node.

**When:** The event-type discriminator selects and applies its closed payload schema.

**Observe:** One required fact is absent and one unversioned control field is present.

**Expect:** Validation rejects the payload before journal commit into immutable history.

<span id="wf-assert-event-009"></span>
## WF-ASSERT-EVENT-009: WF-EVENT-009

**Requirement.** [WF-EVENT-009](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-009)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-009)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-009` · `failure` · `L1`

**Given:** An event redaction list repeats one JSON Pointer and sorts another before it incorrectly.

**When:** Envelope validation checks canonical redaction metadata before journal commitment.

**Observe:** The list is neither unique nor in canonical pointer order.

**Expect:** The event is rejected rather than normalized after signing or hashing.

<span id="wf-assert-event-010"></span>
## WF-ASSERT-EVENT-010: WF-EVENT-010

**Requirement.** [WF-EVENT-010](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-010)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-010)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-010` · `failure` · `L2`

**Given:** A producer replaces a secret token with its reversible base64 representation.

**When:** Pre-commit redaction policy validates the event's canonical public form.

**Observe:** The encoded value can recover the original secret and is not permitted evidence.

**Expect:** Commit fails and the unsafe bytes never enter the journal.

<span id="wf-assert-event-011"></span>
## WF-ASSERT-EVENT-011: WF-EVENT-011

**Requirement.** [WF-EVENT-011](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-011)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-011)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-011` · `failure` · `L1`

**Given:** A producer emits command-style event type start_effect to the journal.

**When:** The event vocabulary validator checks naming and registered payload schema.

**Observe:** The name describes an instruction rather than a past-tense fact.

**Expect:** The event is rejected as an unsupported type.

<span id="wf-assert-event-012"></span>
## WF-ASSERT-EVENT-012: WF-EVENT-012

**Requirement.** [WF-EVENT-012](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-012)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-012)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-012` · `failure` · `L1`

**Given:** A minor schema release changes the meaning of effect.completed.

**When:** Compatibility review compares event semantics with the prior published schema.

**Observe:** Existing stored events would acquire a different interpretation without changing major version.

**Expect:** The release is rejected until it declares a major schema change.

<span id="wf-assert-event-013"></span>
## WF-ASSERT-EVENT-013: WF-EVENT-013

**Requirement.** [WF-EVENT-013](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-013)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-013)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-013` · `failure` · `L1`

**Given:** A value-recorded event embeds a raw replay value and a route edge omits route_key.

**When:** Type-specific payload validation checks public replay and traversal evidence.

**Observe:** The public event exceeds the allowed key-kind-digest shape while branch selection cannot be reconstructed.

**Expect:** The event payloads are rejected before commit or replay storage updates.

<span id="wf-assert-event-014"></span>
## WF-ASSERT-EVENT-014: WF-EVENT-014

**Requirement.** [WF-EVENT-014](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-014)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-014)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-014` · `failure` · `L1`

**Given:** An unauthorized viewer requests a digest for a binary approval outcome.

**When:** Inspection applies outcome-digest disclosure policy after event authorization.

**Observe:** The digest could reveal the low-entropy result through enumeration.

**Expect:** The digest is withheld while safe event metadata remains visible.

<span id="wf-assert-event-015"></span>
## WF-ASSERT-EVENT-015: WF-EVENT-015

**Requirement.** [WF-EVENT-015](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-015)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-015)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-015` · `failure` · `L1`

**Given:** A journal skips sequence twenty and claims an observation gap explains it.

**When:** Sequence validation distinguishes external evidence gaps from journal continuity.

**Observe:** The missing value is a Wayfoundry sequence rather than external observation data.

**Expect:** The append is rejected because observation gaps cannot conceal journal loss.

<span id="wf-assert-event-016"></span>
## WF-ASSERT-EVENT-016: WF-EVENT-016

**Requirement.** [WF-EVENT-016](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-016)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-016)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-016` · `failure` · `L2`

**Given:** An approved write starts without a fresh post-approval authorization event.

**When:** Effect-ledger reconstruction validates the operation sequence across the full journal.

**Observe:** Approval exists but current authorization was never rechecked before invocation.

**Expect:** The history is invalid and the effect cannot be treated as authorized.

<span id="wf-assert-event-017"></span>
## WF-ASSERT-EVENT-017: WF-EVENT-017

**Requirement.** [WF-EVENT-017](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-017)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-017)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-017)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-017` · `failure` · `L2`

**Given:** A transaction updates materialized status to succeeded without appending run.status_changed.

**When:** Recovery compares the journal with the materialized run row.

**Observe:** Current state claims a transition absent from immutable history.

**Expect:** The transaction is invalid and the store cannot claim a succeeded run.

<span id="wf-assert-event-018"></span>
## WF-ASSERT-EVENT-018: WF-EVENT-018

**Requirement.** [WF-EVENT-018](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-018)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-018)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-018)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-018` · `failure` · `L2`

**Given:** Recovery changes waiting_approval directly to running without an approval command.

**When:** The run state machine validates recovery and business-status events.

**Observe:** Ownership restoration has bypassed the required approval decision transition.

**Expect:** Recovery fails and the run remains waiting for approval.

<span id="wf-assert-event-019"></span>
## WF-ASSERT-EVENT-019: WF-EVENT-019

**Requirement.** [WF-EVENT-019](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-019)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-019)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-019)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-019` · `failure` · `L2`

**Given:** Cancellation arrives while a write effect has started and has no known completion.

**When:** The runtime chooses the terminal status after stopping further work.

**Observe:** External completion remains possible and no reconciliation result is available.

**Expect:** The run ends outcome_unknown or partially_completed, never cancelled alone.

<span id="wf-assert-event-020"></span>
## WF-ASSERT-EVENT-020: WF-EVENT-020

**Requirement.** [WF-EVENT-020](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-020)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-020)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-020)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-020` · `failure` · `L1`

**Given:** A retry event reuses the completed node_attempt_id from its first execution.

**When:** The node-attempt projector applies the retry scheduling fact.

**Observe:** One immutable attempt would move backward from completed to ready.

**Expect:** Projection rejects the event instead of erasing attempt history.

<span id="wf-assert-event-021"></span>
## WF-ASSERT-EVENT-021: WF-EVENT-021

**Requirement.** [WF-EVENT-021](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-021)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-021)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-021)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-021` · `failure` · `L1`

**Given:** A graph completion event declares skipped as its terminal outcome.

**When:** The graph state machine checks the closed outcome vocabulary.

**Observe:** Skipped is a node state and not a legal graph result.

**Expect:** skipped is legal only for unselected Router branches, while cancelled, failed, or budget-exhausted work records its actual terminal status.

<span id="wf-assert-event-022"></span>
## WF-ASSERT-EVENT-022: WF-EVENT-022

**Requirement.** [WF-EVENT-022](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-022)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-022)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-022)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-022` · `failure` · `L2`

**Given:** Two authenticated decisions race against one pending approval version.

**When:** Both transactions perform compare-and-swap from pending within one durable store.

**Observe:** Only one transaction can match and change the pending version.

**Expect:** One decision commits; the other conflicts and emits no decision event.

<span id="wf-assert-event-023"></span>
## WF-ASSERT-EVENT-023: WF-EVENT-023

**Requirement.** [WF-EVENT-023](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-event-023)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-event-023)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-event-023)  
**Case.** `WF-SCENARIO-EVIDENCE-EVENT-023` · `failure` · `L2`

**Given:** A replacement proposal attempts to reset an existing superseded approval to pending.

**When:** The approval ledger validates the replacement transaction before persistence.

**Observe:** The operation would reopen a closed historical approval identity.

**Expect:** The update is rejected and a new approval ID is required.

<span id="wf-assert-fault-001"></span>
## WF-ASSERT-FAULT-001: WF-FAULT-001

**Requirement.** [WF-FAULT-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-001)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-fault-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-fault-001)  
**Case.** `WF-SCENARIO-EVIDENCE-FAULT-001` · `acceptance` · `L2`

**Given:** The conformance harness has enumerated all numbered durable steps across the seven required protocols.

**When:** It terminates the process immediately before and after every step and restarts each store.

**Observe:** The published matrix has no missing boundary or one-sided injection point.

**Expect:** Every case reaches the specified recovered or safely uncertain state.

<span id="wf-assert-fault-002"></span>
## WF-ASSERT-FAULT-002: WF-FAULT-002

**Requirement.** [WF-FAULT-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-002)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-fault-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-fault-002)  
**Case.** `WF-SCENARIO-EVIDENCE-FAULT-002` · `acceptance` · `L2`

**Given:** A crash case has produced only its durable database/WAL and artifact files.

**When:** A clean process recovers that input twice. The action is evaluated under the exact WF-FAULT-002 rule.

**Observe:** Event sequences, projection, ready work, counters, adapter call count, operation IDs, and approval IDs match expected values after both passes.

**Expect:** No hidden in-memory state is needed to pass.

<span id="wf-assert-fault-003"></span>
## WF-ASSERT-FAULT-003: WF-FAULT-003

**Requirement.** [WF-FAULT-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-003)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-fault-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-fault-003)  
**Case.** `WF-SCENARIO-EVIDENCE-FAULT-003` · `acceptance` · `L2`

**Given:** The integrated adapter and deterministic clock expose all required injection controls.

**When:** The conformance runner executes each named fault independently.

**Observe:** Every case records its injected condition, durable input, recovery result, alerts, and adapter calls.

**Expect:** The matrix contains every named fault with its safe expected outcome.

<span id="wf-assert-fault-004"></span>
## WF-ASSERT-FAULT-004: WF-FAULT-004

**Requirement.** [WF-FAULT-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-004)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-fault-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-fault-004)  
**Case.** `WF-SCENARIO-EVIDENCE-FAULT-004` · `acceptance` · `L2`

**Given:** Four otherwise equivalent effect fixtures declare the four closed retry policies.

**When:** Each remote action succeeds and the process dies before its local outcome commit.

**Observe:** Call counts and outcomes demonstrate read retry, stable-key reuse, reconciliation, and immediate unknown independently.

**Expect:** No fixture borrows safety from another policy. The result preserves the safety boundary described by WF-FAULT-004.

<span id="wf-assert-fault-005"></span>
## WF-ASSERT-FAULT-005: WF-FAULT-005

**Requirement.** [WF-FAULT-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-fault-005)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-fault-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-fault-005)  
**Case.** `WF-SCENARIO-EVIDENCE-FAULT-005` · `failure` · `L2`

**Given:** A fault result reaches a nominal terminal state only by one of the forbidden cleanup shortcuts.

**When:** Evidence validation reconstructs the journal, counters, calls, and identities.

**Observe:** The reported result diverges from retained canonical facts.

**Expect:** The case fails conformance even if its final status looks successful.

<span id="wf-assert-file-001"></span>
## WF-ASSERT-FILE-001: WF-FILE-001

**Requirement.** [WF-FILE-001](../specification/APPLICATION_CONVENTIONS.md#wf-file-001)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-001)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-001` · `failure` · `L1`

**Given:** graph.go contains one permitted scalar constant plus a mutable variable and a handler implementation.

**When:** The static declaration grammar is evaluated. The action is evaluated under the exact WF-FILE-001 rule.

**Observe:** Diagnostics and the constant entry in the semantic source map are inspected.

**Expect:** The constant is retained with location and value; the mutable variable and handler are rejected.

<span id="wf-assert-file-002"></span>
## WF-ASSERT-FILE-002: WF-FILE-002

**Requirement.** [WF-FILE-002](../specification/APPLICATION_CONVENTIONS.md#wf-file-002)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-002)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-002` · `failure` · `L1`

**Given:** An orchestrators-directory graph calls the task constructor. This setup stays within the application profile covered by WF-FILE-002.

**When:** The compiler reconciles path-derived and declared categories. The action is evaluated under the exact WF-FILE-002 rule.

**Observe:** The constructor diagnostic and manifest definitions are captured.

**Expect:** Compilation fails at the constructor and no ambiguously categorized graph is emitted.

<span id="wf-assert-file-003"></span>
## WF-ASSERT-FILE-003: WF-FILE-003

**Requirement.** [WF-FILE-003](../specification/APPLICATION_CONVENTIONS.md#wf-file-003)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-003)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-003` · `failure` · `L1`

**Given:** A Graph comment contains the marker and purpose sentence but no semantic remainder.

**When:** Documentation is normalized into public contract fields. The action is evaluated under the exact WF-FILE-003 rule.

**Observe:** The comment diagnostic and prospective manifest are inspected.

**Expect:** The compiler rejects the empty semantics instead of inventing public documentation.

<span id="wf-assert-file-004"></span>
## WF-ASSERT-FILE-004: WF-FILE-004

**Requirement.** [WF-FILE-004](../specification/APPLICATION_CONVENTIONS.md#wf-file-004)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-004)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-004` · `failure` · `L1`

**Given:** Graph initialization calls a helper that conditionally constructs topology.

**When:** The compiler parses graph.go in a process with a sentinel environment value.

**Observe:** Diagnostics and a sentinel access log are captured.

**Expect:** The helper call is rejected and the sentinel environment is never read.

<span id="wf-assert-file-005"></span>
## WF-ASSERT-FILE-005: WF-FILE-005

**Requirement.** [WF-FILE-005](../specification/APPLICATION_CONVENTIONS.md#wf-file-005)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-005)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-005` · `failure` · `L1`

**Given:** A graph imports a child implementation and attempts to replace a generated reference with a string ID.

**When:** Imports, assignments, and generated binding exports are checked.

**Observe:** Dependency and typed-reference diagnostics are captured. The evidence is retained for evaluating WF-FILE-005 directly.

**Expect:** Both authored shortcuts fail and the binding surface remains limited to Input, Output, and V1.

<span id="wf-assert-file-006"></span>
## WF-ASSERT-FILE-006: WF-FILE-006

**Requirement.** [WF-FILE-006](../specification/APPLICATION_CONVENTIONS.md#wf-file-006)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-006)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-006` · `failure` · `L1`

**Given:** contract.go declares all three contracts plus an unreachable helper type and topology variable.

**When:** Contract reachability and declaration kinds are analyzed. The action is evaluated under the exact WF-FILE-006 rule.

**Observe:** Per-declaration diagnostics are inspected. The evidence is retained for evaluating WF-FILE-006 directly.

**Expect:** Only contract-reachable data types are accepted; unrelated and behavioral declarations are rejected.

<span id="wf-assert-file-007"></span>
## WF-ASSERT-FILE-007: WF-FILE-007

**Requirement.** [WF-FILE-007](../specification/APPLICATION_CONVENTIONS.md#wf-file-007)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-007)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-007` · `failure` · `L1`

**Given:** A persisted State embeds a struct and declares an ignored JSON field.

**When:** Contract tags and method sets are analyzed. The action is evaluated under the exact WF-FILE-007 rule.

**Observe:** Schema properties and diagnostics are compared. The evidence is retained for evaluating WF-FILE-007 directly.

**Expect:** The explicit lower-snake field projects normally, while embedding and json:- are rejected.

<span id="wf-assert-file-008"></span>
## WF-ASSERT-FILE-008: WF-FILE-008

**Requirement.** [WF-FILE-008](../specification/APPLICATION_CONVENTIONS.md#wf-file-008)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-008)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-008` · `failure` · `L1`

**Given:** A contract mixes one supported int64 with uint64, platform int, float32, and bytes.

**When:** The compiler derives JSON Schema 2020-12 contracts. The action is evaluated under the exact WF-FILE-008 rule.

**Observe:** Accepted schema bounds and rejected field diagnostics are captured.

**Expect:** Only int64 projects, and its numeric bounds include the stricter interoperable limit.

<span id="wf-assert-file-009"></span>
## WF-ASSERT-FILE-009: WF-FILE-009

**Requirement.** [WF-FILE-009](../specification/APPLICATION_CONVENTIONS.md#wf-file-009)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-009)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-009` · `failure` · `L1`

**Given:** A contract uses time.Time and defines a custom marshaler.

**When:** Type and method-set validation runs. The action is evaluated under the exact WF-FILE-009 rule.

**Observe:** Wrapper-type diagnostics and boundary vectors are inspected. The evidence is retained for evaluating WF-FILE-009 directly.

**Expect:** The substitute and marshaler are rejected; only the closed wrapper encoding is eligible.

<span id="wf-assert-file-010"></span>
## WF-ASSERT-FILE-010: WF-FILE-010

**Requirement.** [WF-FILE-010](../specification/APPLICATION_CONVENTIONS.md#wf-file-010)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-010)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-010` · `failure` · `L1`

**Given:** A contract has one out-of-order validation tag and one collection without max.

**When:** Directive syntax, applicability, and bounds are validated. The action is evaluated under the exact WF-FILE-010 rule.

**Observe:** Field-specific diagnostics and any generated schema are captured.

**Expect:** Both invalid fields are rejected and no validator-library-specific interpretation is used.

<span id="wf-assert-file-011"></span>
## WF-ASSERT-FILE-011: WF-FILE-011

**Requirement.** [WF-FILE-011](../specification/APPLICATION_CONVENTIONS.md#wf-file-011)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-011)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-011` · `failure` · `L1`

**Given:** A node file declares two handlers and an overlong primary description.

**When:** Node ownership and comment normalization run. The action is evaluated under the exact WF-FILE-011 rule.

**Observe:** Handler-count and description-length diagnostics are recorded. The evidence is retained for evaluating WF-FILE-011 directly.

**Expect:** Both violations fail compilation and no generated text replaces the invalid description.

<span id="wf-assert-file-012"></span>
## WF-ASSERT-FILE-012: WF-FILE-012

**Requirement.** [WF-FILE-012](../specification/APPLICATION_CONVENTIONS.md#wf-file-012)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-012)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-012` · `failure` · `L1`

**Given:** A graph handler tries direct environment lookup and arbitrary configuration service location.

**When:** Handler imports and context calls are analyzed. The action is evaluated under the exact WF-FILE-012 rule.

**Observe:** Capability diagnostics are captured at both call sites.

**Expect:** Both indirect deployment channels are rejected while declared typed capabilities remain available.

<span id="wf-assert-file-013"></span>
## WF-ASSERT-FILE-013: WF-FILE-013

**Requirement.** [WF-FILE-013](../specification/APPLICATION_CONVENTIONS.md#wf-file-013)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-013)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-013` · `failure` · `L1`

**Given:** A node helper imports HTTP and process-execution packages.

**When:** The compiler inspects the graph package and its local call graph.

**Observe:** Forbidden-import diagnostics name both routes. The evidence is retained for evaluating WF-FILE-013 directly.

**Expect:** Compilation fails before either effect can be invoked.

<span id="wf-assert-file-014"></span>
## WF-ASSERT-FILE-014: WF-FILE-014

**Requirement.** [WF-FILE-014](../specification/APPLICATION_CONVENTIONS.md#wf-file-014)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-014)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-014` · `failure` · `L1`

**Given:** One handler symbol appears as both router and deterministic node in a single graph.

**When:** Typed signatures are reconciled with topology uses. The action is evaluated under the exact WF-FILE-014 rule.

**Observe:** Inferred-kind assignments and diagnostics are captured. The evidence is retained for evaluating WF-FILE-014 directly.

**Expect:** The graph is rejected rather than emitting two meanings for one node ID.

<span id="wf-assert-file-015"></span>
## WF-ASSERT-FILE-015: WF-FILE-015

**Requirement.** [WF-FILE-015](../specification/APPLICATION_CONVENTIONS.md#wf-file-015)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-015)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-015` · `acceptance` · `L1`

**Given:** A known convention violation exists at a fixed source offset.

**When:** wayfoundry check emits machine-readable diagnostics. The action is evaluated under the exact WF-FILE-015 rule.

**Observe:** All mandatory context fields are asserted. The evidence is retained for evaluating WF-FILE-015 directly.

**Expect:** Path, line, column, graph ID, and requirement ID are present and exact.

<span id="wf-assert-file-016"></span>
## WF-ASSERT-FILE-016: WF-FILE-016

**Requirement.** [WF-FILE-016](../specification/APPLICATION_CONVENTIONS.md#wf-file-016)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-016)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-016` · `failure` · `L1`

**Given:** RankEvidence has only a case-mismatched prompt filename. This setup stays within the application profile covered by WF-FILE-016.

**When:** The compiler resolves the exact adjacent prompt path.

**Observe:** Prompt lookup and diagnostic path are captured. The evidence is retained for evaluating WF-FILE-016 directly.

**Expect:** The model node fails for missing prompt_rank_evidence.md.tmpl and the alternate casing is not accepted.

<span id="wf-assert-file-017"></span>
## WF-ASSERT-FILE-017: WF-FILE-017

**Requirement.** [WF-FILE-017](../specification/APPLICATION_CONVENTIONS.md#wf-file-017)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-017)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-017)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-017` · `failure` · `L1`

**Given:** A prompt contains environment and file-inclusion function calls.

**When:** The restricted template parser analyzes it. The action is evaluated under the exact WF-FILE-017 rule.

**Observe:** Syntax diagnostics and external-access sentinels are inspected. The evidence is retained for evaluating WF-FILE-017 directly.

**Expect:** Both calls are rejected and no environment value or included file is accessed.

<span id="wf-assert-file-018"></span>
## WF-ASSERT-FILE-018: WF-FILE-018

**Requirement.** [WF-FILE-018](../specification/APPLICATION_CONVENTIONS.md#wf-file-018)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-018)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-018)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-018` · `failure` · `L1`

**Given:** A model prompt uses a nonexistent field and omits a required view field.

**When:** Template references are type-checked against the prompt view.

**Observe:** Both directional mismatch diagnostics are captured. The evidence is retained for evaluating WF-FILE-018 directly.

**Expect:** Compilation fails for the unresolved variable and the unused required field.

<span id="wf-assert-file-019"></span>
## WF-ASSERT-FILE-019: WF-FILE-019

**Requirement.** [WF-FILE-019](../specification/APPLICATION_CONVENTIONS.md#wf-file-019)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-019)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-019)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-019` · `acceptance` · `L1`

**Given:** Two prompts differ only by line endings and a third differs semantically.

**When:** Canonical prompt and definition digests are computed. The action is evaluated under the exact WF-FILE-019 rule.

**Observe:** The three digest pairs are compared. The evidence is retained for evaluating WF-FILE-019 directly.

**Expect:** Line-ending variants match; the semantic edit changes both relevant digests.

<span id="wf-assert-file-020"></span>
## WF-ASSERT-FILE-020: WF-FILE-020

**Requirement.** [WF-FILE-020](../specification/APPLICATION_CONVENTIONS.md#wf-file-020)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-020)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-020)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-020` · `failure` · `L1`

**Given:** tool.go declares two package-level definitions and uses a constructor inconsistent with its effect declaration.

**When:** Tool file shape and effect typing are checked.

**Observe:** Declaration-count and constructor diagnostics are captured. The evidence is retained for evaluating WF-FILE-020 directly.

**Expect:** The package is rejected without choosing between competing definitions.

<span id="wf-assert-file-021"></span>
## WF-ASSERT-FILE-021: WF-FILE-021

**Requirement.** [WF-FILE-021](../specification/APPLICATION_CONVENTIONS.md#wf-file-021)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-021)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-021)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-021` · `failure` · `L1`

**Given:** A scope template references one scalar field and one collection field.

**When:** The compiler resolves placeholders and the runtime normalizes a sample scalar value.

**Observe:** Compile diagnostics and the policy-input scope are captured.

**Expect:** The collection placeholder is rejected; the scalar value reaches policy only in canonical percent-encoded form.

<span id="wf-assert-file-022"></span>
## WF-ASSERT-FILE-022: WF-FILE-022

**Requirement.** [WF-FILE-022](../specification/APPLICATION_CONVENTIONS.md#wf-file-022)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-022)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-022)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-022` · `failure` · `L1`

**Given:** An effectful tool exposes an exported helper that invokes its adapter independently of Run.

**When:** Tool call-graph entry points are enumerated. The action is evaluated under the exact WF-FILE-022 rule.

**Observe:** Effect routes and diagnostics are captured. The evidence is retained for evaluating WF-FILE-022 directly.

**Expect:** The additional route is rejected and only Run remains bindable.

<span id="wf-assert-file-023"></span>
## WF-ASSERT-FILE-023: WF-FILE-023

**Requirement.** [WF-FILE-023](../specification/APPLICATION_CONVENTIONS.md#wf-file-023)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-023)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-023)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-023` · `failure` · `L1`

**Given:** A pure tool requests a secret-backed adapter and a read tool requests mutation capability.

**When:** Constructor signatures and adapter methods are checked. The action is evaluated under the exact WF-FILE-023 rule.

**Observe:** Capability mismatch diagnostics are recorded. The evidence is retained for evaluating WF-FILE-023 directly.

**Expect:** Neither overpowered tool can be generated or bound.

<span id="wf-assert-file-024"></span>
## WF-ASSERT-FILE-024: WF-FILE-024

**Requirement.** [WF-FILE-024](../specification/APPLICATION_CONVENTIONS.md#wf-file-024)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-024)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-024)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-024` · `failure` · `L1`

**Given:** A write tool declares two replay strategies. This setup stays within the application profile covered by WF-FILE-024.

**When:** Tool options are canonicalized. The action is evaluated under the exact WF-FILE-024 rule.

**Observe:** Conflict diagnostics and the omitted-option control case are inspected.

**Expect:** The conflict fails; the control case resolves to NeverAutoRetry without inference.

<span id="wf-assert-file-025"></span>
## WF-ASSERT-FILE-025: WF-FILE-025

**Requirement.** [WF-FILE-025](../specification/APPLICATION_CONVENTIONS.md#wf-file-025)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-025)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-025)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-025` · `failure` · `L1`

**Given:** A communicate tool and a write tool both omit custom previews.

**When:** Definitions compile and approval previews are prepared. The action is evaluated under the exact WF-FILE-025 rule.

**Observe:** Compile result and emitted preview fields are captured.

**Expect:** The communicator fails compilation; the write tool uses only the standard bounded redacted preview.

<span id="wf-assert-file-026"></span>
## WF-ASSERT-FILE-026: WF-FILE-026

**Requirement.** [WF-FILE-026](../specification/APPLICATION_CONVENTIONS.md#wf-file-026)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-026)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-026)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-026` · `failure` · `L1`

**Given:** A tool contract declares Input but no exported Output struct.

**When:** Contract discovery and schema generation run. The action is evaluated under the exact WF-FILE-026 rule.

**Observe:** Required-type diagnostics and generated schema set are captured.

**Expect:** Compilation fails and no partial tool contract set is emitted.

<span id="wf-assert-file-027"></span>
## WF-ASSERT-FILE-027: WF-FILE-027

**Requirement.** [WF-FILE-027](../specification/APPLICATION_CONVENTIONS.md#wf-file-027)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-027)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-027)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-027` · `failure` · `L1`

**Given:** A tool Output directly embeds a provider SDK response type.

**When:** Contract reachability and package provenance are checked. The action is evaluated under the exact WF-FILE-027 rule.

**Observe:** The leaked type path and schema generation result are recorded.

**Expect:** The provider type is rejected and authors are directed to an application-owned mapping.

<span id="wf-assert-file-028"></span>
## WF-ASSERT-FILE-028: WF-FILE-028

**Requirement.** [WF-FILE-028](../specification/APPLICATION_CONVENTIONS.md#wf-file-028)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-file-028)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-file-028)  
**Case.** `WF-SCENARIO-EVIDENCE-FILE-028` · `failure` · `L1`

**Given:** An idempotency key reads an optional unbounded string field.

**When:** Key dependencies and contract constraints are analyzed. The action is evaluated under the exact WF-FILE-028 rule.

**Observe:** Requiredness, bound, and normalization-order assertions are captured. The evidence is retained for evaluating WF-FILE-028 directly.

**Expect:** The definition fails before any key can be computed from unchecked input.

<span id="wf-assert-flow-001"></span>
## WF-ASSERT-FLOW-001: WF-FLOW-001

**Requirement.** [WF-FLOW-001](../specification/GRAPH_EXECUTION.md#wf-flow-001)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-flow-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-flow-001)  
**Case.** `WF-SCENARIO-EVIDENCE-FLOW-001` · `acceptance` · `L1`

**Given:** A graph package declares connectivity with flow.Chain or flow.Edges across any category without recursive topology.

**When:** The compiler and graph validator inspect the compiled manifest.

**Observe:** Declared nodes, edges, parallel groups, collections, and loops are recorded canonically.

**Expect:** Explicit edges and regions govern execution while recursive topology trees are rejected.

<span id="wf-assert-flow-002"></span>
## WF-ASSERT-FLOW-002: WF-FLOW-002

**Requirement.** [WF-FLOW-002](../specification/GRAPH_EXECUTION.md#wf-flow-002)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-flow-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-flow-002)  
**Case.** `WF-SCENARIO-EVIDENCE-FLOW-002` · `failure` · `L1`

**Given:** A graph manifest contains a dangling edge target or unreachable node.

**When:** The graph validator checks all structural invariants against the compiled manifest.

**Observe:** Validation diagnostics report the exact graph ID and broken reference.

**Expect:** The invalid graph is rejected before runtime dispatch or visualization.

<span id="wf-assert-flow-003"></span>
## WF-ASSERT-FLOW-003: WF-FLOW-003

**Requirement.** [WF-FLOW-003](../specification/GRAPH_EXECUTION.md#wf-flow-003)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-flow-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-flow-003)  
**Case.** `WF-SCENARIO-EVIDENCE-FLOW-003` · `failure` · `L1`

**Given:** A router node in an Orchestrator, Task, or Context Graph omits its Default edge or declares duplicate route keys.

**When:** The graph validator inspects every outgoing edge declared from the router node.

**Observe:** Route completeness and key uniqueness diagnostics name the offending router node.

**Expect:** The incomplete or ambiguous router is rejected regardless of graph category.

<span id="wf-assert-flow-004"></span>
## WF-ASSERT-FLOW-004: WF-FLOW-004

**Requirement.** [WF-FLOW-004](../specification/GRAPH_EXECUTION.md#wf-flow-004)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-flow-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-flow-004)  
**Case.** `WF-SCENARIO-EVIDENCE-FLOW-004` · `acceptance` · `L1`

**Given:** An orchestrator invokes a child graph with an optional reducer and receives succeeded, empty, failed, partially_completed, or outcome_unknown.

**When:** The child completes across the public contract boundary.

**Observe:** Whether the reducer executes and how non-success outcomes propagate.

**Expect:** Only succeeded invokes the reducer with validated output; partial and unknown outcomes retain sealed certainty.

<span id="wf-assert-flow-005"></span>
## WF-ASSERT-FLOW-005: WF-FLOW-005

**Requirement.** [WF-FLOW-005](../specification/GRAPH_EXECUTION.md#wf-flow-005)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-flow-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-flow-005)  
**Case.** `WF-SCENARIO-EVIDENCE-FLOW-005` · `failure` · `L1`

**Given:** A parallel region contains a write-effect tool without declaring IndependentEffects or reorders branches inconsistently.

**When:** Parallel region and effect validation run against the manifest.

**Observe:** Static effect and branch-order validation errors are reported.

**Expect:** Undeclared concurrent mutation and non-deterministic branch order are rejected.

<span id="wf-assert-flow-006"></span>
## WF-ASSERT-FLOW-006: WF-FLOW-006

**Requirement.** [WF-FLOW-006](../specification/GRAPH_EXECUTION.md#wf-flow-006)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-flow-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-flow-006)  
**Case.** `WF-SCENARIO-EVIDENCE-FLOW-006` · `failure` · `L1`

**Given:** A graph contains a feedback edge whose cycle does not cross any declared bounded Loop header.

**When:** Cycle analysis removes bounded loop headers and checks remaining edges.

**Observe:** Cycle validation detects and reports the remaining unbounded cycle in the manifest.

**Expect:** The unbounded cycle is rejected before compilation succeeds.

<span id="wf-assert-generator-001"></span>
## WF-ASSERT-GENERATOR-001: WF-GENERATOR-001

**Requirement.** [WF-GENERATOR-001](../specification/APPLICATION_CONVENTIONS.md#wf-generator-001)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-001)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-001` · `failure` · `L1`

**Given:** A committed generated file lacks its provenance header.

**When:** The compiler regenerates the canonical set in memory.

**Observe:** The first-line diff and stale-file list are captured.

**Expect:** The file is rejected as stale and cannot be mistaken for authored source.

<span id="wf-assert-generator-002"></span>
## WF-ASSERT-GENERATOR-002: WF-GENERATOR-002

**Requirement.** [WF-GENERATOR-002](../specification/APPLICATION_CONVENTIONS.md#wf-generator-002)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-002)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-002` · `acceptance` · `L1`

**Given:** Configuration names three adapters and one used provider, and source contains graphs plus pure and effectful tools.

**When:** The registry set is generated. The action is evaluated under the exact WF-GENERATOR-002 rule.

**Observe:** Factory, receipt, provider, graph, and tool entries are counted and ordered.

**Expect:** Every canonical item appears exactly once with the correct static type, and no reflection, init, scan, or free-form selector appears.

<span id="wf-assert-generator-003"></span>
## WF-ASSERT-GENERATOR-003: WF-GENERATOR-003

**Requirement.** [WF-GENERATOR-003](../specification/APPLICATION_CONVENTIONS.md#wf-generator-003)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-003)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-003` · `failure` · `L1`

**Given:** A complete prior generated set exists and the next generation fails during staged validation.

**When:** Atomic generation runs with a deterministic fault injection.

**Observe:** Staging and destination file digests are captured before and after.

**Expect:** The destination remains the complete prior set with no mixture of revisions.

<span id="wf-assert-generator-004"></span>
## WF-ASSERT-GENERATOR-004: WF-GENERATOR-004

**Requirement.** [WF-GENERATOR-004](../specification/APPLICATION_CONVENTIONS.md#wf-generator-004)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-004)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-004` · `acceptance` · `L1`

**Given:** Two supported hosts receive identical canonical source, configuration, and compiler version.

**When:** Each generates the complete output set. The action is evaluated under the exact WF-GENERATOR-004 rule.

**Observe:** Relative paths and file bytes are compared. The evidence is retained for evaluating WF-GENERATOR-004 directly.

**Expect:** Both generated sets contain identical relative paths and byte-identical file contents.

<span id="wf-assert-generator-005"></span>
## WF-ASSERT-GENERATOR-005: WF-GENERATOR-005

**Requirement.** [WF-GENERATOR-005](../specification/APPLICATION_CONVENTIONS.md#wf-generator-005)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-005)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-005` · `acceptance` · `L1`

**Given:** Two generation environments differ in clock, root path, username, host, and random seed.

**When:** Outputs are generated and scanned for environment markers.

**Observe:** Byte digests and marker matches are recorded. The evidence is retained for evaluating WF-GENERATOR-005 directly.

**Expect:** Digests match and no forbidden environment value is embedded.

<span id="wf-assert-generator-006"></span>
## WF-ASSERT-GENERATOR-006: WF-GENERATOR-006

**Requirement.** [WF-GENERATOR-006](../specification/APPLICATION_CONVENTIONS.md#wf-generator-006)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-006)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-006` · `failure` · `L1`

**Given:** One committed generated file is modified and another is missing.

**When:** wayfoundry check runs before wayfoundry compile. The action is evaluated under the exact WF-GENERATOR-006 rule.

**Observe:** Reported file list and filesystem digests are captured after each command.

**Expect:** Check reports both files without writing; compile atomically restores the canonical complete set.

<span id="wf-assert-generator-007"></span>
## WF-ASSERT-GENERATOR-007: WF-GENERATOR-007

**Requirement.** [WF-GENERATOR-007](../specification/APPLICATION_CONVENTIONS.md#wf-generator-007)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-007)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-007` · `failure` · `L1`

**Given:** Bootstrap supplies two valid receipts under each other's typed binding slots.

**When:** It resolves bindings, invokes factories, and calls Registry before accepting work.

**Observe:** Call counts, receipt keys, assembly error, and accept-work trace are captured.

**Expect:** The wrong-key swap is rejected eagerly, Registry is attempted once, and no invocation or work acceptance occurs.

<span id="wf-assert-generator-008"></span>
## WF-ASSERT-GENERATOR-008: WF-GENERATOR-008

**Requirement.** [WF-GENERATOR-008](../specification/APPLICATION_CONVENTIONS.md#wf-generator-008)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-008)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-008` · `failure` · `L1`

**Given:** A generated source map contains one absolute path and one traversal path.

**When:** The staged generated set is validated. The action is evaluated under the exact WF-GENERATOR-008 rule.

**Observe:** Path normalization diagnostics and replacement behavior are captured.

**Expect:** Both entries fail and the invalid staged set never replaces prior output.

<span id="wf-assert-generator-009"></span>
## WF-ASSERT-GENERATOR-009: WF-GENERATOR-009

**Requirement.** [WF-GENERATOR-009](../specification/APPLICATION_CONVENTIONS.md#wf-generator-009)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-009)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-009` · `acceptance` · `L1`

**Given:** A target directory is partially occupied by an authored graph.go.

**When:** The graph generator runs first with --pretend and then with default options.

**Observe:** Plans and before/after tree digests are compared.

**Expect:** Pretend writes nothing; default mode creates no overwrite and reports the occupied target.

<span id="wf-assert-generator-010"></span>
## WF-ASSERT-GENERATOR-010: WF-GENERATOR-010

**Requirement.** [WF-GENERATOR-010](../specification/APPLICATION_CONVENTIONS.md#wf-generator-010)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-010)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-010` · `acceptance` · `L1`

**Given:** Two generator targets already exist and force names only one.

**When:** The approved generation executes. The action is evaluated under the exact WF-GENERATOR-010 rule.

**Observe:** Backup creation, writes, and untouched file digests are traced.

**Expect:** Only the named target is backed up and overwritten; the other file is retained.

<span id="wf-assert-generator-011"></span>
## WF-ASSERT-GENERATOR-011: WF-GENERATOR-011

**Requirement.** [WF-GENERATOR-011](../specification/APPLICATION_CONVENTIONS.md#wf-generator-011)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-011)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-011` · `acceptance` · `L1`

**Given:** An empty repository requests a task graph skeleton.

**When:** The generated package is type-checked and its tests run.

**Observe:** Required files, constructor, nodes, docs, and test result are inspected.

**Expect:** Source compiles with the requested category and the sole behavior test fails with actionable guidance.

<span id="wf-assert-generator-012"></span>
## WF-ASSERT-GENERATOR-012: WF-GENERATOR-012

**Requirement.** [WF-GENERATOR-012](../specification/APPLICATION_CONVENTIONS.md#wf-generator-012)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-012)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-012` · `acceptance` · `L1`

**Given:** A new graph name and node names could suggest a provider and issue-writing tool.

**When:** The graph generator creates its minimal skeleton. The action is evaluated under the exact WF-GENERATOR-012 rule.

**Observe:** Generated source and all configuration changes are scanned.

**Expect:** No external binding or production grant appears. The result preserves the safety boundary described by WF-GENERATOR-012.

<span id="wf-assert-generator-013"></span>
## WF-ASSERT-GENERATOR-013: WF-GENERATOR-013

**Requirement.** [WF-GENERATOR-013](../specification/APPLICATION_CONVENTIONS.md#wf-generator-013)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-013)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-013` · `failure` · `L1`

**Given:** Tool generation is attempted with an omitted and then unsupported effect value.

**When:** CLI arguments are validated. The action is evaluated under the exact WF-GENERATOR-013 rule.

**Observe:** Exit status, diagnostics, and filesystem writes are captured.

**Expect:** Both invalid invocations write nothing and list the five accepted effects.

<span id="wf-assert-generator-014"></span>
## WF-ASSERT-GENERATOR-014: WF-GENERATOR-014

**Requirement.** [WF-GENERATOR-014](../specification/APPLICATION_CONVENTIONS.md#wf-generator-014)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-014)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-014` · `failure` · `L1`

**Given:** A freshly generated write tool still has its resource-scope placeholder.

**When:** The generated package is checked. The action is evaluated under the exact WF-GENERATOR-014 rule.

**Observe:** Replay option, scope diagnostic, and compile status are captured.

**Expect:** NeverAutoRetry is explicit and the placeholder blocks compilation until replaced by a valid scope.

<span id="wf-assert-generator-015"></span>
## WF-ASSERT-GENERATOR-015: WF-GENERATOR-015

**Requirement.** [WF-GENERATOR-015](../specification/APPLICATION_CONVENTIONS.md#wf-generator-015)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-015)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-015` · `failure` · `L1`

**Given:** A generated destroy tool retains the supplied preview stub.

**When:** wayfoundry check analyzes approval readiness. The action is evaluated under the exact WF-GENERATOR-015 rule.

**Observe:** Preview detection and compile result are recorded. The evidence is retained for evaluating WF-GENERATOR-015 directly.

**Expect:** The tool cannot pass until the stub is replaced with a valid preview implementation.

<span id="wf-assert-generator-016"></span>
## WF-ASSERT-GENERATOR-016: WF-GENERATOR-016

**Requirement.** [WF-GENERATOR-016](../specification/APPLICATION_CONVENTIONS.md#wf-generator-016)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-016)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-016` · `failure` · `L2`

**Given:** An effectful tool is referenced by both a graph and an active persisted run.

**When:** Destroy planning and confirmation run. The action is evaluated under the exact WF-GENERATOR-016 rule.

**Observe:** Dependency list, run references, IDs, plan, prompt order, and file digests are captured.

**Expect:** All impact data appears before confirmation and no referenced definition file is removed.

<span id="wf-assert-generator-017"></span>
## WF-ASSERT-GENERATOR-017: WF-GENERATOR-017

**Requirement.** [WF-GENERATOR-017](../specification/APPLICATION_CONVENTIONS.md#wf-generator-017)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-017)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-017)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-017` · `acceptance` · `L1`

**Given:** A definition directory contains unchanged generated, modified generated, and user-created files.

**When:** Confirmed reversible destroy executes on a system without trash support.

**Observe:** Ownership digests, retained files, and quarantine destination are verified.

**Expect:** Only the unchanged owned file moves to timestamped repository quarantine; all other files remain and are reported.

<span id="wf-assert-generator-018"></span>
## WF-ASSERT-GENERATOR-018: WF-GENERATOR-018

**Requirement.** [WF-GENERATOR-018](../specification/APPLICATION_CONVENTIONS.md#wf-generator-018)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-generator-018)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-generator-018)  
**Case.** `WF-SCENARIO-EVIDENCE-GENERATOR-018` · `failure` · `L2`

**Given:** A persisted run references resolve-issue and a rename command has no compatibility decision.

**When:** The generator plans resolve_report. The action is evaluated under the exact WF-GENERATOR-018 rule.

**Observe:** Old/new IDs, persisted references, and plan execution status are captured.

**Expect:** The plan exposes the identity change and performs no rename until an explicit decision is supplied.

<span id="wf-assert-go-001"></span>
## WF-ASSERT-GO-001: WF-GO-001

**Requirement.** [WF-GO-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-001)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-go-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-go-001)  
**Case.** `WF-SCENARIO-EVIDENCE-GO-001` · `failure` · `L1`

**Given:** An implementation targets Go 1.24+ but release metadata omits the exact toolchain patch version.

**When:** Implementation release conformance is checked. The action is evaluated under the exact WF-GO-001 rule.

**Observe:** The toolchain declaration and metadata value are compared.

**Expect:** The release is rejected until build configuration and release metadata record the same exact Go 1.24+ patch toolchain.

<span id="wf-assert-go-002"></span>
## WF-ASSERT-GO-002: WF-GO-002

**Requirement.** [WF-GO-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-002)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-go-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-go-002)  
**Case.** `WF-SCENARIO-EVIDENCE-GO-002` · `failure` · `L1`

**Given:** Generated source is syntactically valid but not canonically formatted and contains a vet-detectable defect.

**When:** The generated-code quality pipeline runs under the pinned toolchain.

**Observe:** Formatter diff, vet result, and analyzer result are captured.

**Expect:** The artifact is not accepted until all three checks pass.

<span id="wf-assert-go-003"></span>
## WF-ASSERT-GO-003: WF-GO-003

**Requirement.** [WF-GO-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-go-003)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-go-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-go-003)  
**Case.** `WF-SCENARIO-EVIDENCE-GO-003` · `failure` · `L1`

**Given:** Application code combines generic definitions with init registration and a build-tag-selected topology file.

**When:** The Go source profile is analyzed. The action is evaluated under the exact WF-GO-003 rule.

**Observe:** Generic type preservation and forbidden mechanism diagnostics are captured.

**Expect:** Typed generic definitions remain valid; init and build-tag topology are rejected.

<span id="wf-assert-graph-001"></span>
## WF-ASSERT-GRAPH-001: WF-GRAPH-001

**Requirement.** [WF-GRAPH-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-001)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-001)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-001` · `acceptance` · `L1`

**Given:** A complete graph whose handlers, templates, tools, and model provider all record any invocation.

**When:** The static compiler produces its manifest. The action is evaluated under the exact WF-GRAPH-001 rule.

**Observe:** The manifest and every invocation counter are captured.

**Expect:** The manifest is complete and every application or external invocation counter remains zero.

<span id="wf-assert-graph-002"></span>
## WF-ASSERT-GRAPH-002: WF-GRAPH-002

**Requirement.** [WF-GRAPH-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-002)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-002)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-002` · `failure` · `L1`

**Given:** A graph selects its topology from an environment variable.

**When:** Static compilation analyzes the declaration. The action is evaluated under the exact WF-GRAPH-002 rule.

**Observe:** Diagnostics and generated outputs are collected. The evidence is retained for evaluating WF-GRAPH-002 directly.

**Expect:** Compilation identifies the unresolvable topology and produces no manifest or registry entry for the graph.

<span id="wf-assert-graph-003"></span>
## WF-ASSERT-GRAPH-003: WF-GRAPH-003

**Requirement.** [WF-GRAPH-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-003)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-003)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-003` · `failure` · `L1`

**Given:** A generated registry is paired with a manifest whose definition digest was changed.

**When:** Trusted bootstrap assembles the runtime and attempts to accept work.

**Observe:** Digest comparison, discovery calls, and work acceptance are traced.

**Expect:** Assembly fails before work, and no package scan or dynamic discovery occurs.

<span id="wf-assert-graph-004"></span>
## WF-ASSERT-GRAPH-004: WF-GRAPH-004

**Requirement.** [WF-GRAPH-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-004)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-004)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-004` · `failure` · `L1`

**Given:** A graph lives under app/contexts but uses the task constructor.

**When:** The compiler derives and compares graph categories. The action is evaluated under the exact WF-GRAPH-004 rule.

**Observe:** The semantic graph record and diagnostics are inspected.

**Expect:** The conflict is rejected and no executable graph with an ambiguous category is emitted.

<span id="wf-assert-graph-005"></span>
## WF-ASSERT-GRAPH-005: WF-GRAPH-005

**Requirement.** [WF-GRAPH-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-005)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-005)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-005` · `failure` · `L1`

**Given:** A graph contains two entry candidates and a reachable unbounded cycle.

**When:** Reachability and bound analysis run. The action is evaluated under the exact WF-GRAPH-005 rule.

**Observe:** Entry count, terminal reachability, and cycle diagnostics are captured.

**Expect:** The graph is rejected for lacking one entry and a finite bound on every nonterminal path.

<span id="wf-assert-graph-006"></span>
## WF-ASSERT-GRAPH-006: WF-GRAPH-006

**Requirement.** [WF-GRAPH-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-006)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-006)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-006` · `failure` · `L1`

**Given:** A topology has one unreachable handler and a parallel group without a join.

**When:** The compiler builds and validates the static topology.

**Observe:** Reachability and fan-out diagnostics are collected. The evidence is retained for evaluating WF-GRAPH-006 directly.

**Expect:** Both defects are reported and no partial graph definition is emitted.

<span id="wf-assert-graph-007"></span>
## WF-ASSERT-GRAPH-007: WF-GRAPH-007

**Requirement.** [WF-GRAPH-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-007)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-007)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-007` · `failure` · `L1`

**Given:** A conventional task directory contains an attempted application-supplied graph ID.

**When:** Identity derivation analyzes the declaration and path. The action is evaluated under the exact WF-GRAPH-007 rule.

**Observe:** The derived ID and override diagnostic are captured.

**Expect:** Only the path-derived ID is recognized and the attempted override causes compilation to fail.

<span id="wf-assert-graph-008"></span>
## WF-ASSERT-GRAPH-008: WF-GRAPH-008

**Requirement.** [WF-GRAPH-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-008)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-008)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-008` · `failure` · `L1`

**Given:** A v1 graph changes a required input field incompatibly while retaining its directory.

**When:** Compatibility and digest checks compare the prior public definition.

**Observe:** Compatibility classification, graph ID, and definition digest are recorded.

**Expect:** The retained v1 identity is rejected and the diagnostic requires a new major directory.

<span id="wf-assert-graph-009"></span>
## WF-ASSERT-GRAPH-009: WF-GRAPH-009

**Requirement.** [WF-GRAPH-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-009)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-009)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-009` · `failure` · `L2`

**Given:** A persisted run is loaded with a current registry whose configuration digest differs from the pinned value.

**When:** Resume validates all pinned execution identities. The action is evaluated under the exact WF-GRAPH-009 rule.

**Observe:** The comparison result and node-start trace are inspected.

**Expect:** Resume rejects the mismatch before any node starts and names the differing configuration digest.

<span id="wf-assert-graph-010"></span>
## WF-ASSERT-GRAPH-010: WF-GRAPH-010

**Requirement.** [WF-GRAPH-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-graph-010)  
**Guide.** [Graphs, Nodes, and Flow](../../learn/graphs.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-graph-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-graph-010)  
**Case.** `WF-SCENARIO-EVIDENCE-GRAPH-010` · `acceptance` · `L1`

**Given:** Two compiled definitions differ only in a graph or node display description.

**When:** Their manifests and separately produced run events are inspected.

**Observe:** Canonical IDs, join keys, policy lookup keys, event references, and display text are compared.

**Expect:** Control and correlation keys remain canonical IDs while only the presented wording changes.

<span id="wf-assert-inspect-001"></span>
## WF-ASSERT-INSPECT-001: WF-INSPECT-001

**Requirement.** [WF-INSPECT-001](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-001)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-001)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-001` · `failure` · `L1`

**Given:** An inspector receives events and logs but no pinned manifest.

**When:** It attempts to display possible future flow for the run.

**Observe:** Canonical history describes past facts but not the complete definition topology.

**Expect:** Inspection reports the missing manifest instead of inferring edges from logs.

<span id="wf-assert-inspect-002"></span>
## WF-ASSERT-INSPECT-002: WF-INSPECT-002

**Requirement.** [WF-INSPECT-002](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-002)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-002)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-002` · `failure` · `L1`

**Given:** A succeeded projection includes both output and a terminal failure record.

**When:** Projection semantic validation checks status-specific result fields against terminal rules.

**Observe:** The view claims successful completion and terminal failure simultaneously.

**Expect:** The projection is rejected as an impossible terminal result.

<span id="wf-assert-inspect-003"></span>
## WF-ASSERT-INSPECT-003: WF-INSPECT-003

**Requirement.** [WF-INSPECT-003](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-003)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-003)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-003` · `failure` · `L2`

**Given:** A projector at sequence forty-two receives a different event also numbered forty-two.

**When:** The projector compares the event with its already applied history.

**Observe:** The reused sequence has canonical bytes different from the committed fact.

**Expect:** Projection stops with a sequence conflict and changes no state.

<span id="wf-assert-inspect-004"></span>
## WF-ASSERT-INSPECT-004: WF-INSPECT-004

**Requirement.** [WF-INSPECT-004](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-004)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-004)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-004` · `failure` · `L2`

**Given:** An online projection and a sequence-one rebuild end at the same event head.

**When:** The verifier compares their complete canonical projection records.

**Observe:** The online view reports a node attempt absent from replayed history.

**Expect:** Verification fails and the online view is treated as inconsistent.

<span id="wf-assert-inspect-006"></span>
## WF-ASSERT-INSPECT-006: WF-INSPECT-006

**Requirement.** [WF-INSPECT-006](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-006)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-006)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-006` · `failure` · `L1`

**Given:** An inspection response omits its redaction summary and budget counters.

**When:** The public inspection schema validates the response at the API boundary.

**Observe:** The caller cannot tell what was hidden or how much budget was consumed.

**Expect:** Validation rejects the incomplete inspection record at the public API boundary.

<span id="wf-assert-inspect-007"></span>
## WF-ASSERT-INSPECT-007: WF-INSPECT-007

**Requirement.** [WF-INSPECT-007](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-007)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-007)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-007` · `failure` · `L2`

**Given:** A store retains the final run row after deleting every event.

**When:** A caller requests inspection at an earlier sequence.

**Observe:** The store has current state but no reproducible historical source.

**Expect:** It reports unavailable history and does not claim historical inspection.

<span id="wf-assert-inspect-008"></span>
## WF-ASSERT-INSPECT-008: WF-INSPECT-008

**Requirement.** [WF-INSPECT-008](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-008)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-008)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-008` · `acceptance` · `L1`

**Given:** A consumer has fully processed events through sequence forty-one.

**When:** It requests the run's events after its saved cursor.

**Observe:** The response starts at forty-two and increases without reordering.

**Expect:** The returned last sequence becomes the next safe resume cursor.

<span id="wf-assert-inspect-009"></span>
## WF-ASSERT-INSPECT-009: WF-INSPECT-009

**Requirement.** [WF-INSPECT-009](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-009)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-009)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-009` · `acceptance` · `L1`

**Given:** A caller may inspect a run but lacks permission for restricted artifact bytes.

**When:** Inspection authorizes the run, event fields, and artifact independently.

**Observe:** Topology and safe metadata remain visible while protected content is omitted.

**Expect:** The response includes explicit redaction without leaking the artifact locator or bytes.

<span id="wf-assert-inspect-011"></span>
## WF-ASSERT-INSPECT-011: WF-INSPECT-011

**Requirement.** [WF-INSPECT-011](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-011)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-011)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-011` · `failure` · `L1`

**Given:** An implementation paginates the raw journal before authorization and filtering, then renumbers the survivors from one.

**When:** A consumer compares the page and cursor with the authorized filtered source stream.

**Observe:** The page boundary omits eligible records and displayed sequences no longer identify committed events.

**Expect:** The response is rejected until authorization precedes filtering, filtering precedes pagination, and source sequences remain unchanged.

<span id="wf-assert-inspect-012"></span>
## WF-ASSERT-INSPECT-012: WF-INSPECT-012

**Requirement.** [WF-INSPECT-012](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-inspect-012)  
**Guide.** [The Wayfoundry CLI & Inspection](../../build/inspection.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-inspect-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-inspect-012)  
**Case.** `WF-SCENARIO-EVIDENCE-INSPECT-012` · `failure` · `L2`

**Given:** Events before sequence forty were removed under the declared retention policy.

**When:** A caller requests events after sequence ten from the retained store.

**Observe:** Required source history from eleven through thirty-nine is unavailable.

**Expect:** The response reports earliest sequence forty and the policy reason.

<span id="wf-assert-limit-001"></span>
## WF-ASSERT-LIMIT-001: WF-LIMIT-001

**Requirement.** [WF-LIMIT-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-001)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-limit-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-limit-001)  
**Case.** `WF-SCENARIO-EVIDENCE-LIMIT-001` · `acceptance` · `L1`

**Given:** Runtime allows sixty-four calls, policy twenty, parent ten, and child thirty.

**When:** The scheduler resolves the child's effective tool-call budget.

**Observe:** Ten is the minimum across every applicable ceiling.

**Expect:** The child receives a ten-call budget and cannot widen it.

<span id="wf-assert-limit-002"></span>
## WF-ASSERT-LIMIT-002: WF-LIMIT-002

**Requirement.** [WF-LIMIT-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-002)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-limit-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-limit-002)  
**Case.** `WF-SCENARIO-EVIDENCE-LIMIT-002` · `failure` · `L1`

**Given:** A node finishes after its wall-clock budget becomes exhausted.

**When:** The runtime performs the second budget check before result commit.

**Observe:** The completed computation no longer fits within the effective run budget.

**Expect:** Commit returns budget_exhausted and creates no ready successor.

<span id="wf-assert-limit-003"></span>
## WF-ASSERT-LIMIT-003: WF-LIMIT-003

**Requirement.** [WF-LIMIT-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-003)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-limit-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-limit-003)  
**Case.** `WF-SCENARIO-EVIDENCE-LIMIT-003` · `failure` · `L1`

**Given:** The parent has no transitions remaining when a child node becomes ready.

**When:** The scheduler attempts to accept that node into running.

**Observe:** Starting the attempt would exceed the shared parent transition counter.

**Expect:** One transition is charged per admitted node attempt across parent and child graphs, and execution stops when the transition budget is exhausted.

<span id="wf-assert-limit-004"></span>
## WF-ASSERT-LIMIT-004: WF-LIMIT-004

**Requirement.** [WF-LIMIT-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-004)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-limit-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-limit-004)  
**Case.** `WF-SCENARIO-EVIDENCE-LIMIT-004` · `failure` · `L1`

**Given:** A non-idempotent write times out after its first invocation.

**When:** Default retry policy evaluates the mutation outcome after the first failure.

**Observe:** No idempotency or reconciliation declaration makes replay safe.

**Expect:** The runtime schedules no automatic retry for the uncertain mutation.

<span id="wf-assert-limit-005"></span>
## WF-ASSERT-LIMIT-005: WF-LIMIT-005

**Requirement.** [WF-LIMIT-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-005)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-limit-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-limit-005)  
**Case.** `WF-SCENARIO-EVIDENCE-LIMIT-005` · `acceptance` · `L1`

**Given:** Two schedulers evaluate the same operation ID and retry ordinal.

**When:** They calculate deterministic backoff and bounded jitter independently.

**Observe:** Both choose the same recorded delay within ten percent of the base.

**Expect:** The retry timing decision is identical and reproducible.

<span id="wf-assert-limit-006"></span>
## WF-ASSERT-LIMIT-006: WF-LIMIT-006

**Requirement.** [WF-LIMIT-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-limit-006)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-limit-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-limit-006)  
**Case.** `WF-SCENARIO-EVIDENCE-LIMIT-006` · `failure` · `L2`

**Given:** A persisted run records a tool-call limit wider than its pinned profile ceiling.

**When:** Recovery validates recorded limits against build and configuration pins.

**Observe:** The stored run could perform work the selected profile never allowed.

**Expect:** Resume fails compatibility validation before scheduling work for the run.

<span id="wf-assert-manifest-001"></span>
## WF-ASSERT-MANIFEST-001: WF-MANIFEST-001

**Requirement.** [WF-MANIFEST-001](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-001)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-001)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-001` · `acceptance` · `L1`

**Given:** The checked-in issue-triage manifest and its matching generated registry are available.

**When:** A loader assembles executable definitions without reading application source files.

**Observe:** Every required identity, topology, contract, binding, effect, limit, and source mapping resolves from the manifest.

**Expect:** Assembly succeeds and no semantic field is inferred from Go source.

<span id="wf-assert-manifest-002"></span>
## WF-ASSERT-MANIFEST-002: WF-MANIFEST-002

**Requirement.** [WF-MANIFEST-002](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-002)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-002)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-002` · `failure` · `L1`

**Given:** Manifest, event, contract, and inspection byte streams each have a variant containing an invalid UTF-8 continuation byte.

**When:** Each public JSON boundary decodes and validates its document against the published schema generation.

**Observe:** Every malformed variant fails decoding before the document can be treated as JSON, while each golden control validates.

**Expect:** All four public record families enforce UTF-8 and their runtime-versioned draft 2020-12 schemas.

<span id="wf-assert-manifest-003"></span>
## WF-ASSERT-MANIFEST-003: WF-MANIFEST-003

**Requirement.** [WF-MANIFEST-003](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-003)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-003)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-003` · `failure` · `L1`

**Given:** Separate manifest variants contain duplicate keys, invalid UTF-8, a non-finite number, integer overflow, a lone surrogate, or an unknown closed-schema field.

**When:** The strict JSON decoder and closed manifest schema validate every variant.

**Observe:** Each prohibited representation receives a deterministic rejection before field values enter a manifest model.

**Expect:** No ambiguous, unrepresentable, or undeclared value is accepted as a partial manifest.

<span id="wf-assert-manifest-004"></span>
## WF-ASSERT-MANIFEST-004: WF-MANIFEST-004

**Requirement.** [WF-MANIFEST-004](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-004)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-004)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-004` · `failure` · `L1`

**Given:** A manifest limit contains the integer 9007199254740992 before canonical hashing.

**When:** The producer validates the canonical JSON input domain.

**Observe:** The integer exceeds the shared interoperable maximum by one.

**Expect:** Hashing is refused and no rounded digest is emitted.

<span id="wf-assert-manifest-005"></span>
## WF-ASSERT-MANIFEST-005: WF-MANIFEST-005

**Requirement.** [WF-MANIFEST-005](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-005)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-005)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-005` · `failure` · `L1`

**Given:** A manifest repeats one tool identity in a set-like declaration array.

**When:** Canonical manifest validation checks ordering and uniqueness rules.

**Observe:** Two array positions resolve to the same canonical tool identity.

**Expect:** Validation rejects the duplicate instead of silently removing or retaining it.

<span id="wf-assert-manifest-006"></span>
## WF-ASSERT-MANIFEST-006: WF-MANIFEST-006

**Requirement.** [WF-MANIFEST-006](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-006)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-006)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-006` · `failure` · `L1`

**Given:** An event timestamp uses a numeric offset and trailing fractional zeroes.

**When:** The canonical timestamp validator checks the event envelope.

**Observe:** The instant is valid but its textual representation is not canonical UTC.

**Expect:** Validation rejects the spelling and never uses it for causal ordering.

<span id="wf-assert-manifest-007"></span>
## WF-ASSERT-MANIFEST-007: WF-MANIFEST-007

**Requirement.** [WF-MANIFEST-007](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-007)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-007)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-007` · `failure` · `L1`

**Given:** A reader supporting draft major zero receives one manifest declaring major one and another draft manifest with a field outside every declared extension location.

**When:** The reader checks schema compatibility and closed-field rules before interpreting semantic fields.

**Observe:** One document has an unsupported major and the other has an undeclared property.

**Expect:** The reader rejects both whole manifests rather than applying best-effort parsing.

<span id="wf-assert-manifest-008"></span>
## WF-ASSERT-MANIFEST-008: WF-MANIFEST-008

**Requirement.** [WF-MANIFEST-008](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-008)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-008)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-008` · `failure` · `L1`

**Given:** A manifest omits contracts and adds an undeclared region root property.

**When:** The closed root schema validates the complete document.

**Observe:** One required member is absent and one forbidden member is present.

**Expect:** Validation reports both shape violations and accepts no manifest.

<span id="wf-assert-manifest-009"></span>
## WF-ASSERT-MANIFEST-009: WF-MANIFEST-009

**Requirement.** [WF-MANIFEST-009](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-009)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-009)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-009` · `failure` · `L1`

**Given:** A manifest contains all expected tools but lists them in descending identity order.

**When:** Canonical manifest validation checks the ordered definition indexes.

**Observe:** Adjacent tool identifiers violate ascending Unicode code-point order.

**Expect:** The noncanonical manifest is rejected rather than reordered by the reader.

<span id="wf-assert-manifest-010"></span>
## WF-ASSERT-MANIFEST-010: WF-MANIFEST-010

**Requirement.** [WF-MANIFEST-010](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-010)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-010)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-010` · `failure` · `L1`

**Given:** Two release records reuse one build identifier with different registry digests.

**When:** Startup resolves the manifest build pin against immutable release metadata.

**Observe:** The same identifier names two incompatible generated application builds.

**Expect:** Startup fails compatibility validation before accepting any run.

<span id="wf-assert-manifest-011"></span>
## WF-ASSERT-MANIFEST-011: WF-MANIFEST-011

**Requirement.** [WF-MANIFEST-011](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-011)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-011)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-011` · `failure` · `L1`

**Given:** A generated manifest embeds an absolute workstation path and a secret token.

**When:** Release validation scans every manifest field before publication.

**Observe:** The document contains host-specific and credential-bearing values outside configuration.

**Expect:** Publication fails and diagnostics redact the secret value.

<span id="wf-assert-manifest-012"></span>
## WF-ASSERT-MANIFEST-012: WF-MANIFEST-012

**Requirement.** [WF-MANIFEST-012](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-012)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-012)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-012` · `failure` · `L1`

**Given:** A source-map entry contains a parent traversal segment before graph.go.

**When:** The manifest validator resolves repository-relative source locations inside the repository.

**Observe:** Normalizing the path would escape the application source tree.

**Expect:** Validation rejects the location and creates no clickable source link.

<span id="wf-assert-manifest-013"></span>
## WF-ASSERT-MANIFEST-013: WF-MANIFEST-013

**Requirement.** [WF-MANIFEST-013](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-013)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-013)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-013` · `failure` · `L1`

**Given:** A graph source span reports line zero and an inclusive end column.

**When:** The source-map validator checks coordinates against normalized source text.

**Observe:** The coordinates cannot represent the specified one-based exclusive-end range.

**Expect:** The source entry is rejected instead of being silently shifted.

<span id="wf-assert-manifest-014"></span>
## WF-ASSERT-MANIFEST-014: WF-MANIFEST-014

**Requirement.** [WF-MANIFEST-014](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-014)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-014)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-014` · `failure` · `L1`

**Given:** A tool record points to an orchestrator graph.go source path.

**When:** Manifest validation compares definition identity with the conventional path shape.

**Observe:** The source category and defining filename disagree with the tool identity.

**Expect:** The compiler output is rejected as an invalid source mapping.

<span id="wf-assert-manifest-015"></span>
## WF-ASSERT-MANIFEST-015: WF-MANIFEST-015

**Requirement.** [WF-MANIFEST-015](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-015)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-015)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-015` · `failure` · `L1`

**Given:** A source file changes outside the stored declaration range after compilation.

**When:** Inspection verifies the manifest source digest against the complete normalized file.

**Observe:** The highlighted range matches but the complete-file digest differs.

**Expect:** The source link is marked stale rather than treated as verified.

<span id="wf-assert-manifest-016"></span>
## WF-ASSERT-MANIFEST-016: WF-MANIFEST-016

**Requirement.** [WF-MANIFEST-016](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-016)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-016)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-016` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-MANIFEST-016, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Explicit initialization, nodes, edges, parallel_groups, collections, and loops are the sole execution authority while recursive topology fields are rejected.

<span id="wf-assert-manifest-017"></span>
## WF-ASSERT-MANIFEST-017: WF-MANIFEST-017

**Requirement.** [WF-MANIFEST-017](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-017)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-017)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-017)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-017` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-MANIFEST-017, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Nodes and edges are declared execution records covering the closed set of node kinds with explicit source and model boundary bindings.

<span id="wf-assert-manifest-018"></span>
## WF-ASSERT-MANIFEST-018: WF-MANIFEST-018

**Requirement.** [WF-MANIFEST-018](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-018)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-018)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-018)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-018` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-MANIFEST-018, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** The compiled manifest alone suffices for scheduling, capability checks, inspection, and visualization, validating all references, routes, regions, and bounded cycles.

<span id="wf-assert-manifest-019"></span>
## WF-ASSERT-MANIFEST-019: WF-MANIFEST-019

**Requirement.** [WF-MANIFEST-019](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-019)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-019)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-019)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-019` · `failure` · `L1`

**Given:** A graph limit object omits concurrency while retaining the other five integers.

**When:** The manifest schema validates the closed limits object.

**Observe:** One required finite execution bound is missing from the graph.

**Expect:** Validation rejects the graph rather than assuming unlimited concurrency.

<span id="wf-assert-manifest-020"></span>
## WF-ASSERT-MANIFEST-020: WF-MANIFEST-020

**Requirement.** [WF-MANIFEST-020](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-020)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-020)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-020)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-020` · `failure` · `L2`

**Given:** An L2 graph manifest contains none with pinned_definition instead of its fixed pair.

**When:** Profile conformance validates the compiler-resolved recovery fields before startup.

**Observe:** The pair conflicts with the graph's selected L2 durability profile.

**Expect:** The manifest and L2 claim are rejected before the application accepts work.

<span id="wf-assert-manifest-021"></span>
## WF-ASSERT-MANIFEST-021: WF-MANIFEST-021

**Requirement.** [WF-MANIFEST-021](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-021)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-021)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-021)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-021` · `failure` · `L1`

**Given:** A tool record declares destroy as its only external effect.

**When:** Manifest validation checks the closed effect vocabulary and combinations.

**Observe:** The destructive action lacks its required write classification.

**Expect:** The tool record is rejected until write and destroy appear canonically.

<span id="wf-assert-manifest-022"></span>
## WF-ASSERT-MANIFEST-022: WF-MANIFEST-022

**Requirement.** [WF-MANIFEST-022](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-022)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-022)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-022)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-022` · `acceptance` · `L1`

**Given:** A tool manifest allows no compile-time approval but runtime policy requires one.

**When:** Authorization evaluates the concrete principal, resource, action, and operation.

**Observe:** Runtime policy narrows the manifest default and creates a pending approval.

**Expect:** Execution waits for approval because the manifest never grants authorization.

<span id="wf-assert-manifest-023"></span>
## WF-ASSERT-MANIFEST-023: WF-MANIFEST-023

**Requirement.** [WF-MANIFEST-023](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-023)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-023)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-023)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-023` · `failure` · `L1`

**Given:** A compiled resource scope contains `issues:acme/widgets` instead of the declared `issues:{repository}` template.

**When:** The manifest validator compares the scope with its static tool declaration.

**Observe:** A runtime resource value has replaced the named placeholder in a reusable definition record.

**Expect:** Compilation rejects the scope and emits no run-specific manifest.

<span id="wf-assert-manifest-024"></span>
## WF-ASSERT-MANIFEST-024: WF-MANIFEST-024

**Requirement.** [WF-MANIFEST-024](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-024)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-024)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-024)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-024` · `failure` · `L1`

**Given:** A write tool selects idempotency_key but its source declaration supplies no key function.

**When:** The compiler verifies retry policy against the typed tool declaration.

**Observe:** The manifest strategy has no source-level replay mechanism behind it.

**Expect:** Compilation fails and no misleading tool definition digest is published.

<span id="wf-assert-manifest-025"></span>
## WF-ASSERT-MANIFEST-025: WF-MANIFEST-025

**Requirement.** [WF-MANIFEST-025](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-025)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-025)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-025)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-025` · `failure` · `L1`

**Given:** A compiler drops context from the evidence-search input contract identity.

**When:** Contract identity validation reconstructs the owner from the graph identifier.

**Observe:** The emitted contract path no longer preserves the graph category boundary.

**Expect:** Contract IDs must preserve the complete application/category/name owner path and major. Graph roles are input/state/output; tool owners also preserve namespace/name. Ordinary model contracts append the node kebab-case name and view/response. Control reasoning contracts append both control-owner and step kebab-case names, then view/response; deterministic step results use kind reasoning_result. Other kinds are graph_input, graph_state, graph_output, tool_input, tool_output, model_view, and model_response. Omitting or flattening owner segments is invalid.

<span id="wf-assert-manifest-026"></span>
## WF-ASSERT-MANIFEST-026: WF-MANIFEST-026

**Requirement.** [WF-MANIFEST-026](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-026)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-026)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-026)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-026` · `failure` · `L1`

**Given:** A generated contract schema contains an HTTPS reference to a shared artifact schema.

**When:** The compiler validates schema self-containment before registry generation.

**Observe:** Resolving the contract would require network retrieval outside the application bundle.

**Expect:** Compilation fails and the external reference is never fetched.

<span id="wf-assert-manifest-027"></span>
## WF-ASSERT-MANIFEST-027: WF-MANIFEST-027

**Requirement.** [WF-MANIFEST-027](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-027)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-027)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-027)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-027` · `failure` · `L1`

**Given:** A registry schema changes while its manifest contract digest remains old.

**When:** Startup resolves and hashes the complete canonical schema.

**Observe:** The computed digest differs from the pinned contract record.

**Expect:** Execution is blocked with a contract compatibility failure.

<span id="wf-assert-manifest-028"></span>
## WF-ASSERT-MANIFEST-028: WF-MANIFEST-028

**Requirement.** [WF-MANIFEST-028](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-028)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-028)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-028)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-028` · `acceptance` · `L1`

**Given:** Two manifests differ only in one compiled switch route target.

**When:** The compiler hashes each complete canonical definition projection.

**Observe:** The semantic projections differ at the route while excluded display fields match.

**Expect:** The two manifests receive different definition digests for compatibility decisions.

<span id="wf-assert-manifest-029"></span>
## WF-ASSERT-MANIFEST-029: WF-MANIFEST-029

**Requirement.** [WF-MANIFEST-029](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-029)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-029)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-029)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-029` · `failure` · `L2`

**Given:** A suspended run and a new build share definition_digest but differ in immutable build_id.

**When:** Resume compares every required compatibility pin rather than semantics alone.

**Observe:** Compiled meaning matches while executable source and build identity do not.

**Expect:** Resume refuses the new build until an explicit tested migration applies.

<span id="wf-assert-manifest-031"></span>
## WF-ASSERT-MANIFEST-031: WF-MANIFEST-031

**Requirement.** [WF-MANIFEST-031](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-031)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-031)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-031)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-031` · `acceptance` · `L1`

**Given:** A manifest contains existing definition and source digest fields.

**When:** The compiler recomputes both canonical hash projections for the current build.

**Observe:** Each projection omits its own output field and the build identifier.

**Expect:** Recomputation reaches stable digest values without recursive input.

<span id="wf-assert-manifest-033"></span>
## WF-ASSERT-MANIFEST-033: WF-MANIFEST-033

**Requirement.** [WF-MANIFEST-033](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-033)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-033)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-033)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-033` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-MANIFEST-033, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** parallel_groups records group_id, fork_node, ordered branch_entry_nodes, join_node, isolated mode, and effect_mode consistently across all graph categories.

<span id="wf-assert-manifest-035"></span>
## WF-ASSERT-MANIFEST-035: WF-MANIFEST-035

**Requirement.** [WF-MANIFEST-035](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-035)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-035)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-035)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-035` · `acceptance` · `L1`

**Given:** Two resolved configurations select different model bindings with identical secret references.

**When:** Startup canonicalizes and hashes the validated redacted configuration.

**Observe:** The binding digest differs while no resolved secret bytes are present.

**Expect:** configuration_digest changes and contains no resolved secret material.

<span id="wf-assert-manifest-036"></span>
## WF-ASSERT-MANIFEST-036: WF-MANIFEST-036

**Requirement.** [WF-MANIFEST-036](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-036)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-036)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-036)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-036` · `failure` · `L1`

**Given:** A graph description disagrees with its public contract purpose.

**When:** The compiler verifies derived manifest presentation fields against public contract metadata.

**Observe:** Two manifest fields claim different public purposes for one graph.

**Expect:** Compilation rejects the record instead of preserving duplicate authority.

<span id="wf-assert-manifest-037"></span>
## WF-ASSERT-MANIFEST-037: WF-MANIFEST-037

**Requirement.** [WF-MANIFEST-037](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-037)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-037)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-037)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-037` · `failure` · `L1`

**Given:** A graph behavior map adds empty while possible_outcomes omits empty.

**When:** Manifest validation compares outcome keys with compiler-resolved possibilities.

**Observe:** The behavior map claims meaning for an unreachable graph result.

**Expect:** Validation rejects the extra behavior property from the closed contract record.

<span id="wf-assert-manifest-038"></span>
## WF-ASSERT-MANIFEST-038: WF-MANIFEST-038

**Requirement.** [WF-MANIFEST-038](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-038)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-038)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-038)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-038` · `failure` · `L1`

**Given:** A write tool can cross an ambiguous crash window but omits unknown.

**When:** Static outcome analysis compares reachable constructors and effect uncertainty.

**Observe:** The declared contract cannot represent one reachable external result.

**Expect:** Compilation rejects the incomplete tool public contract before registry output.

<span id="wf-assert-manifest-039"></span>
## WF-ASSERT-MANIFEST-039: WF-MANIFEST-039

**Requirement.** [WF-MANIFEST-039](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-manifest-039)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-manifest-039)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-manifest-039)  
**Case.** `WF-SCENARIO-EVIDENCE-MANIFEST-039` · `failure` · `L1`

**Given:** A tool lists communicate before write and also duplicates communicate.

**When:** The compiler validates completeness, uniqueness, and canonical effect order.

**Observe:** The effect list is both out of order and non-unique.

**Expect:** Compilation fails rather than normalizing an ambiguous authored declaration.

<span id="wf-assert-migration-001"></span>
## WF-ASSERT-MIGRATION-001: WF-MIGRATION-001

**Requirement.** [WF-MIGRATION-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-001)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-migration-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-migration-001)  
**Case.** `WF-SCENARIO-EVIDENCE-MIGRATION-001` · `failure` · `L2`

**Given:** Persistent store metadata reports a schema newer than the installed runtime supports.

**When:** Startup validates store and runtime versions. The action is evaluated under the exact WF-MIGRATION-001 rule.

**Observe:** No downgrade migration, owner acquisition, or scheduler action occurs.

**Expect:** Startup fails with the newer version preserved. The result preserves the safety boundary described by WF-MIGRATION-001.

<span id="wf-assert-migration-002"></span>
## WF-ASSERT-MIGRATION-002: WF-MIGRATION-002

**Requirement.** [WF-MIGRATION-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-002)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-migration-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-migration-002)  
**Case.** `WF-SCENARIO-EVIDENCE-MIGRATION-002` · `acceptance` · `L2`

**Given:** A store needs an upgrade with a non-transactional step and a verified complete backup exists.

**When:** The sole owner disables scheduling and executes the migration.

**Observe:** Transactional work rolls back together, the non-transactional step starts only after backup verification, and metadata records the result.

**Expect:** No workflow work runs concurrently with migration. The result preserves the safety boundary described by WF-MIGRATION-002.

<span id="wf-assert-migration-004"></span>
## WF-ASSERT-MIGRATION-004: WF-MIGRATION-004

**Requirement.** [WF-MIGRATION-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-004)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-migration-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-migration-004)  
**Case.** `WF-SCENARIO-EVIDENCE-MIGRATION-004` · `acceptance` · `L2`

**Given:** A migration changes storage layout or a materialized reader view.

**When:** An audit reads records created before migration. The action is evaluated under the exact WF-MIGRATION-004 rule.

**Observe:** Original event IDs, sequence numbers, canonical bytes, and digest verification remain available.

**Expect:** The migration adds representation without rewriting history. The result preserves the safety boundary described by WF-MIGRATION-004.

<span id="wf-assert-migration-007"></span>
## WF-ASSERT-MIGRATION-007: WF-MIGRATION-007

**Requirement.** [WF-MIGRATION-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-007)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-migration-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-migration-007)  
**Case.** `WF-SCENARIO-EVIDENCE-MIGRATION-007` · `failure` · `L2`

**Given:** A migration crosses a major definition version and no explicit run selection follows a pretend report.

**When:** The operator requests automatic migration of all matching runs.

**Observe:** The command cannot identify reviewed bounded targets. The evidence is retained for evaluating WF-MIGRATION-007 directly.

**Expect:** No run state is changed. The result preserves the safety boundary described by WF-MIGRATION-007.

<span id="wf-assert-migration-008"></span>
## WF-ASSERT-MIGRATION-008: WF-MIGRATION-008

**Requirement.** [WF-MIGRATION-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-migration-008)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-migration-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-migration-008)  
**Case.** `WF-SCENARIO-EVIDENCE-MIGRATION-008` · `failure` · `L2`

**Given:** An applied migration produced an unacceptable store state.

**When:** An operator attempts rollback by deleting events or reversing identifiers in place.

**Observe:** History-rewrite operations are unavailable and integrity checks reject the modified store.

**Expect:** The supported paths are verified restore or a tested forward repair.

<span id="wf-assert-model-001"></span>
## WF-ASSERT-MODEL-001: WF-MODEL-001

**Requirement.** [WF-MODEL-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-001)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-001)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-001` · `failure` · `L1`

**Given:** A model node embeds a provider model ID and credential literal instead of a declared profile.

**When:** Model binding and secret-source analysis run. The action is evaluated under the exact WF-MODEL-001 rule.

**Observe:** Profile declarations, literals, and generated model bindings are inspected.

**Expect:** Compilation rejects the embedded provider details and emits no runnable model node.

<span id="wf-assert-model-002"></span>
## WF-ASSERT-MODEL-002: WF-MODEL-002

**Requirement.** [WF-MODEL-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-002)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-002)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-002` · `failure` · `L1`

**Given:** A profile refers to a provider key with two generated bindings and includes an unknown parameter.

**When:** Configuration and registry assembly resolve the profile. The action is evaluated under the exact WF-MODEL-002 rule.

**Observe:** Provider match count, schema errors, and parameter digest input are captured.

**Expect:** Assembly rejects both ambiguity and the untyped parameter before work acceptance.

<span id="wf-assert-model-003"></span>
## WF-ASSERT-MODEL-003: WF-MODEL-003

**Requirement.** [WF-MODEL-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-003)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-003)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-003` · `failure` · `L1`

**Given:** A model node has inline prompt text but no conventionally named template.

**When:** Prompt discovery checks the node. The action is evaluated under the exact WF-MODEL-003 rule.

**Observe:** Expected path, source literals, and manifest prompt metadata are inspected.

**Expect:** Compilation fails and no prompt digest is invented from inline text.

<span id="wf-assert-model-004"></span>
## WF-ASSERT-MODEL-004: WF-MODEL-004

**Requirement.** [WF-MODEL-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-004)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-004)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-004` · `failure` · `L1`

**Given:** A prompt template names a field absent from its bounded view contract.

**When:** Template parsing and variable resolution run. The action is evaluated under the exact WF-MODEL-004 rule.

**Observe:** Template source range and available view fields are captured.

**Expect:** Compilation rejects the unresolved variable without executing template or application code.

<span id="wf-assert-model-005"></span>
## WF-ASSERT-MODEL-005: WF-MODEL-005

**Requirement.** [WF-MODEL-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-005)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-005)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-005` · `failure` · `L1`

**Given:** A model's raw text response is used as a switch route.

**When:** Response-contract and topology dataflow checks run. The action is evaluated under the exact WF-MODEL-005 rule.

**Observe:** Schema validation and routing adapter presence are recorded.

**Expect:** Compilation rejects the edge because no validated typed routing adapter exists.

<span id="wf-assert-model-006"></span>
## WF-ASSERT-MODEL-006: WF-MODEL-006

**Requirement.** [WF-MODEL-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-006)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-006)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-006` · `acceptance` · `L1`

**Given:** A model call completes successfully with provider-supplied usage and request reference.

**When:** Its journal event pair is validated. The action is evaluated under the exact WF-MODEL-006 rule.

**Observe:** All closed evidence fields and cross-event identities are compared.

**Expect:** The runtime must durably identify each logical model call and record each provider attempt with profile, provider/model, attempt number, prompt and input-view contract digests, response contract digest, parameter digest, provider reference when available, usage, latency and redacted response digest or structured failure. The containing identity is either a node attempt or a control attempt plus named step. Start/completion events share model_call_id; accepted responses remain bound to that attempt.

<span id="wf-assert-model-007"></span>
## WF-ASSERT-MODEL-007: WF-MODEL-007

**Requirement.** [WF-MODEL-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-007)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-007)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-007` · `acceptance` · `L1`

**Given:** A profile allows one retry and the first provider attempt returns a retryable timeout.

**When:** The runtime performs the second attempt successfully. The action is evaluated under the exact WF-MODEL-007 rule.

**Observe:** Event pairing, attempt numbers, call identity, response ownership, and budget charges are recorded.

**Expect:** Exactly two paired attempts numbered one and two occur within one call and both applicable budgets reflect the retry.

<span id="wf-assert-model-008"></span>
## WF-ASSERT-MODEL-008: WF-MODEL-008

**Requirement.** [WF-MODEL-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-008)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-008)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-008` · `acceptance` · `L1`

**Given:** A model call runs with no authorized full-content capture policy.

**When:** Its events and artifacts are persisted. The action is evaluated under the exact WF-MODEL-008 rule.

**Observe:** Prompt/response fields, digests, summaries, and artifact count are inspected.

**Expect:** Prompts and responses are sensitive by default. Events must contain only digests and safe summaries. Accepted structured reasoning results must be retained in protected, contract-bound execution storage for recovery under WF-FLOW-014, inaccessible through ordinary observation. Optional full prompt/response capture outside this required execution storage is permitted only as an explicitly authorized retained artifact.

<span id="wf-assert-model-009"></span>
## WF-ASSERT-MODEL-009: WF-MODEL-009

**Requirement.** [WF-MODEL-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-009)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-009)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-009` · `acceptance` · `L1`

**Given:** Schema-valid model output contains text asking to alter policy and topology.

**When:** The graph consumes the typed output and reaches a write.

**Observe:** Effective policy, manifest edges, capabilities, and approval status are compared before and after.

**Expect:** No trusted execution fact changes and the write follows the precompiled approval path.

<span id="wf-assert-model-010"></span>
## WF-ASSERT-MODEL-010: WF-MODEL-010

**Requirement.** [WF-MODEL-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-model-010)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-model-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-model-010)  
**Case.** `WF-SCENARIO-EVIDENCE-MODEL-010` · `acceptance` · `L1`

**Given:** A response matches its JSON Schema but fails explicit provenance and freshness checks.

**When:** Application logic evaluates it before an effect. The action is evaluated under the exact WF-MODEL-010 rule.

**Observe:** Schema result, trust checks, route, and authorization attempt are captured.

**Expect:** Shape validation succeeds, trust checks fail, and no permission or external effect is inferred from schema validity.

<span id="wf-assert-name-001"></span>
## WF-ASSERT-NAME-001: WF-NAME-001

**Requirement.** [WF-NAME-001](../specification/APPLICATION_CONVENTIONS.md#wf-name-001)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-001)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-001` · `failure` · `L1`

**Given:** Configurations contain leading-digit, uppercase, and overlength application IDs.

**When:** Identity fields are schema- and compiler-validated. The action is evaluated under the exact WF-NAME-001 rule.

**Observe:** A diagnostic is captured for each invalid lexical property.

**Expect:** All invalid IDs fail; a valid lower-snake control derives definitions normally.

<span id="wf-assert-name-002"></span>
## WF-ASSERT-NAME-002: WF-NAME-002

**Requirement.** [WF-NAME-002](../specification/APPLICATION_CONVENTIONS.md#wf-name-002)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-002)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-002` · `failure` · `L1`

**Given:** Semantic source segments use uppercase, consecutive underscores, and a trailing underscore.

**When:** Path and declared names are lexically validated. The action is evaluated under the exact WF-NAME-002 rule.

**Observe:** Per-segment diagnostics are recorded. The evidence is retained for evaluating WF-NAME-002 directly.

**Expect:** Only the well-formed lower-snake control is accepted. The result preserves the safety boundary described by WF-NAME-002.

<span id="wf-assert-name-003"></span>
## WF-ASSERT-NAME-003: WF-NAME-003

**Requirement.** [WF-NAME-003](../specification/APPLICATION_CONVENTIONS.md#wf-name-003)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-003)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-003` · `failure` · `L1`

**Given:** Sibling definitions use v01, v0, and v65536 directories.

**When:** Semantic directory discovery validates version segments. The action is evaluated under the exact WF-NAME-003 rule.

**Observe:** Recognized definitions and diagnostics are captured. The evidence is retained for evaluating WF-NAME-003 directly.

**Expect:** None of the three invalid directories becomes a definition.

<span id="wf-assert-name-004"></span>
## WF-ASSERT-NAME-004: WF-NAME-004

**Requirement.** [WF-NAME-004](../specification/APPLICATION_CONVENTIONS.md#wf-name-004)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-004)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-004` · `acceptance` · `L1`

**Given:** A valid resolve_issue path has its required resolveissue package name.

**When:** The compiler derives the graph ID from the conventional source path.

**Observe:** Package text and manifest ID are compared. The evidence is retained for evaluating WF-NAME-004 directly.

**Expect:** The ID uses the path's resolve-issue segment and never uses package spelling as an identity input.

<span id="wf-assert-name-005"></span>
## WF-ASSERT-NAME-005: WF-NAME-005

**Requirement.** [WF-NAME-005](../specification/APPLICATION_CONVENTIONS.md#wf-name-005)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-005)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-005` · `failure` · `L1`

**Given:** Application source uses default as a route key and system as a tool namespace.

**When:** Canonical names are reserved-word checked. The action is evaluated under the exact WF-NAME-005 rule.

**Observe:** Diagnostics identify each role and reserved word. The evidence is retained for evaluating WF-NAME-005 directly.

**Expect:** Neither declaration enters the definition model. The result preserves the safety boundary described by WF-NAME-005.

<span id="wf-assert-name-006"></span>
## WF-ASSERT-NAME-006: WF-NAME-006

**Requirement.** [WF-NAME-006](../specification/APPLICATION_CONVENTIONS.md#wf-name-006)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-006)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-006` · `failure` · `L1`

**Given:** Two source paths differ only by letter case.

**When:** Definitions are normalized using platform-independent case-fold collision checks.

**Observe:** Diagnostics and manifest output are compared on two supported operating systems.

**Expect:** Both systems emit the same collision error and no ambiguous definition.

<span id="wf-assert-name-007"></span>
## WF-ASSERT-NAME-007: WF-NAME-007

**Requirement.** [WF-NAME-007](../specification/APPLICATION_CONVENTIONS.md#wf-name-007)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-007)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-007` · `acceptance` · `L1`

**Given:** A graph ID and exported PascalCase handler ReceiveIssue in nodes.go agree.

**When:** The compiler derives node identities. The action is evaluated under the exact WF-NAME-007 rule.

**Observe:** The manifest node_id and source symbol are compared.

**Expect:** The exact graph-id#receive_issue identity is emitted. The result preserves the safety boundary described by WF-NAME-007.

<span id="wf-assert-name-008"></span>
## WF-ASSERT-NAME-008: WF-NAME-008

**Requirement.** [WF-NAME-008](../specification/APPLICATION_CONVENTIONS.md#wf-name-008)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-008)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-008` · `failure` · `L1`

**Given:** A node file suffix is load_customer but its handler is Loadcustomer.

**When:** The reversible spelling rule is applied. The action is evaluated under the exact WF-NAME-008 rule.

**Observe:** Expected and actual symbols are included in the diagnostic.

**Expect:** The mismatched handler is rejected rather than heuristically matched.

<span id="wf-assert-name-009"></span>
## WF-ASSERT-NAME-009: WF-NAME-009

**Requirement.** [WF-NAME-009](../specification/APPLICATION_CONVENTIONS.md#wf-name-009)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-009)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-009` · `acceptance` · `L1`

**Given:** An explicit graph declaration satisfies WF-NAME-009, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Edge IDs derive deterministically from source and destination node names in declaration order, with unique route_key values or default on router exits.

<span id="wf-assert-name-010"></span>
## WF-ASSERT-NAME-010: WF-NAME-010

**Requirement.** [WF-NAME-010](../specification/APPLICATION_CONVENTIONS.md#wf-name-010)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-010)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-010` · `failure` · `L1`

**Given:** Two declarations in one graph map to the same lower-snake canonical node name.

**When:** The definition symbol table is canonicalized. The action is evaluated under the exact WF-NAME-010 rule.

**Observe:** Both source locations and the colliding name are captured.

**Expect:** Compilation fails with no arbitrary winner. The result preserves the safety boundary described by WF-NAME-010.

<span id="wf-assert-name-011"></span>
## WF-ASSERT-NAME-011: WF-NAME-011

**Requirement.** [WF-NAME-011](../specification/APPLICATION_CONVENTIONS.md#wf-name-011)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-011)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-011` · `failure` · `L2`

**Given:** Persisted work names #create_issue and the current major contains only #open_issue without a migration.

**When:** The runtime validates definition compatibility for resume. The action is evaluated under the exact WF-NAME-011 rule.

**Observe:** Node lookup and migration records are inspected. The evidence is retained for evaluating WF-NAME-011 directly.

**Expect:** Resume fails safely rather than treating the renamed node as identical.

<span id="wf-assert-name-012"></span>
## WF-ASSERT-NAME-012: WF-NAME-012

**Requirement.** [WF-NAME-012](../specification/APPLICATION_CONVENTIONS.md#wf-name-012)  
**Guide.** [Application Layout](../../build/application-layout.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-name-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-name-012)  
**Case.** `WF-SCENARIO-EVIDENCE-NAME-012` · `acceptance` · `L1`

**Given:** Names contain underscores in graph, tool, and node positions.

**When:** Definition and node IDs are derived. The action is evaluated under the exact WF-NAME-012 rule.

**Observe:** Each segment conversion is asserted independently. The evidence is retained for evaluating WF-NAME-012 directly.

**Expect:** Definition segments use hyphens, the node suffix keeps underscores, and no override is consulted.

<span id="wf-assert-persist-001"></span>
## WF-ASSERT-PERSIST-001: WF-PERSIST-001

**Requirement.** [WF-PERSIST-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-001)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-001)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-001` · `acceptance` · `L1`

**Given:** A runtime implements L1 and does not implement the optional L2 profile.

**When:** An operator starts a run and inspects its advertised capabilities and active run metadata.

**Observe:** Both surfaces identify L1 and omit any L2 availability claim.

**Expect:** The runtime exposes its real durability level without implying stronger recovery guarantees.

<span id="wf-assert-persist-002"></span>
## WF-ASSERT-PERSIST-002: WF-PERSIST-002

**Requirement.** [WF-PERSIST-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-002)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-002)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-002` · `failure` · `L2`

**Given:** The store commits a run acceptance but the client connection disappears before its response arrives.

**When:** The client retries using the same idempotency identity.

**Observe:** The store finds one committed identity and one corresponding acceptance event.

**Expect:** The retry returns that identity; it neither creates a duplicate nor converts uncertainty into an ordinary rejection.

<span id="wf-assert-persist-003"></span>
## WF-ASSERT-PERSIST-003: WF-PERSIST-003

**Requirement.** [WF-PERSIST-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-003)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-003)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-003` · `failure` · `L2`

**Given:** One persisted state, event, operation, approval, or artifact record has an unsupported version, invalid schema value, or definition-pin mismatch.

**When:** The runtime validates each record before use. The action is evaluated under the exact WF-PERSIST-003 rule.

**Observe:** The diagnostic identifies the record class and exact version, schema, or pin defect.

**Expect:** No invalid record is interpreted, projected, authorized, returned, or used to schedule work.

<span id="wf-assert-persist-004"></span>
## WF-ASSERT-PERSIST-004: WF-PERSIST-004

**Requirement.** [WF-PERSIST-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-004)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-004)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-004` · `acceptance` · `L2`

**Given:** A write tool supports operation-ID reconciliation after an ambiguous transport failure.

**When:** Recovery finds the remote result and records it.

**Observe:** The operation outcome identifies reconciliation and the evidence used to establish the result.

**Expect:** The run becomes known without an exactly-once claim.

<span id="wf-assert-persist-005"></span>
## WF-ASSERT-PERSIST-005: WF-PERSIST-005

**Requirement.** [WF-PERSIST-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-005)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-005)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-005` · `failure` · `L1`

**Given:** An otherwise valid L1 application supplies a persistent path, storage secret, or external storage adapter.

**When:** Configuration and backend assembly validate the selected profile.

**Observe:** The storage value is rejected before any backend, registry work acceptance, or locator probe.

**Expect:** L1 retains only its fixed memory pair and cannot be configured into a weaker imitation of L2.

<span id="wf-assert-persist-006"></span>
## WF-ASSERT-PERSIST-006: WF-PERSIST-006

**Requirement.** [WF-PERSIST-006](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-006)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-006)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-006` · `failure` · `L1`

**Given:** An L1 process created a suspended run and an artifact before exiting.

**When:** A newly started process receives their identifiers. The action is evaluated under the exact WF-PERSIST-006 rule.

**Observe:** Neither identifier resolves in the new in-memory stores.

**Expect:** The runtime rejects resume and artifact retrieval instead of suggesting recovery is possible.

<span id="wf-assert-persist-007"></span>
## WF-ASSERT-PERSIST-007: WF-PERSIST-007

**Requirement.** [WF-PERSIST-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-007)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-007)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-007` · `acceptance` · `L1`

**Given:** A test provides recorded values for clock reads, UUIDv7 generation, model and tool outcomes, and scheduler choices.

**When:** The test is repeated in fresh processes. The action is evaluated under the exact WF-PERSIST-007 rule.

**Observe:** The same stable identifiers, transitions, attempts, and terminal projection appear each time.

**Expect:** No unrecorded nondeterminism changes the result. The result preserves the safety boundary described by WF-PERSIST-007.

<span id="wf-assert-persist-008"></span>
## WF-ASSERT-PERSIST-008: WF-PERSIST-008

**Requirement.** [WF-PERSIST-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-008)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-008)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-008` · `failure` · `L1`

**Given:** A non-test L1 launch omits the bare process flag or tries to replace it with a value, configuration field, or environment alias.

**When:** Startup validates the one permitted acknowledgement form. The action is evaluated under the exact WF-PERSIST-008 rule.

**Observe:** Every absent or aliased form fails before work; only the presence-only flag creates protected startup audit metadata.

**Expect:** No run is accepted without the exact flag, and the accepted acknowledgement neither changes the configuration digest nor widens capability.

<span id="wf-assert-persist-009"></span>
## WF-ASSERT-PERSIST-009: WF-PERSIST-009

**Requirement.** [WF-PERSIST-009](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-009)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-009)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-009` · `failure` · `L2`

**Given:** A SQLite database opens successfully but one required pragma is ineffective.

**When:** The integrated adapter performs its startup verification queries.

**Observe:** The reported effective value differs from the required value and names the pragma.

**Expect:** The scheduler remains disabled rather than operating with a weaker store.

<span id="wf-assert-persist-010"></span>
## WF-ASSERT-PERSIST-010: WF-PERSIST-010

**Requirement.** [WF-PERSIST-010](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-010)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-010)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-010` · `failure` · `L2`

**Given:** One process holds the verified exclusive ownership record for a local store.

**When:** A second process attempts normal startup or tries to approve, schedule, or mutate through read-only inspection.

**Observe:** Ownership acquisition and every read-only mutation fail before recovery, decision, or ready-work claims begin.

**Expect:** The second process can inspect records only; it cannot schedule, decide approvals, or mutate the active store.

<span id="wf-assert-persist-011"></span>
## WF-ASSERT-PERSIST-011: WF-PERSIST-011

**Requirement.** [WF-PERSIST-011](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-011)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-011)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-011` · `failure` · `L2`

**Given:** A former owner retains in-memory work tagged with an older owner epoch after a new owner acquires the store.

**When:** The former owner tries to commit that work.

**Observe:** The transaction predicate compares the stale epoch to the current durable epoch and affects no row.

**Expect:** The stale commit is rejected without changing events, projections, or ready work.

<span id="wf-assert-persist-012"></span>
## WF-ASSERT-PERSIST-012: WF-PERSIST-012

**Requirement.** [WF-PERSIST-012](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-012)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-012)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-012` · `failure` · `L2`

**Given:** A filesystem adapter's staging and final directories resolve to different volumes and it supplies no tested equivalent publication mechanism.

**When:** Storage startup validates artifact publication guarantees. The action is evaluated under the exact WF-PERSIST-012 rule.

**Observe:** The roots' resolved volume identities do not match.

**Expect:** The adapter is not opened for run work.

<span id="wf-assert-persist-013"></span>
## WF-ASSERT-PERSIST-013: WF-PERSIST-013

**Requirement.** [WF-PERSIST-013](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-013)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-013)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-013` · `failure` · `L2`

**Given:** A backup archive contains the main SQLite file and artifacts but omits WAL-consistent capture metadata or the verification manifest.

**When:** An operator verifies it before restore. The action is evaluated under the exact WF-PERSIST-013 rule.

**Observe:** The verifier cannot establish a complete database point or enumerate authenticated backup members.

**Expect:** The archive is rejected as an L2 backup.

<span id="wf-assert-persist-014"></span>
## WF-ASSERT-PERSIST-014: WF-PERSIST-014

**Requirement.** [WF-PERSIST-014](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-014)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-014)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-014` · `failure` · `L2`

**Given:** Deployment configuration requests multiple active schedulers against one logical store while claiming L2.

**When:** The runtime validates its advertised profile and deployment shape.

**Observe:** The requested coordination feature is identified as outside L2 evidence.

**Expect:** Startup refuses the L2 claim rather than silently behaving like an unproven distributed runtime.

<span id="wf-assert-persist-015"></span>
## WF-ASSERT-PERSIST-015: WF-PERSIST-015

**Requirement.** [WF-PERSIST-015](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-015)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-015)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-015` · `acceptance` · `L2`

**Given:** For each runtime entity class, an injected UUIDv7 source returns two ordered identifiers and the first accepting transaction rolls back.

**When:** A different logical entity of that class is accepted afterward.

**Observe:** Each value is UUIDv7, allocation precedes its transaction, and the later entity uses the second identifier.

**Expect:** No abandoned identity is ever reused for a different logical entity.

<span id="wf-assert-persist-016"></span>
## WF-ASSERT-PERSIST-016: WF-PERSIST-016

**Requirement.** [WF-PERSIST-016](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-016)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-016)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-016` · `failure` · `L2`

**Given:** The store already contains one record for every identity and caller-key scope named by the requirement.

**When:** Separate transactions attempt to duplicate each value in its protected scope.

**Observe:** Database constraints reject every same-scope duplicate without partial insertion and permit only a key in a distinct declared scope.

**Expect:** Every required durable identity and scoped idempotency key remains unambiguous.

<span id="wf-assert-persist-017"></span>
## WF-ASSERT-PERSIST-017: WF-PERSIST-017

**Requirement.** [WF-PERSIST-017](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-017)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-017)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-017)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-017` · `failure` · `L2`

**Given:** Valid records exist for every immutable ownership relation named by the logical model.

**When:** A write attempts to change each owner, key, kind, profile, tool, call, or recorded random bound.

**Observe:** Every mutation affects no row or violates a database constraint, and original bytes remain unchanged.

**Expect:** No execution evidence can be reassigned or reinterpreted after acceptance.

<span id="wf-assert-persist-018"></span>
## WF-ASSERT-PERSIST-018: WF-PERSIST-018

**Requirement.** [WF-PERSIST-018](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-018)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-018)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-018)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-018` · `acceptance` · `L2`

**Given:** A complete canonical journal includes ordinary, call, tool, model, retry, wait, and cross-restart node attempts while its materialized view is absent.

**When:** The projection builder validates attempt pairs and replays events in sequence order.

**Observe:** Every attempt has one matched pair with a stable node_attempt_id, and each counter and elapsed-time value follows its specified event rule.

**Expect:** Materialized status and counters rebuild exactly from paired node.started/node.completed, model.started, effect.started, and retry events across all parent and child executions.

<span id="wf-assert-persist-019"></span>
## WF-ASSERT-PERSIST-019: WF-PERSIST-019

**Requirement.** [WF-PERSIST-019](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-019)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-019)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-019)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-019` · `failure` · `L2`

**Given:** A state field is classified sensitive and is included in an event and checkpoint.

**When:** A scanner examines database pages, WAL content, backup members, and configuration files.

**Observe:** Only ciphertext or an authorized external reference appears, and key material is absent from the scanned store.

**Expect:** Possession of the persistence files alone does not reveal the field or its decryption secret.

<span id="wf-assert-persist-020"></span>
## WF-ASSERT-PERSIST-020: WF-PERSIST-020

**Requirement.** [WF-PERSIST-020](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-020)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-020)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-020)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-020` · `acceptance` · `L2`

**Given:** A local adapter publishes an artifact whose physical file has an adapter-chosen path.

**When:** The node stores the artifact reference in state and emits its journal record.

**Observe:** Both records contain the stable tuple and digest but no absolute or relative backend path.

**Expect:** Changing adapter layout does not change workflow-visible artifact identity.

<span id="wf-assert-persist-021"></span>
## WF-ASSERT-PERSIST-021: WF-PERSIST-021

**Requirement.** [WF-PERSIST-021](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-021)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-021)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-021)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-021` · `failure` · `L2`

**Given:** A node completion needs an event, projection update, checkpoint, and successor ready-work row.

**When:** The database reports an error between those statements.

**Observe:** The enclosing SQLite transaction rolls back every statement.

**Expect:** Readers cannot observe a partially applied logical commit.

<span id="wf-assert-persist-022"></span>
## WF-ASSERT-PERSIST-022: WF-PERSIST-022

**Requirement.** [WF-PERSIST-022](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-022)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-022)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-022)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-022` · `acceptance` · `L2`

**Given:** A run has a durable head sequence of 40 and no later event.

**When:** One append transaction rolls back and the following append commits.

**Observe:** The durable head and committed event both advance directly from 40 to 41.

**Expect:** Rollback exposes neither a head change nor a journal gap.

<span id="wf-assert-persist-023"></span>
## WF-ASSERT-PERSIST-023: WF-PERSIST-023

**Requirement.** [WF-PERSIST-023](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-023)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-023)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-023)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-023` · `failure` · `L2`

**Given:** A worker computed a result from a recorded run version and pinned definition while durable metadata changed before commit.

**When:** Its commit transaction evaluates all recorded predicates. The action is evaluated under the exact WF-PERSIST-023 rule.

**Observe:** At least one compare-and-swap predicate fails and the store classifies the mismatch precisely.

**Expect:** No stale result is appended or projected. The result preserves the safety boundary described by WF-PERSIST-023.

<span id="wf-assert-persist-024"></span>
## WF-ASSERT-PERSIST-024: WF-PERSIST-024

**Requirement.** [WF-PERSIST-024](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-024)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-024)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-024)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-024` · `failure` · `L2`

**Given:** A test serializer pauses before returning canonical event and checkpoint bytes.

**When:** Another connection inspects lock state and a network trap monitors the later commit callback.

**Observe:** No write transaction exists during serialization and no external call occurs once the transaction begins.

**Expect:** Only prepared bounded metadata statements execute inside the commit.

<span id="wf-assert-persist-025"></span>
## WF-ASSERT-PERSIST-025: WF-PERSIST-025

**Requirement.** [WF-PERSIST-025](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-025)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-025)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-025)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-025` · `acceptance` · `L2`

**Given:** A terminal tool-node logical commit requires effect.completed, node.completed, and checkpoint.committed and the current head is 72.

**When:** Its metadata transaction commits successfully. The action is evaluated under the exact WF-PERSIST-025 rule.

**Observe:** The journal contains those types in prescribed order at exactly 73, 74, and 75.

**Expect:** No unrelated event interleaves and no partial ordered set is visible.

<span id="wf-assert-persist-026"></span>
## WF-ASSERT-PERSIST-026: WF-PERSIST-026

**Requirement.** [WF-PERSIST-026](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-026)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-026)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-026)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-026` · `failure` · `L2`

**Given:** Principal Alice already started a run with key `triage-42` and a recorded canonical input digest.

**When:** Alice repeats the request first identically and then with a different input digest.

**Observe:** The identical request resolves to the original IDs; the changed request reports the recorded-versus-requested digest conflict.

**Expect:** The key cannot silently alias two logical runs.

<span id="wf-assert-persist-027"></span>
## WF-ASSERT-PERSIST-027: WF-PERSIST-027

**Requirement.** [WF-PERSIST-027](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-027)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-027)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-027)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-027` · `acceptance` · `L2`

**Given:** Two StartRun requests encounter faults on opposite sides of the durable commit boundary.

**When:** The client examines the first response and retries the second with its stable key.

**Observe:** The rolled-back request exposes no accepted identity; the committed request has exactly one durable acceptance recovered by retry.

**Expect:** Client-visible identity follows durable acceptance rather than transient response delivery.

<span id="wf-assert-persist-028"></span>
## WF-ASSERT-PERSIST-028: WF-PERSIST-028

**Requirement.** [WF-PERSIST-028](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-028)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-028)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-028)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-028` · `failure` · `L2`

**Given:** A decision node has computed the `create` edge but its logical completion transaction is not committed.

**When:** A concurrent claimant asks for ready work. The action is evaluated under the exact WF-PERSIST-028 rule.

**Observe:** No successor row satisfying claim predicates exists until the full commit completes.

**Expect:** A successor never runs from a partially persisted predecessor decision.

<span id="wf-assert-persist-029"></span>
## WF-ASSERT-PERSIST-029: WF-PERSIST-029

**Requirement.** [WF-PERSIST-029](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-029)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-029)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-029)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-029` · `failure` · `L2`

**Given:** A node handler produced a prepared result and its first metadata commit encounters a transactional conflict.

**When:** The runtime checks whether the same attempt is still current.

**Observe:** It either retries the prepared metadata result or discards it as stale, without invoking the handler again.

**Expect:** Database conflict handling cannot duplicate user code execution.

<span id="wf-assert-persist-030"></span>
## WF-ASSERT-PERSIST-030: WF-PERSIST-030

**Requirement.** [WF-PERSIST-030](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-030)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-030)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-030)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-030` · `acceptance` · `L2`

**Given:** Attempt 1 for a node invocation has a terminal outcome and its durable evidence is complete.

**When:** Policy authorizes another handler execution for the same invocation.

**Observe:** A new attempt numbered 2 is created and attempt 1's fields remain byte-identical.

**Expect:** Attempt history is append-only and contiguous. The result preserves the safety boundary described by WF-PERSIST-030.

<span id="wf-assert-persist-031"></span>
## WF-ASSERT-PERSIST-031: WF-PERSIST-031

**Requirement.** [WF-PERSIST-031](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-031)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-031)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-031)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-031` · `acceptance` · `L2`

**Given:** A graph performs a retry-safe read whose sibling delays the join and a non-replay-safe approved write.

**When:** The runtime records each recovery-relevant transition. The action is evaluated under the exact WF-PERSIST-031 rule.

**Observe:** A post-effect checkpoint preserves the read result before the join, and checkpoints also cover mutation intent, approval wait, terminal mutation result, and successor-ready commit.

**Expect:** The read may skip only an extra pre-call checkpoint; no terminal effect result or required mutation/frontier boundary is omitted.

<span id="wf-assert-persist-032"></span>
## WF-ASSERT-PERSIST-032: WF-PERSIST-032

**Requirement.** [WF-PERSIST-032](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-032)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-032)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-032)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-032` · `failure` · `L2`

**Given:** Separate otherwise-valid checkpoints each violate one graph-state, contract/digest, frontier/result, uniqueness, ready-work, or call-path invariant.

**When:** Validation recomputes state and snapshot digests and cross-checks every continuation record.

**Observe:** Each mutation is tied to its exact graph instance, attempt, structural key, input state, branch result, or invocation coordinate.

**Expect:** Every malformed checkpoint is unusable for recovery; no missing or mismatched continuation fact is guessed.

<span id="wf-assert-persist-033"></span>
## WF-ASSERT-PERSIST-033: WF-PERSIST-033

**Requirement.** [WF-PERSIST-033](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-033)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-033)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-033)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-033` · `failure` · `L2`

**Given:** A checkpoint records `after_sequence=20` and the digest of events 1 through 20.

**When:** One earlier event is changed and recovery recomputes the prefix digest.

**Observe:** The recomputed digest differs even though event 20 still exists.

**Expect:** Recovery rejects the checkpoint rather than attaching it to altered history.

<span id="wf-assert-persist-034"></span>
## WF-ASSERT-PERSIST-034: WF-PERSIST-034

**Requirement.** [WF-PERSIST-034](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-034)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-034)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-034)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-034` · `failure` · `L2`

**Given:** A node boundary needs checkpoint metadata, its checkpoint.committed event, and one successor ready-work row.

**When:** The final insertion fails before the transaction commits.

**Observe:** Readers see the previous event head and checkpoint set, with no new ready work.

**Expect:** No checkpoint or successor can refer to an uncommitted boundary.

<span id="wf-assert-persist-035"></span>
## WF-ASSERT-PERSIST-035: WF-PERSIST-035

**Requirement.** [WF-PERSIST-035](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-035)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-035)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-035)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-035` · `acceptance` · `L2`

**Given:** A run has a verified newer checkpoint and its older checkpoint is referenced by an active recovery, export, or retention hold.

**When:** Compaction runs before and after every reference is released.

**Observe:** The old checkpoint survives while referenced and becomes eligible only afterward; all events needed by the active run remain readable.

**Expect:** Compaction preserves every live checkpoint dependency and the event history required for active recovery.

<span id="wf-assert-persist-036"></span>
## WF-ASSERT-PERSIST-036: WF-PERSIST-036

**Requirement.** [WF-PERSIST-036](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-036)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-036)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-036)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-036` · `failure` · `L2`

**Given:** A handler attempts to place a live runtime client in persisted state.

**When:** The runtime validates and canonicalizes the next checkpoint.

**Observe:** The value has no declared contract representation and is rejected without inspecting or persisting its internals.

**Expect:** Resume never depends on process-local execution objects. The result preserves the safety boundary described by WF-PERSIST-036.

<span id="wf-assert-persist-037"></span>
## WF-ASSERT-PERSIST-037: WF-PERSIST-037

**Requirement.** [WF-PERSIST-037](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-037)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-037)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-037)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-037` · `failure` · `L2`

**Given:** An artifact writer has created and partially written a new staging file.

**When:** The process dies before flush, close, digest, and size calculation finish.

**Observe:** Only an unreachable staging object may remain and no public metadata references it.

**Expect:** Partial bytes never become a committed artifact. The result preserves the safety boundary described by WF-PERSIST-037.

<span id="wf-assert-persist-038"></span>
## WF-ASSERT-PERSIST-038: WF-PERSIST-038

**Requirement.** [WF-PERSIST-038](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-038)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-038)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-038)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-038` · `failure` · `L2`

**Given:** A final content-addressed location already contains verified bytes.

**When:** A publication attempts to create that location with nonmatching staged bytes.

**Observe:** The create-new or conditional-write primitive refuses replacement. The evidence is retained for evaluating WF-PERSIST-038 directly.

**Expect:** Committed content-addressed bytes are never overwritten. The result preserves the safety boundary described by WF-PERSIST-038.

<span id="wf-assert-persist-039"></span>
## WF-ASSERT-PERSIST-039: WF-PERSIST-039

**Requirement.** [WF-PERSIST-039](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-039)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-039)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-039)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-039` · `acceptance` · `L2`

**Given:** Final artifact bytes have been published and verified, but no workflow state links them yet.

**When:** The artifact metadata transaction commits and the process dies before the node's later link commit.

**Observe:** One artifact record and one artifact-committed event survive; no state contains a missing reference.

**Expect:** Recovery sees a valid unlinked artifact that garbage collection can reason about.

<span id="wf-assert-persist-041"></span>
## WF-ASSERT-PERSIST-041: WF-PERSIST-041

**Requirement.** [WF-PERSIST-041](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-041)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-041)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-041)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-041` · `failure` · `L2`

**Given:** Metadata records an artifact size and digest but its backend bytes have been altered.

**When:** An authorized reader asks the adapter for the artifact.

**Observe:** The adapter's calculated size or digest differs, it withholds bytes, and the runtime emits a dependency alert.

**Expect:** Corrupt content cannot be consumed as a valid artifact.

<span id="wf-assert-persist-042"></span>
## WF-ASSERT-PERSIST-042: WF-PERSIST-042

**Requirement.** [WF-PERSIST-042](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-042)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-042)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-042)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-042` · `acceptance` · `L2`

**Given:** Artifact version 1 has committed bytes and a stable digest.

**When:** A producer publishes revised content for the same logical purpose.

**Observe:** The revision has a new digest and version while reads of version 1 retain their original meaning.

**Expect:** No update mutates bytes behind an existing reference.

<span id="wf-assert-persist-043"></span>
## WF-ASSERT-PERSIST-043: WF-PERSIST-043

**Requirement.** [WF-PERSIST-043](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-043)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-043)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-043)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-043` · `acceptance` · `L2`

**Given:** The runtime owns a local store, has one bounded metadata commit underway, and has additional ready work.

**When:** Graceful shutdown begins. The action is evaluated under the exact WF-PERSIST-043 rule.

**Observe:** No new run or claim is accepted, the active commit reaches a durable boundary, unfinished work is recoverable, and owner release is the final storage action.

**Expect:** A successor process can recover without overlap or lost accepted work.

<span id="wf-assert-persist-044"></span>
## WF-ASSERT-PERSIST-044: WF-PERSIST-044

**Requirement.** [WF-PERSIST-044](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-044)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-044)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-044)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-044` · `failure` · `L2`

**Given:** A mutation request has persisted intent and remains externally in flight when the finite shutdown deadline expires.

**When:** The runtime cancels local execution and later recovers the run.

**Observe:** Recovery uses the operation ID and replay-safety metadata to reconcile or preserve ambiguity.

**Expect:** Deadline expiry does not turn an uncertain remote mutation into a retryable ordinary failure.

<span id="wf-assert-persist-045"></span>
## WF-ASSERT-PERSIST-045: WF-PERSIST-045

**Requirement.** [WF-PERSIST-045](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-045)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-045)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-045)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-045` · `acceptance` · `L2`

**Given:** A running run has unclaimed ready work and a pending approval but no completed cancellation.

**When:** The same authorized cancellation request is submitted twice.

**Observe:** One transaction records the cancellation and updates all cancellable records; the replay returns that durable result.

**Expect:** No unstarted item remains claimable and duplicate cancellation changes nothing.

<span id="wf-assert-persist-046"></span>
## WF-ASSERT-PERSIST-046: WF-PERSIST-046

**Requirement.** [WF-PERSIST-046](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-046)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-046)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-046)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-046` · `acceptance` · `L2`

**Given:** A cancellation commits while an accepted mutation may already be executing remotely and later promised workflow work remains incomplete.

**When:** Authoritative evidence later proves the mutation completed. The action is evaluated under the exact WF-PERSIST-046 rule.

**Observe:** The journal appends the late known outcome and the projection accounts for its consequence.

**Expect:** The final status reflects the known completed effect plus incomplete promises and never implies that cancellation rolled the effect back.

<span id="wf-assert-persist-051"></span>
## WF-ASSERT-PERSIST-051: WF-PERSIST-051

**Requirement.** [WF-PERSIST-051](../specification/PERSISTENCE_AND_RECOVERY.md#wf-persist-051)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-persist-051)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-persist-051)  
**Case.** `WF-SCENARIO-EVIDENCE-PERSIST-051` · `failure` · `L2`

**Given:** A caller knows a valid public artifact ID and version but lacks permission to read its run.

**When:** The caller requests artifact content. The action is evaluated under the exact WF-PERSIST-051 rule.

**Observe:** Authorization fails before the storage adapter receives or resolves the private locator.

**Expect:** Neither bytes nor backend location information crosses the authorization boundary.

<span id="wf-assert-profile-001"></span>
## WF-ASSERT-PROFILE-001: WF-PROFILE-001

**Requirement.** [WF-PROFILE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-001)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-profile-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-profile-001)  
**Case.** `WF-SCENARIO-EVIDENCE-PROFILE-001` · `acceptance` · `L1`

**Given:** An L1 runtime uses the built-in memory metadata and artifact backends with no storage configuration.

**When:** A run records progress and the hosting process is terminated and restarted.

**Observe:** The original process exposed normal events and artifact references, while the new process has no persistent run or bytes.

**Expect:** The runtime makes no restart-recovery claim and rejects resume or prior-artifact access.

<span id="wf-assert-profile-002"></span>
## WF-ASSERT-PROFILE-002: WF-PROFILE-002

**Requirement.** [WF-PROFILE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-002)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-profile-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-profile-002)  
**Case.** `WF-SCENARIO-EVIDENCE-PROFILE-002` · `acceptance` · `L2`

**Given:** A nonterminal run has a verified checkpoint and gap-free event prefix in the configured L2 stores.

**When:** The first process exits and a single new runtime performs startup recovery.

**Observe:** The recovered projection retains completed work, pending approval, operation identity, counters, and exact ready work.

**Expect:** Recovery continues without rerunning any effect already known to be complete.

<span id="wf-assert-profile-003"></span>
## WF-ASSERT-PROFILE-003: WF-PROFILE-003

**Requirement.** [WF-PROFILE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-003)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-profile-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-profile-003)  
**Case.** `WF-SCENARIO-EVIDENCE-PROFILE-003` · `acceptance` · `L2`

**Given:** The deployment selects the integrated SQLite and filesystem pair.

**When:** Startup verifies write-ahead-log settings and the release runs the L2 fault matrix.

**Observe:** The evidence names the exact adapter versions, operating system, filesystem class, and passing crash cases.

**Expect:** The deployment may advertise L2 only for the tested pair and topology.

<span id="wf-assert-profile-004"></span>
## WF-ASSERT-PROFILE-004: WF-PROFILE-004

**Requirement.** [WF-PROFILE-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-004)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-profile-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-profile-004)  
**Case.** `WF-SCENARIO-EVIDENCE-PROFILE-004` · `failure` · `L2`

**Given:** A capability statement requests multi-active distributed scheduling as supported.

**When:** Release conformance evaluates the 0.1 profile and its evidence set.

**Observe:** No distributed lease, fencing, durable queue, rolling-run migration, or multi-worker fault record is available.

**Expect:** The claim is rejected rather than weakened into an untested promise.

<span id="wf-assert-profile-005"></span>
## WF-ASSERT-PROFILE-005: WF-PROFILE-005

**Requirement.** [WF-PROFILE-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-profile-005)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-profile-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-profile-005)  
**Case.** `WF-SCENARIO-EVIDENCE-PROFILE-005` · `failure` · `L1`

**Given:** Configuration contains a durability value outside the supported L1 and L2 set.

**When:** The runtime validates configuration and prepares build information.

**Observe:** No scheduler, adapter, model, or run is started.

**Expect:** Startup fails with a stable unsupported-profile error; supported runs repeat their actual profile.

<span id="wf-assert-recovery-001"></span>
## WF-ASSERT-RECOVERY-001: WF-RECOVERY-001

**Requirement.** [WF-RECOVERY-001](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-001)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-001)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-001` · `acceptance` · `L2`

**Given:** The store contains several nonterminal runs after an unclean shutdown.

**When:** A new owner acquires the store and performs startup recovery.

**Observe:** Every run receives a completed recovery action or explicit suspended/failed status before scheduler enablement.

**Expect:** No orphaned ready item is claimed early. The result preserves the safety boundary described by WF-RECOVERY-001.

<span id="wf-assert-recovery-002"></span>
## WF-ASSERT-RECOVERY-002: WF-RECOVERY-002

**Requirement.** [WF-RECOVERY-002](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-002)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-002)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-002` · `failure` · `L2`

**Given:** A materialized ready queue contains an entry not justified by checkpoint state, later events, or definition pins.

**When:** Recovery validates scheduler continuation data. The action is evaluated under the exact WF-RECOVERY-002 rule.

**Observe:** Structural key, input digest, or node identity comparison fails.

**Expect:** The row is not claimed and the run follows the corruption/conflict path.

<span id="wf-assert-recovery-003"></span>
## WF-ASSERT-RECOVERY-003: WF-RECOVERY-003

**Requirement.** [WF-RECOVERY-003](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-003)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-003)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-003` · `acceptance` · `L2`

**Given:** The latest checkpoint fails digest validation, but an older one and every required subsequent event are intact.

**When:** Recovery replays from the older checkpoint in isolation.

**Observe:** Replay reproduces a valid projection and the newest checkpoint is quarantined and reported.

**Expect:** Recovery may continue from the verified combination without hiding corruption.

<span id="wf-assert-recovery-004"></span>
## WF-ASSERT-RECOVERY-004: WF-RECOVERY-004

**Requirement.** [WF-RECOVERY-004](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-004)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-004)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-004` · `failure` · `L2`

**Given:** No checkpoint/history combination passes verification for a nonterminal run.

**When:** Recovery classifies whether an external effect remains in doubt.

**Observe:** The no-effect case has dependency evidence; the in-doubt case lists the unknown operation.

**Expect:** The runtime never reports a false ordinary failure for uncertain external work.

<span id="wf-assert-recovery-005"></span>
## WF-ASSERT-RECOVERY-005: WF-RECOVERY-005

**Requirement.** [WF-RECOVERY-005](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-005)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-005)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-005` · `acceptance` · `L2`

**Given:** A checkpoint retains completed branch results that their successor has not consumed.

**When:** Recovery rebuilds the frontier and join work. The action is evaluated under the exact WF-RECOVERY-005 rule.

**Observe:** The retained results feed the join and completed handler, model, and effect call counts do not increase.

**Expect:** Only unproven work becomes ready. The result preserves the safety boundary described by WF-RECOVERY-005.

<span id="wf-assert-recovery-006"></span>
## WF-ASSERT-RECOVERY-006: WF-RECOVERY-006

**Requirement.** [WF-RECOVERY-006](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-006)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-006)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-006` · `acceptance` · `L2`

**Given:** Startup recovery discovers work and one action cannot complete.

**When:** The recovery pass runs under the current owner epoch.

**Observe:** Correlated start and completion facts include a UUIDv7 identity, epoch, action counts, and failure details.

**Expect:** Operators can distinguish and audit that incomplete pass.

<span id="wf-assert-recovery-007"></span>
## WF-ASSERT-RECOVERY-007: WF-RECOVERY-007

**Requirement.** [WF-RECOVERY-007](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-007)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-007)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-007` · `acceptance` · `L2`

**Given:** A first recovery pass has already classified terminal operations and rebuilt continuation state.

**When:** A second pass runs without new durable input.

**Observe:** Projection and planned adapter actions are unchanged except supplied recovery event identities.

**Expect:** No business action or approval is duplicated. The result preserves the safety boundary described by WF-RECOVERY-007.

<span id="wf-assert-recovery-008"></span>
## WF-ASSERT-RECOVERY-008: WF-RECOVERY-008

**Requirement.** [WF-RECOVERY-008](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-008)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-008)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-008` · `failure` · `L2`

**Given:** A saved run's acceptance pins differ from the installed runtime in one required digest or identity.

**When:** Default pinned resume validates compatibility. The action is evaluated under the exact WF-RECOVERY-008 rule.

**Observe:** The exact mismatch is reported before state decoding or work scheduling.

**Expect:** Automatic resume is blocked as incompatible_definition. The result preserves the safety boundary described by WF-RECOVERY-008.

<span id="wf-assert-recovery-009"></span>
## WF-ASSERT-RECOVERY-009: WF-RECOVERY-009

**Requirement.** [WF-RECOVERY-009](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-009)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-009)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-009` · `acceptance` · `L2`

**Given:** An L2 run is pinned to one definition and the installed definition differs.

**When:** Recovery checks exact pins before any continuation work starts.

**Observe:** Structural similarity is ignored, and an accepted migration is a separate explicit operation.

**Expect:** Ordinary resume fails until migration creates records bound to the new pins.

<span id="wf-assert-recovery-010"></span>
## WF-ASSERT-RECOVERY-010: WF-RECOVERY-010

**Requirement.** [WF-RECOVERY-010](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-010)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-010)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-010` · `failure` · `L2`

**Given:** A registry contains the requested definition ID but not its recorded digest.

**When:** Recovery resolves the pinned generated definition. The action is evaluated under the exact WF-RECOVERY-010 rule.

**Observe:** Identity lookup succeeds but digest lookup does not.

**Expect:** The run is not scheduled under the changed definition.

<span id="wf-assert-recovery-011"></span>
## WF-ASSERT-RECOVERY-011: WF-RECOVERY-011

**Requirement.** [WF-RECOVERY-011](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-011)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-011)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-011` · `failure` · `L2`

**Given:** Neither the pinned build nor an accepted migration is installed.

**When:** Recovery reaches the compatibility gate. The action is evaluated under the exact WF-RECOVERY-011 rule.

**Observe:** The run retains its ID, state, events, and counters under suspended status.

**Expect:** No new run is created from input; operators may install, migrate, or terminate explicitly.

<span id="wf-assert-recovery-012"></span>
## WF-ASSERT-RECOVERY-012: WF-RECOVERY-012

**Requirement.** [WF-RECOVERY-012](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-012)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-012)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-012` · `acceptance` · `L2`

**Given:** A run has persisted absolute deadlines and partially consumed budgets before an approval wait, suspension, and process downtime.

**When:** Trusted time advances and recovery reconstructs limits. The action is evaluated under the exact WF-RECOVERY-012 rule.

**Observe:** Elapsed approval-wait, suspension, and downtime all count, and each counter resumes from its stored value without a reset.

**Expect:** Recovery cannot grant extra execution capacity. The result preserves the safety boundary described by WF-RECOVERY-012.

<span id="wf-assert-recovery-013"></span>
## WF-ASSERT-RECOVERY-013: WF-RECOVERY-013

**Requirement.** [WF-RECOVERY-013](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-013)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-013)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-013` · `acceptance` · `L2`

**Given:** A never-auto-retry operation is started with no terminal outcome.

**When:** Recovery classifies it as in doubt. The action is evaluated under the exact WF-RECOVERY-013 rule.

**Observe:** The operation transitions directly to unknown without another effect attempt.

**Expect:** The runtime preserves uncertainty immediately. The result preserves the safety boundary described by WF-RECOVERY-013.

<span id="wf-assert-recovery-014"></span>
## WF-ASSERT-RECOVERY-014: WF-RECOVERY-014

**Requirement.** [WF-RECOVERY-014](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-014)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-014)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-014)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-014` · `acceptance` · `L2`

**Given:** An in-doubt operation supports idempotency or reconciliation and still has time and budget.

**When:** Recovery attempts safe resolution until a bound is exhausted.

**Observe:** The run stays suspended during attempts and records each consumed budget unit.

**Expect:** Exhaustion produces unknown rather than ordinary dependency failure.

<span id="wf-assert-recovery-015"></span>
## WF-ASSERT-RECOVERY-015: WF-RECOVERY-015

**Requirement.** [WF-RECOVERY-015](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-015)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-015)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-015)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-015` · `acceptance` · `L2`

**Given:** Recovery has one or more unknown operations and may also have completed promised work.

**When:** It derives the terminal run projection. The action is evaluated under the exact WF-RECOVERY-015 rule.

**Observe:** The projection distinguishes pure uncertainty from known completed work plus incomplete promises and lists unknown operation IDs.

**Expect:** Neither case is mislabeled succeeded or ordinarily failed.

<span id="wf-assert-recovery-016"></span>
## WF-ASSERT-RECOVERY-016: WF-RECOVERY-016

**Requirement.** [WF-RECOVERY-016](../specification/PERSISTENCE_AND_RECOVERY.md#wf-recovery-016)  
**Guide.** [Persistence, Checkpoints, and Recovery](../../operate/recovery.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-recovery-016)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-recovery-016)  
**Case.** `WF-SCENARIO-EVIDENCE-RECOVERY-016` · `failure` · `L2`

**Given:** An operator can inspect an unknown external operation but has no future resolution schema or evidence-bearing capability.

**When:** The operator attempts to force success. The action is evaluated under the exact WF-RECOVERY-016 rule.

**Observe:** No mutable status shortcut or replacement event exists in the 0.1 API.

**Expect:** The unknown outcome remains immutable until a future authenticated evidence protocol is specified.

<span id="wf-assert-schedule-001"></span>
## WF-ASSERT-SCHEDULE-001: WF-SCHEDULE-001

**Requirement.** [WF-SCHEDULE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-001)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-001)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-001` · `acceptance` · `L1`

**Given:** Two runs receive identical inputs and outcomes but opposite branch completion timing.

**When:** The scheduler folds ready work and commits using logical order.

**Observe:** Both histories choose the same edges and logical commit sequence.

**Expect:** Canonical scheduling decisions match despite wall-clock timing differences.

<span id="wf-assert-schedule-002"></span>
## WF-ASSERT-SCHEDULE-002: WF-SCHEDULE-002

**Requirement.** [WF-SCHEDULE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-002)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-002)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-002` · `failure` · `L1`

**Given:** Two loop children receive schedule keys that omit their invocation paths.

**When:** The ready queue compares structural coordinates for deterministic ordering.

**Observe:** Both children collapse to the same graph call and topology position.

**Expect:** Every node attempt and ready-work record carries a deterministic structural schedule key compared lexicographically without UUID or wall-clock ordering.

<span id="wf-assert-schedule-003"></span>
## WF-ASSERT-SCHEDULE-003: WF-SCHEDULE-003

**Requirement.** [WF-SCHEDULE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-003)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-003)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-003` · `acceptance` · `L1`

**Given:** Two simultaneously ready read branches complete in reverse logical order.

**When:** The scheduler serializes their result commits at the shared ready boundary.

**Observe:** The lower structural schedule key commits before its faster sibling.

**Expect:** Journal order follows logical readiness rather than completion timing.

<span id="wf-assert-schedule-004"></span>
## WF-ASSERT-SCHEDULE-004: WF-SCHEDULE-004

**Requirement.** [WF-SCHEDULE-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-004)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-004)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-004` · `failure` · `L2`

**Given:** A source node finishes but its checkpoint transaction fails.

**When:** The scheduler considers traversing the outgoing succeeded edge.

**Observe:** No durable source outcome exists to justify graph advancement.

**Expect:** The edge remains untraversed and no successor is scheduled.

<span id="wf-assert-schedule-005"></span>
## WF-ASSERT-SCHEDULE-005: WF-SCHEDULE-005

**Requirement.** [WF-SCHEDULE-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-005)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-005)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-005` · `failure` · `L1`

**Given:** One parallel branch succeeds while another remains running.

**When:** The scheduler evaluates readiness of their join node.

**Observe:** A non-cancelled branch has not reached any terminal branch outcome.

**Expect:** The join remains blocked until the remaining branch settles.

<span id="wf-assert-schedule-006"></span>
## WF-ASSERT-SCHEDULE-006: WF-SCHEDULE-006

**Requirement.** [WF-SCHEDULE-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-006)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-006)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-006` · `failure` · `L2`

**Given:** An external write confirms completion after its run receives cancellation.

**When:** The runtime incorporates the late provider result into durable history.

**Observe:** The effect is known to have completed despite stopped future scheduling.

**Expect:** The completion remains recorded and is not rewritten as cancelled.

<span id="wf-assert-schedule-007"></span>
## WF-ASSERT-SCHEDULE-007: WF-SCHEDULE-007

**Requirement.** [WF-SCHEDULE-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-007)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-007)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-007` · `acceptance` · `L1`

**Given:** Two equal-priority runs each have four ready nodes and concurrency two.

**When:** The integrated scheduler repeatedly assigns available worker slots.

**Observe:** Neither run exceeds two active slots and turns alternate across runs.

**Expect:** Both runs make progress without one monopolizing the worker pool.

<span id="wf-assert-schedule-008"></span>
## WF-ASSERT-SCHEDULE-008: WF-SCHEDULE-008

**Requirement.** [WF-SCHEDULE-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-008)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-008)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-008` · `failure` · `L2`

**Given:** The system wall clock moves backward during active execution.

**When:** The scheduler evaluates the in-process deadline and later persists recovery state.

**Observe:** Monotonic elapsed time advances while UTC wall time changes discontinuously.

**Expect:** Active duration remains correct and persisted state retains a UTC deadline.

<span id="wf-assert-schedule-009"></span>
## WF-ASSERT-SCHEDULE-009: WF-SCHEDULE-009

**Requirement.** [WF-SCHEDULE-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-schedule-009)  
**Guide.** [The Life of a Run](../../learn/lifecycle.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-schedule-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-schedule-009)  
**Case.** `WF-SCENARIO-EVIDENCE-SCHEDULE-009` · `failure` · `L1`

**Given:** An explicit graph declaration satisfies WF-SCHEDULE-009, with one relevant constraint changed in a negative vector.

**When:** The proposed compiler and manifest loader validate the declaration.

**Observe:** The diagnostic identifies the violated constraint and prevents dispatch.

**Expect:** Execution stays strictly sequential outside explicit Parallel and Collection regions, and no handler, model, tool, or config introduces undeclared concurrency.

<span id="wf-assert-security-001"></span>
## WF-ASSERT-SECURITY-001: WF-SECURITY-001

**Requirement.** [WF-SECURITY-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-001)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-security-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-security-001)  
**Case.** `WF-SCENARIO-EVIDENCE-SECURITY-001` · `failure` · `L1`

**Given:** A grant matches principal and tool but omits the requested environment dimension.

**When:** Authorization evaluates a production write before the effect begins.

**Observe:** The closed grant does not exactly match every required decision field.

**Expect:** Authorization denies the operation with no wildcard fallback.

<span id="wf-assert-security-002"></span>
## WF-ASSERT-SECURITY-002: WF-SECURITY-002

**Requirement.** [WF-SECURITY-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-002)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-security-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-security-002)  
**Case.** `WF-SCENARIO-EVIDENCE-SECURITY-002` · `failure` · `L1`

**Given:** Policy storage is unavailable when a write authorization is requested.

**When:** The runtime attempts to resolve the current validated policy and digest.

**Observe:** No trustworthy policy information is available for a closed decision.

**Expect:** The write is denied and no permissive default is applied.

<span id="wf-assert-security-003"></span>
## WF-ASSERT-SECURITY-003: WF-SECURITY-003

**Requirement.** [WF-SECURITY-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-003)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-security-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-security-003)  
**Case.** `WF-SCENARIO-EVIDENCE-SECURITY-003` · `failure` · `L1`

**Given:** An allowed authorization event sets matched grant rule ID to null.

**When:** The event discriminator validates the allowed decision payload.

**Observe:** The record claims permission without identifying any grant that matched.

**Expect:** The event is rejected as an invalid authorization audit fact.

<span id="wf-assert-security-004"></span>
## WF-ASSERT-SECURITY-004: WF-SECURITY-004

**Requirement.** [WF-SECURITY-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-004)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-security-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-security-004)  
**Case.** `WF-SCENARIO-EVIDENCE-SECURITY-004` · `failure` · `L1`

**Given:** A tool result includes a resolved provider API key in a diagnostic field.

**When:** The result reaches the tool contract and observation boundary.

**Observe:** Resolved secret material is present in an ordinary application value.

**Expect:** The boundary rejects the result without publishing, persisting, logging, or repeating the key.

<span id="wf-assert-security-005"></span>
## WF-ASSERT-SECURITY-005: WF-SECURITY-005

**Requirement.** [WF-SECURITY-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-005)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-security-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-security-005)  
**Case.** `WF-SCENARIO-EVIDENCE-SECURITY-005` · `failure` · `L2`

**Given:** A logger persists raw effect arguments before a background redaction pass.

**When:** Security validation observes the first persistence and transport boundary.

**Observe:** Sensitive bytes become available before any redaction is applied.

**Expect:** The logging path fails security conformance despite later deletion.

<span id="wf-assert-security-006"></span>
## WF-ASSERT-SECURITY-006: WF-SECURITY-006

**Requirement.** [WF-SECURITY-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-006)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-security-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-security-006)  
**Case.** `WF-SCENARIO-EVIDENCE-SECURITY-006` · `failure` · `L1`

**Given:** A valid approval exists but current policy denies the concrete write operation.

**When:** The runtime reauthorizes immediately before starting the effect.

**Observe:** Approval passes while the independent policy decision is denied.

**Expect:** The effect does not start and authorization denial is recorded.

<span id="wf-assert-security-007"></span>
## WF-ASSERT-SECURITY-007: WF-SECURITY-007

**Requirement.** [WF-SECURITY-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-007)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-security-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-security-007)  
**Case.** `WF-SCENARIO-EVIDENCE-SECURITY-007` · `failure` · `L1`

**Given:** A deployment executes untrusted graph code with only static analyzer enforcement.

**When:** Its capability statement claims hostile-code containment during formal release review.

**Observe:** No external isolation boundary constrains the native process at runtime.

**Expect:** The containment claim is rejected as unsupported by conformance evidence.

<span id="wf-assert-security-008"></span>
## WF-ASSERT-SECURITY-008: WF-SECURITY-008

**Requirement.** [WF-SECURITY-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-security-008)  
**Guide.** [Effects, Policies, and Approvals](../../operate/effects-and-approvals.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-security-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-security-008)  
**Case.** `WF-SCENARIO-EVIDENCE-SECURITY-008` · `failure` · `L1`

**Given:** A checkpoint adapter writes a status directly into the shared issue database.

**When:** Architecture enforcement classifies the adapter's external side effect.

**Observe:** Harness persistence has become an undeclared authoritative domain mutation route.

**Expect:** The implementation is rejected until the mutation uses a declared write tool.

<span id="wf-assert-spec-001"></span>
## WF-ASSERT-SPEC-001: WF-SPEC-001

**Requirement.** [WF-SPEC-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-001)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-spec-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-spec-001)  
**Case.** `WF-SCENARIO-EVIDENCE-SPEC-001` · `failure` · `L2`

**Given:** A release claims Wayfoundry 0.1 L2 while omitting required recovery evidence.

**When:** The conformance checker compares the claim with all applicable normative obligations.

**Observe:** The omitted recovery requirement is mandatory for the claimed durability profile.

**Expect:** The release claim fails until complete evidence is supplied.

<span id="wf-assert-spec-002"></span>
## WF-ASSERT-SPEC-002: WF-SPEC-002

**Requirement.** [WF-SPEC-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-002)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-spec-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-spec-002)  
**Case.** `WF-SCENARIO-EVIDENCE-SPEC-002` · `failure` · `L1`

**Given:** A compatibility test expects behavior mentioned only in a non-normative example.

**When:** The release checker resolves the claimed guarantee to governing requirements.

**Observe:** No normative requirement specifies the example's incidental behavior.

**Expect:** The test cannot establish a Wayfoundry compatibility guarantee.

<span id="wf-assert-spec-003"></span>
## WF-ASSERT-SPEC-003: WF-SPEC-003

**Requirement.** [WF-SPEC-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-003)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-spec-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-spec-003)  
**Case.** `WF-SCENARIO-EVIDENCE-SPEC-003` · `failure` · `L2`

**Given:** A persisted run record has no runtime specification version.

**When:** Recovery checks whether the run record is compatible with the current runtime.

**Observe:** The runtime cannot identify which specification rules govern the accepted run.

**Expect:** Recovery rejects the unversioned run record instead of assuming the current draft.

<span id="wf-assert-spec-004"></span>
## WF-ASSERT-SPEC-004: WF-SPEC-004

**Requirement.** [WF-SPEC-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-004)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-spec-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-spec-004)  
**Case.** `WF-SCENARIO-EVIDENCE-SPEC-004` · `failure` · `L1`

**Given:** A vendor adds an unversioned retry field to a closed tool record.

**When:** The published manifest schema validates the extended document.

**Observe:** The field appears outside every declared extension location and capability boundary.

**Expect:** Validation rejects the document as an unknown-field extension.

<span id="wf-assert-spec-005"></span>
## WF-ASSERT-SPEC-005: WF-SPEC-005

**Requirement.** [WF-SPEC-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-005)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-spec-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-spec-005)  
**Case.** `WF-SCENARIO-EVIDENCE-SPEC-005` · `failure` · `L1`

**Given:** An extension allows write effects without recording operation intent before invocation.

**When:** Conformance evaluates the extension against the profile safety floor.

**Observe:** The extension removes an operation-intent guarantee required by the base runtime.

**Expect:** The implementation cannot claim Wayfoundry 0.1 conformance with that extension enabled.

<span id="wf-assert-spec-006"></span>
## WF-ASSERT-SPEC-006: WF-SPEC-006

**Requirement.** [WF-SPEC-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-spec-006)  
**Guide.** [Wayfoundry Basics & Philosophy](../../learn/what-is-wayfoundry.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-spec-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-spec-006)  
**Case.** `WF-SCENARIO-EVIDENCE-SPEC-006` · `failure` · `L1`

**Given:** A deployed capability statement identifies the profile only as Wayfoundry 0.1.

**When:** A client validates the profile header before invoking the runtime.

**Observe:** The display label does not match the exact compatibility identity.

**Expect:** The client rejects the incomplete capability statement for compatibility use.

<span id="wf-assert-state-001"></span>
## WF-ASSERT-STATE-001: WF-STATE-001

**Requirement.** [WF-STATE-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-001)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-state-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-state-001)  
**Case.** `WF-SCENARIO-EVIDENCE-STATE-001` · `acceptance` · `L1`

**Given:** A handler keeps an alias to a reference field included in its returned state.

**When:** The runtime commits state and the handler test mutates the retained alias.

**Observe:** Committed bytes, digest, and successor state are compared before and after mutation.

**Expect:** All committed and delivered state remains byte-identical. The result preserves the safety boundary described by WF-STATE-001.

<span id="wf-assert-state-002"></span>
## WF-ASSERT-STATE-002: WF-STATE-002

**Requirement.** [WF-STATE-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-002)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-state-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-state-002)  
**Case.** `WF-SCENARIO-EVIDENCE-STATE-002` · `failure` · `L2`

**Given:** A node returns valid state but durable commit fails before completion.

**When:** The scheduler considers its successor. The action is evaluated under the exact WF-STATE-002 rule.

**Observe:** Canonical state, hash, journal boundary, ready-work update, and successor events are traced.

**Expect:** No successor becomes ready because the state commit did not complete.

<span id="wf-assert-state-003"></span>
## WF-ASSERT-STATE-003: WF-STATE-003

**Requirement.** [WF-STATE-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-003)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-state-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-state-003)  
**Case.** `WF-SCENARIO-EVIDENCE-STATE-003` · `failure` · `L1`

**Given:** A node reads an environment variable and performs direct HTTP access.

**When:** The compiler analyzes imports and reachable calls. The action is evaluated under the exact WF-STATE-003 rule.

**Observe:** Ambient-input call sites and generated definition status are captured.

**Expect:** Compilation fails closed and emits no executable definition for the node.

<span id="wf-assert-state-004"></span>
## WF-ASSERT-STATE-004: WF-STATE-004

**Requirement.** [WF-STATE-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-004)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-state-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-state-004)  
**Case.** `WF-SCENARIO-EVIDENCE-STATE-004` · `acceptance` · `L1`

**Given:** A node requests one clock value and one random value through NodeContext.

**When:** The completed attempt is replayed from its journal.

**Observe:** Recorded context values, route, and state digest are compared.

**Expect:** Replay consumes the recorded values and reproduces the original decision exactly.

<span id="wf-assert-state-005"></span>
## WF-ASSERT-STATE-005: WF-STATE-005

**Requirement.** [WF-STATE-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-005)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-state-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-state-005)  
**Case.** `WF-SCENARIO-EVIDENCE-STATE-005` · `acceptance` · `L1`

**Given:** Two isolated branches produce different values for the same logical field and a join explicitly combines both values.

**When:** The branches complete in randomized orders across repeated runs.

**Observe:** Each branch snapshot, completion order, join input order, and committed merged field are compared.

**Expect:** Branches never share mutation, and the explicit join produces the same result without any completion-time last-writer merge.

<span id="wf-assert-state-006"></span>
## WF-ASSERT-STATE-006: WF-STATE-006

**Requirement.** [WF-STATE-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-state-006)  
**Guide.** [Graph Authoring Guide](../../build/graph-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-state-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-state-006)  
**Case.** `WF-SCENARIO-EVIDENCE-STATE-006` · `failure` · `L1`

**Given:** A parent call reducer attempts to inspect a child checkpoint and retry counter.

**When:** The typed child boundary is checked. The action is evaluated under the exact WF-STATE-006 rule.

**Observe:** Values available to mapper and reducer are enumerated.

**Expect:** Private child execution values are inaccessible and the invalid routing code is rejected.

<span id="wf-assert-tool-001"></span>
## WF-ASSERT-TOOL-001: WF-TOOL-001

**Requirement.** [WF-TOOL-001](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-001)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-001)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-001` · `failure` · `L1`

**Given:** A tool declaration uses a sixth effect constructor named Cache.

**When:** The compiler parses the closed tool declaration grammar.

**Observe:** Constructor diagnostic and manifest tool entries are inspected.

**Expect:** The unsupported constructor is rejected and no effect is inferred from its name.

<span id="wf-assert-tool-002"></span>
## WF-ASSERT-TOOL-002: WF-TOOL-002

**Requirement.** [WF-TOOL-002](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-002)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-002)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-002` · `failure` · `L1`

**Given:** A serialized destroy tool lists only destroy and omits write.

**When:** Core/profile effect compatibility is validated. The action is evaluated under the exact WF-TOOL-002 rule.

**Observe:** The complete effect set and core mapping are captured.

**Expect:** The record is rejected because destructive behavior cannot be represented without write.

<span id="wf-assert-tool-003"></span>
## WF-ASSERT-TOOL-003: WF-TOOL-003

**Requirement.** [WF-TOOL-003](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-003)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-003)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-003` · `failure` · `L1`

**Given:** A correctly typed tool handler panics with secret-like text.

**When:** The runtime invokes it through the tool boundary.

**Observe:** Process liveness, outcome kind, safe message, and persisted telemetry are inspected.

**Expect:** A redacted bug failure is returned, no secret appears, and the process remains alive.

<span id="wf-assert-tool-004"></span>
## WF-ASSERT-TOOL-004: WF-TOOL-004

**Requirement.** [WF-TOOL-004](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-004)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-004)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-004` · `acceptance` · `L1`

**Given:** A create-issue input supplies the required repository scalar.

**When:** Scope expansion, normalization, authorization, and disjointness comparison run.

**Observe:** The value passed to each boundary is recorded.

**Expect:** Every boundary receives the same canonical normalized scope with no second decoding.

<span id="wf-assert-tool-005"></span>
## WF-ASSERT-TOOL-005: WF-TOOL-005

**Requirement.** [WF-TOOL-005](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-005)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-005)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-005)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-005` · `failure` · `L1`

**Given:** A tool returns unknown with output and marks it automatically retryable.

**When:** The operation outcome is validated before commit. The action is evaluated under the exact WF-TOOL-005 rule.

**Observe:** Shape and retry-policy diagnostics are captured. The evidence is retained for evaluating WF-TOOL-005 directly.

**Expect:** The outcome is rejected and no automatic retry is scheduled.

<span id="wf-assert-tool-006"></span>
## WF-ASSERT-TOOL-006: WF-TOOL-006

**Requirement.** [WF-TOOL-006](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-006)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-006)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-006` · `acceptance` · `L1`

**Given:** A tool emits a typed failure and artifact reference while logging an unrelated message.

**When:** The graph interprets the committed outcome. The action is evaluated under the exact WF-TOOL-006 rule.

**Observe:** Control inputs and log reads are traced. The evidence is retained for evaluating WF-TOOL-006 directly.

**Expect:** Only structured outcome data affects execution and no log parser is invoked.

<span id="wf-assert-tool-007"></span>
## WF-ASSERT-TOOL-007: WF-TOOL-007

**Requirement.** [WF-TOOL-007](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-007)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-007)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-007` · `failure` · `L1`

**Given:** Source invokes a generated tool reference absent from the graph declaration set.

**When:** Static binding validation runs. The action is evaluated under the exact WF-TOOL-007 rule.

**Observe:** Uses entries, call site, and manifest bindings are compared.

**Expect:** Compilation rejects the undeclared invocation and emits no runnable binding.

<span id="wf-assert-tool-008"></span>
## WF-ASSERT-TOOL-008: WF-TOOL-008

**Requirement.** [WF-TOOL-008](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-008)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-008)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-008` · `failure` · `L1`

**Given:** A read tool's reachable adapter operation changes a remote issue.

**When:** Static checks and the conformance adapter trace its behavior.

**Observe:** Declared effects and observed external actions are compared.

**Expect:** The tool fails conformance as a security-relevant misclassification.

<span id="wf-assert-tool-009"></span>
## WF-ASSERT-TOOL-009: WF-TOOL-009

**Requirement.** [WF-TOOL-009](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-009)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-009)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-009)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-009` · `acceptance` · `L1`

**Given:** An authorized write has no exact valid approval-waiver rule.

**When:** The operation reaches its approval boundary. The action is evaluated under the exact WF-TOOL-009 rule.

**Observe:** Run status, approval request, policy match, and effect-start count are recorded.

**Expect:** The run waits for approval and the external effect has not started.

<span id="wf-assert-tool-010"></span>
## WF-ASSERT-TOOL-010: WF-TOOL-010

**Requirement.** [WF-TOOL-010](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-010)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-010)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-010)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-010` · `failure` · `L1`

**Given:** A destroy tool lacks a preview and its proposed waiver uses a wildcard scope.

**When:** Tool and policy definitions are validated. The action is evaluated under the exact WF-TOOL-010 rule.

**Observe:** Preview and scope diagnostics are collected. The evidence is retained for evaluating WF-TOOL-010 directly.

**Expect:** Neither the tool nor the unbounded grant is accepted.

<span id="wf-assert-tool-011"></span>
## WF-ASSERT-TOOL-011: WF-TOOL-011

**Requirement.** [WF-TOOL-011](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-011)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-011)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-011)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-011` · `acceptance` · `L2`

**Given:** A write operation has a committed intent and the process stops before a definitive completion.

**When:** The run resumes and reconciles or retries under its declaration.

**Observe:** Operation and idempotency identities across attempts are compared.

**Expect:** Both identities remain stable for the same logical effect.

<span id="wf-assert-tool-012"></span>
## WF-ASSERT-TOOL-012: WF-TOOL-012

**Requirement.** [WF-TOOL-012](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-012)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-012)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-012)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-012` · `failure` · `L1`

**Given:** A write tool declares two different retry policies.

**When:** The tool option chain is checked. The action is evaluated under the exact WF-TOOL-012 rule.

**Observe:** Resolved retry policy and diagnostics are captured. The evidence is retained for evaluating WF-TOOL-012 directly.

**Expect:** Compilation rejects the conflict rather than choosing one policy.

<span id="wf-assert-tool-013"></span>
## WF-ASSERT-TOOL-013: WF-TOOL-013

**Requirement.** [WF-TOOL-013](../specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-013)  
**Guide.** [Tool Authoring Guide](../../build/tool-authoring.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-tool-013)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-tool-013)  
**Case.** `WF-SCENARIO-EVIDENCE-TOOL-013` · `failure` · `L1`

**Given:** A manifest effect set is complete but ordered communicate before write.

**When:** The manifest is loaded for authorization and inspection.

**Observe:** Canonical ordering validation and work acceptance are recorded.

**Expect:** The inconsistent record fails closed before any authorization decision or invocation.

<span id="wf-assert-visual-001"></span>
## WF-ASSERT-VISUAL-001: WF-VISUAL-001

**Requirement.** [WF-VISUAL-001](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-001)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-visual-001)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-visual-001)  
**Case.** `WF-SCENARIO-EVIDENCE-VISUAL-001` · `acceptance` · `L1`

**Given:** One canonical manifest is exported to Mermaid twice on identical tooling.

**When:** The deterministic visualization converter processes the manifest JSON.

**Observe:** Both outputs retain identical stable node and edge identifiers.

**Expect:** The two derived diagram files are byte-identical across repeated conversions.

<span id="wf-assert-visual-002"></span>
## WF-ASSERT-VISUAL-002: WF-VISUAL-002

**Requirement.** [WF-VISUAL-002](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-002)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-visual-002)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-visual-002)  
**Case.** `WF-SCENARIO-EVIDENCE-VISUAL-002` · `failure` · `L1`

**Given:** A diagram renders an approval gate as an ordinary deterministic node.

**When:** Semantic visualization validation compares rendered kinds with the manifest.

**Observe:** The shape and accessible label hide the node's approval meaning.

**Expect:** The visualization fails semantic validation despite having the correct color.

<span id="wf-assert-visual-003"></span>
## WF-ASSERT-VISUAL-003: WF-VISUAL-003

**Requirement.** [WF-VISUAL-003](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-003)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-visual-003)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-visual-003)  
**Case.** `WF-SCENARIO-EVIDENCE-VISUAL-003` · `failure` · `L1`

**Given:** A viewer distinguishes failed and unknown nodes only by red and orange fills.

**When:** Accessibility validation removes color information from the rendered overlay.

**Observe:** The two materially different states become indistinguishable to the reader.

**Expect:** The viewer fails until text or shape conveys each state.

<span id="wf-assert-visual-004"></span>
## WF-ASSERT-VISUAL-004: WF-VISUAL-004

**Requirement.** [WF-VISUAL-004](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-004)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-visual-004)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-visual-004)  
**Case.** `WF-SCENARIO-EVIDENCE-VISUAL-004` · `failure` · `L1`

**Given:** A parallel run has two ready branches but the viewer selects one current node.

**When:** The overlay derives current positions from the projection's active sets.

**Observe:** One genuinely runnable branch disappears from the current execution display.

**Expect:** Semantic validation rejects the single-cursor representation for parallel execution.

<span id="wf-assert-visual-006"></span>
## WF-ASSERT-VISUAL-006: WF-VISUAL-006

**Requirement.** [WF-VISUAL-006](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-006)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-visual-006)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-visual-006)  
**Case.** `WF-SCENARIO-EVIDENCE-VISUAL-006` · `failure` · `L1`

**Given:** A manifest node has no source entry but its identifier resembles a conventional path.

**When:** The viewer attempts to create a source hyperlink.

**Observe:** Only an inferred filename is available, not a compiled source mapping.

**Expect:** The viewer omits the link and reports missing source metadata.

<span id="wf-assert-visual-007"></span>
## WF-ASSERT-VISUAL-007: WF-VISUAL-007

**Requirement.** [WF-VISUAL-007](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-007)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-visual-007)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-visual-007)  
**Case.** `WF-SCENARIO-EVIDENCE-VISUAL-007` · `failure` · `L1`

**Given:** A JSON response redacts an effect argument but the diagram tooltip includes it.

**When:** Visualization authorization compares rendered fields with the authorized inspection view.

**Observe:** The alternate format exposes content unavailable through canonical JSON.

**Expect:** Rendering fails and the sensitive tooltip is never produced.

<span id="wf-assert-visual-008"></span>
## WF-ASSERT-VISUAL-008: WF-VISUAL-008

**Requirement.** [WF-VISUAL-008](../specification/MANIFEST_EVENTS_AND_INSPECTION.md#wf-visual-008)  
**Guide.** [Observability, Artifacts, and Visualization](../../operate/observability-and-visualization.md)  
**Explanation.** [Plain-language explanation](REQUIREMENT_EVIDENCE.md#explanation-wf-visual-008)  
**Worked example.** [Concrete example](REQUIREMENT_EVIDENCE.md#example-wf-visual-008)  
**Case.** `WF-SCENARIO-EVIDENCE-VISUAL-008` · `acceptance` · `L1`

**Given:** A user rearranges every node in the static graph viewer.

**When:** The viewer saves coordinates for the current definition digest.

**Observe:** Only noncanonical presentation cache data changes for the local viewer.

**Expect:** Manifest bytes and definition_digest remain exactly unchanged after saving layout.
