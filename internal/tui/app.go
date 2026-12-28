package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"torrentcheap-tui/internal/keyring"
	"torrentcheap-tui/internal/update"
)

func New(email, version string) tea.Model {
	m := model{updates: updateState{checking: true}, w: 80, h: 24, email: email, version: version, remember: true}
	m.theme = readTheme()
	m.orders = readOrders()
	m.saved = m.theme
	if from, notes := update.ConsumeJustUpdated(version); from != "" {
		m.updates.justUpdatedFrom = from
		m.updates.justUpdatedNotes = notes
		m.panel = "whatsnew"
	}
	s := keyring.Restore(m.email)
	if s.Access != "" {
		m.token, m.refresh, m.email = s.Access, s.Refresh, s.Email
		m.busy, m.loading, m.generation = true, true, 1
	} else {
		m.edit("Email")
	}
	return &selectable{model: m}
}
