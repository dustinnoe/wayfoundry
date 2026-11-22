package evidencesearch

// SearchCode invokes only the declared read tool.
func SearchCode(ctx flow.NodeContext, state State) (State, error) {
    result := tool.Call(ctx, searchcode.V1, searchcode.Input{
        Repository: state.Repository, Query: state.Query, Limit: 16,
    })
    switch result.Status() {
    case tool.StatusEmpty:
        return state, nil
    case tool.StatusOK:
        output, _ := result.Output()
        for _, hit := range output.Hits {
            state.Code = append(state.Code, Evidence{
                Source: "code", Path: hit.Path, Summary: hit.Summary, Line: hit.Line,
            })
        }
        return state, nil
    default:
        return state, result.Err()
    }
}
