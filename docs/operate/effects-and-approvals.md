---
title: Effects, Policies, and Approvals
summary: How Wayfoundry classifies external side effects, enforces fail-closed authorization policies, and seals human approvals cryptographically to the exact action.
status: validated
audience: workflow authors, approvers, security reviewers, and operators
normative: false
requirements: ["WF-TOOL-002", "WF-TOOL-009", "WF-SECURITY-001", "WF-SECURITY-006", "WF-EFFECT-001", "WF-EFFECT-010", "WF-APPROVAL-001", "WF-APPROVAL-009", "WF-AUTHOR-027", "WF-AUTHOR-038"]
---

# Effects, Policies, and Approvals

<div class="wf-prologue" markdown="1">

This guide explains how Wayfoundry governs external side effects — separating safe reads from real-world changes and binding human approval decisions cryptographically to the exact operation reviewed.

After reading this guide, you will know:

- Why prompt-level safety instructions are never enough — and how Wayfoundry enforces permissions in code and policy.
- How the five tool effect classes (`pure`, `read`, `write`, `communicate`, `destroy`) control authorization and approval defaults.
- The exact seven-step gate every protected tool call passes through.
- How cryptographic `binding_digest` sealing, secret redaction, `self_approval: false`, and compare-and-swap decisions protect reviewers.
- How operators list, inspect, approve, and reject paused runs from the CLI.

</div>

!!! info "Explanatory, non-normative"
    This guide explains effects and approvals in plain English. Official normative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-TOOL-*`, `WF-SECURITY-*`) and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-EFFECT-*`, `WF-APPROVAL-*`).

---

## 1. Why Guardrails Live in Code and Policy — Not Prompts

Telling an AI model inside a prompt *"please ask a human before deleting anything"* is not real security. Untrusted data (like a bug report containing a prompt injection) can easily trick a model into skipping instructions or passing unexpected arguments.

Wayfoundry moves enforcement out of prompts and into two deterministic layers:

1. **Compile-time category enforcement:** A Context Graph cannot even compile if it tries to bind a `write`, `communicate`, or `destroy` tool, and an Orchestrator cannot bind any tool directly.
2. **Runtime fail-closed policy and approval gates:** Every tool invocation — whether requested by plain Go or an AI model — passes through the exact same validation, normalized scope check, policy evaluation, and human approval gate. When in doubt or missing a rule, Wayfoundry **fails closed** (denies the action).

---

## 2. The Five Effect Classes

Every tool wears one of five explicit effect labels declared in `tool.go`:

| Effect | Constructor | Risk Profile | Default Approval Behavior |
| --- | --- | --- | --- |
| **`pure`** | `tool.Pure` | Deterministic computation only; no external I/O. | Allowed when granted; no approval required. |
| **`read`** | `tool.Read` | Fetches external data without modifying anything. | Allowed when granted; no approval required. |
| **`write`** | `tool.Write` | Creates or mutates external state (tickets, rows, files). | **Pauses for human approval** unless narrowly waived by trusted policy. |
| **`communicate`** | `tool.Communicate` | Sends messages (email, Slack, webhooks) to people or external systems. | **Pauses for human approval** + requires a bounded `tool.Preview`. |
| **`destroy`** | `tool.Destroy` | Permanently deletes or removes resources (also implies `write`). | **Pauses for human approval** + requires a bounded `tool.Preview`. |

---

## 3. How a Protected Operation Works, Step by Step

When a Task Graph step invokes a `write`, `communicate`, or `destroy` tool, seven things happen in strict order:

1. **Contract & category check:** Wayfoundry validates tool `Input` against its JSON Schema and verifies that the graph declared `flow.Uses(...)` and has category permission.
2. **Scope normalization:** The tool's `tool.Scope(...)` template is filled with validated inputs and normalized (rejecting path traversal or malformed encoding).
3. **Policy evaluation:** `config/policies.yaml` evaluates principal class, graph ID, tool ID, effect, normalized scope, and environment to return **allow**, **deny**, or **require approval**.
4. **Durable proposal & pause (`waiting_approval`):** When approval is required, Wayfoundry computes a cryptographic **`binding_digest`**, writes the intent and pending approval record to the `L2` store, emits `approval.requested`, and pauses the run cleanly in `waiting_approval`.
5. **Safe reviewer inspection:** Reviewers inspect the approval record showing the tool ID, effect, target scope, secret-free preview, arguments digest, requester, and expiry deadline. Secrets are replaced with classification, digest, and omission reason.
6. **Authenticated compare-and-swap decision:** An independently authorized reviewer submits `approved` or `rejected` referencing that exact `approval_id` and `binding_digest`. Only **one** terminal decision (`approved`, `rejected`, or runtime `expired`) can ever win from `pending`.
7. **Re-verification & execution:** On approval, Wayfoundry re-checks that nothing changed (arguments, scope, preview, build, config, policy, or expiry) before executing the tool under one stable logical `operation_id` and logging its honest outcome.

