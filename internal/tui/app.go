package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"torrentcheap-tui/internal/keyring"
)

func New(email string) tea.Model {
	m := model{w: 80, h: 24, email: email}
	m.theme = readTheme()
	m.saved = m.theme
	s := keyring.Restore(m.email)
	if s.Access != "" {
		m.token, m.refresh, m.email, m.busy = s.Access, s.Refresh, s.Email, true
	} else {
		m.edit("Email")
	}
	return m
}
