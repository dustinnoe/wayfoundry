package askllm

import "testing"

func TestPresentAnswer(t *testing.T) {
	out, err := PresentAnswer(nil, State{
		Input:  Input{Question: "Why determinism?"},
		Answer: "It enables reliable replay and auditing.",
	})
	if err != nil {
		t.Fatalf("PresentAnswer failed: %v", err)
	}
	if out.Answer != "It enables reliable replay and auditing." {
		t.Fatalf("unexpected answer: %q", out.Answer)
	}
}
