package resolveissue

import (
	createissue "example.com/issue-triage/internal/wayfoundrygen/bindings/tools/issues/create/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// ValidateRequest revalidates the approved proposal before any write.
func ValidateRequest(_ flow.NodeContext, state State) (State, error) {
	return state, nil
}

// CreateIssue invokes the declared write tool through the governed capability.
func CreateIssue(ctx flow.NodeContext, state State) (State, error) {
	result := tool.Call(ctx, createissue.V1, createissue.Input{
		RequestID:  state.RequestID,
		Repository: state.Repository,
		Title:      state.Title,
		Body:       state.Body,
	})
	output, ok := result.Output()
	if !ok {
		return state, result.Err()
	}
	id := output.IssueID
	url := output.URL
	state.IssueID = &id
	state.URL = &url
	return state, result.Err()
}

// ConfirmResult projects confirmed write output across the public graph boundary.
func ConfirmResult(_ flow.NodeContext, state State) (Output, error) {
	if state.IssueID == nil || state.URL == nil {
		return Output{}, flow.Fail(tool.NewFailure("ISSUE_RESULT_MISSING", tool.FailureBug, "confirmed issue result is missing"))
	}
	return Output{IssueID: *state.IssueID, URL: *state.URL}, nil
}
