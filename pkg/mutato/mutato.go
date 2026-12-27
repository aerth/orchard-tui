// Package mutato implements the Mutation Hook concept: an ordered chain of
// convo-mutation handlers (same signature as PreTextHookEditP2-style hooks)
// run per request round.
//
// Cache philosophy: most handlers pass the slice through unchanged (or append
// a sticky tail message), keeping the cached prefix intact. Only handlers
// that actually mutate (reorder, shrink, compress) pay the cache-bust cost,
// and they should do so only when triggered (user opt-in, staleness, etc).
//
// Handlers run in registration order; ordering matters: shrink/compress
// first, then append stickies, then reorders — appending after a compress
// avoids re-paying for content that was just dropped.
package mutato

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/aerth/mostly/mllm"
)

// Hook is the mutation handler signature (same shape as orchard's
// PreTextHookEditP2 / PreTextHookEditP1 hooks, so handlers are portable
// between slots).
type Hook func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error)

// Manager holds an ordered registry of mutation hooks.
type Manager struct {
	mu   sync.Mutex
	name []string
	fns  []Hook
}

// New returns an empty Manager.
func New() *Manager { return &Manager{} }

// RegisterHook adds fn to the end of the chain and returns an unregister
// func (safe to call multiple times; no-op after first call).
func (m *Manager) RegisterHook(name string, fn Hook) func() {
	m.mu.Lock()
	m.name = append(m.name, name)
	m.fns = append(m.fns, fn)
	m.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			if i := slices.Index(m.name, name); i >= 0 {
				m.name = append(m.name[:i], m.name[i+1:]...)
				m.fns = append(m.fns[:i], m.fns[i+1:]...)
			}
		})
	}
}

// Run executes every registered hook in order, threading convo through each.
// A hook error aborts the chain and is returned wrapped with the hook name.
func (m *Manager) Run(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
	m.mu.Lock()
	fns := slices.Clone(m.fns)
	m.mu.Unlock()
	for i, fn := range fns {
		var err error
		convo, err = fn(ctx, convo)
		if err != nil {
			return nil, fmt.Errorf("mutato hook %d (%s): %w", i, m.name[i], err)
		}
	}
	return convo, nil
}
