package issuetriage

// DecideResolution chooses a declared route from validated evidence.
func DecideResolution(_ flow.NodeContext, state State) (flow.Route, error) {
    if len(state.Evidence) == 0 {
        return flow.Route("empty"), nil
    }
    return flow.Route("create_issue"), nil
}
