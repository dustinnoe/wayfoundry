package evidencesearch

import (
	searchcode "example.com/issue-triage/internal/wayfoundrygen/bindings/tools/search/code/v1"
	searchdocs "example.com/issue-triage/internal/wayfoundrygen/bindings/tools/search/docs/v1"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// InitSearch initializes private state with empty slices from validated input.
func InitSearch(_ flow.NodeContext, input Input) (State, error) {
	return State{
		Input:  input,
		Code:   []Evidence{},
		Docs:   []Evidence{},
		Merged: []Evidence{},
		Ranked: []Evidence{},
	}, nil
}

// BuildQuery derives one bounded deterministic query from validated state.
func BuildQuery(_ flow.NodeContext, state State) (State, error) {
	q := state.Problem
	if len(q) > 500 {
		q = q[:500]
	}
	state.Query = q
	return state, nil
}

// SearchCode invokes the declared code search read tool.
func SearchCode(ctx flow.NodeContext, state State) (State, error) {
	result := tool.Call(ctx, searchcode.V1, searchcode.Input{
		Repository: state.Repository, Query: state.Query, Limit: 16,
	})
	switch result.Status() {
	case tool.StatusEmpty:
		return state, nil
	case tool.StatusOK:
		output, _ := result.Output()
		for _, hit := range output.Hits {
			state.Code = append(state.Code, Evidence{
				Source: "code", Path: hit.Path, Summary: hit.Summary, Line: hit.Line,
			})
		}
		return state, nil
	default:
		return state, result.Err()
	}
}

// SearchDocs invokes the declared documentation search read tool.
func SearchDocs(ctx flow.NodeContext, state State) (State, error) {
	result := tool.Call(ctx, searchdocs.V1, searchdocs.Input{
		Repository: state.Repository, Query: state.Query, Limit: 16,
	})
	switch result.Status() {
	case tool.StatusEmpty:
		return state, nil
	case tool.StatusOK:
		output, _ := result.Output()
		for _, hit := range output.Hits {
			state.Docs = append(state.Docs, Evidence{
				Source: "docs", Path: hit.Path, Summary: hit.Summary, Line: hit.Line,
			})
		}
		return state, nil
	default:
		return state, result.Err()
	}
}

// MergeEvidence combines parallel branch results in declaration order.
func MergeEvidence(_ flow.NodeContext, branches flow.Branches[State]) (State, error) {
	state := branches.Base()
	codeBranch := branches.At(0)
	docsBranch := branches.At(1)
	if codeBranch.Status() != flow.BranchSucceeded {
		return state, codeBranch.Err()
	}
	if docsBranch.Status() != flow.BranchSucceeded {
		return state, docsBranch.Err()
	}
	code, _ := codeBranch.State()
	docs, _ := docsBranch.State()
	state.Code = code.Code
	state.Docs = docs.Docs
	state.Merged = append(state.Merged, state.Code...)
	state.Merged = append(state.Merged, state.Docs...)
	return state, nil
}

type RankPrompt struct {
	Problem  string     `json:"problem" validate:"required,max=20000"`
	Evidence []Evidence `json:"evidence" validate:"max=32"`
}

type RankedEvidence struct {
	Items []Evidence `json:"items" validate:"max=32"`
}

// RankEvidence ranks merged evidence using the configured model profile.
func RankEvidence(ctx flow.NodeContext, state State) (State, error) {
	ranked, err := model.Structured[RankPrompt, RankedEvidence](
		ctx,
		"evidence_ranker",
		RankPrompt{Problem: state.Problem, Evidence: state.Merged},
	)
	if err != nil {
		return state, err
	}
	if ranked.Items == nil {
		state.Ranked = []Evidence{}
	} else {
		state.Ranked = ranked.Items
	}
	return state, nil
}

// ProjectEvidence returns ranked evidence across the public contract boundary.
func ProjectEvidence(_ flow.NodeContext, state State) (Output, error) {
	return Output{Ranked: state.Ranked}, nil
}
