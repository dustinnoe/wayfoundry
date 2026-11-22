package resolveissue

// CreateIssue invokes the declared write tool through the governed capability.
func CreateIssue(ctx flow.NodeContext, state State) (State, error) {
    result := tool.Call(ctx, createissue.V1, createissue.Input{
        RequestID: state.RequestID,
        Repository: state.Repository,
        Title: state.Title,
        Body: state.Body,
    })
    output, ok := result.Output()
    if !ok {
        return state, result.Err()
    }
    state.IssueID = &output.IssueID
    state.URL = &output.URL
    return state, result.Err()
}
