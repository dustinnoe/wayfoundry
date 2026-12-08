package greet

import (
	"fmt"
	"strings"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

// NormalizeName trims leading/trailing whitespace and collapses internal spaces.
func NormalizeName(_ flow.NodeContext, state State) (State, error) {
	state.NormalizedName = strings.Join(strings.Fields(state.Name), " ")
	return state, nil
}

// BuildGreeting formats the greeting and reads a replay-safe timestamp from NodeContext.
func BuildGreeting(ctx flow.NodeContext, state State) (State, error) {
	now, err := ctx.Now("greeted_at")
	if err != nil {
		return state, err
	}
	state.Greeting = fmt.Sprintf("Hello, %s!", state.NormalizedName)
	state.GreetedAt = now.UTC().Format(time.RFC3339)
	return state, nil
}

// PresentGreeting projects final state to the public Output contract.
func PresentGreeting(_ flow.NodeContext, state State) (Output, error) {
	return Output{
		Greeting:  state.Greeting,
		GreetedAt: state.GreetedAt,
	}, nil
}
