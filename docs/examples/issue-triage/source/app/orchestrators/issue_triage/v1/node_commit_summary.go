package issuetriage

// CommitSummary commits the run-owned summary before its reference enters state.
func CommitSummary(ctx flow.NodeContext, state State) (State, error) {
    ref, err := artifact.CommitJSON(
        ctx,
        "issue_triage_summary",
        artifact.Confidential,
        state,
    )
    if err != nil {
        return state, err
    }
    state.SummaryArtifact = &ref
    return state, nil
}
