package removecollaborator

import "testing"

func TestBuildPreview(t *testing.T) {
	prev, err := BuildPreview(nil, Input{Owner: "acme", Repo: "payments-api", Username: "svc-ci", Reason: "compromised"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if prev.Repository != "acme/payments-api" || prev.Username != "svc-ci" {
		t.Fatalf("unexpected preview: %+v", prev)
	}
}
