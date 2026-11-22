// Package create adapts approved issue creation.
package create

// Tool: Create one issue. Creates at most one issue in the normalized repository scope for a stable request ID.
var Tool = tool.Write[Input, Output](
    Run,
    tool.Scope("issues:{repository}"),
    tool.Idempotency(func(in Input) string {
        return in.Repository + ":" + in.RequestID
    }),
)

// Run performs the write through a capability supplied by trusted bootstrap.
func Run(ctx tool.Context, in Input) tool.Outcome[Output] {
    out, problem := tool.Adapter[Adapter](ctx).Create(ctx, in)
    if problem != nil {
        if problem.Completion() == tool.CompletionUnknown {
            return tool.Unknown[Output](problem.Failure())
        }
        return tool.Fail[Output](problem.Failure())
    }
    return tool.OK(out)
}
