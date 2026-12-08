package resolveissue

import (
	"testing"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
)

func TestConfirmResult(t *testing.T) {
	id := "ISSUE-1234"
	url := wayfoundry.URI("https://issues.example.invalid/acme/wayfoundry/issues/ISSUE-1234")
	out, err := ConfirmResult(nil, State{
		IssueID: &id,
		URL:     &url,
	})
	if err != nil {
		t.Fatalf("ConfirmResult failed: %v", err)
	}
	if out.IssueID != "ISSUE-1234" {
		t.Fatalf("unexpected IssueID: %q", out.IssueID)
	}
}
