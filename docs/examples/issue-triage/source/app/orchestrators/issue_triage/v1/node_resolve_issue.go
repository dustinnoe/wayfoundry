package issuetriage

// ResolveIssue maps the approved proposal to the Task Graph input.
func ResolveIssue(state State) (resolveissue.Input, error) {
    return resolveissue.Input{
        RequestID: state.RequestID,
        Repository: state.Repository,
        Title: state.Title,
        Body: state.Description,
    }, nil
}
