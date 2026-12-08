package main

import "testing"

func TestCLIVersionAndHelp(t *testing.T) {
	if code := run([]string{"version"}); code != 0 {
		t.Fatalf("version: expected exit 0, got %d", code)
	}
	if code := run([]string{"help"}); code != 0 {
		t.Fatalf("help: expected exit 0, got %d", code)
	}
	if code := run([]string{"unknown-cmd"}); code != 2 {
		t.Fatalf("unknown-cmd: expected exit 2, got %d", code)
	}
	if code := run([]string{"serve", "--demo", "--bundle", "."}); code != 2 {
		t.Fatalf("--demo + --bundle: expected exit 2, got %d", code)
	}
	if code := run([]string{"serve", "--repo", ".", "--db", "runtime.db"}); code != 2 {
		t.Fatalf("--repo + --db: expected exit 2, got %d", code)
	}
}
