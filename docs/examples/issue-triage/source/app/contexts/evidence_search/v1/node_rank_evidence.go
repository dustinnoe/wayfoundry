package evidencesearch

type RankPrompt struct {
    Problem  string     `json:"problem" validate:"required,max=20000"`
    Evidence []Evidence `json:"evidence" validate:"max=32"`
}

type RankedEvidence struct {
    Items []Evidence `json:"items" validate:"max=32"`
}

// RankEvidence uses the declared model profile and stores validated ranked evidence.
func RankEvidence(ctx flow.NodeContext, state State) (State, error) {
    ranked, err := model.Structured[RankPrompt, RankedEvidence](
        ctx,
        "evidence_ranker",
        RankPrompt{Problem: state.Problem, Evidence: state.Merged},
    )
    if err != nil {
        return state, err
    }
    state.Ranked = ranked.Items
    return state, nil
}
