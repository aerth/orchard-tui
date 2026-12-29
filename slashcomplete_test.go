package main

import (
	"sort"
	"testing"
)

func TestSlashCandidates(t *testing.T) {
	if got := slashCandidates("w"); len(got) != 3 || got[0] != "write" || got[1] != "writeall" || got[2] != "writereq" {
		t.Fatalf("slashCandidates(w) = %v", got)
	}
	if got := slashCandidates("help"); len(got) != 1 || got[0] != "help" {
		t.Fatalf("slashCandidates(help) = %v", got)
	}
	if got := slashCandidates("zzz"); len(got) != 0 {
		t.Fatalf("slashCandidates(zzz) = %v", got)
	}
	if got := slashCandidates(""); len(got) != len(SlashCommands()) {
		t.Fatalf("empty prefix should return all commands, got %d", len(got))
	}
	// sorted output
	got := slashCandidates("")
	if !sort.StringsAreSorted(got) {
		t.Fatal("expected sorted output")
	}
}

func TestCompleteSlashPrefix(t *testing.T) {
	tests := []struct {
		in   []string
		want string
	}{
		{[]string{"write", "writeall"}, "write"},
		{[]string{"help"}, "help"},
		{[]string{"exit", "image"}, ""},
		{nil, ""},
	}
	for _, tt := range tests {
		if got := completeSlashPrefix(tt.in); got != tt.want {
			t.Errorf("completeSlashPrefix(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
