package code

// Adapter is the only provider port trusted bootstrap may bind for this tool.
type Adapter interface {
    Search(tool.Context, Input) (Output, *tool.AdapterError)
}
