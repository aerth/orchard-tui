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
	calCharsPerToken = 4
	msgOverhead      = 3
)

// CountCalibrated estimates conversation tokens as total content bytes
// divided by a chars-per-token ratio plus per-message overhead.
func CountCalibrated(msgs mllm.ChatMessages) int {
	n := 0
	for _, m := range msgs {
		n += len(m.Content)/calCharsPerToken + msgOverhead
	}
	return n
}
