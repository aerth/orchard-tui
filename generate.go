package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/uistream"
)

// SystemMessageUpdate sent to UI thread for page4
type SystemMessageUpdate string

// startGen prepares the request for a new orchard run
func startGen(ctx context.Context, e orchard.Config, actualconvo mllm.ChatMessages, pending *uistream.PendingStreamTUI) {
	slog.Info("Starting gen", "lenTop", len(actualconvo.Top().Content), "top", actualconvo.Top().Content)

	global.cancelGen(fmt.Errorf("startGen cancelled previous")) // one gen at a time
	if len(actualconvo) == 0 || actualconvo[0].Role == "" {
		slog.Error("cant stream empty convo", "size", len(actualconvo), "messages", actualconvo)
		global.SendFunc(fmt.Errorf("cant stream empty convo, size=%d", len(actualconvo)))
		return
	}
	ctx, global.cancelGen = context.WithCancelCause(ctx)
	slog.Info("starting", "size_convo", len(actualconvo), "top", actualconvo.Top().Message, "db", e.DB != nil)

	// create row for the new user message
	if e.DB != nil {
		if err := e.DB.Create(ctx, &actualconvo[len(actualconvo)-1]); err != nil {
			go global.SendFunc(err)
			return
		}
	}

	// add our [mllm.StreamHandler] to get streamed text to UI

	var collector mllm.ChatResponse
	e.E.Handlers = append(e.E.Handlers, pending.StreamHandler, func(cr mllm.ChatResponse) error {
		if err := collector.Handler(cr); err != nil {
			return err
		}
		if cr.Done {
			global.SendFunc(collector)
			collector = mllm.ChatResponse{}
		}
		return nil
	})

	// orchard hooks
	hookitup(&e, pending)

	// orchard ai - multiple rounds, tool calls
	ctx2 := ctx
	ctx2 = mllm.WithClient(ctx2, e.E)
	ctx2 = orchard.WithConfig(ctx2, e)
	err := orchard.CreateConvo(ctx2, e, actualconvo)
	if err != nil {
		slog.Error("error streaming", "err", err)
		go global.SendFunc(err)
		return
	}
	pending.Reset()
}
