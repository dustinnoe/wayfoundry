// Package evidencesearch gathers bounded read-only evidence for a report.
package evidencesearch

// Graph: Gather issue evidence. Reads code and documentation in parallel, joins in declaration order, and returns bounded ranked evidence without mutation.
var Graph = flow.ContextGraph[Input, State, Output](
    flow.Uses(searchcode.V1, searchdocs.V1),
    flow.Models("evidence_ranker"),
    flow.Seq(
        BuildQuery,
        flow.Par(SearchCode, SearchDocs).Join(MergeEvidence),
        RankEvidence,
        flow.Finish(ProjectEvidence),
    ),
)
