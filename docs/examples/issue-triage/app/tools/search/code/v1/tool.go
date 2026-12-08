// Package code provides bounded repository code search.
package code

import (
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Reads bounded matching code excerpts from one normalized repository scope.
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("repository:{repository}"),
)

// Run searches the bounded local code index for matching keywords.
func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	index := []Hit{
		{
			Path:    "internal/engine/recovery.go",
			Summary: "RecoverAll reloads L2 checkpoints and reconciles pending write operations before resuming.",
			Line:    42,
		},
		{
			Path:    "internal/store/sqlite.go",
			Summary: "AppendEvents enforces contiguous event sequence numbers and rejects duplicate commits.",
			Line:    188,
		},
		{
			Path:    "internal/engine/effects.go",
			Summary: "InvokeTool records effect intent and approval binding before executing write tools.",
			Line:    315,
		},
	}
	terms := strings.Fields(strings.ToLower(in.Query))
	hits := make([]Hit, 0, len(index))
	for _, entry := range index {
		haystack := strings.ToLower(entry.Path + " " + entry.Summary)
		for _, term := range terms {
			if len(term) >= 4 && strings.Contains(haystack, term) {
				hits = append(hits, entry)
				break
			}
		}
		if int64(len(hits)) >= in.Limit {
			break
		}
	}
	if len(hits) == 0 {
		return tool.Empty[Output]()
	}
	return tool.OK(Output{Hits: hits})
}
