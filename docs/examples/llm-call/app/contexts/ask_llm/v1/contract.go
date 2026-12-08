package askllm

// Input is the validated caller input for the ask_llm context graph.
type Input struct {
	Question string `json:"question" validate:"required,max=1000"`
}

// State holds the graph scratchpad across nodes.
type State struct {
	Input
	Answer string `json:"answer" validate:"max=2000"`
}

// Output is the typed structured answer returned by flow.Finish.
type Output struct {
	Answer string `json:"answer" validate:"required,max=2000"`
}
