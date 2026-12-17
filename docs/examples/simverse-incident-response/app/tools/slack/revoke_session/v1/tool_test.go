package revokesession

import "testing"

func TestBuildPreview(t *testing.T) {
	prev, err := BuildPreview(nil, Input{UserID: "U00000004", Username: "svc-ci", Reason: "compromised"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if prev.UserID != "U00000004" {
		t.Fatalf("unexpected preview: %+v", prev)
	}
}
