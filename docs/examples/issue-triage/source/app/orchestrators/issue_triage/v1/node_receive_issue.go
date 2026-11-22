package issuetriage

// ReceiveIssue accepts the validated Input-to-State projection.
func ReceiveIssue(_ flow.NodeContext, state State) (State, error) {
    return state, nil
}
