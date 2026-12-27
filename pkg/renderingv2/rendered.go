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
	ID        string // unique message id
	Role      string // assistant / user / tool / system / ...
	From      string // display name / caller
	CreatedAt string // formatted timestamp

	// Body
	Thinking string // reasoning block
	Content  string // assistant/user content

	// Tool call blocks (assistant role)
	ToolCalls []ToolCall

	// Tool output (tool role)
	ToolOut string

	// Usage / timing block
	Usage string

	// UsageShort is the compact one-line form ("(5.84s, 1234 tokens)")
	// used only by FoldedSummary.
	UsageShort string

	// Aux / error info
	Aux string

	// Pending tool calls rendered inline when Content is empty.
	Pending string

	// Folded means render only the one-line minimized summary.
	Folded bool
}

// ToolCall describes a single assistant tool invocation.
type ToolCall struct {
	ID        string
	Index     int
	Name      string
	Arguments string // raw JSON arguments string
}

// FoldedSummary returns the single-line minimized summary of rm,
// prefixed with a fold indicator (▸) so the user knows it can be
// expanded. It packs in as much info as fits on one line: timestamp,
// quoted content preview, tool-call names, hidden line counts and
// token usage.
func (rm RenderedMessage) FoldedSummary() string {
	var parts []string
	if rm.CreatedAt != "" {
		parts = append(parts, rm.CreatedAt)
	}
	switch rm.Role {
	case "tool":
		name := rm.ToolName()
		if name == "" {
			name = rm.From
		}
		lines := lineCount(rm.ToolOut)
		parts = append(parts, fmt.Sprintf("tool %s: %s (%d lines hidden)", name, clip(firstLine(rm.ToolOut), 80), lines))
	case "assistant":
		var lines []string // output lines; first becomes the header
		header := "assistant:"
		if l := firstLine(rm.Content); l != "" {
			header += " " + clip(l, 80)
		}
		if len(rm.ToolCalls) > 0 {
			for _, tc := range rm.ToolCalls {
				arg := string(tc.Arguments) // json; flatten to one line
				arg = strings.Join(strings.Fields(arg), " ")
				lines = append(lines, fmt.Sprintf("call %s(%s)", tc.Name, clip(arg, 80)))
			}
		} else {
			// Only mention thinking when there are no tool calls: a
			// contentless assistant with thinking usually means a
			// cancelled (ctrl+c) stream.
			if rm.Thinking != "" && firstLine(rm.Content) == "" {
				header += " [thinking: " + fmt.Sprint(lineCount(rm.Thinking)) + " lines]"
			}
			if firstLine(rm.Content) == "" && len(lines) == 0 {
				header += " (empty)"
			}
		}
		if rm.UsageShort != "" {
			header += " " + clip(rm.UsageShort, 40)
		}
		out := append([]string{header}, lines...)
		return "▸ " + strings.Join(parts, " ") + " " + strings.Join(out, "\n")
	case "user":
		if l := firstLine(rm.Content); l != "" {
			s := "user: " + clip(l, 100)
			if n := lineCount(rm.Content); n > 1 {
				s += fmt.Sprintf(" (%d lines)", n)
			}
			parts = append(parts, s)
		} else {
			parts = append(parts, "user: (empty)")
		}
	default:
		if rm.From != "" {
			parts = append(parts, rm.From+":")
		}
		if l := firstLine(rm.Content); l != "" {
			parts = append(parts, clip(l, 100))
		}
	}
	return "▸ " + strings.Join(parts, " ")
}

// lineCount returns the number of lines in s (min 1 if non-empty).
func lineCount(s string) int {
	if strings.TrimSpace(s) == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// clip truncates s to at most n runes, appending an ellipsis when cut.
func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}

// ToolName returns the tool name for tool-role messages.
func (rm RenderedMessage) ToolName() string {
	return rm.From
}

// Convert turns a ChatMessage into a RenderedMessage.
//
// It is pure: it never mutates cm, never touches package globals, and
// never performs terminal styling. Fold state is not consulted here;
// set rm.Folded before calling Renderer.Render.
func Convert(cm mllm.ChatMessage) RenderedMessage {
	rm := RenderedMessage{
		ID:        cm.MessageID.String(),
		Role:      cm.Role,
		From:      cm.From,
		CreatedAt: cm.CreatedAt.Format("15:04:05"),
	}

	if cm.Aux != nil {
		rm.Aux = formatAux(cm.Aux)
		return rm
	}

	if cm.IsEmpty() {
		if len(cm.PendingToolCalls) != 0 {
			js := cm.PendingToolCalls.Combined().ToJSON()
			bb := ncode.TwistAny(js, func(v json.RawMessage) []byte {
				return v
			})
			rm.Pending = "PENDING TOOL CALLS: " + string(bytesJoin(bb, []byte("\n")))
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
	// Compact stats summary: total duration + token counts, e.g. "(5.84s, 1234 tokens)".
	if cm.Usage != nil || cm.Timings != nil {
		st := mllm.NewStats(cm.Usage, cm.Timings)
		// full multi-line summary for the unfolded view
		rm.Usage = strings.TrimSpace(cm.SummaryString())
		// compact one-line form for folded summaries,
		// e.g. "(5.84s, 1234 tokens)"
		var u []string
		if st.TotalDuration != 0 {
			u = append(u, fmt.Sprintf("%.2fs", st.TotalDuration.Seconds()))
		}
		if cm.Usage != nil && cm.Usage.TotalTokens != nil {
			u = append(u, fmt.Sprintf("%d tokens", *cm.Usage.TotalTokens))
		}
		if len(u) != 0 {
			rm.UsageShort = "(" + strings.Join(u, ", ") + ")"
		}
	}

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
	for line := range strings.SplitSeq(s, "\n") {
		if strings.TrimSpace(line) != "" {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

func bytesJoin(bb [][]byte, sep []byte) []byte {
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
