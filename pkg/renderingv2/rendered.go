package renderingv2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/ncode"
)

// formatCall renders a single tool call as one tidy line:
// name({"key": "value"}) with arguments flattened to a single line.
// Arguments are NOT clipped: pending tool calls stream live and must
// show their full (partial) argument text so the user sees calls being
// formed; the terminal wraps long lines.
func formatCall(name, args string) string {
	args = strings.Join(strings.Fields(args), " ")
	if args != "" && !strings.HasPrefix(args, "{") {
		args = `"` + args + `"` // partial string mid-stream
	}
	return fmt.Sprintf("%s(%s)", name, args)
}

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
				lines = append(lines, formatCall(tc.Name, tc.Arguments))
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

	// Streaming pending tool calls: during a stream, partial tool call
	// arguments arrive as fragments (PendingToolCalls) so the UI can show
	// calls being formed live. Render them even when content is present.
	// Display only funcname: rawargs, one call per line; id/index are
	// protocol noise.
	// Once the stream is Done, ToolCalls is populated and PendingToolCalls
	// is cleared; but as a safety net, suppress pending once parsed calls
	// exist so the yellow pending line never lingers next to a parsed
	// "tool call:" line.
	if len(cm.PendingToolCalls) != 0 && len(cm.ToolCalls) == 0 {
		bb := bytes.NewBuffer(nil)
		for _, call := range cm.PendingToolCalls.Combined() {
			bb.WriteString(formatCall(call.Function.Name, call.Function.Arguments))
			bb.WriteString("\n")
		}
		rm.Pending = strings.TrimRight(bb.String(), "\n")
	}

	if cm.IsEmpty() {
		if rm.Pending != "" {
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
		// append cache info, e.g. "cache: 10240/10579 (96.8%)"
		// skipped when the provider does not report cached tokens
		if cached, pt, ok := cacheInfo(cm); ok {
			pct := 0.0
			if pt > 0 {
				pct = 100 * float64(cached) / float64(pt)
			}
			rm.Usage += fmt.Sprintf("\ncache hit:            %d/%d tokens (%.1f%%)", cached, pt, pct)
		}
		// compact one-line form for folded summaries,
		// e.g. "(5.84s, 1234 tokens)"
		var u []string
		if st.TotalDuration != 0 {
			u = append(u, fmt.Sprintf("%.2fs", st.TotalDuration.Seconds()))
		}
		if cm.Usage != nil && cm.Usage.TotalTokens != nil {
			u = append(u, fmt.Sprintf("%d tokens", *cm.Usage.TotalTokens))
		}
		if cached, pt, ok := cacheInfo(cm); ok && pt > 0 {
			u = append(u, fmt.Sprintf("%.0f%% cache", 100*float64(cached)/float64(pt)))
		}
		if len(u) != 0 {
			rm.UsageShort = "(" + strings.Join(u, ", ") + ")"
		}
	}

	for _, v := range cm.ToolCalls {
		tc := ToolCall{Arguments: string(v)}
		// mllm.Call has a custom UnmarshalJSON (see mostly/mllm/tools.go)
		// that repairs double-encoded (stringified) arguments like
		// "arguments": "{\"city\":\"SF\"}" by unquoting before decoding.
		var call mllm.Call[json.RawMessage]
		if err := json.Unmarshal(v, &call); err == nil {
			tc.ID = call.ID
			tc.Index = call.Index
			tc.Name = call.Function.Name
			if len(call.Function.Arguments) > 0 {
				tc.Arguments = string(call.Function.Arguments)
			}
		} else {
			// Fall back to raw: keep Arguments as the original JSON so
			// the renderer still shows something meaningful.
			tc.Arguments = string(v)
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

// cacheInfo returns cached and total prompt tokens from cm.Usage,
// ok is false when the provider does not report cache info or has
// nothing cached (so callers can skip a wasted line).
func cacheInfo(cm mllm.ChatMessage) (cached, prompt int, ok bool) {
	if cm.Usage == nil || cm.Usage.PromptTokensDetails == nil || cm.Usage.PromptTokens == nil {
		return 0, 0, false
	}
	cached = cm.Usage.PromptTokensDetails.CachedTokens
	if cached <= 0 {
		return 0, 0, false
	}
	return cached, *cm.Usage.PromptTokens, true
}
