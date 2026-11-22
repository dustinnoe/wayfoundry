// Package resolveissue owns the bounded issue-creation operation.
package resolveissue

// Graph: Create a reviewed issue. Creates at most one issue after operation-bound authorization and approval, preserving unknown completion.
var Graph = flow.Task[Input, State, Output](
    flow.Uses(createissue.V1),
    flow.Seq(
        ValidateRequest,
        CreateIssue,
        flow.Finish(ConfirmResult),
    ),
)
