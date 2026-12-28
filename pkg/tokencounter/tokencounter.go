// Package tokencounter estimates token counts for chat conversations.
// It is used by tests in pkg/persistent to validate counter accuracy
// against the usage recorded by the API (±10% of usage.TotalTokens).
package tokencounter

import "github.com/aerth/mostly/mllm"

// CountCalibrated is a heuristic counter: content chars divided by a
// calibrated chars-per-token ratio, plus a fixed framing overhead per
// message (real APIs add a few tokens per message). Ratio and overhead
// are calibrated empirically against recorded usage in the test.
const (
	calCharsPerToken = 3
	msgOverhead      = 3
	// baseOverhead accounts for the fixed framing that real APIs prepend
	// to every request but is not present in the persisted conversation:
	// system prompt, tool definitions, chat template, etc.
	baseOverhead = 3500
)

// CountCalibrated estimates conversation tokens by dividing the wire
// payload of every message (content, reasoning, tool calls) by a
// calibrated chars-per-token ratio, plus a fixed framing overhead per
// message and a base overhead for system/tooling framing. Ratio and
// overhead are calibrated empirically against recorded usage in the test.
func CountCalibrated(msgs mllm.ChatMessages) int {
	n := baseOverhead
	for _, m := range msgs {
		n += len(m.Content)/calCharsPerToken + msgOverhead
		n += len(m.Reasoning) / calCharsPerToken
		for _, tc := range m.ToolCalls {
			n += len(tc) / calCharsPerToken
		}
	}
	return n
}
