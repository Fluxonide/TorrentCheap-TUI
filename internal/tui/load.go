package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"torrentcheap-tui/internal/api"
)

func (m *model) load(reset bool) tea.Cmd {
	m.generation++
	m.polling = false
	if reset {
		m.pending = nil
		m.rows, m.matches = nil, nil
		m.filter = ""
		m.pos, m.top = 0, 0
	}
	m.busy = true
	m.loading = true
	m.refreshing = !reset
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
		v := reply{rows: a, loaded: true, err: e}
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
