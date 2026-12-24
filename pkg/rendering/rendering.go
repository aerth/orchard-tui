// Package rendering for message-to-markdown with and without rendering for terminal
package rendering

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"charm.land/lipgloss/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/stackerr"
	"github.com/aerth/orchard-tui/pkg/tuilite"
)

func IsRaw() bool {
	return mdrend == nil
}

// mdrend is replaced with resize events and toggle-render shift+tab
var (
	mdrend  *tuilite.MarkdownRenderer = tuilite.NewRenderer(true, 80)
	oldrend *tuilite.MarkdownRenderer = nil
)

func Render(s string, style int) (string, error) {
	if style == tuilite.StyleHidden {
		return "", nil
	}
	if mdrend == nil {
		return s, nil
	}
	return mdrend.Render(s, style)
}

func ToggleMdRend(hasDarkBG bool, widthMaybe int) {
	if (mdrend == nil) && (oldrend == nil) {
		slog.Warn("both were nil/non-nil", "nilness", mdrend == nil)
		mdrend = tuilite.NewRenderer(hasDarkBG, widthMaybe)
		oldrend = nil
		return
	}
	oldrend, mdrend = mdrend, oldrend
}

// UpdateWidth swaps out the renderer
func UpdateWidth(hasDarkBG bool, n int) {
	if oldrend == nil && mdrend == nil {
		mdrend = tuilite.NewRenderer(hasDarkBG, n)
		oldrend = nil
		return
	}
	if oldrend != nil {
		if mdrend == nil && oldrend.Width == n {
			return
		}
		oldrend.Width = n
		oldrend = tuilite.NewRenderer(hasDarkBG, n)
	}
	if mdrend != nil {
		if oldrend == nil && mdrend.Width == n {
			return
		}
		mdrend.Width = n
		mdrend = tuilite.NewRenderer(hasDarkBG, n)
	}
}

var resetcode = "\x1b[0m" // TODO: same as ? lipgloss.NewStyle().Background(lipgloss.NoColor{}).Render(" ")

// RenderSlicePair in place, fn may be nil for default switch
func RenderSlicePair(atIndex int, convo mllm.ChatMessages, markdown []string, fn FormatterFunc) {
	if len(convo) != len(markdown) {
		panic("mismatch size")
	}
	if len(convo) == 0 {
		return
		//panic("no convo given to render")
	}
	if fn == nil {
		fn = FormatMessage
	}
	//width := 0
	var rnfn func(str ...string) string
	if false && mdrend != nil { //
		//	width := mdrend.Width
		//rnfn = lipgloss.NewStyle().Height(25).Width(width).Padding(0).Margin(0).Render
		rnfn = lipgloss.NewStyle().Padding(0).Margin(0).Render
	} else {
		//width = oldrend.Width
		rnfn = func(strs ...string) string { return strings.Join(strs, "\n\n") }
	}
	l := len(convo)
	for i := range convo {
		s := rnfn(fn(convo[i]))
		s = strings.TrimSpace(s)
		if isDebugging {
			markdown[i] = fmt.Sprintf("%04d/%04d %s\n", atIndex+i+1, atIndex+l, convo[i].MessageID) +
				firstLineOnly(s) + resetcode
		} else {
			markdown[i] = s + resetcode
		}
		if true {
			continue
		}
		slog.Info("RenderSlicePair", "i", i,
			"len", len(convo), "acc", strings.Count(strings.Join(markdown, "\n"), "\n"),
			"on", mdrend != nil, "lines", strings.Count(s, "\n"),
			"caller4", stackerr.GetFuncCallerInfo().String(),
			"caller5", stackerr.GetFuncCallerInfo(1).String(),
		)
	}
}

var isDebugging = false

func firstLineOnly(s string) string {
	if !isDebugging {
		return s
	}
	slog.Info("getting", "s", s[:min(60, len(s))], "len", len(s))
	return s
}

