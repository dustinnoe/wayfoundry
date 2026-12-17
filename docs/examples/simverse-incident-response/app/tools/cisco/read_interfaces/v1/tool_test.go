package readinterfaces

import "testing"

func TestInputContract(t *testing.T) {
	in := Input{DeviceID: "sw01"}
	if in.DeviceID != "sw01" {
		t.Fatalf("unexpected input: %+v", in)
	}
}
