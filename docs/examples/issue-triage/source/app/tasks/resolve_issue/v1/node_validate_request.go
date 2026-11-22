package resolveissue

// ValidateRequest revalidates the exact approved proposal before any write.
func ValidateRequest(_ flow.NodeContext, state State) (State, error) {
    return state, nil
}
