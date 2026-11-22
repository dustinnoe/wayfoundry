package issuetriage

// GatherEvidence maps parent state to the Context Graph input.
func GatherEvidence(state State) (evidencesearch.Input, error) {
    return evidencesearch.Input{
        Repository: state.Repository,
        Problem:    state.Title + "\n\n" + state.Description,
    }, nil
}
