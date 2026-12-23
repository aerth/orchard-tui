package rendering

import (
	"testing"
	"uuid"

	"github.com/aerth/mostly/mllm"
)

func TestFoldToggle(t *testing.T) {
	id := uuid.New()
	cm := mllm.ChatMessage{
		Message: mllm.Message{
			Role:    "assistant",
			Content: "Hello world\nsecond line",
		},
	}
	cm.MessageID = id
	s := id.String()

	// not folded initially
	if IsFolded(s) {
		t.Fatal("expected not folded initially")
	}
	// folded summary is multi-line when expanded
	full := FormatMessage(cm)
	if full == "" || full == "(Empty)" {
		t.Fatalf("expected full render, got %q", full)
	}
	// toggle fold on
	ToggleFold(s)
	if !IsFolded(s) {
		t.Fatal("expected folded after toggle")
	}
	folded := FormatMessage(cm)
	if folded != "▸ assistant: Hello world" {
		t.Fatalf("unexpected folded summary: %q", folded)
	}
	// toggle fold off
	ToggleFold(s)
	if IsFolded(s) {
		t.Fatal("expected unfolded after second toggle")
	}
	if FormatMessage(cm) != full {
		t.Fatal("expected full render after unfold")
	}
	// cleanup
	ClearFolded()
	if IsFolded(s) {
		t.Fatal("ClearFolded did not clear")
	}
}

func TestConfigToggle(t *testing.T) {
	if GetConfig().HideUsageStats {
		t.Fatal("expected usage stats shown by default")
	}
	SetHideUsageStats(true)
	if !GetConfig().HideUsageStats {
		t.Fatal("expected usage stats hidden after SetHideUsageStats(true)")
	}
	SetHideUsageStats(false)
	if GetConfig().HideUsageStats {
		t.Fatal("expected usage stats shown after SetHideUsageStats(false)")
	}
}
