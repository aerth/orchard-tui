package renderingv2

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/ncode"
)

// RenderedMessage is the structured, pre-rendered form of a ChatMessage.
//
// It separates "what should be shown" (conversion, done once) from
// "how it should look" (styling, done by Renderer). A message can be
// folded, in which case only FoldedSummary should be displayed.
type RenderedMessage struct {
	ID        string   // unique message id
	Role      string   // assistant / user / tool / system / ...
	From      string   // display name / caller
	CreatedAt string   // formatted timestamp

	// Body
	Thinking string // reasoning block
	Content  string // assistant/user content

	// Tool call blocks (assistant role)
	ToolCalls []ToolCall

	// Tool output (tool role)
	ToolOut string

	// Usage / timing block
	Usage string

	// Aux / error info
	Aux string

	// Pending tool calls rendered inline when Content is empty.
	Pending string

	// Folded means render only the one-line minimized summary.
	Folded bool
}

// ToolCall describes a single assistant tool invocation.
type ToolCall struct {
	ID       string
	Index    int
	Name     string
	Arguments string // raw JSON arguments string (may be pretty-printed)
}

// FoldedSummary returns the single-line minimized summary of rm,
// prefixed with a fold indicator (▸) so the user knows it can be expanded.
func (rm RenderedMessage) FoldedSummary() string {
	switch rm.Role {
	case "tool":
		name := rm.ToolName()
		if name == "" {
			name = rm.From
		}
		return fmt.Sprintf("▸ tool: %s", name)
	case "assistant":
		if rm.Thinking != "" {
			return "▸ assistant: [thinking]"
		}
		if rm.Content != "" {
			return "▸ assistant: " + firstLine(rm.Content)
		}
		if len(rm.ToolCalls) > 0 {
			return "▸ assistant: [tool calls]"
		}
		return "▸ assistant: (empty)"
	case "user":
		if rm.Content != "" {
			return "▸ user: " + firstLine(rm.Content)
		}
		return "▸ user: (empty)"
	default:
		if rm.From != "" {
			return fmt.Sprintf("▸ %s: %s", rm.From, firstLine(rm.Content))
		}
		return "▸ " + firstLine(rm.Content)
	}
}

// ToolName returns the tool name for tool-role messages.
func (rm RenderedMessage) ToolName() string {
	// Derived from Aux? No — keep it simple: callers set From/Content.
	// For tool messages, From holds the tool name in practice.
	return rm.From
}

// Convert turns a ChatMessage into a RenderedMessage.
//
// It is pure: it never mutates cm, never touches package globals, and
// never performs terminal styling. Fold state is not consulted here;
// set rm.Folded before calling Renderer.Render.
func Convert(cm mllm.ChatMessage) RenderedMessage {
	rm := RenderedMessage{
		ID:         cm.MessageID.String(),
		Role:       cm.Role,
		From:       cm.From,
		CreatedAt:  cm.CreatedAt.Format("15:04:05"),
	}

	if cm.Aux != nil {
		rm.Aux = formatAux(cm.Aux)
		return rm
	}

	if cm.IsEmpty() {
		if len(cm.PendingToolCalls) != 0 {
			rm.Pending = pendingToolCallsString(cm.PendingToolCalls)
			return rm
		}
		rm.Content = "[empty message] " + ncode.JSONString(cm)
		return rm
	}

	// Tool role
	if cm.Role == "tool" {
		rm.ToolOut = cm.Content
		if cm.ToolName != "" {
			rm.From = cm.ToolName
		}
		return rm
	}

	// Non-assistant roles (user, system, etc.)
	if cm.Role != "" && cm.Role != "assistant" {
		rm.Content = strings.TrimSpace(cm.Content)
		return rm
	}

	// Assistant role
	if cm.Role == "" {
		rm.Role = "???"
	}

	if strings.TrimSpace(cm.Content) == "" && cm.Reasoning == "" && len(cm.ToolCalls) == 0 {
		rm.Content = "[pending]"
	}

	rm.Thinking = cm.Reasoning
	rm.Content = cm.Content

	for _, v := range cm.ToolCalls {
		tc := ToolCall{Arguments: string(v)}
		var call mllm.Call[json.RawMessage]
		if err := json.Unmarshal(v, &call); err == nil {
			tc.ID = call.ID
			tc.Index = call.Index
			tc.Name = call.Function.Name
			if len(call.Function.Arguments) > 0 {
				tc.Arguments = string(call.Function.Arguments)
			}
		}
		rm.ToolCalls = append(rm.ToolCalls, tc)
	}

	return rm
}

// firstLine returns the first non-empty line of s, trimmed.
func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

// pendingToolCallsString renders pending tool calls as a single line.
func pendingToolCallsList(calls any) string {
	bb := ncode.TwistAny(calls, func(v json.RawMessage) []byte {
		return v
	})
	return "PENDING TOOL CALLS: " + string(bytesJoin(bb, []byte("\n")))
}

func pendingToolCallsString(calls any) string {
	bb := ncode.TwistAny(calls, func(v json.RawMessage) []byte {
		return v
	})
	return "PENDING TOOL CALLS: " + string(bytesJoin(bb, []byte("\n")))
}

func bytesJoin(bb [][]byte, sep []byte) []byte {
	return bytesJoinImpl(bb, sep)
}

func bytesJoinImpl(bb [][]byte, sep []byte) []byte {
	if len(bb) == 0 {
		return nil
	}
	out := make([]byte, 0, len(bb)*16)
	for i, b := range bb {
		if i > 0 {
			out = append(out, sep...)
		}
		out = append(out, b...)
	}
	return out
}

func formatAux(v any) string {
	switch aux := v.(type) {
	case error:
		return "Error: " + aux.Error()
	case string:
		return aux
	default:
		return fmt.Sprintf("%T: %v", aux, aux)
	}
}
