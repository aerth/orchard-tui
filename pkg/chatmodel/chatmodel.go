// Package chatmodel displays a chat conversation (list of messages)
package chatmodel

import (
	"log/slog"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard"
)

var _ tea.Model = M{}

type M struct {
	Convo  mllm.ChatMessages
	Config orchard.Config
	I      int
	vp     viewport.Model
}

// Init implements [tea.Model].
func (m M) Init() tea.Cmd {
	return nil
}

// Update implements [tea.Model].
func (m M) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	slog.Info("update CM")
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.vp.SetWidth(msg.Width)
		m.vp.SetHeight(msg.Height)
		return m, nil
	case struct{}:
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+up":
			m.I++
			if m.I > len(m.Convo)-1 {
				m.I = len(m.Convo) - 1
			}
		case "ctrl+down":
			m.I--
			if m.I < 0 {
				m.I = 0
			}
		case "up", "down", "pgup", "pgdown":
			m.vp, _ = m.vp.Update(msg) // never returns a cmd
			return m, nil
		case "ctrl+c", "q":
			return nil, tea.Quit
		case "ctrl+1", "ctrl+left", "ctrl+right", "enter":
			return nil, nil
		}
	default:
		m.vp, _ = m.vp.Update(msg) // never returns a cmd
	}
	return m, nil
}

// View implements [tea.Model].
func (m M) View() tea.View {
	return tea.View{Content: "Hello"}
}
