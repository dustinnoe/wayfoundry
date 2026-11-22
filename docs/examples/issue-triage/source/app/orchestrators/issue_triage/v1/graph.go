// Package issuetriage coordinates evidence, approval, and issue resolution.
package issuetriage

// Graph: Coordinate issue triage. Calls bounded evidence and resolution children, returns empty when no evidence supports creation, commits one summary artifact, and preserves child outcome certainty.
var Graph = flow.Orchestrator[Input, State, Output](
    flow.Seq(
        ReceiveIssue,
        flow.Call(GatherEvidence, evidencesearch.V1).Merge(MergeEvidence),
        flow.Switch(DecideResolution).
            Case("create_issue", flow.Call(ResolveIssue, resolveissue.V1).Merge(MergeResolution)).
            Default(SkipResolution),
        CommitSummary,
        flow.Finish(Summarize),
    ),
)
