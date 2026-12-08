package evidencesearch

import "testing"

func TestBuildQueryAndProjectEvidence(t *testing.T) {
	st, err := BuildQuery(nil, State{
		Input: Input{Repository: "acme/wayfoundry", Problem: "Checkpoint recovery issue"},
	})
	if err != nil {
		t.Fatalf("BuildQuery failed: %v", err)
	}
	if st.Query != "Checkpoint recovery issue" {
		t.Fatalf("unexpected query: %q", st.Query)
	}
	st.Ranked = []Evidence{{Source: "code", Path: "recovery.go", Summary: "Checks sequence", Line: 42, Rank: 1}}
	out, err := ProjectEvidence(nil, st)
	if err != nil || len(out.Ranked) != 1 {
		t.Fatalf("ProjectEvidence failed: out=%+v err=%v", out, err)
	}
}
