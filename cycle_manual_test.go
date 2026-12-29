package main

import "testing"

func TestCycleWrit(t *testing.T) {
	sc := slashCompletion{candidates: []string{"write", "writeall"}, typed: "/writ"}
	if got := sc.cycle(); got != "write" {
		t.Fatalf("first tab: got %q, want write", got)
	}
	if got := sc.cycle(); got != "writeall" {
		t.Fatalf("second tab: got %q, want writeall", got)
	}
	sc2 := slashCompletion{candidates: []string{"write", "writeall"}, typed: "/write"}
	if got := sc2.cycle(); got != "writeall" {
		t.Fatalf("third tab: got %q, want writeall", got)
	}
}
