// Package code is the trusted provider implementation for code search.
package code

// Client is injected by bootstrap and keeps provider-native clients and credentials
// outside application contracts and graph state.
type Client interface {
	Search(context.Context, searchcode.Input) (searchcode.Output, error)
}

type Adapter struct {
	client Client
}

func New(client Client) *Adapter { return &Adapter{client: client} }

var _ searchcode.Adapter = (*Adapter)(nil)

func (a *Adapter) Search(ctx tool.Context, in searchcode.Input) (searchcode.Output, *tool.AdapterError) {
	out, err := a.client.Search(ctx.Cancellation(), in)
	if err != nil {
		failure := tool.NewFailure("CODE_SEARCH_PROVIDER_FAILED", tool.FailureDependency, "code search provider failed")
		return searchcode.Output{}, tool.NewAdapterError(ctx, failure, tool.CompletionNotPerformed)
	}
	return out, nil
}
