package containnetwork

import "testing"

func TestRouteVerification(t *testing.T) {
	r, err := RouteVerification(nil, State{FirewallVerified: true, SwitchVerified: false})
	if err != nil || string(r) != "retry" {
		t.Fatalf("expected retry when switch not verified, got %q err=%v", r, err)
	}
	r, err = RouteVerification(nil, State{FirewallVerified: true, SwitchVerified: true})
	if err != nil || string(r) != "converged" {
		t.Fatalf("expected converged when both devices verified, got %q err=%v", r, err)
	}
}
