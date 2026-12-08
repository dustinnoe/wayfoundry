package create

import (
	"testing"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func TestRunCreatesIssue(t *testing.T) {
	out := Run(nil, Input{
		RequestID:  "req-1042",
		Repository: "acme/wayfoundry",
		Title:      "Test issue",
		Body:       "Details",
	})
	if out.Status() != tool.StatusOK {
		t.Fatalf("expected ok, got %s", out.Status())
	}
	v, ok := out.Output()
	if !ok || !v.Created || v.IssueID == "" {
		t.Fatalf("unexpected output: %+v", v)
	}
}
