// Package docs adapts bounded repository documentation search.
package docs

// Tool: Search repository documentation. Reads bounded matching documentation excerpts from one normalized repository scope without mutation.
var Tool = tool.Read[Input, Output](
    Run,
    tool.Scope("repository:{repository}"),
)

// Run performs the read through a capability supplied by trusted bootstrap.
func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
    out, problem := tool.Adapter[Adapter](ctx).Search(ctx, in)
    if problem != nil {
        return tool.Fail[Output](problem.Failure())
    }
    if len(out.Hits) == 0 {
        return tool.Empty[Output]()
    }
    return tool.OK(out)
}
