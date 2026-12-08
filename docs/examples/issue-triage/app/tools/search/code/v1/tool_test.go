package code

import (
	"testing"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func TestRunMatchesCode(t *testing.T) {
	out := Run(nil, Input{Repository: "acme/wayfoundry", Query: "checkpoint recovery", Limit: 5})
	if out.Status() != tool.StatusOK {
		t.Fatalf("expected ok, got %s", out.Status())
	}
	v, ok := out.Output()
	if !ok || len(v.Hits) == 0 {
		t.Fatalf("expected at least one hit, got %+v", v)
	}
}
