// Package rendering for message-to-markdown with and without rendering for terminal
package rendering

import (
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"charm.land/lipgloss/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard-tui/pkg/tuilite"
)

func IsRaw() bool {
	return mdrend == nil
}

var oldrend = mdrend

func Render(s string, style int) (string, error) {
	return mdrend.Render(s, style)
}

func ToggleMdRend(widthMaybe int) {
	if mdrend != nil {
		oldrend = mdrend
		mdrend = nil
	} else {
		if oldrend != nil {
			mdrend = oldrend
		} else {
			mdrend = tuilite.NewRenderer(widthMaybe)
		}
	}
}

func UpdateWidth(n int) {
	if mdrend == nil {
		return
	}
	mdrend = tuilite.NewRenderer(n)
}

// RenderConvoSlice returns a string slice the size of convo
//
// Deprecated: use [RenderSlicePair]
func RenderConvoSlice(convo mllm.ChatMessages, fn FormatterFunc) []string {
	s := make([]string, len(convo))
	RenderSlicePair(convo, s, fn)
	return s
}

// RenderSlicePair in place, fn may be nil for default switch
func RenderSlicePair(convo mllm.ChatMessages, markdown []string, fn FormatterFunc) {
	if fn == nil {
		fn = FormatMessage
	}
	for i := range convo {
		markdown[i] = fn(convo[i])
	}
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

type FormatterFunc = func(m mllm.ChatMessage) string

func FormatMessage(cm mllm.ChatMessage) string {
	x := v1{}.FormatMessageRaw(cm)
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

func indent(s string, i int) string {
	space := strings.Repeat(" ", i)
	return space + strings.ReplaceAll(s, "\n", "\n"+space)
}

func NewAux(s string, threadID uuid.UUID) *mllm.ChatMessage {
	latest := mllm.Message{}.ToThreadMessage("", threadID)
	latest.Aux = s
	return latest
}
