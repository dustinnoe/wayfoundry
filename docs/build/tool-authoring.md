---
title: Tool Authoring Guide
summary: Complete guide to designing safe, typed Wayfoundry tools with explicit effects, narrow scopes, crash-recovery strategies, approval previews, and structured outcomes.
status: validated
audience: tool authors, security reviewers, and graph authors
normative: false
requirements: ["WF-TOOL-001", "WF-TOOL-003", "WF-TOOL-004", "WF-TOOL-011", "WF-SECURITY-001", "WF-EFFECT-001", "WF-ERROR-003", "WF-ERROR-004", "WF-AUTHOR-032", "WF-AUTHOR-034", "WF-AUTHOR-036", "WF-AUTHOR-037", "WF-AUTHOR-038", "WF-AUTHOR-040", "WF-AUTHOR-042", "WF-AUTHOR-043", "WF-AUTHOR-044", "WF-AUTHOR-066", "WF-AUTHOR-069", "WF-AUTHOR-070", "WF-AUTHOR-071"]
---

# Tool Authoring Guide

<div class="wf-prologue" markdown="1">

This guide explains how to design and implement Wayfoundry **tools** — the guarded doorways between your workflow graphs and external systems like GitHub, databases, webhooks, and email.

After reading this guide, you will know:

- When to build a Wayfoundry tool versus putting helper code in `app/core/`.
- How the five effect constructors (`Pure`, `Read`, `Write`, `Communicate`, `Destroy`) govern graph permissions and policy defaults.
- How to write narrow contracts and parameterized `tool.Scope(...)` templates.
- How to handle mid-call crashes safely using `tool.NeverAutoRetry()`, `tool.Idempotency(...)`, or `tool.Reconcile(...)`.
- How to build safe human approval previews (`tool.Preview`) and return honest outcomes and structured failures.

</div>

!!! info "Explanatory, non-normative"
    This guide teaches tool authoring in plain English. Official normative rules live in the [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-TOOL-*`, `WF-SECURITY-*`, `WF-ERROR-*`), [Authoring API](../reference/specification/AUTHORING_API.md) (`WF-AUTHOR-032`–`044`), and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-EFFECT-*`, `WF-APPROVAL-*`).

---

## 1. What Is a Tool — and Where Does It Live?

A **tool** wraps one specific external capability behind four mandatory declarations:

1. **Typed `Input` and `Output` contracts** (`contract.go`).
2. **An effect class** (`pure`, `read`, `write`, `communicate`, or `destroy`).
3. **A resource scope template** (`tool.Scope(...)`) naming the exact external resource touched.
4. **A retry and recovery policy** declaring what is safe to do if a network call crashes mid-flight.

Tools live under `app/tools/<namespace>/<name>/v<major>/`, while concrete SDK implementations live separately under `internal/adapters/`:

```text
app/tools/github/update_labels/v1/
├── contract.go       # Narrow Input and Output structs
├── tool.go           # Adapter interface, var Tool, Run (plus optional Preview / Reconcile)
├── adapter.go        # Optional split for the Adapter interface
└── tool_test.go      # Tests for contracts, scopes, outcomes, redaction, and previews

internal/adapters/github/update_labels/v1/
└── adapter.go        # Real HTTP/SDK client and credential lookup (wired in cmd/<service>/main.go)
```

!!! tip "Use `app/core/` for Ordinary Pure Helpers"
    You do not need a tool for plain math, text formatting, or domain calculations. Put ordinary deterministic Go helpers in `app/core/<domain>/` and call them directly from your graph steps. Note that `WF-CONVENTION-006` forbids package-level `var` declarations (including `var re = regexp.MustCompile(...)`) in `app/core/` to prevent mutable global state — compile regexes or lookup tables inside helper functions or use `const` values instead.

---

## 2. The Five Effect Classes

Every tool starts from one of five closed effect constructors. This makes side effects statically visible in `manifest.gen.json` and lets the compiler enforce graph category boundaries automatically:

