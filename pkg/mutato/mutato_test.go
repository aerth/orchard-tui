package mutato

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/aerth/mostly/mllm"
)

func msg(role, content string) mllm.ChatMessage {
	return mllm.ChatMessage{Message: mllm.Message{Role: role, Content: content}}
}

func equalConvo(a, b mllm.ChatMessages) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Role != b[i].Role || a[i].Content != b[i].Content {
			return false
		}
	}
	return true
}

func TestEmptyManagerPassesThrough(t *testing.T) {
	m := New()
	convo := mllm.ChatMessages{msg("user", "hi")}
	got, err := m.Run(context.Background(), convo)
	if err != nil {
		t.Fatal(err)
	}
	if !equalConvo(got, convo) {
		t.Fatalf("expected unchanged convo, got %v", got)
	}
}

func TestChainOrderAndPassthrough(t *testing.T) {
	m := New()
	var order []string
	// passthrough hook
	m.RegisterHook("passthrough", func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		order = append(order, "passthrough")
		return convo, nil // no mutation, no cache cost
	})
	// appending hook (sticky tail message pattern)
	m.RegisterHook("sticky", func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		order = append(order, "sticky")
		return append(convo, msg("user", "fresh content")), nil
	})
	convo := mllm.ChatMessages{msg("system", "mission"), msg("user", "hello")}
	got, err := m.Run(context.Background(), convo)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(order, []string{"passthrough", "sticky"}) {
		t.Fatalf("unexpected order: %v", order)
	}
	if len(got) != 3 || got[2].Content != "fresh content" {
		t.Fatalf("sticky not appended: %v", got)
	}
	// prefix unchanged => cached prefix still valid
	if got[0].Content != "mission" || got[1].Content != "hello" {
		t.Fatal("prefix mutated")
	}
}

func TestUnregister(t *testing.T) {
	m := New()
	un := m.RegisterHook("a", func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		return append(convo, msg("user", "a")), nil
	})
	m.RegisterHook("b", func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		return append(convo, msg("user", "b")), nil
	})
	un()
	un() // idempotent
	got, err := m.Run(context.Background(), mllm.ChatMessages{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Content != "b" {
		t.Fatalf("unregister failed: %v", got)
	}
}

func TestHookErrorAbortsChain(t *testing.T) {
	m := New()
	boom := errors.New("boom")
	var reached bool
	m.RegisterHook("bad", func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		return nil, boom
	})
	m.RegisterHook("after", func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		reached = true
		return convo, nil
	})
	_, err := m.Run(context.Background(), mllm.ChatMessages{})
	if !errors.Is(err, boom) {
		t.Fatalf("expected wrapped boom, got %v", err)
	}
	if reached {
		t.Fatal("chain continued after error")
	}
}

func TestConcurrentRegistration(t *testing.T) {
	m := New()
	done := make(chan struct{})
	go func() {
		defer close(done)
		m.RegisterHook("x", func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
			return convo, nil
		})
	}()
	_, err := m.Run(context.Background(), mllm.ChatMessages{})
	<-done
	if err != nil {
		t.Fatal(err)
	}
}
