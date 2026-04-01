package screens

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/RyanDev-21/api"
	// "charm.land/lipgloss/v2"
)

var (
	focusedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	blurryStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	focusedButton = focusedStyle.Render("[ Submit ]")
	blurredButton = fmt.Sprintf("[ %s ]", blurryStyle.Render("Submit"))
)

func makeTi(placeholder string, setVCursor bool, charLimit int, echoMode textinput.EchoMode, width int) *textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.SetVirtualCursor(setVCursor)
	ti.CharLimit = charLimit
	ti.EchoMode = echoMode
	ti.SetWidth(width)
	return &ti
}

type SignUp struct {
	inputs   []textinput.Model
	focusIdx int
	Quitting bool
	Done     bool
	errMsg   string
}

func InitSignUpModel() tea.Model {
	ti1 := makeTi("Email", false, 30, textinput.EchoNormal, 30)
	ti1.Focus()
	ti2 := makeTi("Password", false, 30, textinput.EchoPassword, 30)
	return SignUp{
		inputs:   []textinput.Model{*ti1, *ti2},
		focusIdx: 0,
	}
}

func (m SignUp) Init() tea.Cmd {
	return m.inputs[0].Focus()
}

func (m SignUp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.Quitting = true

			return m, nil

		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()
			if s == "enter" && m.focusIdx == len(m.inputs) {
				email := m.inputs[0].Value()
				pass := m.inputs[1].Value()
				valid := m.ValidateSignUp(email, pass)
				if valid {
					m.errMsg = ""
					api.SavedToFile(email, pass)
					m.Done = true
					return m, nil
				}
				return m, nil
			}
			if s == "up" || s == "shift+tab" {
				m.focusIdx--
			} else {
				m.focusIdx++
			}
			if m.focusIdx > len(m.inputs) {
				m.focusIdx = 0
			} else if m.focusIdx < 0 {
				m.focusIdx = len(m.inputs)
			}

			cmds := make([]tea.Cmd, len(m.inputs))
			for i := range m.inputs {
				if i == m.focusIdx {
					cmds[i] = m.inputs[i].Focus()
					continue
				}
				m.inputs[i].Blur()
			}
			return m, tea.Batch(cmds...)

		}
	}
	cmd := m.inputHandle(msg)
	return m, cmd
}

func (m SignUp) View() tea.View {
	var b strings.Builder
	var c *tea.Cursor

	for i, in := range m.inputs {
		b.WriteString(m.inputs[i].View())
		if i < len(m.inputs)-1 {
			b.WriteRune('\n')
		}
		if in.Focused() {
			c = in.Cursor()
			if c != nil {
				c.Y = i
			}
		}
	}
	button := &blurredButton
	if m.focusIdx == len(m.inputs) {
		button = &focusedButton
	}
	fmt.Fprintf(&b, "\n\n%s\n\n", *button)
	if m.errMsg != "" {
		fmt.Fprintf(&b, "\n%s\n", lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(m.errMsg))
	}
	if m.Quitting {
		b.WriteRune('\n')
	}
	v := tea.NewView(b.String())
	v.Cursor = c
	return v
}

func (m *SignUp) inputHandle(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return tea.Batch(cmds...)
}

var ErrNotValidPassword = errors.New("not valid password")

func (m *SignUp) ValidateSignUp(email string, password string) bool {
	err := validateEmail(email)
	if err != nil {
		m.errMsg = err.Error()
		return false
	}
	err = validatePassword(password)
	if err != nil {
		m.errMsg = err.Error()
		return false
	}

	return true
}

func validateEmail(email string) error {
	_, err := mail.ParseAddress(email)
	if err != nil {
		return errors.New("email is not valid")
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password length has to be greater than 8")
	}
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()\,.?":{}|<>]`).MatchString(password)

	if !hasUpper {
		return errors.New("password has to contian at least one upperCase")
	}
	if !hasSpecial {
		return errors.New("password has to contian at least one speicial char")
	}
	return nil
}
