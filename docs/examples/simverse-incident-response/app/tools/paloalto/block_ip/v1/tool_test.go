package blockip

import "testing"

func TestBuildPreview(t *testing.T) {
	prev, err := BuildPreview(nil, Input{DeviceID: "fw01", RuleName: "block-c2-198-51-100-44", DestinationIP: "198.51.100.44", Reason: "C2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if prev.RuleName != "block-c2-198-51-100-44" || prev.DestinationIP != "198.51.100.44" {
		t.Fatalf("unexpected preview: %+v", prev)
	}
}
