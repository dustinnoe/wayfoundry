// Package configuredprovider is the trusted implementation for the
// configured_provider model binding.
package configuredprovider

type Client interface {
	Invoke(context.Context, model.Request) (model.Response, *model.ProviderError)
}

type Provider struct {
	client Client
}

func New(client Client) *Provider { return &Provider{client: client} }

var _ model.Provider = (*Provider)(nil)

func (p *Provider) Invoke(
	ctx context.Context,
	request model.Request,
) (model.Response, *model.ProviderError) {
	return p.client.Invoke(ctx, request)
}
