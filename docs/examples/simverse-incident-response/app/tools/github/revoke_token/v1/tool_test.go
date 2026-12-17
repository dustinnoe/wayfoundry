package revoketoken

import "testing"

func TestBuildPreview(t *testing.T) {
	prev, err := BuildPreview(nil, Input{TokenID: "tok-ci-001", Reason: "leaked"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if prev.TokenID != "tok-ci-001" {
		t.Fatalf("unexpected preview: %+v", prev)
	}
}
