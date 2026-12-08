// Package evidencesearch gathers bounded read-only evidence for a report.
package evidencesearch

import (
	searchcode "example.com/issue-triage/internal/wayfoundrygen/bindings/tools/search/code/v1"
	searchdocs "example.com/issue-triage/internal/wayfoundrygen/bindings/tools/search/docs/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// Reads code and documentation in parallel, joins in declaration order, and returns ranked evidence.
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Init(InitSearch),
	flow.Uses(searchcode.V1, searchdocs.V1),
	flow.Models("evidence_ranker"),
	flow.Edges(
		flow.StartAt(BuildQuery),
		flow.Edge(MergeEvidence, RankEvidence),
		flow.Edge(RankEvidence, flow.Finish(ProjectEvidence)),
	),
	flow.Parallel("searches", BuildQuery, SearchCode, SearchDocs).
		OnBranchOutcomes("succeeded", "failed").
		Join(MergeEvidence),
)
