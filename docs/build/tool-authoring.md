---
title: Authoring tools
summary: How to expose external capabilities with explicit contracts, effects, scope, approvals, and retry semantics.
status: validated
audience: tool authors, security reviewers, and graph authors
normative: false
requirements: ["WF-TOOL-001", "WF-TOOL-003", "WF-TOOL-004", "WF-TOOL-011", "WF-SECURITY-001", "WF-EFFECT-001", "WF-ERROR-003", "WF-ERROR-004", "WF-AUTHOR-032", "WF-AUTHOR-034", "WF-AUTHOR-036", "WF-AUTHOR-037", "WF-AUTHOR-038", "WF-AUTHOR-040", "WF-AUTHOR-042", "WF-AUTHOR-043", "WF-AUTHOR-044", "WF-AUTHOR-066", "WF-AUTHOR-069", "WF-AUTHOR-070", "WF-AUTHOR-071"]
---

# Authoring tools

> **Explanatory, non-normative.** If this page and the specification differ, the specification wins.
>
> Wayfoundry is a proposed, unimplemented design. Governing rules: [runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-TOOL-*`, `WF-SECURITY-*`, `WF-ERROR-*`) and [persistence and recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-EFFECT-*`, `WF-APPROVAL-*`).

## What is it?

A **tool** is Wayfoundry’s guarded adapter to an external or specialized capability. It pairs a versioned input/output contract with declared effects, resource scope, authorization and approval behavior, and retry/outcome semantics.

Wayfoundry has exactly five effect classes: `pure`, `read`, `write`, `communicate`, and `destroy`. Their constructors are, respectively, `tool.Pure`, `tool.Read`, `tool.Write`, `tool.Communicate`, and `tool.Destroy`. The `destroy` class describes destructive operations and also implies `write`; that implication is preserved in the manifest rather than weakening its classification.

## Why does it exist?

A normal function call does not automatically validate model-generated arguments, constrain resource scope, check a principal’s authority, record approval, assign a stable operation identity, or preserve an unknown remote outcome. A **principal** is the authenticated person or service identity asking Wayfoundry to act. The tool boundary centralizes those checks so deterministic and model-selected calls receive the same protection.

Pure local code does not need a tool. Put deterministic parsing, validation, formatting, and calculation in `app/core` and call it directly; pure code performs no external input/output (I/O).

### Who calls and reviews tools?

Task Graphs call explicitly authorized tools. Context Graphs use only pure/read capabilities. Orchestrators coordinate child graphs and do not call domain tools directly. Security reviewers inspect effect, scope, policy, secret handling, idempotency, and audit behavior. The runtime performs the final invocation-boundary checks.

### When do you create a tool?

Create one when code reads or changes a domain system, sends content, deletes or restricts a resource, invokes a specialized service, or needs capability policy at the call boundary. Do not create a tool merely to hide a pure helper or to make an internal Go package look like a service.

### Where does it live?

Use `app/tools/<namespace>/<name>/v1/`:

```text
app/tools/github/update_labels/v1/
  adapter.go
  contract.go
  tool.go
  tool_test.go

internal/adapters/github/update_labels/v1/
  adapter.go
```

The namespace, tool identifier (ID), and version become part of inspectable identity. `app/.../adapter.go` defines the narrow application-owned port; the matching `internal/adapters/...` package implements it with configured provider clients and secrets. Generated bootstrap binds them before runs are accepted. Neither clients nor credentials live in `tool.Context`, public input, or graph state.

### How do you author one?

### 1. Define a narrow contract

Input identifies the intended resource and operation without accepting unrestricted endpoints, paths, or commands. Output communicates known result, valid no-op/empty result, partial completion, and an unknown outcome where remote commitment cannot be determined.

### 2. Classify every effect

- `pure` / `tool.Pure` performs deterministic computation without observable I/O.
- `read` / `tool.Read` obtains domain information without requested mutation.
- `write` / `tool.Write` creates or changes a domain resource.
- `communicate` / `tool.Communicate` transmits information to a recipient, audience, or system.
- `destroy` / `tool.Destroy` performs a destructive operation such as deleting, revoking, or irreversibly replacing a resource; it also implies `write`.

Effects drive graph compatibility, policy, approval, retry, and audit. They describe what the operation can do, not what the author hopes will happen on one call.

