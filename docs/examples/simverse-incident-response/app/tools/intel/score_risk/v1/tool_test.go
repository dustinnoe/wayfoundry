package scorerisk

import (
	"testing"

	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

func TestScoreRiskExtractsIOCs(t *testing.T) {
	out := Run(nil, Input{
		JiraKey:         "SEC-102",
		JiraPriority:    "Critical",
		JiraSummary:     "Active C2 beacon 198.51.100.44 from sw01 GigabitEthernet1/0/2",
		JiraDescription: "Compromised svc-ci (U00000004) in acme/payments-api with tok-ci-001 and tok-ci-002",
		JiraLabels:      []string{"incident", "c2", "leaked-token"},
		ActiveTokenIDs:  []string{"tok-ci-001", "tok-ci-002"},
	})
	if out.Status() != tool.StatusOK {
		t.Fatalf("expected OK, got %s", out.Status())
	}
	v, ok := out.Output()
	if !ok || v.Severity != "critical" || v.SuspectedC2IP != "198.51.100.44" || v.SuspectedSwitchPort != "GigabitEthernet1/0/2" || len(v.CompromisedTokens) != 2 || v.CompromisedSlackID != "U00000004" {
		t.Fatalf("unexpected score output: %+v", v)
	}
}
