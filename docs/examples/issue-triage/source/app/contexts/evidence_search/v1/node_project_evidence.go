package evidencesearch

// ProjectEvidence returns only the ranked public evidence contract.
func ProjectEvidence(_ flow.NodeContext, state State) (Output, error) {
    return Output{Ranked: state.Ranked}, nil
}