// SetMdRend updates hasDarkBg and width.
//
// width may be 0 to use the current width of the renderer.
func SetMdRend(hasDarkBG bool, width int) *tuilite.MarkdownRenderer {
	// get width
	curwidth := 0
	if mdrend != nil {
		curwidth = mdrend.Width
	}
	if oldrend != nil {
		curwidth = oldrend.Width
	}
	if width == 0 {
		width = curwidth
	}
	if curwidth != width && oldrend == nil {
		mdrend = tuilite.NewRenderer(hasDarkBG, width)
	} else if curwidth != width && mdrend == nil {
		oldrend = tuilite.NewRenderer(hasDarkBG, width)
	}
	mdrend, oldrend = oldrend, mdrend // swap (toggle markdown rendering)
	return mdrend
}

type FormatterFunc = func(m mllm.ChatMessage) string

func FormatMessage(cm mllm.ChatMessage) string {
	if cm.Role == "tool" && HideToolOut {
		return ""
	}
	id := cm.MessageID.String()
	if IsFolded(id) {
		return FoldedSummary(cm)
	}
	x := v1{}.FormatMessageRaw(cm)
	if x == "" {
		return "(Empty)"
	}
	if mdrend == nil || alreadyTermRendered(cm.Aux) {
		return x
	}
	y, z := Render(x, tuilite.StyleA)
	if z != nil {
		slog.Error("markdown", "err", z)
		return x
	}
	if y == "" {
		return "(became empty)"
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
		return fmt.Sprintf("%T: %v", aux, aux)
	}
}

func italicMarkdown(s string) string {
	if mdrend == nil {
		return s
	}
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

// FoldedSummary renders a single-line minimized summary of a message,
// prefixed with a fold indicator (▸) so the user knows it can be expanded.
func FoldedSummary(cm mllm.ChatMessage) string {
	who := cm.Role
	if who == "" {
		who = "?"
	}
	label := who + ":"
	if cm.ToolName != "" {
		label = "tool:" + cm.ToolName
	} else if cm.From != "" {
		label = who + " (" + cm.From + "):"
	}
	// first non-empty line of content, truncated
	line := ""
	for _, l := range strings.Split(cm.Content, "\n") {
		if strings.TrimSpace(l) != "" {
			line = strings.TrimSpace(l)
			break
		}
	}
	if line == "" {
		if len(cm.ToolCalls) > 0 {
			line = fmt.Sprintf("tool call: %s", toolCallString(cm.ToolCalls))
		} else if cm.Reasoning != "" {
			line = "(thinking…)"
		} else {
			line = "(empty)"
		}
	}
	line = strings.ReplaceAll(line, "\n", " ")
	//if len(line) > 100 {
	//	line = line[:97] + "…"
	//}
	return "▋" + label + " " + line
}

func toolCallString(rawMessage []json.RawMessage) string {
	if len(rawMessage) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, raw := range rawMessage {
		if i > 0 {
			sb.WriteString("\n")
		}
		var call mllm.Call[json.RawMessage]
		_ = json.Unmarshal(raw, &call)
		switch call.Function.Name {
		case "run_bash":
			sb.WriteString("bash: ")
			var bashargs struct {
				Command string `json:"cmdline"`
			}
			_ = json.Unmarshal(call.Function.Arguments, &bashargs)
			sb.WriteString(bashargs.Command)
		default:
			sb.WriteString(string(call.Function.Name))
			sb.WriteString("(")
			sb.WriteString(string(call.Function.Arguments))
			sb.WriteString(")")
		}
	}
	return sb.String()
}

func indent(s string, i int) string {
	if s == "" {
		return s
	}
	space := strings.Repeat(" ", i)
	return space + strings.ReplaceAll(strings.TrimSuffix(s, "\n"), "\n", "\n"+space)
}

func NewAux(s string, threadID uuid.UUID) *mllm.ChatMessage {
	latest := mllm.Message{}.ToThreadMessage("", threadID)
	latest.Aux = s
	return latest
}