| Constructor | Effect Label | Allowed in Context Graphs? | Allowed in Task Graphs? | Default Approval Policy | Default Auto-Retry? |
| --- | --- | --- | --- | --- | --- |
| `tool.Pure` | `pure` | Yes | Yes | Not required | Up to 2 retries |
| `tool.Read` | `read` | Yes | Yes | Not required | Up to 2 retries |
| `tool.Write` | `write` | **No** (compile error) | Yes | **Required** unless waived by policy | **Never** unless idempotent/reconciled |
| `tool.Communicate` | `communicate` | **No** (compile error) | Yes | **Required** + mandatory `tool.Preview` | **Never** unless idempotent/reconciled |
| `tool.Destroy` | `destroy` (implies `write`) | **No** (compile error) | Yes | **Required** + mandatory `tool.Preview` | **Never** unless idempotent/reconciled |

Orchestrators cannot call tools directly regardless of effect class — they delegate work to Context Graphs and Task Graphs.

---

## 3. Designing Narrow Inputs and Resource Scopes

### 3.1 Keep Contracts Narrow

Good tools expose one specific business action (such as `issues/create` or `github/update_labels`) with tight validation tags. Avoid "swiss-army-knife" tools that accept arbitrary URLs, raw SQL strings, or shell commands — they defeat policy scoping and auditability.

### 3.2 Parameterized Scopes (`tool.Scope`)

Declare which external resource each invocation touches using placeholders bound to `Input` fields:

```go
tool.Scope("github:repository/{repository}/issues/{number}")
```

Before `Run` executes, Wayfoundry substitutes validated input values, normalizes the scope (rejecting dot segments like `..`, lowercase percent-encoding, or encoded slashes), and evaluates it against `config/policies.yaml`.

---

## 4. Handling Mid-Call Crashes and Retries Safely

Read-only tools (`tool.Pure`, `tool.Read`) can safely retry up to twice on transient errors. Mutating tools (`tool.Write`, `tool.Communicate`, `tool.Destroy`) are trickier: if your server loses power right after the remote API succeeds, blindly retrying creates duplicate tickets or double-sends emails.

For every mutating tool, you explicitly pick **one** recovery strategy:

### 4.1 `tool.NeverAutoRetry()` (Safest Default)

If the call crashes or times out in doubt, Wayfoundry does **not** retry automatically. It surfaces `outcome_unknown` so an operator can verify external state rather than risking duplicates.

### 4.2 `tool.Idempotency(...)`

When the remote service supports idempotency keys, Wayfoundry passes the same deterministic key derived from the logical `operation_id` on every retry so the remote service returns the original result instead of performing the mutation twice.

### 4.3 `tool.Reconcile(fn)`

When the remote service has no idempotency key header, supply a **read-only** reconciliation function that queries external evidence using `request.OperationID` and returns one of three explicit conclusions:

- `tool.Reconciled(tool.OK(output))` — authoritative proof that the action already succeeded.
- `tool.Absent[Output]()` — authoritative proof that the action definitely did not happen (safe to attempt).
- `tool.ReconcileUnknown[Output](failure)` — still cannot prove what happened (surfaces `outcome_unknown`).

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

### 4.4 Reusable External System Targets (`app/targets/<name>/target.go` & `tool.Target`)

When multiple tools talk to the same external system (such as Stripe, GitHub, or an internal ledger), declare the system's baseline consistency and idempotency capabilities **once** under `app/targets/<name>/target.go` (or scaffold it with `wayfoundry generate target <name>`):

```go
// app/targets/stripe/target.go
package stripe

import (
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

var Target = tool.DefineTarget(
	tool.StrongConsistency(),
	tool.SupportsIdempotencyKeys(tool.Retention(24*time.Hour)),
)
```

Then reuse `stripe.Target` on each tool and override only the capabilities that differ for a specific endpoint:

```go
// Inherits 24h idempotency retention; overrides consistency for an eventually consistent endpoint
var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("stripe:account/{account}/reports"),
	tool.Target(
		stripe.Target,
		tool.EventualConsistency(15*time.Second, tool.MaxProbes(4)),
		tool.IdempotencyKey(func(in Input) string {
			return "report:" + in.Account + ":" + in.ReportID
		}),
		tool.VerifyWith(Reconcile), // optional fallback if key retention expires
	),
)
```

