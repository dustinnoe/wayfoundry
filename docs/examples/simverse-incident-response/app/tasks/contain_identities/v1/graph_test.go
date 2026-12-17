package containidentities

import "testing"

func TestSelectTokensAndKey(t *testing.T) {
	items, err := SelectTokens(nil, State{Input: Input{CompromisedTokens: []string{"tok-ci-001", "tok-ci-002"}}})
	if err != nil || len(items) != 2 {
		t.Fatalf("expected 2 token items, got %+v err=%v", items, err)
	}
	if TokenKey(items[0]) != "tok-ci-001" || TokenKey(items[1]) != "tok-ci-002" {
		t.Fatalf("unexpected token keys: %+v", items)
	}
}
