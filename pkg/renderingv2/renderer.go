package renderingv2

import (
	"strings"
	"sync"

	"charm.land/lipgloss/v2"
	"github.com/aerth/orchard-tui/pkg/tuilite"
)

// Renderer turns RenderedMessage into terminal-styled strings.
//
// It owns config, fold state, and lipgloss renderers. Methods are safe
// for concurrent use.
type Renderer struct {
	mu   sync.Mutex
	cfg  Config
	dark bool
	width int

	plain bool // markdown rendering off (shift+tab / -plain)

	mdrender *tuilite.MarkdownRenderer

	// styles are prebuilt lipgloss styles.
	styles styles
}

type styles struct {
	sender, thinking, toolcall, usage, errorStyle, warning, infoStyle, folded lipgloss.Style
}

// NewRenderer returns a Renderer with DefaultConfig and dark background
// set by hasDarkBG. width <= 0 means no wrapping cap (terminal width is
// supplied later via SetWidth).
func NewRenderer(hasDarkBG bool, width int) *Renderer {
	r := &Renderer{
		cfg:  DefaultConfig(),
		dark: hasDarkBG,
		width: width,
	}
	r.rebuildMarkdown()
	r.styles = newStyles()
	return r
}

// SetWidth updates the markdown wrap width. Only recreates the underlying
// glamour renderer when the width actually changes. Width <= 0 means "no
// limit" (no word-wrap).
func (r *Renderer) SetWidth(width int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if width == r.width && !r.plain {
		return // nothing to do
	}
	r.width = width
	r.rebuildMarkdown()
}

// rebuildMarkdown recreates the glamour renderer at the current width and
// plain state. Caller must hold r.mu.
func (r *Renderer) rebuildMarkdown() {
	if r.plain {
		r.mdrender = nil
		return
	}
	if r.width > 0 {
		r.mdrender = tuilite.NewRenderer(r.dark, r.width)
	} else {
		// Unlimited: glamour only wraps when WordWrap > 0, so pass 0.
		r.mdrender = tuilite.NewRenderer(r.dark, 0)
		r.mdrender.Width = 0
	}
}

// Config returns the current config (copy).
func (r *Renderer) Config() Config {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cfg
}

// SetConfig replaces the rendering config.
func (r *Renderer) SetConfig(cfg Config) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cfg = cfg
}

// SetDarkBG toggles dark-background styling.
func (r *Renderer) SetDarkBG(dark bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if dark == r.dark {
		return
	}
	r.dark = dark
	r.rebuildMarkdown()
}

// ToggleMarkdown switches between markdown rendering and raw text output.
// When markdown is disabled, mdrender is nil and Render/RenderString return
// unmodified text. Toggling back on restores rendering at the current width.
func (r *Renderer) ToggleMarkdown() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.plain = !r.plain
	r.rebuildMarkdown()
}

// FoldState exposes fold get/set for the TUI layer to drive toggling.
type FoldState interface {
	IsFolded(id string) bool
	SetFold(id string, folded bool)
}

// SimpleFold is a mutex-protected map[string]bool implementation of
// FoldState. The TUI may use this or supply its own.
type SimpleFold struct {
	mu sync.Mutex
	m  map[string]bool
}

// NewSimpleFold returns an empty SimpleFold.
func NewSimpleFold() *SimpleFold {
	return &SimpleFold{m: map[string]bool{}}
}

func (f *SimpleFold) IsFolded(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.m[id]
}

func (f *SimpleFold) SetFold(id string, folded bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.m[id] = folded
}

// fold holds an optional external fold state. When nil, Renderer uses
// an internal SimpleFold.
type foldHolder struct {
	fold FoldState
	mu   sync.Mutex
}

var globalFold = foldHolder{fold: NewSimpleFold()}

// SetFoldProvider replaces the fold-state provider used by all renderers
// created before the call. Renderers capture their own fold at construction
// time unless OverrideFold is set on the Renderer directly.
func SetFoldProvider(fs FoldState) {
	globalFold.mu.Lock()
	defer globalFold.mu.Unlock()
	globalFold.fold = fs
}

