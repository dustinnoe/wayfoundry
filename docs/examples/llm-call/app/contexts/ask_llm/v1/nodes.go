package askllm

import (
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
)

// PromptView is the bounded view passed to prompt_ask_model.md.tmpl.
type PromptView struct {
	Question string `json:"question" validate:"required,max=1000"`
}

// AnswerResponse is the structured JSON contract enforced on the model reply.
type AnswerResponse struct {
	Answer string `json:"answer" validate:"required,max=2000"`
}

// AskModel invokes the declared "assistant" model profile with PromptView.
func AskModel(ctx flow.NodeContext, state State) (State, error) {
	resp, err := model.Structured[PromptView, AnswerResponse](ctx, "assistant", PromptView{
		Question: state.Question,
	})
	if err != nil {
		return state, err
	}
	state.Answer = resp.Answer
	return state, nil
}

// PresentAnswer projects final state to the public Output contract.
func PresentAnswer(_ flow.NodeContext, state State) (Output, error) {
	return Output{Answer: state.Answer}, nil
}
