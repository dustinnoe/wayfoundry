package postalert

import "testing"

func TestBuildPreview(t *testing.T) {
	prev, err := BuildPreview(nil, Input{Channel: "secops", Message: "Incident contained"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if prev.Channel != "#secops" || prev.Message != "Incident contained" {
		t.Fatalf("unexpected preview: %+v", prev)
	}
}
