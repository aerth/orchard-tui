// Package uistream for streaming llm output to TUI
package uistream

import (
	"log/slog"
	"runtime/debug"
	"time"
	"uuid"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/stackerr"
)

var (
	Refresh  = time.Second / 3
	SendFunc = func(any) {
		println("FATAL: uistream.SendFunc not configured")
	}
)

var lastsent time.Time

type (
	NewAppendMessage mllm.ChatMessage // NewAppendMessage  (tool,toolout,empty assistant) to add to UI convo
	// Frag fills in the empty assistant message that has matching ID
	Frag struct {
		ID   uuid.UUID
		M    mllm.ChatMessage
		Done bool
	}
)

// PendingStreamTUI collects the streaming llm response, periodically (quickly) sending to UI thread
//
// Caller must assign NonText, PreText, [orchard.Config.FinishHook] to [orchard.Config] to work properly.
type PendingStreamTUI struct {
	post mllm.ChatMessages
	cr   mllm.ChatResponse // to collect text/errors/stats
	cur  *mllm.ChatMessage // ptr, with MessageID, to post item set by [Pending.PreText] copied from cr each frame

	// keep after reset

	From   string
	Thread uuid.UUID
}

// NewPending with PreText
func NewPending(from string, threadID uuid.UUID) *PendingStreamTUI {
	x := &PendingStreamTUI{
		From:   from,
		Thread: threadID,
	}
	return x
}

// NonText for tool runner outputs (Hook for [orchard.Config])
func (p *PendingStreamTUI) NonText(x mllm.Message) error {
	newmsg := x.ToThreadMessage(p.From, p.Thread)
	slog.Info("NonText", "tool_name", newmsg.ToolName, "content_size", len(x.Content), "tokens_pre", p.post.Top().Usage)
	p.post = append(p.post, *newmsg)
	go SendFunc(NewAppendMessage(*newmsg)) // block
	return nil
}

// Finish for when this run is finished (Hook for [orchard.Config])
func (p *PendingStreamTUI) Finish(fullConfo mllm.ChatMessages) {
	//p.mu.Lock()
	//defer p.mu.Unlock()
	//p.reset()
	//go SendFunc(struct{}{})
}

// PreText pre-generation, append empty (Hook for [orchard.Config])
func (p *PendingStreamTUI) PreText() error {
	p.Reset()
	newone := mllm.Message{Role: "assistant", Content: ""}.ToThreadMessage(p.From, p.Thread) // new ID
	l := len(p.post)
	p.post = append(p.post, *newone)
	p.cur = &p.post[l]
	slog.Info("PreText UI hook", "post", len(p.post), "id", newone.MessageID.String())
	go SendFunc(NewAppendMessage(*newone)) // block
	return nil
}

func (p *PendingStreamTUI) Reset() {
	p.cr = mllm.ChatResponse{}
	p.cur = nil
	p.post = nil
}

// StreamHandler is a [mllm.StreamHandler] collecting text to the current p.cur, p.cr
//
// this is in a single frame (very fast)
func (p *PendingStreamTUI) StreamHandler(cr mllm.ChatResponse) error {
	if p.cur == nil {
		debug.PrintStack()
		return stackerr.Errorf("PendingStreamTUI.cur is nil, did you forget PreText?")
	}
	if cr.Object != "chat.completion.chunk" {
		slog.Warn("got type", "o", cr.Object) // TODO: investigate what objects
	}
	if err := p.cr.Handler(cr); err != nil {
		go SendFunc(stackerr.Errorf("cr.Handler %w %#v", err, cr))
		return stackerr.Errorf("%w", err)
	}
	if !p.cr.Message.IsEmpty() {
		p.cur.Message = p.cr.Message // since p.cur is a different..
	}
	if cr.Usage != nil {
		p.cur.Usage = cr.Usage
	}
	if p.cur.Usage != nil && cr.Model != "" {
		p.cur.Usage.Model = cr.Model
	}
	if cr.Timings != nil {
		p.cur.Timings = cr.Timings
		slog.Debug("timings", // debug cache usage for now
			"cache_n", cr.Timings.CacheN,
			"prompt_n", cr.Timings.PromptN,
			"predicted_n", cr.Timings.PredictedN,
			"prompt_ms", cr.Timings.PromptMs,
			"predicted_ms", cr.Timings.PredictedMs,
		)
	}
	go znotify(p.cr, *p.cur) // send latest fragment to tui thread
	return nil
}

func znotify(cr mllm.ChatResponse, cur mllm.ChatMessage) {
	if cr.Done || time.Since(lastsent) > Refresh {
		lastsent = time.Now()
		if cur.IsBlank() && cr.Usage == nil && len(cur.PendingToolCalls) == 0 {
			slog.Warn("sending blank", "x", cr, "p", cr)
		}
		x := cur
		if cr.Usage != nil {
			x.Usage = cr.Usage
		}
		go SendFunc(Frag{M: x, Done: cr.Done, ID: cur.MessageID}) // send this fragment to tui thread, handled in model.Update
	} else if debugging {
		slog.Debug("dropped znotify", "cur", cur)
	}
}

var debugging = false