For eventually consistent targets, return `tool.ReconcilePending("still indexing")` from `Reconcile` while remote state is settling so Wayfoundry re-probes read-only reconciliation with deterministic backoff up to `MaxProbes` / `settleWindow`. Returning `tool.Absent()` is rejected for eventually consistent targets so lag can never trigger a duplicate write.

!!! warning "Reconcile Functions Are Strictly Read-Only"
    A `Reconcile` handler only queries authoritative external state — it never performs or retries the mutation itself (`WF-AUTHOR-043`).

---

## 5. Human Approval Previews (`tool.Preview`)

Every `tool.Communicate` and `tool.Destroy` tool (and optionally `tool.Write` tools) declares a `tool.Preview(BuildPreview)` function so human reviewers see a bounded, secret-free summary of *exactly* what will be sent or deleted before approving:

```go
type NotificationPreview struct {
	DestinationClass string `json:"destination_class" validate:"required,max=64"`
	RecipientID      string `json:"recipient_id" validate:"required,max=128"`
	ContentDigest    string `json:"content_digest" validate:"required,max=128"`
}

func BuildPreview(_ tool.PreviewContext, in Input) (NotificationPreview, error) {
	return NotificationPreview{
		DestinationClass: "internal_webhook",
		RecipientID:      in.RecipientID,
		ContentDigest:    in.BodyDigest,
	}, nil
}

// Sends one reviewed notification to the chosen recipient.
var Tool = tool.Communicate[Input, Output](
	Run,
	tool.Scope("notifications:recipient/{recipient_id}"),
	tool.NeverAutoRetry(),
	tool.Preview(BuildPreview),
)
```

`BuildPreview` implements `tool.PreviewHandler[Input, P]` (`func(tool.PreviewContext, Input) (P, error)`), where `P` is a contract-valid struct. For `destroy` tools, the preview identifies the exact target being removed (vague summaries like `"allow all"` are rejected). For `communicate` tools, it identifies the destination class and a content digest. Any secret fields are automatically replaced with classification, digest, and redaction reason.

---

## 6. Returning Honest Outcomes and Structured Failures

Inside `Run(ctx tool.Context, in Input) tool.Outcome[Output]`, invoke your adapter via `tool.Adapter[Adapter](ctx)` and return one of **five closed outcomes**:

| Helper | Outcome Status | When to Return It |
| --- | --- | --- |
| `tool.OK(output)` | `ok` | The operation succeeded and returned contract-valid `Output`. |
| `tool.Empty[Output]()` | `empty` | No qualifying record existed (e.g., 404 on a lookup) — not an error. |
| `tool.Partial(output, failure)` | `partial` | Some work finished and is usable, while the remaining work failed. |
| `tool.Fail[Output](failure)` | `failed` | The operation failed cleanly before mutating external state. |
| `tool.Unknown[Output](failure)` | `unknown` | A mutating call timed out or crashed mid-flight and completion cannot be proved. |

When constructing a failure, always use `tool.NewFailure` with a stable machine code (`^[A-Z][A-Z0-9_]{2,63}$`), a closed failure kind, a safe human-readable message, and optional bounded string details or `tool.Because(cause)` (never raw secrets or HTML dumps):

```go
failure := tool.NewFailure(
	"CODE_SEARCH_PROVIDER_FAILED",
	tool.FailureDependency,
	"code search is temporarily unavailable",
	tool.Retryable(true),
	tool.Detail("adapter", "repository_search"),
)
```

### 6.1 Closed Failure Kinds and Default Retryability

Every `tool.FailureKind` has an explicit default retryability (`DefaultRetryable()`). Notably, `tool.FailureDependency` defaults to **`false`**, so pass `tool.Retryable(true)` explicitly for transient HTTP 5xx or upstream outages.

