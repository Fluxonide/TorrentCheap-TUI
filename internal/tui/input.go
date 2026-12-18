package tui

import (
	"torrentcheap-tui/internal/api"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

func (m *model) edit(mode string) tea.Cmd {
	m.mode = mode
	m.input = textinput.New()
	m.input.Width = max(12, m.w-20)
	m.input.Prompt = "› "
	if mode == "Password" {
		m.input.EchoMode = textinput.EchoPassword
	}
	if mode == "Email" {
		m.input.SetValue(m.email)
	}
	if mode == "Filter" {
		m.input.SetValue(m.filter)
	}
	return m.input.Focus()
}

func (m model) inputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	k := msg.String()
	if k == "esc" {
		switch m.mode {
		case "Email":
			return m, tea.Quit
		case "Password":
			cmd = m.edit("Email")
		default:
			m.mode = ""
			m.input.Reset()
		}
	} else if k == "enter" {
		s := m.input.Value()
		m.note = ""
		switch m.mode {
		case "Email":
			if strings.TrimSpace(s) != "" {
				m.email = strings.TrimSpace(s)
				cmd = m.edit("Password")
			}
		case "Password":
			if s != "" {
				m.mode = ""
				m.input = textinput.Model{}
				m.busy = true
				cmd = func() tea.Msg { t, e := api.Login(m.email, s); return reply{auth: t, err: e} }
			}
		case "Filter":
			m.filter = s
			m.pos = 0
			m.mode = ""
		case "Magnet":
			s = strings.TrimSpace(s)
			if !strings.HasPrefix(s, "magnet:?xt=urn:") {
				m.note = "Paste a magnet URI"
				break
			}
			m.mode = ""
			m.busy = true
			m.input.Reset()
			cmd = func() tea.Msg {
				e := api.AddMagnet(m.token, s)
				return reply{note: "Queued • Tab to view transfers", err: e}
			}
		}
	} else {
		m.input, cmd = m.input.Update(msg)
	}
	return m, cmd
}
