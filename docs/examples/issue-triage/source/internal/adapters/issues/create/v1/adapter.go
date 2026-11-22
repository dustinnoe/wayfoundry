// Package create is the trusted provider implementation for issue creation.
package create

type Client interface {
	Create(context.Context, string, createissue.Input) (createissue.Output, error)
}

type Adapter struct {
	client Client
}

func New(client Client) *Adapter { return &Adapter{client: client} }

var _ createissue.Adapter = (*Adapter)(nil)

func (a *Adapter) Create(ctx tool.Context, in createissue.Input) (createissue.Output, *tool.AdapterError) {
	idempotencyKey, ok := ctx.IdempotencyKey()
	if !ok {
		failure := tool.NewFailure("IDEMPOTENCY_KEY_MISSING", tool.FailureBug, "issue adapter is missing its idempotency key")
		return createissue.Output{}, tool.NewAdapterError(ctx, failure, tool.CompletionNotPerformed)
	}
	out, err := a.client.Create(ctx.Cancellation(), idempotencyKey, in)
	if err != nil {
		// This illustrative client cannot prove whether a failed request committed,
		// so the mutating adapter conservatively preserves unknown completion.
		failure := tool.NewFailure("ISSUE_PROVIDER_OUTCOME_UNKNOWN", tool.FailureDependency, "issue provider completion is unknown")
		return createissue.Output{}, tool.NewAdapterError(ctx, failure, tool.CompletionUnknown)
	}
	return out, nil
}