### 3. Constrain scope

Represent allowed organizations, repositories, resource kinds, or other domains as structured scope checked against trusted context. Avoid a raw “target Uniform Resource Locator (URL)” or arbitrary command that turns one narrow tool into a universal capability.

A scope template is normally a string literal. When the same scalar deserves a name, `tool.go` may use one direct compile-time constant with one explicit literal value, such as `const issueScope = "github:repository/{repository}/issues"`. The compiler resolves and records it without running code. Computed strings, aliases, imported selectors, and variables remain invalid.

### 4. Declare effect replay behavior

For `write`, `communicate`, or `destroy`, choose the declaration that matches the adapter: `tool.Idempotency`, `tool.Reconcile`, or `tool.NeverAutoRetry`. Omitting one resolves to `tool.NeverAutoRetry`. The logical operation ID remains stable across attempts of the same intended action, and an in-doubt operation is not blindly repeated.

`tool.Reconcile` supplies a read-only handler for an interrupted mutation. It receives the stable operation ID, original validated input, idempotency-key digest when present, and current attempt number. It must use authoritative evidence and return exactly one of three conclusions:

```go
func ReconcileDelivery(
    ctx tool.Context,
    request tool.ReconcileRequest[Input],
) tool.ReconcileResult[Output] {
    if output, found := lookupCompletedDelivery(ctx, request.OperationID); found {
        return tool.Reconciled(tool.OK(output))
    }
    if deliveryDefinitelyDidNotHappen(ctx, request.OperationID) {
        return tool.Absent[Output]()
    }
    return tool.ReconcileUnknown[Output](uncertainDeliveryFailure())
}
```

`Reconciled(...)` reports an outcome proven by authoritative evidence. `Absent()` proves the mutation did not happen and permits a later retry only when policy and budgets allow it. `ReconcileUnknown(...)` preserves uncertainty. The reconciliation handler may inspect remote state, but it must never perform or retry the proposed mutation itself.

Communicating and destructive tools must also declare a deterministic, effect-free preview. These proposed declarations are complete; each would be the single `Tool` declaration in its own conventional package:

```go
// Tool: Send one reviewed notification. Send at most one notification to the normalized recipient scope.
var Tool = tool.Communicate[Input, Output](
    Run,
    tool.Scope("notifications:recipient/{recipient_id}"),
    tool.NeverAutoRetry(),
    tool.Preview(BuildPreview),
)

func BuildPreview(ctx tool.PreviewContext, input Input) (Preview, error)
```

```go
// Tool: Delete one reviewed issue. Delete at most one issue in the normalized repository scope.
var Tool = tool.Destroy[Input, Output](
    Run,
    tool.Scope("github:repository/{repository}/issues/{issue_number}"),
    tool.Reconcile(ReconcileDeletion),
    tool.Preview(BuildPreview),
)
```

`tool.Communicate` declares the `communicate` effect. `tool.Destroy` declares both `write` and `destroy`. The preview returns a bounded redacted data transfer object; its context exposes operation identity, effects, scopes, cancellation, and deadline, but no provider adapter, secret, model, artifact, clock, randomness, or configuration. A preview failure creates neither approval nor external effect.

### 5. Return a typed outcome

`tool.Outcome` carries the public result and effect certainty instead of collapsing timeout, rejection, partial work, and confirmed completion into one error string. A timeout does not prove the remote service did nothing.

The adapter returns application-owned data and a bounded `*tool.AdapterError`, never a `tool.Outcome` or raw provider object. `Run` calls `tool.Adapter[Adapter](ctx)` and directly maps that result to `tool.OK`, `tool.Empty`, `tool.Partial`, `tool.Fail`, or `tool.Unknown`. This small visible mapping is what makes closed-world outcome inference possible. A missing or wrong adapter binding fails assembly before serving work.

When an adapter maps a provider error, it passes its current `tool.Context` to `tool.NewAdapterError`. The constructor uses that unforgeable context to permit an unknown completion only for a tool that can mutate or communicate; a caller cannot claim mutating effects with a Boolean argument. Tool handlers have no artifact capability in 0.1. They can accept an already committed artifact reference in typed input and attach an already committed reference to an outcome, but a graph artifact node owns artifact creation and reading.

