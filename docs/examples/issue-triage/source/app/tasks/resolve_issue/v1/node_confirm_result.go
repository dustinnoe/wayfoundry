package resolveissue

// ConfirmResult projects only confirmed write output across the graph boundary.
func ConfirmResult(_ flow.NodeContext, state State) (Output, error) {
    if state.IssueID == nil || state.URL == nil {
        return Output{}, flow.Fail(tool.NewFailure("ISSUE_RESULT_MISSING", tool.FailureBug, "confirmed issue result is missing"))
    }
    return Output{IssueID: *state.IssueID, URL: *state.URL}, nil
}
