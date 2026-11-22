package evidencesearch

// BuildQuery derives one bounded deterministic query from validated state.
func BuildQuery(_ flow.NodeContext, state State) (State, error) {
    state.Query = state.Problem
    return state, nil
}