Create a public failure with a stable machine code, a closed kind, and a safe human message. Optional details are bounded redacted strings, not raw provider payloads:

```go
failure := tool.NewFailure(
    "CODE_SEARCH_PROVIDER_FAILED",
    tool.FailureDependency,
    "code search is temporarily unavailable",
    tool.Retryable(true),
    tool.Detail("adapter", "repository_search"),
)
```

The code stays stable when wording changes. Use `tool.Because` only to retain one already-safe structured cause; the complete chain is capped at 16 failures. Execution identity belongs to the enclosing outcome or event, so it is recorded once rather than copied into nested failures where it could disagree.

A destructive or communicating tool also declares a preview. Wayfoundry records intent, runs the deterministic preview through a restricted `tool.PreviewContext`, validates and hashes the result, and only then creates the approval request. A write without a custom preview uses a fixed safe summary containing only tool identity, effects, normalized scopes, and the canonical input digest. The preview context exposes identity, scope, effects, cancellation, and deadline—not the provider adapter, artifacts, secrets, models, configuration, clock, or randomness. The full tool context does not exist until approval succeeds.

### 6. Keep policy outside the handler

The declaration exposes effects and scope; trusted policy decides whether this principal and graph may invoke the operation and whether approval is needed. The handler still validates provider responses and maps them to one of the closed outcome constructors. The compiler derives the conservative outcome set instead of asking the declaration to repeat it.

### 7. Test the dangerous boundaries

Test malformed input, scope escape, missing authority, required approval, provider rejection, retry with the same operation ID, remote commit followed by local failure, reconciliation, redaction, and output validation. A mock that only returns success leaves the important semantics untested.

## What do I write or configure?

Write bounded `Input`/`Output` contracts, one compact `Tool` declaration with a conventional two-sentence `Tool:` comment, one narrow `Adapter` port, one `Run` outcome mapping, and focused tests in the conventional tool package. Implement the port in its matching trusted adapter directory; configure its canonical path-keyed endpoint, secret reference, timeout, and policy outside public contracts. Bind the generated tool symbol through `flow.Uses` in eligible graphs.

## What does Wayfoundry guarantee?

The compiler records the constructor effect, statically resolved normalized resource template, contract digests, and retry strategy in the manifest. The invocation boundary validates input/output, graph binding, category, authenticated principal, authorization, scope, and approval. Every non-pure call follows the durable operation protocol.

## What can fail?

Compilation can reject an effect/declaration mismatch, invalid scope template, unsupported contract, or unsafe dependency. Invocation can fail validation, authentication, authorization, approval, provider access, budgets, or output mapping. A mutating call can be partial or unknown after interruption; that outcome remains distinct from ordinary failure.

## Where is it specified?

- [Runtime specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-TOOL-*`, `WF-SECURITY-*`, `WF-ERROR-*`.
- [Application conventions](../reference/specification/APPLICATION_CONVENTIONS.md): `WF-FILE-020` through `WF-FILE-028` and compiler rules.
- [Persistence and recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): operation, retry, reconciliation, and approval protocol.

### Terms used here

| Term | Meaning |
| --- | --- |
| Effect | The class of domain impact a tool can cause. |
| Resource scope | The structured set of resources an invocation is allowed to address. |
| Operation ID | Stable identity for one intended external effect across attempts. |
| Idempotency | The property or provider mechanism that makes repeating the same intended operation safe. |
| Reconciliation | Checking remote state before deciding whether to retry or report an outcome. |
| Unknown outcome | A result stating that the runtime cannot safely determine whether a remote effect committed. |

<!-- BEGIN GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
### Requirement evidence

The prose and examples below are rendered from the authored evidence records. The linked specification remains authoritative.

#### WF-TOOL-001 — Every tool starts from one of five

<span id="explanation-wf-tool-001"></span>
**Plain-language explanation.** Every tool starts from one of five effect constructors—pure, read, write, communicate, or destroy—so effect class is explicit and closed to ad hoc additions. This explains [WF-TOOL-001](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-001).

<span id="example-wf-tool-001"></span>
**Worked example.** Declare tool.Cache for search/code; checking rejects the unknown constructor, while tool.Read in the golden example produces the read effect.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/search/code/v1/tool.go), planned fixture `docs/reference/conformance/cases/tool/unknown-constructor/tool.go` (implementation gate).

#### WF-TOOL-002 — The five profile effects have stable wire

<span id="explanation-wf-tool-002"></span>
**Plain-language explanation.** The five profile effects have stable wire names, with communicate retaining the full external-communication meaning and destroy retaining destructive meaning plus write. This explains [WF-TOOL-002](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-002).

<span id="example-wf-tool-002"></span>
**Worked example.** Compile a destroy fixture and inspect effects [write, destroy]; a manifest containing destroy alone fails compatibility validation. The recorded result makes the WF-TOOL-002 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/tool/effect-wire-mapping/expected.json` (implementation gate), [artifact](../reference/schemas/graph-manifest.schema.json).

#### WF-TOOL-003 — A tool handler has one typed context

<span id="explanation-wf-tool-003"></span>
**Plain-language explanation.** A tool handler has one typed context/input-to-outcome signature, and runtime containment turns a panic into a safe bug failure rather than leaking stack data or crashing the worker. This explains [WF-TOOL-003](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-003).

<span id="example-wf-tool-003"></span>
**Worked example.** Make search/code panic with a token in its message; invocation returns a redacted bug failure and the worker continues accepting work.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/search/code/v1/tool.go), planned fixture `docs/reference/conformance/cases/tool/panic-containment/expected-outcome.json` (implementation gate).

