// Package badcoordinator intentionally violates WF-CATEGORY-001 by declaring a
// tool directly inside an Orchestrator instead of delegating to a Task graph.
package badcoordinator

import (
	mutatetool "example.com/invalid-architecture/internal/wayfoundrygen/bindings/tools/records/mutate/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Intentionally invalid: Orchestrators coordinate child graphs and may not declare tools.
var Graph = flow.Orchestrator[Input, State, Output](
	flow.Uses(mutatetool.V1),
	flow.Chain(MutateDirectly, flow.Finish(Done)),
)
