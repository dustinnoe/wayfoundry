package issuetriage

// SkipResolution leaves state unchanged when no issue should be created.
func SkipResolution(_ flow.NodeContext, state State) (State, error) {
    return state, nil
}