#### WF-TOOL-004 — Every tool declares at least one literal

<span id="explanation-wf-tool-004"></span>
**Plain-language explanation.** Every tool declares at least one literal resource template; input values expand into one normalized canonical scope before policy or concurrency decisions, and later components cannot reinterpret it. This explains [WF-TOOL-004](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-004).

<span id="example-wf-tool-004"></span>
**Worked example.** Expand github:repository/{repository}/issues with repository acme/widgets and obtain github:repository/acme/widgets/issues; an alternate percent-decoding comparison is rejected.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tool/scope-normalization/expected.json` (implementation gate).

#### WF-TOOL-005 — Tool results use exactly five statuses with

<span id="explanation-wf-tool-005"></span>
**Plain-language explanation.** Tool results use exactly five statuses with fixed output/failure shapes; unknown is never automatically retried, and safe retry applies only to pure or read work. This explains [WF-TOOL-005](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-005).

<span id="example-wf-tool-005"></span>
**Worked example.** Construct partial without a failure and unknown with output; both fail validation, while the checked-in partial search outcome contains usable output plus one structured failure.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/tool-outcome-search.json), planned fixture `docs/reference/conformance/cases/tool/outcome-shapes/invalid.json` (implementation gate).

#### WF-TOOL-006 — Control flow consumes typed failures and committed

<span id="explanation-wf-tool-006"></span>
**Plain-language explanation.** Control flow consumes typed failures and committed artifact references from tool outcomes, never messages scraped from logs. This keeps the WF-TOOL-006 rule visible as a distinct, testable behavior in the compiled application. This explains [WF-TOOL-006](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-006).

<span id="example-wf-tool-006"></span>
**Worked example.** Return a structured SEARCH_TIMEOUT failure and a report ArtifactRef; the graph reads outcome fields while deleting the related log line has no effect.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/failure.json), [artifact](../examples/issue-triage/fixtures/artifact-reference.json), planned fixture `docs/reference/conformance/cases/tool/no-log-control/expected.json` (implementation gate).

#### WF-TOOL-007 — A graph can invoke only generated tool

<span id="explanation-wf-tool-007"></span>
**Plain-language explanation.** A graph can invoke only generated tool references declared in Uses and repeated in its manifest; any disagreement closes the invocation path. This explains [WF-TOOL-007](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-007).

<span id="example-wf-tool-007"></span>
**Worked example.** Call issues/create from a node after removing it from flow.Uses; compilation rejects the call. Tamper a loaded manifest to omit it and runtime assembly also fails closed.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tasks/resolve_issue/v1/graph.go), [artifact](../examples/issue-triage/fixtures/manifest.json), planned fixture `docs/reference/conformance/cases/tool/undeclared-reference/expected.json` (implementation gate).

#### WF-TOOL-008 — Pure work has no observable dependency or

<span id="explanation-wf-tool-008"></span>
**Plain-language explanation.** Pure work has no observable dependency or effect, while read work can observe an external system but cannot change it; claiming either label for mutation is a security defect. This explains [WF-TOOL-008](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-008).

<span id="example-wf-tool-008"></span>
**Worked example.** A tool declared Read calls an adapter method named UpdateIssue and emits a remote mutation trace; conformance analysis flags effect misclassification.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/tool/misclassified-read/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/tool/misclassified-read/adapter.go` (implementation gate), planned fixture `docs/reference/conformance/cases/tool/misclassified-read/expected.json` (implementation gate).

