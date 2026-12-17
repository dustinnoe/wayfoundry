package readpolicy

import "testing"

func TestInputContract(t *testing.T) {
	in := Input{DeviceID: "fw01"}
	if in.DeviceID != "fw01" {
		t.Fatalf("unexpected input: %+v", in)
	}
}
