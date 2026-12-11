package badresearch

import (
	mutatetool "example.com/invalid-architecture/internal/wayfoundrygen/bindings/tools/records/mutate/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// WriteDuringResearch illegally invokes a Write tool from a ContextGraph.
func WriteDuringResearch(ctx flow.NodeContext, state State) (State, error) {
	res := tool.Call(ctx, mutatetool.V1, mutatetool.Input{
		RecordID: state.RecordID,
		Value:    state.Value,
	})
	if out, ok := res.Output(); ok {
		state.Updated = out.Updated
	}
	return state, res.Err()
}

// Done finishes the graph.
func Done(_ flow.NodeContext, state State) (Output, error) {
	return Output{Updated: state.Updated}, nil
}
