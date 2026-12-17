package readchannel

import "testing"

func TestInputContract(t *testing.T) {
	in := Input{Channel: "#secops"}
	if in.Channel != "#secops" {
		t.Fatalf("unexpected input: %+v", in)
	}
}
