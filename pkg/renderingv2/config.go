package renderingv2

import "github.com/aerth/mostly/mllm"

// Config holds all rendering preferences for Renderer.
//
// Zero value is usable: everything shown, no truncation, no folding.
type Config struct {
	// HideThink hides reasoning/thinking blocks in assistant messages.
	HideThink bool

	// HideToolCalls hides tool call blocks in assistant messages.
	HideToolCalls bool

	// HideUsageStats hides usage/timing stats at the bottom of messages.
	HideUsageStats bool

	// TruncateLogToolOutChars truncates tool output content to this many chars.
	// 0 = no truncation, -1 = hide tool output entirely.
	TruncateLogToolOutChars int

	// HideToolOut hides tool-role messages entirely when set,
	// unless ToolName == "edit_replace".
	HideToolOut bool
}

// DefaultConfig returns a Config with everything shown (previous
// mllm.Defaults behavior).
func DefaultConfig() Config {
	return Config{
		HideThink:               false,
		HideToolCalls:           false,
		HideUsageStats:          false,
		TruncateLogToolOutChars: 0,
		HideToolOut:             false,
	}
}

// Stats mirrors mllm.Stats for convenience.
type Stats = mllm.Stats

var NewStats = mllm.NewStats
