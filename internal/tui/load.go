package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"torrentcheap-tui/internal/api"
)

func (m *model) load(reset bool) tea.Cmd {
	m.generation++
	m.afterLoad = tea.KeyMsg{}
	m.polling = false
	if reset {
		m.pending = nil
		m.rows, m.matches = nil, nil
		m.index = rowIndex{}
		m.filter = ""
		m.pos, m.top = 0, 0
	}
	m.busy = true
	m.loading = true
	m.refreshing = !reset
	return m.listCommand()
}

func (m model) listCommand() tea.Cmd {
	generation := m.generation
	id := ""
	if m.tab == 0 && len(m.stack) > 0 {
		id = m.stack[len(m.stack)-1].UserFileHash
	}
	token, tab := m.token, m.tab
	if tab == 1 && m.scope == completed {
		tab = 2
	}
	auth := api.Session{Email: m.email, Access: token, Refresh: m.refresh}
	return func() tea.Msg {
		a, e := api.List(token, tab, id)
		v := reply{generation: generation, rows: a, loaded: true, err: e}
		if e == api.ErrUnauthorized && auth.Refresh != "" {
			fresh, err := api.Renew(auth)
			if err == nil {
				v.auth = fresh
				v.rows, v.err = api.List(fresh.Access, tab, id)
			}
		}
		return v
	}
}

// Keep local controls responsive while the list request is in flight.
// Selection-dependent actions must wait for the new rows.
func (m *model) allowDuringLoad(v tea.KeyMsg) bool {
	m.afterLoad = tea.KeyMsg{}
	switch v.String() {
	case "p", "a", "n", "/", "s", "?", "m", "u", "t", "1", "2", "tab", "shift+tab", "ctrl+left", "ctrl+right", "F", "H", "esc", "backspace", "left", "h":
		return true
	case "o", " ", "L":
		m.afterLoad = v
	case "up", "down", "j", "k", "home", "end", "pgup", "pgdown", "g", "G":
		if m.refreshing {
			return true
		}
		m.afterLoad = v
	}
	return false
}
