package rendering

import (
	"github.com/aerth/mostly/mllm"
)

// Config holds local rendering preferences, replacing mllm.Defaults for
// message-to-markdown formatting. This gives us better control over how
// messages are rendered without relying on the mllm package globals.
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
}

// DefaultConfig returns a Config with sensible defaults matching the
// previous mllm.Defaults behavior (everything shown).
func DefaultConfig() Config {
	return Config{
		HideThink:               false,
		HideToolCalls:           false,
		HideUsageStats:          false,
		TruncateLogToolOutChars: -1,
	}
}

type Stats = mllm.Stats

var NewStats = mllm.NewStats
