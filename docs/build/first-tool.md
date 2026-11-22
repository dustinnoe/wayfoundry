---
title: Your first tool
summary: Define a small read capability with a typed contract, narrow scope, and inspectable effect.
status: validated
audience: first-time Wayfoundry tool author
normative: false
requirements: ["WF-TOOL-001", "WF-TOOL-004", "WF-SECURITY-001", "WF-CONVENTION-005", "WF-CLI-001", "WF-AUTHOR-032", "WF-AUTHOR-035", "WF-AUTHOR-038", "WF-AUTHOR-069", "WF-AUTHOR-070", "WF-AUTHOR-071"]
---

# Your first tool

> **Explanatory, non-normative.** The authoring interface and commands shown are the specified, proposed design. No Wayfoundry runtime implementation exists yet, so the snippets are not presently executable.

## What is it?

You will define the source package `app/tools/github/get_issue/v1`, whose derived identifier (ID) is `acme/tool/github/get-issue/v1`. It is a `read` tool that accepts a configured repository and issue number and returns a normalized issue snapshot. The tool declaration is short; its contract and scope carry the important meaning.

## Why does it exist?

Reading GitHub is domain input/output (I/O). A plain software development kit (SDK) call inside a node would hide validation, repository scope, credentials, effect classification, observation, and authorization. A tool makes that capability visible to the compiler and routes every invocation through the same guard.

## What do I write or configure?

### 1. Generate the package

The proposed command-line interface (CLI) command is:

```shell
wayfoundry generate tool github get_issue --effect read --major 1
```

It creates `app/tools/github/get_issue/v1/` with `contract.go`, `adapter.go`, `tool.go`, and `tool_test.go`, plus the matching trusted adapter implementation directory.

### 2. Define a narrow contract

The proposed application programming interface (API) uses ordinary bounded data shapes:

```go
// Specified/proposed API; the runtime is not implemented yet.
type Label struct {
    Name string `json:"name" validate:"required,max=128"`
}

type Input struct {
    Repository string `json:"repository" validate:"required,resource_name"`
    Number     int64  `json:"number" validate:"gte=1"`
}

type Output struct {
    Number int64    `json:"number" validate:"gte=1"`
    Title  string   `json:"title" validate:"max=500"`
    Body   string   `json:"body" validate:"max=65536"`
    Labels []Label `json:"labels" validate:"max=100"`
}
```

Nested values validate from their own declared fields. The slice bounds the number of labels, while `Label.Name` bounds each label; Wayfoundry does not use a `dive` validator directive.

The input does not accept a credential, arbitrary API endpoint, or raw request. Repository scope is checked against trusted policy and execution context.

### 3. Declare and implement the tool

The specified declaration and handler shapes are:

```go
// Specified/proposed API; the runtime is not implemented yet.
// Tool: Read one GitHub issue. Return a normalized issue or empty without mutating GitHub.
var Tool = tool.Read[Input, Output](
    Run,
    tool.Scope("github:repository/{repository}/issues/{number}"),
)

type Adapter interface {
    GetIssue(tool.Context, Input) (Output, bool, *tool.AdapterError)
}

func Run(ctx tool.Context, input Input) tool.Outcome[Output] {
    out, found, problem := tool.Adapter[Adapter](ctx).GetIssue(ctx, input)
    if problem != nil {
        return tool.Fail[Output](problem.Failure())
    }
    if !found {
        return tool.Empty[Output]()
    }
    return tool.OK(out)
}
```

The rigid `Tool:` comment supplies purpose and semantics. The resource template makes intended scope inspectable. `tool.Context` carries cancellation and stable operation metadata but no arbitrary client or secret getter. `tool.Adapter[Adapter]` returns the one typed provider port wired by trusted bootstrap. Public input remains ordinary validated data, and `Run` visibly maps the adapter response to the closed outcomes the compiler records.

### 4. Bind it to an allowed graph

A Context Graph or Task Graph imports the tool's generated binding package (for example, as `getissue`), lists its exact-major reference through `flow.Uses(getissue.V1)`, and calls it with `tool.Call(ctx, getissue.V1, input)`. An Orchestrator does not call it directly. The compiler checks the binding; the runtime checks authority and scope again for each invocation.

