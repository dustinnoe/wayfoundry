// Package containnetwork blocks C2 egress on Palo Alto fw01 and isolates the
// compromised workstation port on Cisco sw01 concurrently (disjoint scopes +
// branch-level checkpointing), then verifies live device state in a bounded loop.
package containnetwork

import (
	ciscoread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/cisco/read_interfaces/v1"
	ciscoshut "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/cisco/shutdown_port/v1"
	panosblock "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/paloalto/block_ip/v1"
	panosread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/paloalto/read_policy/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var Graph = flow.Task[Input, State, Output](
	flow.Init(InitNetworkContainment),
	flow.Uses(panosblock.V1, ciscoshut.V1, panosread.V1, ciscoread.V1),
	flow.Edges(
		flow.StartAt(PrepareNetwork),
		flow.Edge(JoinNetworkActions, VerifyDevices),
		flow.Edge(VerifyDevices, flow.Router(RouteVerification)),
		flow.Edge(RouteVerification, VerifyDevices).Route("retry"),
		flow.Edge(RouteVerification, flow.Finish(FinishNetworkContainment)).Route("converged"),
		flow.Edge(RouteVerification, flow.Finish(FinishNetworkContainment)).Default(),
	),
	flow.Parallel("network_containment", PrepareNetwork, BlockC2Egress, IsolateWorkstation).
		IndependentEffects().
		Join(JoinNetworkActions),
	flow.Loop("verify_convergence").
		Header(VerifyDevices).
		MaxVisits(3),
)