#### WF-TOOL-009 — Writes communications and destructive operations pause for

<span id="explanation-wf-tool-009"></span>
**Plain-language explanation.** Writes, communications, and destructive operations pause for approval unless trusted policy grants a narrowly bounded waiver tied to tool, principal class, scope, environment, and expiry. This explains [WF-TOOL-009](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-009).

<span id="example-wf-tool-009"></span>
**Worked example.** Invoke issues/create without a matching waiver and observe waiting_approval; a grant missing its finite validity interval does not bypass the wait.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/approval-record.json), [artifact](../examples/issue-triage/source/config/policies.yaml), planned fixture `docs/reference/conformance/cases/tool/approval-default/expected-events.json` (implementation gate).

#### WF-TOOL-010 — Destructive work always presents a bounded preview

<span id="explanation-wf-tool-010"></span>
**Plain-language explanation.** Destructive work always presents a bounded preview or explicit targets before approval, and policy cannot authorize an unlimited wildcard resource. This explains [WF-TOOL-010](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-010).

<span id="example-wf-tool-010"></span>
**Worked example.** Declare records/delete without Preview and pair it with scope *; compilation and policy validation report the missing preview and unbounded scope.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/tool/destroy-preview-and-scope/tool.go` (implementation gate), planned fixture `docs/reference/conformance/cases/tool/destroy-preview-and-scope/policies.yaml` (implementation gate).

#### WF-TOOL-011 — Every non-pure tool call is a durable

<span id="explanation-wf-tool-011"></span>
**Plain-language explanation.** Every non-pure tool call is a durable logical operation with a stable operation identifier and, when declared, a stable idempotency key across retries and recovery. This explains [WF-TOOL-011](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-011).

<span id="example-wf-tool-011"></span>
**Worked example.** Crash after persisting the create-issue intent and resume; the second attempt carries the same operation ID and idempotency-key digest. The recorded result makes the WF-TOOL-011 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** [artifact](../examples/issue-triage/fixtures/events.json), [artifact](../examples/issue-triage/fixtures/checkpoints.json), planned fixture `docs/reference/conformance/cases/tool/stable-operation-recovery/expected-events.json` (implementation gate).

#### WF-TOOL-012 — Retry behavior is one closed policy safe

<span id="explanation-wf-tool-012"></span>
**Plain-language explanation.** Retry behavior is one closed policy—safe retry, idempotency key, reconciliation, or no automatic retry—and mutation defaults to no automatic retry unless stronger evidence is declared. This explains [WF-TOOL-012](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-012).

<span id="example-wf-tool-012"></span>
**Worked example.** Omit a retry option from issues/create and observe never_auto_retry in the manifest; adding both Idempotency and Reconcile is rejected as ambiguous.

**Concrete evidence.** [artifact](../examples/issue-triage/source/app/tools/issues/create/v1/tool.go), planned fixture `docs/reference/conformance/cases/tool/retry-policy-conflict/tool.go` (implementation gate).

#### WF-TOOL-013 — A tool publishes its complete effect set

<span id="explanation-wf-tool-013"></span>
**Plain-language explanation.** A tool publishes its complete effect set in one canonical order; pure stands alone, destroy includes write, and communicate can coexist with other applicable effects. This explains [WF-TOOL-013](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md#wf-tool-013).

<span id="example-wf-tool-013"></span>
**Worked example.** Serialize a communicate-and-write tool as [communicate, write]; schema/semantic validation rejects the reordered set, while [write, communicate] passes. The recorded result makes the WF-TOOL-013 distinction visible without relying on an unstated runtime choice.

**Concrete evidence.** planned fixture `docs/reference/conformance/cases/tool/effect-set-order/vectors.json` (implementation gate), [artifact](../reference/schemas/graph-manifest.schema.json).

<!-- END GENERATED SEMANTIC REQUIREMENT EVIDENCE -->