!!! warning "Approving Permits Execution — It Does Not Guarantee Success"
    Clicking **Approve** authorizes Wayfoundry to attempt the exact sealed operation. Once execution starts, the remote server can still fail, time out, partially finish, or end in `outcome_unknown`.

---

## 4. Cryptographic Sealing (`binding_digest`) and Separation of Duties

An approval record's `binding_digest` hashes every security-relevant property of the proposal:

- Operation ID, tool ID, and canonical arguments
- Effect set and normalized resource scopes
- Safe preview summary (mandatory for `communicate` and `destroy`)
- Requester principal, policy digest, build `definition_digest`, `configuration_digest`, environment, and expiry timestamp

This prevents **bait-and-switch attacks**: nobody can obtain approval for a harmless preview and then swap arguments, widen a target scope, or replay an expired approval against a newer build.

In `config/policies.yaml`, setting `self_approval: false` enforces **separation of duties**: the requesting `operator` who started a run cannot approve their own write — a distinct principal with class `approver` has to decide.

---

## 5. Operating Approvals from the CLI

In an `L2` application (such as [End-to-End Issue Triage](../examples/issue-triage/README.md)), operators manage paused runs directly with `wayfoundry approvals`:

=== "Bash"

    ```bash
    # 1. List all pending approvals (optionally filtered by --run)
    wayfoundry approvals list --repo docs/examples/issue-triage

    # 2. Inspect the exact proposal, preview, scope, and binding_digest
    wayfoundry approvals show <APPROVAL_ID> --repo docs/examples/issue-triage

    # 3. Approve as an authorized reviewer and resume from the L2 checkpoint
    wayfoundry approvals approve <APPROVAL_ID> \
      --repo docs/examples/issue-triage \
      --principal user:reviewer \
      --principal-class approver \
      --reason "Verified evidence; safe to open issue" \
      --resume
    ```

=== "PowerShell"

    ```powershell
    # 1. List all pending approvals (optionally filtered by --run)
    wayfoundry approvals list --repo docs/examples/issue-triage

    # 2. Inspect the exact proposal, preview, scope, and binding_digest
    wayfoundry approvals show <APPROVAL_ID> --repo docs/examples/issue-triage

    # 3. Approve as an authorized reviewer and resume from the L2 checkpoint
    wayfoundry approvals approve <APPROVAL_ID> `
      --repo docs/examples/issue-triage `
      --principal user:reviewer `
      --principal-class approver `
      --reason "Verified evidence; safe to open issue" `
      --resume
    ```

To decline a request instead, substitute `reject` for `approve` — the run wakes cleanly with a policy/approval rejection without executing the tool.

---

## 6. What Can Fail?

- **Policy denial before approval:** If `authorization.grants` does not allow the principal/graph/tool/scope tuple, Wayfoundry fails immediately without even creating an approval request.
- **Invalid or vague preview:** A `destroy` preview saying only `"allow all"` or a `communicate` preview missing its destination class is rejected (`invalid_approval_preview`) before an approval record is created.
- **Reviewer denial or expiry:** If a reviewer rejects the proposal — or the validity deadline elapses — the approval transitions terminally to `rejected` or `expired` (with distinct human vs. runtime decision evidence).
- **Unauthorized or duplicate decision:** Attempting self-approval when `self_approval: false`, deciding without an `approve` grant, or deciding an already-resolved record fails closed (exit code `3`).
- **Process restart while waiting:** In `L2` mode, pending approvals survive restarts cleanly; in `L1` mode, exiting the process discards them.
- **Cancellation mid-call:** Cancelling after an approved tool has already started does not undo remote changes and preserves `outcome_unknown` if completion is uncertain.

---

## 7. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-TOOL-*`, `WF-SECURITY-*`), [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-EFFECT-*`, `WF-APPROVAL-*`), and the [Approval Record](../reference/schemas/approval-record.schema.json) & [Tool Outcome](../reference/schemas/tool-outcome.schema.json) schemas.
- **Requirement evidence:** [Effects, Policies, and Approvals requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-effects-and-approvals) in the Requirement Evidence Catalog.
- **Continue reading:** Learn how Wayfoundry checkpoints state and recovers safely from crashes in [Persistence, Checkpoints, and Recovery](recovery.md).
