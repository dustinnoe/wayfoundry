// Package incidentresponse coordinates investigation, severity routing,
// workflow approval, identity containment, network containment, and reporting.
// As an Orchestrator, it binds zero external tools directly (WF-CATEGORY-001).
package incidentresponse

import (
	investigate "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/contexts/investigate_incident/v1"
	containid "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tasks/contain_identities/v1"
	containnet "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tasks/contain_network/v1"
	reportclose "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tasks/report_and_close/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

var Graph = flow.Orchestrator[Input, State, Output](
	flow.Init(InitIncident),
	flow.Edges(
		flow.StartAt(StampIncidentID),
		flow.Edge(StampIncidentID, flow.Call(RunInvestigation, investigate.V1).Reduce(MergeInvestigation)),
		flow.Edge(RunInvestigation, flow.Router(RouteSeverity)),
		flow.Edge(RouteSeverity, flow.Approve[State, ContainmentPlanPreview](ApproveContainmentPlan)).Route("full_containment"),
		flow.Edge(RouteSeverity, MarkMonitorOnly).Route("monitor_only"),
		flow.Edge(RouteSeverity, MarkMonitorOnly).Default(),
		flow.Edge(ApproveContainmentPlan, flow.Call(RunIdentityContainment, containid.V1).Reduce(MergeIdentityContainment)).OnOutcome("approved"),
		flow.Edge(RunIdentityContainment, flow.Call(RunNetworkContainment, containnet.V1).Reduce(MergeNetworkContainment)),
		flow.Edge(RunNetworkContainment, flow.Call(RunReportAndClose, reportclose.V1).Reduce(MergeReportAndClose)),
		flow.Edge(MarkMonitorOnly, RunReportAndClose),
		flow.Edge(RunReportAndClose, flow.Finish(FinishIncident)),
	),
)
