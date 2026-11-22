package issuetriage

// MergeResolution maps the confirmed child result into parent state.
func MergeResolution(state State, child resolveissue.Output) (State, error) {
    state.CreatedIssueID = &child.IssueID
    return state, nil
}
