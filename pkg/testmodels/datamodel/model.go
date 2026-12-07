package datamodel

import (
	"context"
	"fmt"
	"strings"
	"time"
	"uuid"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/tuilite"
)

var _ tea.Model

type M struct {
	latestView tea.View
	vp         viewport.Model
	*orchard.Config
	Convo mllm.ChatMessages
}

// Init implements [tea.Model].
func (m M) Init() tea.Cmd {
	return tea.Batch(tea.RequestWindowSize)
}

func (m *M) reload() {
	m.latestView.AltScreen = true
	ctx := context.TODO()
	if m.Config.DB == nil {
		m.latestView.Content = "Error: no database"
		return
	}
	if m.Config.E.ThreadID == uuid.Nil() {
		m.latestView.Content = "Error: no thread ID"
		return
	}
	s, err := m.Config.DB.
		Where("thread = ?", m.Config.E.ThreadID).
		Order("created_at asc").Find(ctx)
	if err != nil {
		m.latestView.Content = "Error: " + err.Error()
	} else {
		m.Convo = s

		m.vp.SetContent(m.draw())
		m.latestView.Content = "Data refreshed at: " + time.Now().Format(time.RFC3339)
		m.latestView.Content += "\n" + m.vp.View()
	}
}

func (m *M) draw() string {
	var str strings.Builder
	l := len(m.Convo)
	for i := range m.Convo {
		v := m.Convo[l-1-i]
		fmt.Fprintf(&str, "%s\n%d %s %s\n", v.MessageID, l-1-i, v.Role, v.Content)
	}
	return str.String()
}

func (m *M) initialize() {
	m.vp = viewport.New(viewport.WithHeight(25), viewport.WithWidth(80))
	m.vp.SoftWrap = true
}

// Update implements [tea.Model].
func (m M) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if !m.vp.SoftWrap {
		m.initialize()
	}
	switch msg := msg.(type) {
	default:
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd
	case tea.View:
		m.latestView = msg
	case struct{}:
		m.reload()
		return m, nil
	case tea.WindowSizeMsg:
		m.vp.SetWidth(msg.Width)
		m.vp.SetHeight(msg.Height)
		return m, nil
	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "up", "down", "pgup", "pgdn":
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(msg)
			return m, cmd
		case "left", "right":
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(msg)
			return m, cmd
		case "home", "end":
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(msg)
			return m, cmd
		case "enter":
			return m, tuilite.SendMessage(struct{}{})
		}
		return m, nil
	case tea.QuitMsg:
		m.latestView.Content = "Data out..."
	}
	return m, nil
}

// View implements [tea.Model].
func (m M) View() tea.View {
	return m.latestView
}

var _ tea.Model = M{}
