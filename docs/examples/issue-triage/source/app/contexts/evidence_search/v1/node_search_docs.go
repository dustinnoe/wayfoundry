package evidencesearch

// SearchDocs invokes the second declared read tool on an isolated branch state.
func SearchDocs(ctx flow.NodeContext, state State) (State, error) {
    result := tool.Call(ctx, searchdocs.V1, searchdocs.Input{
        Repository: state.Repository, Query: state.Query, Limit: 16,
    })
    switch result.Status() {
    case tool.StatusEmpty:
        return state, nil
    case tool.StatusOK:
        output, _ := result.Output()
        for _, hit := range output.Hits {
            state.Docs = append(state.Docs, Evidence{
                Source: "docs", Path: hit.Path, Summary: hit.Summary, Line: hit.Line,
            })
        }
        return state, nil
    default:
        return state, result.Err()
    }
}
