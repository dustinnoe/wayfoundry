package create

// Adapter is the only provider port trusted bootstrap may bind for this tool.
type Adapter interface {
    Create(tool.Context, Input) (Output, *tool.AdapterError)
}