// Render renders rm into a single styled string.
//
// If rm.Folded is true, only FoldedSummary is shown. Otherwise the full
// message (thinking, content, tool calls, usage) is rendered per config.
func (r *Renderer) Render(rm RenderedMessage) string {
	r.mu.Lock()
	cfg := r.cfg
	dark := r.dark
	mdrend := r.mdrender
	r.mu.Unlock()

	if rm.Folded {
		s := rm.FoldedSummary()
		// dim every line so folded messages visually recede; the
		// sender label is bold so it still stands out.
		st := r.styles.folded.Render(r.renderSender(dark, rm.Role, rm.From, ""))
		lines := strings.Split(s, "\n")
		for i, l := range lines {
			if i == 0 {
				continue
			}
			lines[i] = r.styles.folded.Render("  " + strings.TrimPrefix(l, "▸ "))
		}
		lines[0] = st + " " + strings.TrimPrefix(lines[0], "▸ ")
		return strings.Join(lines, "\n")
	}

	var buf strings.Builder

	// Sender / role header
	buf.WriteString(r.renderSender(dark, rm.Role, rm.From, ""))

	// Aux / error
	if rm.Aux != "" {
		buf.WriteString("\n")
		if after, ok := strings.CutPrefix(rm.Aux, "Error: "); ok {
			buf.WriteString(r.styles.errorStyle.Render("Error:"))
			buf.WriteString(" ")
			buf.WriteString(after)
		} else {
			buf.WriteString(r.styles.infoStyle.Render(rm.Aux))
		}
		buf.WriteString("\n")
	}

	// Thinking block
	if !cfg.HideThink && rm.Thinking != "" {
		think := strings.TrimSpace(rm.Thinking)
		if mdrend != nil {
			if y, err := mdrend.Render(think, tuilite.StyleA); err == nil && strings.TrimSpace(y) != "" {
				think = y
			}
		}
		buf.WriteString("\n")
		buf.WriteString(r.styles.thinking.Render(think))
		buf.WriteString("\n")
	}

	// Content (markdown-rendered when enabled; styled header lines above
	// must NOT be fed back through glamour, they get mangled)
	if rm.Content != "" {
		out := rm.Content
		if mdrend != nil {
			if y, err := mdrend.Render(rm.Content, tuilite.StyleA); err == nil && strings.TrimSpace(y) != "" {
				out = y
			}
		}
		buf.WriteString(strings.TrimRight(out, "\n"))
		buf.WriteString("\n")
	}

	// Pending tool calls (live stream: partial tool calls being formed).
	// Rendered after content/reasoning so the call being formed always
	// appears below the streaming text, at the bottom of the message.
	if rm.Pending != "" {
		buf.WriteString("\n")
		buf.WriteString(r.styles.warning.Render(rm.Pending))
		buf.WriteString("\n")
	}

	// Tool calls
	for _, tc := range rm.ToolCalls {
		buf.WriteString(r.styles.toolcall.Render("tool call:"))
		buf.WriteString(" ")
		buf.WriteString(tc.Name)
		buf.WriteString("\n")
		if !cfg.HideToolCalls {
			args := tc.Arguments
			if mdrend != nil {
				if y, err := mdrend.Render("\n```json\n"+tc.Arguments+"\n```\n", tuilite.StyleA); err == nil && strings.TrimSpace(y) != "" {
					args = y
				}
			}
			buf.WriteString(strings.TrimRight(args, "\n"))
			buf.WriteString("\n")
		}

	}

	// Tool output (tool role)
	if rm.Role == "tool" && rm.ToolOut != "" {
		if cfg.HideToolOut && rm.From != "edit_replace" {
			// hidden entirely
		} else if cfg.TruncateLogToolOutChars > 0 && len(rm.ToolOut) > cfg.TruncateLogToolOutChars {
			buf.WriteString("\n")
			out := rm.ToolOut[:cfg.TruncateLogToolOutChars]
			if mdrend != nil {
				if y, err := mdrend.Render(out, tuilite.StyleA); err == nil && strings.TrimSpace(y) != "" {
					out = y
				}
			}
			buf.WriteString(strings.TrimRight(out, "\n"))
			buf.WriteString("\n")
		} else {
			out := rm.ToolOut
			if mdrend != nil {
				if y, err := mdrend.Render(out, tuilite.StyleA); err == nil && strings.TrimSpace(y) != "" {
					out = y
				}
			}
			buf.WriteString("\n")
			buf.WriteString(strings.TrimRight(out, "\n"))
			buf.WriteString("\n")
		}
	}

	// Usage stats
	if !cfg.HideUsageStats && rm.Usage != "" {
		buf.WriteString("\n")
		buf.WriteString(r.styles.usage.Render(rm.Usage))
		buf.WriteString("\n")
	}

	// Content was already markdown-rendered above; return the assembled
	// string as-is (re-running glamour over it would double-render).
	return strings.TrimSpace(buf.String())
}

// renderSender builds the role/name header line.
func (r *Renderer) renderSender(dark bool, role, from, text string) string {
	if from == "" {
		from = tuilite.Title(role)
	}
	st := r.styles.sender
	if dark {
		st = st.Foreground(lipgloss.Color("5"))
	} else {
		st = st.Foreground(lipgloss.Color("4"))
	}
	label := role
	if from != "" {
		label = from
	}
	if text == "" {
		return st.Render(label + ":")
	}
	return st.Render(label + ": " + text)
}

func newStyles() styles {
	return styles{
		sender:     lipgloss.NewStyle().Bold(true),
		thinking:   lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("4")),
		toolcall:   lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6")),
		usage:      lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("7")),
		errorStyle: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1")),
		warning:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3")),
		infoStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("7")),
		folded:     lipgloss.NewStyle().Faint(true),
	}
}

// RenderString applies markdown styling to a raw string (e.g. JSON blocks
// for page 2/3), returning the styled string.
func (r *Renderer) RenderString(s string) string {
	if r.mdrender == nil {
		return s
	}
	y, err := r.mdrender.Render(s, tuilite.StyleB)
	if err != nil {
		return s
	}
	if y == "" {
		return "(became empty)"
	}
	return y
}

// RenderState is a comparable snapshot of everything that affects rendered
// output (width, dark background, markdown-plain mode). Render-cache owners
// fold this into their cache keys so entries invalidate automatically when
// the renderer changes (e.g. on terminal resize or shift+tab).
type RenderState struct {
	Width  int
	Dark   bool
	Plain  bool
}

// State returns a snapshot of the renderer's output-affecting settings.
func (r *Renderer) State() RenderState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return RenderState{Width: r.width, Dark: r.dark, Plain: r.plain}
}
