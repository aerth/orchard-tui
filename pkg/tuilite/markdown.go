// Package tuilite easy now. Part of the Orchard AI project (https://github.com/aerth/orchard)
package tuilite

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
)

var ErrUserCtrlC = errors.New("ctrl+c pressed")

type MarkdownRenderer struct {
	TermRenderer *glamour.TermRenderer
	Alt          *glamour.TermRenderer
	Width        int // to avoid replacing same width
}

type TickMsg struct {
	TickTime time.Duration
	T        time.Time
	N        uint64
	D        time.Duration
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

func SendMessage[T any](msg T) tea.Cmd {
	return func() tea.Msg {
		return msg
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

func NewRenderer(hasDarkBG bool, width int) *MarkdownRenderer {
	if width == 0 {
		slog.Warn("using default renderer width of 120")
		width = 120
	}
	if width < 10 {
		return nil
	}
	innerWidth := width - 2 - 2
	if innerWidth < 0 {
		innerWidth = width
	}
	horizontalBar := strings.Repeat("─", innerWidth)

	//hasDarkBG := lipgloss.HasDarkBackground(os.Stdin, os.Stdout)

	// Dynamically build the frames
	customStyle := styles.TokyoNightStyleConfig
	altStyle := styles.DraculaStyleConfig
	if !hasDarkBG {
		println("IS NOT DARK")
		customStyle = styles.LightStyleConfig
		altStyle = *new(styles.LightStyleConfig)
	}
	customStyle.Emph.Faint = new(true)
	customStyle.Emph.Color = new("244")
	customStyle.Text.Color = new("14")
	customStyle.CodeBlock.BlockPrefix = "╭" + horizontalBar + "╮\n"
	customStyle.CodeBlock.BlockSuffix = "\n╰" + horizontalBar + "╯"
	customStyle.CodeBlock.IndentToken = new("│ ")
	customStyle.CodeBlock.Indent = new(uint(1))
	customStyle.Document.Margin = new(uint(1))
	flags := []glamour.TermRendererOption{
		glamour.WithWordWrap(width),
		glamour.WithPreservedNewLines(), glamour.WithEmoji(),
		// glamour.WithEnvironmentConfig(),
	}
	r, err := glamour.NewTermRenderer(append(flags,
		glamour.WithStyles(customStyle))...)
	if err != nil {
		slog.Error("could not make renderer", "err", err)
		return nil
	}
	alt, err := glamour.NewTermRenderer(append(flags,
		glamour.WithStyles(altStyle))...)
	//			styles.DraculaStyleConfig))...)
	if err != nil {
		slog.Error("could not make alt renderer", "err", err)
		return nil
	}
	return &MarkdownRenderer{TermRenderer: r, Alt: alt, Width: width}
}

func (tr *MarkdownRenderer) Render(in string, style int) (string, error) {
	if tr == nil {
		return in, nil
	}
	if style == StyleHidden {
		return "", nil
	}
	r := tr.TermRenderer
	if style != 0 && tr.Alt != nil {
		r = tr.Alt
	}
	b, err := r.RenderBytes([]byte(in))
	return string(b), err
}
