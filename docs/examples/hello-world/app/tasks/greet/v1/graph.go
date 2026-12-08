package greet

import "github.com/dustinnoe/wayfoundry/wayfoundry/flow"

// Normalizes a name and formats a deterministic greeting with a recorded timestamp.
var Graph = flow.Task[Input, State, Output](
	flow.Chain(
		NormalizeName,
		BuildGreeting,
		flow.Finish(PresentGreeting),
	),
)
