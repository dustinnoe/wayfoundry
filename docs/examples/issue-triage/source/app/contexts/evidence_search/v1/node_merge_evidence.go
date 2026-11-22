package evidencesearch

// MergeEvidence receives branch results in manifest order, never completion order.
func MergeEvidence(_ flow.NodeContext, branches flow.Branches[State]) (State, error) {
    state := branches.Base()
    codeBranch := branches.At(0)
    docsBranch := branches.At(1)
    if codeBranch.Status() != flow.BranchSucceeded {
        return state, codeBranch.Err()
    }
    if docsBranch.Status() != flow.BranchSucceeded {
        return state, docsBranch.Err()
    }
    code, _ := codeBranch.State()
    docs, _ := docsBranch.State()
    state.Code = code.Code
    state.Docs = docs.Docs
    state.Merged = append(state.Merged, state.Code...)
    state.Merged = append(state.Merged, state.Docs...)
    return state, nil
}
