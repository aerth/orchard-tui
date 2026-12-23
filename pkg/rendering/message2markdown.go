package rendering

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/ncode"
)

type v1 struct{}

// cfg is the local rendering configuration, replacing mllm.Defaults.
var cfg = DefaultConfig()

// SetConfig replaces the local rendering configuration.
func SetConfig(c Config) { cfg = c }

// SetHideUsageStats toggles hiding of usage/timing stats.
func SetHideUsageStats(hide bool) { cfg.HideUsageStats = hide }

// SetHideThink toggles hiding of reasoning blocks.
func SetHideThink(hide bool) { cfg.HideThink = hide }

// SetHideToolCalls toggles hiding of tool call blocks.
func SetHideToolCalls(hide bool) { cfg.HideToolCalls = hide }

// GetConfig returns the current local rendering configuration.
func GetConfig() Config { return cfg }

// folded tracks which messages are currently folded (minimized to one line).
// Keyed by message ID string.
var folded = map[string]bool{}

// ToggleFold toggles the folded state of a message by its ID.
func ToggleFold(id string) { folded[id] = !folded[id] }

// IsFolded reports whether a message is currently folded.
func IsFolded(id string) bool { return !folded[id] }

// SetFold sets the folded state of a message by its ID.
func SetFold(id string, f bool) { folded[id] = !f }

// ClearFolded resets all fold state.
func ClearFolded() {
	for k := range folded {
		delete(folded, k)
	}
}

// FormatMessageRaw formats a ChatMessage into raw markdown text
func (v1) FormatMessageRaw(cm mllm.ChatMessage) string {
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
	if cm.Role == "tool" && HideToolOut && cm.ToolName != "edit_replace" {
		return ""
	}
	if cm.Role == "tool" && cfg.TruncateLogToolOutChars > 0 && len(cm.Content) > cfg.TruncateLogToolOutChars {
		cm.Content = cm.Content[:cfg.TruncateLogToolOutChars]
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

	// new: do it here using local config
	if !cfg.HideThink && cm.Reasoning != "" {
		buf.WriteString("\n")
		buf.WriteString(italicMarkdown(cm.Reasoning))
		buf.WriteString("\n")
	}
	if cm.Content != "" {
		buf.WriteString(cm.Content)
	}
	if !cfg.HideToolCalls {
		for _, v := range cm.ToolCalls {
			buf.WriteString("\ntool call\n```json\n")
			var call mllm.Call[json.RawMessage]
			_ = json.Unmarshal(v, &call)
			_ = json.NewEncoder(&buf).Encode(call.Function)
			buf.WriteString("\n```\n")
		}
	}
	if !cfg.HideUsageStats {
		if cm.Usage != nil && cm.Timings != nil { // TODO: ollama /v1 has no timings...
			buf.WriteString("\n\n")
			buf.WriteString(indent(italicMarkdown(NewStats(cm.Usage, cm.Timings).SummaryString()), 2))
			buf.WriteString("\n")
			if cm.Usage.TotalTokens != nil {
				fmt.Fprintf(&buf, "  *total count:          %d tokens*\n", *cm.Usage.TotalTokens)
			}
			if cm.Usage != nil && cm.Usage.Model != "" {
				fmt.Fprintf(&buf, "  *model:                %s*\n", cm.Usage.Model)
			}
			buf.WriteString("\n")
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
