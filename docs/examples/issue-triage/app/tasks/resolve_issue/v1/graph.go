// Package resolveissue owns the bounded issue-creation operation.
package resolveissue

import (
	createissue "example.com/issue-triage/internal/wayfoundrygen/bindings/tools/issues/create/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Validates the request, creates at most one issue after approval, and confirms the result.
var Graph = flow.Task[Input, State, Output](
	flow.Uses(createissue.V1),
	flow.Chain(ValidateRequest, CreateIssue, flow.Finish(ConfirmResult)),
)
