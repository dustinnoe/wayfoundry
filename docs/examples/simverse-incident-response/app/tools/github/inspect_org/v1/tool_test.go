package inspectorg

import "testing"

func TestInputContract(t *testing.T) {
	in := Input{Org: "acme"}
	if in.Org != "acme" {
		t.Fatalf("unexpected input: %+v", in)
	}
}
