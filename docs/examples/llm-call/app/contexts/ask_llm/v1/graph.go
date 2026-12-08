package askllm

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

// Sends a single question to the configured LLM profile and returns a structured answer.
var Graph = flow.ContextGraph[Input, State, Output](
	flow.Models("assistant"),
	flow.Chain(
		AskModel,
		flow.Finish(PresentAnswer),
	),
)
