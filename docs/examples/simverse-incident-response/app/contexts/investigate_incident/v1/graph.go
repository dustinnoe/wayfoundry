// Package investigateincident gathers read-only evidence in parallel across all
// five Simverse systems, scores risk deterministically, synthesizes a structured
// containment recommendation via an LLM, and commits an immutable Evidence Dossier.
package investigateincident

import (
	ciscoread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/cisco/read_interfaces/v1"
	ghinspect "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/github/inspect_org/v1"
	scorerisk "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/intel/score_risk/v1"
	jiraread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/jira/read_issue/v1"
	panosread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/paloalto/read_policy/v1"
	slackread "example.com/simverse-incident-response/internal/wayfoundrygen/bindings/tools/slack/read_channel/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Graph is strictly read-only (Pure + Read tools only, enforced by wayfoundry compile).
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Init(InitInvestigation),
	flow.Uses(
		scorerisk.V1,
		ghinspect.V1,
		jiraread.V1,
		slackread.V1,
		panosread.V1,
		ciscoread.V1,
	),
	flow.Models("incident_analyst"),
	flow.Edges(
		flow.StartAt(StartInvestigation),
		flow.Edge(JoinEvidence, ScoreRisk),
		flow.Edge(ScoreRisk, AssessIncident),
		flow.Edge(AssessIncident, CommitDossier),
		flow.Edge(CommitDossier, flow.Finish(FinishInvestigation)),
	),
	flow.Parallel("read_twins", StartInvestigation,
		InspectJira,
		InspectGitHub,
		InspectSlack,
		InspectFirewall,
		InspectSwitch,
	).Join(JoinEvidence),
)
