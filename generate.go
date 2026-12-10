package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/stackerr"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/uistream"
)

// SystemMessageUpdate sent to UI thread for page4
type (
	SystemMessageUpdate string
	UnBlur              struct{}
)

// startGen prepares the request for a new orchard run (for exmaple, convo -> assistant,call,tool,assistant)
func startGen(ctx context.Context, e orchard.Config, actualconvo mllm.ChatMessages, pending *uistream.PendingStreamTUI) {
	global.isRunning.Add(1)
	defer func() {
		global.isRunning.Add(-1)
		go global.SendFunc(UnBlur{})
	}()
	global.cancelGen(fmt.Errorf("startGen cancelled previous")) // one gen at a time
	if len(actualconvo) == 0 || actualconvo[0].Role == "" {
		slog.Error("cant stream empty convo", "size", len(actualconvo), "messages", actualconvo)
		go global.SendFunc(fmt.Errorf("cant stream empty convo, size=%d", len(actualconvo)))
		return
	}
	ctx, global.cancelGen = context.WithCancelCause(ctx)
	// create row for the new user message. all other messages are stored by orchard loop
	if e.DB != nil {
		if err := e.DB.Create(ctx, &actualconvo[len(actualconvo)-1]); err != nil {
			slog.Error("create db row", "err", err)
			go global.SendFunc(err)
			return
		}
	}

	// add our [mllm.StreamHandler] to get streamed text to UI

	var collector mllm.ChatResponse
	e.E.Handlers = append([]mllm.StreamHandler{}, pending.StreamHandler, func(cr mllm.ChatResponse) error {
		if err := collector.Handler(cr); err != nil {
			return err
		}
		if collector.Done {
			go global.SendFunc(collector)   // send full for page 4 ([model.gotoPage4])
			collector = mllm.ChatResponse{} // reset for next turn of this run
		}
		return nil
	})

	// orchard hooks
	hookitup(&e, pending)

	// orchard ai - multiple rounds, tool calls
	ctx2 := ctx
	ctx2 = mllm.WithClient(ctx2, e.E)
	ctx2 = orchard.WithConfig(ctx2, e)
	err := e.Run(ctx2, actualconvo)
	if err != nil {
		slog.Error("error streaming", "err", err)
		go global.SendFunc(stackerr.Errorf("%w", err))
		return
	}
	pending.Reset()
}
