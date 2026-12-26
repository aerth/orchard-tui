package main

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/roles"
	"github.com/aerth/orchard-tui/pkg/uistream"
	"github.com/aerth/orchard/pkg/compression"
)

// hookitup REPLACES ALL HANDLERS
func hookitup(e *orchard.Config, pending *uistream.PendingStreamTUI) {
	var collector mllm.ChatResponse
	// add our [mllm.StreamHandler] to get streamed text to UI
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
	e.PreTextHook = pending.PreText
	e.NonTextHook = pending.NonText
	// simple pre-request updates the mostRecentRequest page
	e.E.PreRequest = func(_ uuid.UUID, request *mllm.ChatRequest) error {
		if request == nil {
			return nil
		}
		req := *request // TODO: not yet completely json-go-json unmarshalable yet
		req.Messages = slices.Clone(req.Messages)
		go global.SendFunc(req) // for the "most recent request" view
		return nil
	}

	e.PreToolHook = func(ctx context.Context, name string, args map[string]any) error {
		if len(approvals.allowedToolNames) != 0 && !slices.Contains(approvals.allowedToolNames, name) {
			return fmt.Errorf("tool never existed")
		}
		if slices.Contains(approvals.needsApprovals, name) {
			req := createApprovalRequest("Tool run: " + name)
			go global.SendFunc(fmt.Sprintf("You must `/approve` or `/deny` the request to run %q tool:\n%s", name, req.UUID))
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
					id := req.UUID
					slog.Warn("waiting for approval or disapproval", "id", id.String())
				}
			}
			if !getResolved(req.UUID).Approved {
				return fmt.Errorf("that tool call was denied") // TODO: more info, AND hook error that allows continue orchard loop
			}
		}
		return nil
	}
	//e.FinishHook = pending.Finish
	if e.Role != "" {
		roleBody, err := roles.ReadRole(e.Role)
		if err != nil {
			slog.Error("error streaming", "err", err)
			go global.SendFunc(err)
		}
		e.PromptSuffix = roleBody
	}

	// for page4 to show the most recent system prompt
	e.PreTextHookEditP2 = func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		if len(convo) > 0 {
			go global.SendFunc(SystemMessageUpdate(convo[0].Content))
		}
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
		xconvo, err := compression.V1(ctx, convo)
		// handle UI sync in AfterCompress
		return xconvo, err
	}
	e.AfterCompress = func(convo mllm.ChatMessages) {
		go global.SendFunc(CompressedConvo{M: convo}) // blocks
	}
}
