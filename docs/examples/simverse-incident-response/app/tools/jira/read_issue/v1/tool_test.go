package readissue

import "testing"

func TestInputContract(t *testing.T) {
	in := Input{IssueKey: "SEC-102"}
	if in.IssueKey != "SEC-102" {
		t.Fatalf("unexpected input: %+v", in)
	}
}
