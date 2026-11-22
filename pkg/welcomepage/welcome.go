// Package welcomepage is what the user will see when they open the program.
//
// Greeting, basic environment information, and ask user to proceed.
package welcomepage

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Welcomemodel struct {
	next tea.Model
}

func New(next tea.Model) Welcomemodel {
	return Welcomemodel{next}
}

var _ tea.Model = Welcomemodel{}

var welcomemessage string

func SetWelcomeMessage(s string) {
	welcomemessage = s
}

func (m Welcomemodel) View() tea.View {
	x := lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	return tea.View{
		AltScreen:                 false,
		Content:                   x.Render("\n\n\n\n" + welcomemessage + "\n\nPress ENTER to proceed, or ctrl+c to quit.\n"),
		WindowTitle:               "Welcome to Orchard AI",
		DisableBracketedPasteMode: true,
	}
}

func (m Welcomemodel) Init() tea.Cmd {
	return nil
}

func (m Welcomemodel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "ctrl+q":
			return m, tea.Quit
		case "enter":
			return m.next, m.next.Init()
		default:
			return m, nil
		}
	}
	return m, nil
}