!!! note "Tool Retry & Backoff Behavior"
    Read-only (`pure`, `read`) tools and idempotent write tools automatically retry failures with `Retryable == true` up to `runtime.OpenOptions.MaxToolRetries` (default `2`) bounded by the run's `limits.retries`. Backoff is a fixed jittered ~4x exponential schedule (~250ms, ~1s, ~4s) clamped to remaining `wall_clock` (`Retry-After` is not currently propagated on `tool.Failure`). Under `outage_policy: suspend`, only recoverable retryable outages (`FailureRateLimited`, `FailureTimeout`, or `FailureDependency` with `tool.Retryable(true)`) suspend the run; non-retryable `FailureDependency` errors fail normally and honor `flow.Parallel`/`flow.Collection` `.OnBranchOutcomes(...)`.

| Constant | Default Retryable | Typical Use |
| --- | :---: | --- |
| `tool.FailureValidation` | `false` | Invalid input or schema violation |
| `tool.FailureAuthentication` | `false` | Missing or invalid credentials |
| `tool.FailureAuthorization` | `false` | Caller denied by policy or remote ACL |
| `tool.FailureApprovalRequired` | `false` | Human approval gate denied or expired |
| `tool.FailurePolicyDenied` | `false` | Policy rule blocked operation |
| `tool.FailureNotFound` | `false` | Missing resource when not modeled as `tool.Empty` |
| `tool.FailureConflict` | `false` | Version or idempotency key conflict |
| `tool.FailureRateLimited` | **`true`** | Upstream HTTP 429 / quota throttling |
| `tool.FailureTimeout` | **`true`** | Per-attempt adapter or network timeout |
| `tool.FailureDependency` | `false` | Upstream service error (add `tool.Retryable(true)` for transient HTTP 5xx) |
| `tool.FailureBudgetExhausted` | `false` | Run transition/retry/wall-clock ceiling hit |
| `tool.FailureCancelled` | `false` | Context or run cancelled |
| `tool.FailureIncompatibleDef` | `false` | Manifest or contract version mismatch |
| `tool.FailureBug` | `false` | Unexpected internal error or recovered panic |

Note: keep only one package-level `var Tool` declaration in `tool.go` (`WF-COMPILER-004`). Place shared fixtures or read-only lookup helpers inside functions or `app/core/`.

---

## 7. Testing Tools (`tool_test.go`)

Release checks (`wayfoundry check --release`) require `tool_test.go`. Use `flowtest.NewToolContext` and `flowtest.NewPreviewContext` to inject fake adapters, attempt counters, deadlines, and idempotency keys directly under `go test` without booting `runtime.Open`:

```go
func TestRunWithFakeAdapter(t *testing.T) {
	ctx := flowtest.NewToolContext(
		flowtest.WithAdapter(&fakeClient{status: 200}),
		flowtest.WithAttempt(1),
		flowtest.WithIdempotencyKey("req-001"),
	)
	out := Run(ctx, Input{Query: "timeout"})
	if out.Status() != tool.StatusOK {
		t.Fatalf("expected ok, got %s", out.Status())
	}
}
```

A thorough tool test suite covers:

- Valid and invalid `Input` / `Output` contracts.
- Canonical normalized resource scope resolution.
- Every reachable outcome (`OK`, `Empty`, `Fail`, `Partial`, `Unknown`).
- Secret redaction in error details and observations.
- Replay safety (`Idempotency` or `Reconcile` conclusions) and approval preview generation for `communicate` and `destroy` tools.

---

## 8. Specification Reference and Next Steps

- **Normative specifications:** [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md) (`WF-TOOL-*`, `WF-SECURITY-*`, `WF-ERROR-*`), [Authoring API](../reference/specification/AUTHORING_API.md) (`WF-AUTHOR-032`–`044`, `WF-AUTHOR-069`–`071`), and [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md) (`WF-EFFECT-*`, `WF-APPROVAL-*`).
- **Requirement evidence:** [Tool Authoring Guide requirements](../reference/conformance/REQUIREMENT_EVIDENCE.md#guide-tool-authoring) in the Requirement Evidence Catalog.
- **Continue reading:** Configure policies, models, and environments in [Configuring Wayfoundry Applications](configuration.md), or read [Effects, Policies, and Approvals](../operate/effects-and-approvals.md).
