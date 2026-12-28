package persistent

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aerth/mostly/mllm"
	"gorm.io/gorm"
)

// LongestUntruncatedThread finds the longest thread whose assistant
// prompt_tokens count never decreased between consecutive assistant
// messages. A decrease means the history was truncated (limit-db or
// /truncate), so such threads are skipped. Returns the thread ID and
// its messages in chronological order.
//
// Used for testing the tokencounter
func LongestUntruncatedThread(ctx context.Context, db *gorm.DB) (thread string, convo mllm.ChatMessages, err error) {
	if db == nil {
		return "", nil, fmt.Errorf("persistent: nil db")
	}
	threads, err := allThreads(ctx, db)
	if err != nil {
		return "", nil, err
	}
	slog.Debug("persistent: found threads", "n", len(threads))
	best, bestLen := "", 0
	for _, t := range threads {
		convo, err = threadConvo(ctx, db, t)
		if err != nil {
			slog.Warn("persistent: read thread", "thread", t, "err", err)
			continue
		}
		if !monotonicTokens(convo) {
			continue
		}
		if len(convo) > bestLen {
			best, bestLen = t, len(convo)
			slog.Info("persistent: candidate thread", "thread", t, "messages", len(convo))
		}
	}
	if best == "" {
		return "", nil, fmt.Errorf("persistent: no untouched thread found")
	}
	convo, err = threadConvo(ctx, db, best)
	return best, convo, err
}

func allThreads(ctx context.Context, db *gorm.DB) ([]string, error) {
	var rows []string
	err := db.Raw("SELECT DISTINCT thread FROM chat_messages WHERE thread IS NOT NULL AND thread != ''").Scan(&rows).Error
	return rows, err
}

func threadConvo(ctx context.Context, db *gorm.DB, thread string) (mllm.ChatMessages, error) {
	var convo mllm.ChatMessages
	err := db.Where("thread = ?", thread).Order("created_at asc").Find(&convo).Error
	return convo, err
}

// monotonicTokens reports whether the prompt_tokens of consecutive
// assistant messages never decreases. Truncation (limit-db / /truncate)
// drops older messages, which drops the prompt token count, so a
// non-monotonic series means the thread was truncated at some point.
func monotonicTokens(convo mllm.ChatMessages) bool {
	prev := -1
	for i := range convo {
		c := convo[i]
		if c.Role != "assistant" || c.Usage == nil || c.Usage.PromptTokens == nil {
			continue
		}
		if *c.Usage.PromptTokens < prev {
			return false
		}
		prev = *c.Usage.PromptTokens
	}
	return true
}
