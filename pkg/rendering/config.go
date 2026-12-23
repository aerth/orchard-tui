package rendering

import (
	"bytes"
	"fmt"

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

// SummaryString formats the stats into a human-readable summary string.
func (st Stats) SummaryString() string {
	var buf bytes.Buffer
	_ = doSummary(&buf, st)
	return buf.String()
}

func doSummary(w *bytes.Buffer, st Stats) error {
	st = NewStats(st.Usage, st.Timings)
	if st.TotalDuration != 0 {
		fmt.Fprintf(w, "total duration:       %v\n", st.TotalDuration)
	}
	usage := st.Usage
	if usage != nil && usage.PromptTokens != nil {
		st.PromptEvalCount = *usage.PromptTokens
	}
	if st.PromptEvalCount != 0 {
		fmt.Fprintf(w, "prompt eval count:    %d token(s)\n", st.PromptEvalCount)
	}
	if st.PromptEvalDuration != 0 {
		fmt.Fprintf(w, "prompt eval duration: %s\n", st.PromptEvalDuration)
	}
	if st.PromptEvalCount != 0 && st.PromptEvalDuration != 0 {
		fmt.Fprintf(w, "prompt eval rate:     %.2f tokens/s\n", float64(st.PromptEvalCount)/st.PromptEvalDuration.Seconds())
	}
	if usage != nil && usage.CompletionTokens != nil {
		st.EvalCount = *usage.CompletionTokens
	}
	if st.EvalCount != 0 {
		fmt.Fprintf(w, "eval count:           %d token(s)\n", st.EvalCount)
	}
	if st.EvalDuration != 0 {
		fmt.Fprintf(w, "eval duration:        %s\n", st.EvalDuration)
		fmt.Fprintf(w, "eval rate:            %.2f tokens/s\n", float64(st.EvalCount)/st.EvalDuration.Seconds())
	}
	return nil
}
