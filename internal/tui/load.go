package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"torrentcheap-tui/internal/api"
)

type listKey struct {
	tab int
	id  string
}

func (m model) currentListKey() listKey {
	id := ""
	if m.tab == 0 && len(m.stack) > 0 {
		id = m.stack[len(m.stack)-1].UserFileHash
	}
	tab := m.tab
	if tab == 1 && m.scope == completed {
		tab = 2
	}
	return listKey{tab: tab, id: id}
}

func (m *model) load(reset bool) tea.Cmd {
	m.generation++
	m.afterLoad = tea.KeyMsg{}
	m.polling = false
	key := m.currentListKey()
	if reset {
		m.pending = nil
		m.matches = nil
		m.index = rowIndex{}
		m.filter = ""
		m.pos, m.top = 0, 0
		if cached, ok := m.lists[key]; ok {
			m.rows = cached
			m.refreshing = true
		} else {
			m.rows = nil
			m.refreshing = false
		}
	} else {
		m.refreshing = true
	}
	m.busy = true
	m.loading = true
	return m.listCommand()
}

func (m model) listCommand() tea.Cmd {
	generation := m.generation
	key := m.currentListKey()
	return m.withSession(func(token string) reply {
		rows, err := api.List(token, key.tab, key.id)
		return reply{generation: generation, listKey: key, rows: rows, loaded: true, err: err}
	})
}

// Keep local controls responsive while the list request is in flight.
// Selection-dependent actions must wait for the new rows.
func (m *model) allowDuringLoad(v tea.KeyMsg) bool {
	m.afterLoad = tea.KeyMsg{}
	k := normalizeKey(v.String())
	switch k {
	case "p", "L", "a", "n", "/", "s", "?", "m", "u", "t", "1", "2", "tab", "shift+tab", "ctrl+left", "ctrl+right", "f", "H", "esc", "backspace", "left", "h":
		return true
	case "o", " ", "x", "delete", "e", "c", "d", "D", "S", "enter", "right", "l":
		if m.refreshing {
			return true
		}
		if k == "o" || k == " " {
			m.afterLoad = v
		}
	case "up", "down", "j", "k", "home", "end", "pgup", "pgdown", "g", "G":
		if m.refreshing {
			return true
		}
		m.afterLoad = v
	}
	return false
}
