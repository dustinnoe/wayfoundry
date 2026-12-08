package greet

import (
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
)

type fixedNowContext struct {
	flow.NodeContext
	now time.Time
}

func (c fixedNowContext) Now(_ string) (time.Time, error) {
	return c.now, nil
}

func TestGreetNodesDeterministic(t *testing.T) {
	st, err := NormalizeName(nil, State{Input: Input{Name: "  Ada   Lovelace  "}})
	if err != nil {
		t.Fatalf("NormalizeName failed: %v", err)
	}
	if st.NormalizedName != "Ada Lovelace" {
		t.Fatalf("expected %q, got %q", "Ada Lovelace", st.NormalizedName)
	}

	fixedTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	st, err = BuildGreeting(fixedNowContext{now: fixedTime}, st)
	if err != nil {
		t.Fatalf("BuildGreeting failed: %v", err)
	}

	out, err := PresentGreeting(nil, st)
	if err != nil {
		t.Fatalf("PresentGreeting failed: %v", err)
	}
	if out.Greeting != "Hello, Ada Lovelace!" {
		t.Fatalf("expected greeting %q, got %q", "Hello, Ada Lovelace!", out.Greeting)
	}
	if out.GreetedAt != "2026-01-01T00:00:00Z" {
		t.Fatalf("expected greeted_at %q, got %q", "2026-01-01T00:00:00Z", out.GreetedAt)
	}
}
