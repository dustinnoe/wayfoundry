package reportandclose

import "testing"

func TestInitReporting(t *testing.T) {
	st, err := InitReporting(nil, Input{
		IncidentID:     "INC-SEC-102-1001",
		JiraKey:        "SEC-102",
		SlackChannel:   "#secops",
		ResolutionMode: "contained",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.JiraKey != "SEC-102" || st.ResolutionMode != "contained" {
		t.Fatalf("unexpected state: %+v", st)
	}
}
