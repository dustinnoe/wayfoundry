// Package issuetriage coordinates evidence, approval, and issue resolution.
package issuetriage

import (
	evidencesearch "example.com/issue-triage/internal/wayfoundrygen/bindings/contexts/evidence_search/v1"
	resolveissue "example.com/issue-triage/internal/wayfoundrygen/bindings/tasks/resolve_issue/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Coordinates bounded evidence gathering, optional issue creation, and summary commitment.
var Graph = flow.Orchestrator[Input, State, Output](
	flow.Init(ReceiveIssue),
	flow.Edges(
		flow.StartAt(flow.Call(GatherEvidence, evidencesearch.V1).Reduce(MergeEvidence)),
		flow.Edge(GatherEvidence, flow.Router(DecideResolution)),
		flow.Edge(DecideResolution, flow.Call(ResolveIssue, resolveissue.V1).Reduce(MergeResolution)).Route("create_issue"),
		flow.Edge(DecideResolution, SkipResolution).Default(),
		flow.Edge(ResolveIssue, CommitSummary),
		flow.Edge(SkipResolution, CommitSummary),
		flow.Edge(CommitSummary, flow.Finish(Summarize)),
	),
)
