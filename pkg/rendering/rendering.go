// Package rendering for message-to-markdown with and without rendering for terminal
package rendering

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"unicode"
	"uuid"

	"charm.land/lipgloss/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/ncode"
	"github.com/aerth/orchard-tui/pkg/tuilite"
)

func IsRaw() bool {
	return mdrend == nil
}

func Render(s string, style int) (string, error) {
	return mdrend.Render(s, style)
}

func ToggleMdRend(widthMaybe int) {
	if mdrend != nil {
		mdrend = nil
	} else {
		mdrend = tuilite.NewRenderer(widthMaybe)
	}
}

func UpdateWidth(n int) {
	if mdrend == nil {
		return
	}
	mdrend = tuilite.NewRenderer(n)
}

// RenderConvoSlice returns a string slice the size of convo
func RenderConvoSlice(convo mllm.ChatMessages, fn FormatterFunc) []string {
	if fn == nil {
		fn = FormatMessageRaw
	}
	s := make([]string, len(convo))
	for i := range convo {
		s[i] = fn(convo[i])
	}
	return s
}

// mdrend is replaced with resize events and toggle-render shift+tab
var mdrend = tuilite.NewRenderer(80)

func SetMdRend(width int) *tuilite.MarkdownRenderer {
	if width == 0 {
		mdrend = nil
		return nil
	}
	mdrend = tuilite.NewRenderer(width)
	return mdrend
}

type (
	FormatterFuncSwitch = func(m mllm.ChatMessage) string
	FormatterFunc       = func(m mllm.ChatMessage) string
)

func DefaultFormatterSwitch(m mllm.ChatMessage) string {
	if mdrend == nil {
		return FormatMessageRaw(m)
	}
	return FormatMessage(m)
}

func FormatMessage(cm mllm.ChatMessage) string {
	x := FormatMessageRaw(cm)
	if mdrend == nil || alreadyTermRendered(cm.Aux) {
		return x
	}
	y, z := mdrend.Render(x, tuilite.StyleA)
	if z != nil {
		slog.Error("markdown", "err", z)
		return x
	}
	return y
}

var styles = struct {
	senderStyle, warningStyle, errorStyle lipgloss.Style
}{
	senderStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("5")),
	errorStyle:   lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
	warningStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
}

func alreadyTermRendered(v any) bool {
	if v == nil {
		return false
	}
	switch v.(type) {
	case error:
		return true
	default:
		return false
	}
}

func formatAux(v any) string {
	switch aux := v.(type) {
	case error:
		latest := styles.errorStyle.Render("Error:") + " " + aux.Error()
		return latest
	case string:
		return aux
	default:
		return fmt.Sprint(aux)
	}
}

func italicMarkdown(s string) string {
	if s == "" {
		return ""
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			lines[i] = "*" + line + "*"
		}
	}
	return strings.Join(lines, "\n")
}

var HideToolOut = false

// FormatMessageRaw formats a ChatMessage into raw markdown text
func FormatMessageRaw(cm mllm.ChatMessage) string {
	if cm.Aux != nil {
		return formatAux(cm.Aux)
	}
	if cm.IsEmpty() {
		if len(cm.PendingToolCalls) != 0 {
			bb := ncode.TwistAny(cm.PendingToolCalls.Combined().ToJSON(), func(v json.RawMessage) []byte {
				return v
			})
			return "PENDING TOOL CALLS: " + string(bytes.Join(bb, []byte("\n")))
		}
		return fmt.Sprintf("[empty message] %s", ncode.JSONString(cm))
	}
	if cm.Role == "tool" && HideToolOut {
		return ""
	}
	if cm.Role == "tool" && mllm.TruncateLogToolOutChars > 0 && len(cm.Content) > mllm.TruncateLogToolOutChars {
		cm.Content = cm.Content[:mllm.TruncateLogToolOutChars]
	}

	if cm.Role != "" && cm.Role != "assistant" {
		role := []rune(cm.Role)
		role[0] = unicode.ToTitle(role[0])
		if cm.From != "" {
			role = []rune(fmt.Sprintf("%s (%s)", string(role), cm.From))
		}
		return fmt.Sprintf("%s: %s",
			string(role), strings.TrimSpace(cm.Content))
	}
	if cm.Role == "" {
		cm.Role = "???"
	}
	if strings.TrimSpace(cm.Content) == "" && cm.Reasoning == "" && len(cm.ToolCalls) == 0 {
		cm.Content = "[pending]"
	}
	var buf strings.Builder

	buf.WriteString(cm.From)
	buf.WriteString(": ")

	//mllm.HideThink = true // TODO actual hide think here
	// old: think, content, tools
	//_ = mllm.NewHandlerOut(&buf, "", "").HandleChat(mllm.ChatResponse{Done: true, Message: cm.Message})

	// new: do it here
	if !mllm.HideThink && cm.Reasoning != "" {
		buf.WriteString("\n")
		buf.WriteString(italicMarkdown(cm.Reasoning))
		buf.WriteString("\n")
	}
	if cm.Content != "" {
		buf.WriteString(cm.Content)
	}
	if !mllm.HideToolCalls {
		for _, v := range cm.ToolCalls {
			buf.WriteString("\ntool call\n```json\n")
			//	_ = mllm.ToolWriter(&buf, v)
			var call mllm.Call[json.RawMessage]
			_ = json.Unmarshal(v, &call)
			_ = json.NewEncoder(&buf).Encode(call.Function)
			buf.WriteString("\n```\n")
		}
	}
	/*
		if len(cm.ToolCalls) == 0 {
			return buf.String()
		}
		buf.WriteString("\n---\n")
		for i := range cm.ToolCalls {
			buf.WriteString("tool call:\n```json\n")
			buf.WriteString(string(cm.ToolCalls[i])) // is js, no newline
			buf.WriteString("\n```\n---\n")
		}*/
	if !mllm.HideUsageStats {
		if cm.Usage != nil && cm.Timings != nil {
			buf.WriteString("\n")
			buf.WriteString(indent(italicMarkdown(mllm.NewStats(*cm.Usage, *cm.Timings).SummaryString()), 2))
			buf.WriteString("\n---\n")
		} else if cm.Usage != nil {
			buf.WriteString("\n```json\n")
			buf.WriteString(ncode.JSONString(cm.Usage))
			buf.WriteString("\n```\n")
		} else if cm.Timings != nil {
			buf.WriteString("\n```json\n")
			buf.WriteString(ncode.JSONString(cm.Timings))
			buf.WriteString("\n```\n")
		}
	}
	return strings.TrimSpace(buf.String())
}

func indent(s string, i int) string {
	space := strings.Repeat(" ", i)
	return space + strings.ReplaceAll(s, "\n", "\n"+space)
}

func NewAux(s string, threadID uuid.UUID) *mllm.ChatMessage {
	latest := mllm.Message{}.ToThreadMessage("", threadID)
	latest.Aux = s
	return latest
}
