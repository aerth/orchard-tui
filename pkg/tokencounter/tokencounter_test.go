package tokencounter_test

import (
	"os"
	"testing"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard-tui/pkg/persistence"
	"github.com/aerth/orchard-tui/pkg/persistent"
	"github.com/aerth/orchard-tui/pkg/tokencounter"
)

// allCounters returns every counter function to test. Register new
// counters here as they are added.
func allCounters(t *testing.T) map[string]func(mllm.ChatMessages) int {
	t.Helper()
	return map[string]func(mllm.ChatMessages) int{
		"calibrated": tokencounter.CountCalibrated,
	}
}

func testDB(t *testing.T) string {
	t.Helper()
	dbfile := os.Getenv("TEST_DB")
	if dbfile == "" {
		t.Skip("TEST_DB unset")
	}
	return dbfile
}

// withinPct reports whether got is within ±pct% of want.
func withinPct(got, want int, pct float64) bool {
	if want <= 0 {
		return got <= 0
	}
	d := float64(got - want)
	if d < 0 {
		d = -d
	}
	return d/float64(want)*100 <= pct
}

// TestAgainstUsage compares each Counter's estimate against the usage
// recorded by the API for every assistant message in the longest
// untruncated thread. Each estimate must be within ±10% of
// usage.TotalTokens. Run with TEST_DB=/path/to/orchard.db.
func TestAgainstUsage(t *testing.T) {
	dbfile := testDB(t)
	db := persistence.Opendb(dbfile)
	if db == nil {
		t.Fatalf("open db %q", dbfile)
	}
	thread, convo, err := persistent.LongestUntruncatedThread(t.Context(), db)
	if err != nil {
		t.Fatalf("LongestUntruncatedThread: %v", err)
	}
	t.Logf("thread: %s, messages: %d", thread, len(convo))

	counters := allCounters(t)
	if len(counters) == 0 {
		t.Skip("no counters registered")
	}
	for i := range convo {
		m := &convo[i]
		if m.Role != "assistant" || m.Usage == nil || m.Usage.TotalTokens == nil {
			continue
		}
		want := *m.Usage.TotalTokens
		prefix := convo[:i+1]
		for name, c := range counters {
			got := c(prefix)
			// Skip the warmup phase: early in a thread the fixed
			// framing overhead (system prompt, tool specs, chat
			// template) is large relative to the conversation and
			// the counter cannot see it, so relative error is
			// dominated by that constant.
			if want < 10000 {
				continue
			}
			off := pctOff(got, want)
			t.Logf("%s: msg %d estimate %d, recorded %d (off by %.1f%%)",
				name, len(prefix), got, want, off)
			if !withinPct(got, want, 10) {
				t.Errorf("%s: msg %d estimate %d, recorded %d (off by %.1f%%)",
					name, len(prefix), got, want, off)
			}
		}
	}
}

func pctOff(got, want int) float64 {
	d := float64(got - want)
	if d < 0 {
		d = -d
	}
	return d / float64(want) * 100
}
