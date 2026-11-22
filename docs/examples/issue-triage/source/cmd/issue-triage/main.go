// Package main illustrates trusted, typed adapter assembly before run acceptance.
package main

// openStorage uses the closed, validated storage configuration. The resulting
// backends are passed only to runtime assembly, never to graph or tool code.
func openStorage(
	ctx context.Context,
	configured storage.Config,
	secrets storage.SecretResolver,
) (storage.Backends, error) {
	return storage.Open(ctx, configured, secrets)
}

func resolveBindings(configured config.Application) (wayfoundrygen.BindingConfig, error) {
	return wayfoundrygen.ResolveBindingConfig(configured)
}

type ClientFactories struct {
	IssuesCreate       func(config.Binding) (createadapter.Client, error)
	SearchCode         func(config.Binding) (codeadapter.Client, error)
	SearchDocs         func(config.Binding) (docsadapter.Client, error)
	ConfiguredProvider func(config.Binding) (configuredprovider.Client, error)
}

func buildRegistry(
	bindings wayfoundrygen.BindingConfig,
	factories ClientFactories,
) (registry generated.Registry, err error) {
	issuesCreate, err := bindings.BindAdapterIssuesCreate(
		func(record config.Binding) (createissue.Adapter, error) {
			client, err := factories.IssuesCreate(record)
			if err != nil {
				return nil, err
			}
			return createadapter.New(client), nil
		},
	)
	if err != nil {
		return registry, err
	}
	searchCode, err := bindings.BindAdapterSearchCode(
		func(record config.Binding) (searchcode.Adapter, error) {
			client, err := factories.SearchCode(record)
			if err != nil {
				return nil, err
			}
			return codeadapter.New(client), nil
		},
	)
	if err != nil {
		return registry, err
	}
	searchDocs, err := bindings.BindAdapterSearchDocs(
		func(record config.Binding) (searchdocs.Adapter, error) {
			client, err := factories.SearchDocs(record)
			if err != nil {
				return nil, err
			}
			return docsadapter.New(client), nil
		},
	)
	if err != nil {
		return registry, err
	}
	configuredProvider, err := bindings.BindProviderConfiguredProvider(
		func(record config.Binding) (model.Provider, error) {
			client, err := factories.ConfiguredProvider(record)
			if err != nil {
				return nil, err
			}
			return configuredprovider.New(client), nil
		},
	)
	if err != nil {
		return registry, err
	}

	return wayfoundrygen.Registry(
		bindings,
		wayfoundrygen.Adapters{
			IssuesCreate: issuesCreate,
			SearchCode:   searchCode,
			SearchDocs:   searchDocs,
		},
		wayfoundrygen.Providers{
			ConfiguredProvider: configuredProvider,
		},
	)
}
