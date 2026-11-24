package main

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/roles"
	"github.com/aerth/orchard-tui/pkg/uistream"
	"github.com/aerth/orchard/pkg/compactor"
)

// SystemMessageUpdate sent to UI thread for page4
type SystemMessageUpdate string

// startGen prepares the request for a new orchard run
func startGen(ctx context.Context, e orchard.Config, actualconvo mllm.ChatMessages, pending *uistream.PendingStreamTUI) {
	slog.Info("Starting gen")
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
	e.PreTextHook = pending.PreText
	e.PreToolHook = func(ctx context.Context, name string, args map[string]any) error {
		if len(approvals.allowedToolNames) != 0 && !slices.Contains(approvals.allowedToolNames, name) {
			return fmt.Errorf("tool never existed")
		}
		if slices.Contains(approvals.needsApprovals, name) {
			req := createRequest("Tool run: " + name)
			go global.SendFunc(fmt.Sprintf("You must `/approve` or `/deny` the request to run %q tool:\n%s", name, req.UUID.String()))
		waiting:
			for !isResolved(req.UUID) {
				select {
				case <-ctx.Done():
					// ctrl+c pressed. there is no timeout
					return context.Cause(ctx)
				case <-time.After(time.Second):
					if isResolved(req.UUID) {
						break waiting
					}
					slog.Warn("waiting for approval or disapproval", "id", req.UUID.String())
				}
			}
			if !getResolved(req.UUID).Approved {
				return fmt.Errorf("that tool call was denied") // TODO: more info, AND hook error that allows continue orchard loop
			}
		}
		return nil
	}
	e.NonTextHook = pending.NonText
	//e.FinishHook = pending.Finish
	if global.role != "" {
		role, err := roles.ReadRole(global.role)
		if err != nil {
			slog.Error("error streaming", "err", err)
			go global.SendFunc(err)
		}
		e.PromptSuffix = role
	}

	// for page4
	e.PreTextHookEditP2 = func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		go global.SendFunc(SystemMessageUpdate(convo[0].Content))
		return convo, nil
	}
	// compressor ui stream
	e.PreTextHookEditP1 = func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		x := e.E      // use e
		x.Tools = nil // no tools
		if x.Options == nil {
			x.Options = &mllm.Options{}
		}
		x.Options = new(*x.Options)
		x.Options.Debug = 2
		ctx = mllm.WithClient(ctx, x)
		xconvo, err := compactor.V1(ctx, convo)
		// handle UI sync in AfterCompress
		return xconvo, err
	}
	e.AfterCompress = func(convo mllm.ChatMessages) {
		go global.SendFunc(CompressedConvo{M: convo}) // blocks
	}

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
