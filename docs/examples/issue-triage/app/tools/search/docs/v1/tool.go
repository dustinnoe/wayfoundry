// Package docs provides bounded repository documentation search.
package docs

import (
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Reads bounded matching documentation excerpts from one normalized repository scope.
var Tool = tool.Read[Input, Output](
	Run,
	tool.Scope("repository:{repository}"),
)

// Run searches the bounded local documentation index for matching keywords.
func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	index := []Hit{
		{
			Path:    "docs/operate/recovery.md",
			Summary: "L2 recovery verifies the latest committed checkpoint sequence before resuming or reconciling external effects.",
			Line:    24,
		},
		{
			Path:    "docs/operate/effects-and-approvals.md",
			Summary: "Write tools record effect intent and require human approval bound to the exact arguments and scope.",
			Line:    51,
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
