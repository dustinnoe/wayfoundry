package shutdownport

import "testing"

func TestBuildPreview(t *testing.T) {
	prev, err := BuildPreview(nil, Input{DeviceID: "sw01", Interface: "GigabitEthernet1/0/2", Reason: "C2 beacon"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if prev.Interface != "GigabitEthernet1/0/2" {
		t.Fatalf("unexpected preview: %+v", prev)
	}
}
