package issuetriage

// MergeEvidence maps the child output back into private parent state.
func MergeEvidence(state State, child evidencesearch.Output) (State, error) {
    state.Evidence = make([]Evidence, 0, len(child.Ranked))
    for _, item := range child.Ranked {
        state.Evidence = append(state.Evidence, Evidence{
            Source: item.Source, Path: item.Path, Summary: item.Summary, Line: item.Line,
        })
    }
    return state, nil
}
