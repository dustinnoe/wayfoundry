package incidentresponse

import "testing"

func TestRouteSeverity(t *testing.T) {
	r, err := RouteSeverity(nil, State{Severity: "critical", RecommendedAction: "full_containment"})
	if err != nil || string(r) != "full_containment" {
		t.Fatalf("expected full_containment, got %q err=%v", r, err)
	}
	r, err = RouteSeverity(nil, State{Severity: "medium", RecommendedAction: "monitor_only"})
	if err != nil || string(r) != "monitor_only" {
		t.Fatalf("expected monitor_only, got %q err=%v", r, err)
	}
}
