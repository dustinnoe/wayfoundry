// Package badresearch intentionally violates WF-CATEGORY-002 by declaring a
// Write tool inside a ContextGraph.
package badresearch

import (
	mutatetool "example.com/invalid-architecture/internal/wayfoundrygen/bindings/tools/records/mutate/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Intentionally invalid: ContextGraphs may only use pure/read tools.
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Uses(mutatetool.V1),
	flow.Chain(WriteDuringResearch, flow.Finish(Done)),
)