`tool.Call` returns the opaque `tool.Outcome[Output]`, not `Output` directly. Read its closed status first. `Output()` returns `(output, true)` only for `ok` or `partial`; `Failure()` returns a value only for `partial`, `failed`, or `unknown`; and `Err()` is nil only for `ok`. A node that does not deliberately handle another status returns `Err()` unchanged, which preserves `empty`, `partial`, `failed`, or `unknown` for graph propagation:

```go
result := tool.Call(ctx, getissue.V1, input)
if result.Status() != tool.StatusOK {
    return state, result.Err()
}
output, _ := result.Output() // StatusOK guarantees the value is present.
state.Issue = output
return state, nil
```

### 5. Check and inspect

```shell
wayfoundry compile
wayfoundry check
wayfoundry manifest
wayfoundry doctor
```

Inspection shows tool identity/version, effect `read`, contract references, resource shape, graph bindings, and source location. `doctor` diagnoses configured adapters and dependencies without turning an unavailable provider into a successful tool call.

## What does Wayfoundry guarantee?

The declared effect appears in the canonical manifest and participates in category and policy checks. Input is validated before the handler, output/outcome before it crosses the boundary, and resource scope against trusted context. Provider credentials remain outside public input, graph state, prompts, normal results, and ordinary events.

The same checks apply when deterministic code or a model selects the tool. Calling the provider SDK from elsewhere does not become an alternative authorized path.

## What can fail?

- The graph can lack a declared binding or authority.
- Repository scope can reject the requested target.
- Input can be malformed or the issue can be absent.
- Provider authentication, rate limits, transport, or response validation can fail.
- Event/evidence access can be redacted even when the call itself succeeds.
- A read can become stale immediately after it is returned; provenance and time remain relevant.
- Because the runtime is not implemented, current commands and imports exist only as specification fixtures.

## Where is it specified?

- [Wayfoundry Runtime Specification](../reference/specification/WAYFOUNDRY_RUNTIME_SPECIFICATION.md): `WF-TOOL-*`, `WF-SECURITY-*`, `WF-CLI-*`.
- [Authoring API](../reference/specification/AUTHORING_API.md): exact proposed tool constructors, semantic-comment convention, outcome inference, invocation, and reconciliation APIs.
- [Persistence and Recovery](../reference/specification/PERSISTENCE_AND_RECOVERY.md): `WF-EFFECT-*`.
- [Application Conventions](../reference/specification/APPLICATION_CONVENTIONS.md): `WF-CONVENTION-*`, `WF-NAME-*`, `WF-GENERATOR-*`.
- [Manifest, Events, and Inspection](../reference/specification/MANIFEST_EVENTS_AND_INSPECTION.md): tool manifest and invocation-event fields.
- [Tool outcome schema](../reference/schemas/tool-outcome.schema.json).

### When the first tool is a write

Use `tool.Write`, `tool.Communicate`, or `tool.Destroy` as applicable, then declare replay safety. The compiler includes uncertain completion for effectful tools automatically. For example, a write package whose `Input` includes a bounded `RequestID` can declare provider idempotency:

```go
// Specified/proposed API; the runtime is not implemented yet.
// Tool: Create one GitHub issue. Create at most one issue in the normalized repository scope.
var Tool = tool.Write[Input, Output](
    Run,
    tool.Scope("github:repository/{repository}/issues"),
    tool.Idempotency(func(in Input) string {
        return in.Repository + ":" + in.RequestID
    }),
)
```

Approval and idempotency solve different problems: approval authorizes an intended action; idempotency helps repeated attempts avoid duplicating that same action.

### Terms used here

| Term | Meaning |
| --- | --- |
| Resource template | A structured description of the resource addressed by tool input. |
| Scoped client | A provider client made available only with the authority needed for the invocation. |
| Read effect | Domain access that does not request mutation. |
| Tool outcome | Typed result carrying value/failure and, for effects, certainty about remote commitment. |
| Binding | A graph’s declared dependency on a versioned tool. |
