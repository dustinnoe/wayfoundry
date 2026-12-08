package issuetriage

import "testing"

func TestDecideResolution(t *testing.T) {
	route, err := DecideResolution(nil, State{})
	if err != nil || route != "empty" {
		t.Fatalf("expected empty route, got %q err=%v", route, err)
	}
	route, err = DecideResolution(nil, State{
		Evidence: []Evidence{{Source: "code", Path: "recovery.go", Summary: "Checks sequence", Line: 42}},
	})
	if err != nil || route != "create_issue" {
		t.Fatalf("expected create_issue route, got %q err=%v", route, err)
	}
}
