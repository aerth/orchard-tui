// Package tuilite easy now. Part of the Orchard AI project (https://github.com/aerth/orchard)
package tuilite

import (
	"fmt"
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/aerth/mostly/stackerr"
)

// Title returns a copy of the string s with all Unicode letters that begin
// words mapped to their title case. It is a replacement for the deprecated
// strings.Title (see golang.org/x/text/cases).
func Title(s string) string {
	return cases.Title(language.Und).String(s)
}

type MarkdownRenderer struct {
	TermRenderer *glamour.TermRenderer
	Alt          *glamour.TermRenderer
	Width        int // to avoid replacing same width
}

func (tr *MarkdownRenderer) RenderString(s string, style int) string {
	if s == "" {
		return "nothing to render"
	}
	v, err := tr.Render(s, style)
	if err != nil {
		slog.Error("render", "err", err)
		return "(error)"
	}
	if v == "" {
		v = "empty rendered"
	}
	return v
}

type TickMsg struct {
	TickTime time.Duration
	T        time.Time
	N        uint64
	D        time.Duration
}

func (msg TickMsg) Do() tea.Msg {
	time.Sleep(msg.D)
	msg.N++
	msg.T = time.Now()
	return msg
}

type FakeMessage struct {
	Header  string
	Message string
}

func (f FakeMessage) String() string {
	if f.Header != "" {
		return fmt.Sprintf("## %s\n\n%s", f.Header, f.Message)
	}
	return f.Message
}

// SendMessage for when you already have the value
func SendMessage[T any](msg T) tea.Cmd {
	return func() tea.Msg {
		return msg
	}
}

// SendMessageLazy for when extra lazy
func SendMessageLazy[T any](msg func() T) tea.Cmd {
	return func() tea.Msg {
		return msg()
	}
}

const (
	StyleA          = 0
	StyleB          = 1
	StyleC          = 3
	StyleHidden     = 4
	StyleUnrendered = 5
)

type StyleType = int

var Style1, Style2 ansi.StyleConfig

func Styles(hasDarkBG bool) (ansi.StyleConfig, ansi.StyleConfig) {
	// Dynamically build the frames
	customStyle := styles.TokyoNightStyleConfig
	altStyle := *new(customStyle)
	//altStyle := styles.DraculaStyleConfig
	if !hasDarkBG {
		println("IS NOT DARK")
		customStyle = styles.LightStyleConfig
		altStyle = *new(styles.LightStyleConfig)
	}
	//customStyle.Emph.Faint = new(true)
	//customStyle.Emph.Color = new("244")
	//customStyle.Text.Color = new("14")
	//	customStyle.CodeBlock.IndentToken = new("│ ")
	//	*customStyle.Document.IndentToken = ">"
	//customStyle.CodeBlock.Indent = new(uint(2))
	//customStyle.CodeBlock.Margin = new(uint(2))
	//customStyle.Document.Margin = new(uint(0))
	//customStyle.DefinitionList.Indent = new(uint(2))

	Style1, Style2 = customStyle, altStyle
	return customStyle, altStyle
}

func NewRenderer(hasDarkBG bool, width int) *MarkdownRenderer {
	if width <= 0 {
		// Unlimited wrap: glamour only word-wraps when WordWrap > 0,
		// so pass 0 instead of falling back to a fixed default.
		width = 0
	}
	innerWidth := width //width - 2 - 2
	if innerWidth < 0 {
		innerWidth = width
	}
	// slow
	//hasDarkBG := lipgloss.HasDarkBackground(os.Stdin, os.Stdout)

	flags := []glamour.TermRendererOption{
		glamour.WithWordWrap(innerWidth),
		glamour.WithPreservedNewLines(), glamour.WithEmoji(),
	}
	customStyle, altStyle := Style1, Style2
	if Style1 == (ansi.StyleConfig{}) {
		customStyle, altStyle = Styles(hasDarkBG)
	}

	r, err := glamour.NewTermRenderer(append(flags, glamour.WithStyles(customStyle))...)
	if err != nil {
		slog.Error("could not make renderer", "err", err)
		return nil
	}
	alt, err := glamour.NewTermRenderer(append(flags, glamour.WithStyles(altStyle))...)
	if err != nil {
		slog.Error("could not make alt renderer", "err", err)
		return nil
	}
	return &MarkdownRenderer{TermRenderer: r, Alt: alt, Width: width}
}

func (tr *MarkdownRenderer) Render(in string, style int) (string, error) {
	if in == "" {
		return "(empty one)", nil
	}
	if tr == nil {
		return in, nil
	}
	if style == StyleHidden {
		return "", nil
	}
	r := tr.TermRenderer
	if style == StyleB {
		r = tr.Alt
	}
	//if style != 0 && tr.Alt != nil {
	//	r = tr.Alt
	//}
	b, err := r.RenderBytes([]byte(in))
	if err != nil {
		return string(b), stackerr.Errorf("%w", err)
	}
	if len(b) == 0 {
		return "Wow empty", nil
	}
	return string(b), err
}
