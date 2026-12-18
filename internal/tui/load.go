package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"torrentcheap-tui/internal/api"
)

func (m *model) load(reset bool) tea.Cmd {
	if reset {
		m.pending = nil
		m.rows, m.matches = nil, nil
		m.filter = ""
		m.pos, m.top = 0, 0
	}
	m.busy = true
	m.refreshing = !reset && len(m.rows) > 0
	id := ""
	if m.tab == 0 && len(m.stack) > 0 {
		id = m.stack[len(m.stack)-1].UserFileHash
	}
	token, tab := m.token, m.tab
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
		if tab == 1 && v.err == nil {
			if v.auth.Access != "" {
				token = v.auth.Access
			}
			history, err := api.List(token, 2, "")
			if err != nil {
				v.note = "History unavailable • r to retry"
			} else {
				v.rows = append(v.rows, history...)
			}
		}
		return v
	}
}
