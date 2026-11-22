package issuetriage

// Summarize projects only the public output and performs no effects.
func Summarize(_ flow.NodeContext, state State) (Output, error) {
    if state.SummaryArtifact == nil {
        return Output{}, flow.Fail(tool.NewFailure("SUMMARY_ARTIFACT_MISSING", tool.FailureBug, "summary artifact is missing"))
    }
    if state.CreatedIssueID == nil {
        return Output{}, flow.Empty()
    }
    return Output{IssueID: *state.CreatedIssueID, SummaryArtifact: *state.SummaryArtifact}, nil
}
