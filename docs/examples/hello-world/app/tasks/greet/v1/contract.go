package greet

// Input is the validated caller input for the greet task graph.
type Input struct {
	Name string `json:"name" validate:"required,max=100"`
}

// State holds the graph scratchpad passed between deterministic nodes.
type State struct {
	Input
	NormalizedName string `json:"normalized_name" validate:"max=100"`
	Greeting       string `json:"greeting" validate:"max=200"`
	GreetedAt      string `json:"greeted_at" validate:"max=64"`
}

// Output is the typed public result projected by flow.Finish.
type Output struct {
	Greeting  string `json:"greeting" validate:"required,max=200"`
	GreetedAt string `json:"greeted_at" validate:"required,max=64"`
}
