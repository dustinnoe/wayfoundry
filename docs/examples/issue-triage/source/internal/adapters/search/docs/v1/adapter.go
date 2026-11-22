// Package docs is the trusted provider implementation for documentation search.
package docs

type Client interface {
	Search(context.Context, searchdocs.Input) (searchdocs.Output, error)
}

type Adapter struct {
	client Client
}

func New(client Client) *Adapter { return &Adapter{client: client} }

var _ searchdocs.Adapter = (*Adapter)(nil)

func (a *Adapter) Search(ctx tool.Context, in searchdocs.Input) (searchdocs.Output, *tool.AdapterError) {
	out, err := a.client.Search(ctx.Cancellation(), in)
	if err != nil {
		failure := tool.NewFailure("DOCS_SEARCH_PROVIDER_FAILED", tool.FailureDependency, "documentation search provider failed")
		return searchdocs.Output{}, tool.NewAdapterError(ctx, failure, tool.CompletionNotPerformed)
	}
	return out, nil
}
