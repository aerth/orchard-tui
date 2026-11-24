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
	y, z := mdrend.Render(x, tuilite.StyleB)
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
			return string(bytes.Join(bb, []byte("\n")))
		}
		return ""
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

	buf.WriteString("AI")
	if cm.From != "" {
		fmt.Fprintf(&buf, " (%s)", cm.From)
	}
	if cm.From != "" {
		_, _ = fmt.Fprintf(&buf, " (%s)", cm.From)
	}
	buf.WriteString(": ")
	old := mllm.ToolWriterOut
	mllm.ToolWriterOut = &buf
	_ = mllm.NewHandlerOut(&buf, mllm.DefaultThinkPre, mllm.DefaultThinkPost).HandleChat(mllm.ChatResponse{Done: true, Message: cm.Message})
	mllm.ToolWriterOut = old // TODO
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
	return buf.String()
}

func NewAux(s string, threadID uuid.UUID) *mllm.ChatMessage {
	latest := mllm.Message{}.ToThreadMessage("", threadID)
	latest.Aux = s
	return latest
}
