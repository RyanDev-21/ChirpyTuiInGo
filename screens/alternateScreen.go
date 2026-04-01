package screens

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	keywordStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("204")).Background(lipgloss.Color("235"))
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

type AltModel struct {
	Altscreen  bool
	Quitting   bool
	suspending bool
}

func InitAltModel() tea.Model {
	return AltModel{
		Altscreen: true,
	}
}

func (m AltModel) Init() tea.Cmd {
	return nil
}

func (m AltModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.ResumeMsg:
		m.suspending = false
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.Quitting = true
			return m, nil
		case "ctrl+z":
			m.suspending = true
			return m, tea.Suspend
		case "space":
			var cmd tea.Cmd
			m.Altscreen = !m.Altscreen
			return m, cmd
		}
	}
	return m, nil
}

func (m AltModel) View() tea.View {
	if m.suspending {
		v := tea.NewView("")
		v.AltScreen = m.Altscreen
		return v
	}

	if m.Quitting {
		v := tea.NewView("Bye!\n")
		v.AltScreen = m.Altscreen
		return v
	}

	const (
		altscreenMode = " altscreen mode "
		inlineMode    = " inline mode "
	)

	var mode string
	if m.Altscreen {
		mode = altscreenMode
	} else {
		mode = inlineMode
	}

	v := tea.NewView(fmt.Sprintf("\n\n  You're in %s\n\n\n", keywordStyle.Render(mode)) +
		helpStyle.Render("  space: switch modes • ctrl-z: suspend • q: exit\n"))
	v.AltScreen = m.Altscreen
	return v
}
