// Package mutate defines a write-effect tool that only Task graphs may invoke.
package mutate

import "github.com/dustinnoe/wayfoundry/wayfoundry/tool"

// Mutates an external record under a scoped resource boundary.
var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("record:{record_id}"),
	tool.NeverAutoRetry(),
)

// Run applies the record mutation.
func Run(_ tool.Context, _ Input) tool.Outcome[Output] {
	return tool.OK(Output{Updated: true})
}
