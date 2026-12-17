package investigateincident

import "testing"

func TestInitInvestigation(t *testing.T) {
	st, err := InitInvestigation(nil, Input{
		IncidentID:   "INC-SEC-102-1001",
		JiraKey:      "SEC-102",
		Org:          "acme",
		SlackChannel: "#secops",
		FirewallID:   "fw01",
		SwitchID:     "sw01",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.JiraKey != "SEC-102" || st.FirewallID != "fw01" {
		t.Fatalf("unexpected state: %+v", st)
	}
}
