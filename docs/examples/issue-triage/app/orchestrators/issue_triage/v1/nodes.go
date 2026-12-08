package issuetriage

import (
	evidencesearch "example.com/issue-triage/internal/wayfoundrygen/bindings/contexts/evidence_search/v1"
	resolveissue "example.com/issue-triage/internal/wayfoundrygen/bindings/tasks/resolve_issue/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/artifact"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// ReceiveIssue initializes private state from validated public input.
func ReceiveIssue(_ flow.NodeContext, input Input) (State, error) {
	return State{
		Input:    input,
		Evidence: []Evidence{},
	}, nil
}

// GatherEvidence maps parent state to the evidence-search child input.
func GatherEvidence(state State) (evidencesearch.Input, error) {
	return evidencesearch.Input{
		Repository: state.Repository,
		Problem:    state.Title + "\n\n" + state.Description,
	}, nil
}

// MergeEvidence reduces ranked child evidence into parent state.
func MergeEvidence(_ flow.NodeContext, state State, child evidencesearch.Output) (State, error) {
	state.Evidence = make([]Evidence, 0, len(child.Ranked))
	for _, item := range child.Ranked {
		state.Evidence = append(state.Evidence, Evidence{
			Source: item.Source, Path: item.Path, Summary: item.Summary, Line: item.Line,
		})
	}
	return state, nil
}

// DecideResolution chooses whether to create an issue from committed evidence.
func DecideResolution(_ flow.NodeContext, state State) (flow.Route, error) {
	if len(state.Evidence) == 0 {
		return flow.Route("empty"), nil
	}
	return flow.Route("create_issue"), nil
}

// ResolveIssue maps parent state to the resolve-issue child input.
func ResolveIssue(state State) (resolveissue.Input, error) {
	return resolveissue.Input{
		RequestID:  state.RequestID,
		Repository: state.Repository,
		Title:      state.Title,
		Body:       state.Description,
	}, nil
}

// MergeResolution stores the confirmed issue ID in parent state.
func MergeResolution(_ flow.NodeContext, state State, child resolveissue.Output) (State, error) {
	id := child.IssueID
	state.CreatedIssueID = &id
	state.Resolution = "issue_created"
	return state, nil
}

// SkipResolution leaves state unchanged when no issue should be created.
func SkipResolution(_ flow.NodeContext, state State) (State, error) {
	state.Resolution = "skipped"
	return state, nil
}

// CommitSummary commits the run-owned summary before its reference enters state.
func CommitSummary(ctx flow.NodeContext, state State) (State, error) {
	ref, err := artifact.CommitJSON(
		ctx,
		"issue_triage_summary",
		artifact.Confidential,
		state,
	)
	if err != nil {
		return state, err
	}
	state.SummaryArtifact = &ref
	return state, nil
}

// Summarize projects public output without performing effects.
func Summarize(_ flow.NodeContext, state State) (Output, error) {
	if state.SummaryArtifact == nil {
		return Output{}, flow.Fail(tool.NewFailure("SUMMARY_ARTIFACT_MISSING", tool.FailureBug, "summary artifact is missing"))
	}
	if state.CreatedIssueID == nil {
		return Output{}, flow.Empty()
	}
	return Output{IssueID: *state.CreatedIssueID, SummaryArtifact: *state.SummaryArtifact}, nil
}
