package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"torrentcheap-tui/internal/api"
)

type bookmark struct {
	pos, top   int
	filter, id string
}

func rowID(r api.Row) string {
	if r.UserFileHash != "" {
		return r.UserFileHash
	}
	return string(r.TaskID)
}

func (m model) location() bookmark {
	b := bookmark{pos: m.pos, top: m.top, filter: m.filter}
	if a := m.visible(); m.pos >= 0 && m.pos < len(a) {
		b.id = rowID(a[m.pos])
	}
	return b
}

func (m *model) restoreLocation(b bookmark) {
	m.setFilter(b.filter)
	m.pos, m.top = b.pos, b.top
	a := m.visible()
	if b.id != "" {
		for i, r := range a {
			if rowID(r) == b.id {
				m.pos = i
				break
			}
		}
	}
	m.clamp(len(a))
}

// Keep the first visible row fixed until the cursor crosses a page edge.
func viewport(top, pos, count, page int) int {
	page = max(1, page)
	top = max(top, pos-page+1)
	top = min(top, pos)
	return max(0, min(top, count-page))
}
func (m *model) clamp(count int) {
	m.pos = max(0, min(m.pos, count-1))
	m.top = viewport(m.top, m.pos, count, m.pageSize())
}

func (m *model) move(k string) bool {
	page := m.pageSize()
	switch k {
	case "up", "k":
		m.pos--
	case "down", "j":
		m.pos++
	case "pgup":
		m.pos -= page
		m.top -= page
	case "pgdown":
		m.pos += page
		m.top += page
	case "home", "g":
		m.pos = 0
	case "end", "G":
		m.pos = len(m.visible()) - 1
	default:
		return false
	}
	m.clamp(len(m.visible()))
	return true
}

func (m *model) navigate(b bookmark) tea.Cmd {
	cmd := m.load(true)
	if len(m.rows) > 0 {
		m.restoreLocation(b)
	} else {
		m.pending = &b
	}
	return cmd
}
func (m *model) parent(depth int) tea.Cmd {
	if depth < 0 || depth >= len(m.stack) {
		return nil
	}
	b := m.parents[depth]
	m.stack = m.stack[:depth]
	m.parents = m.parents[:depth]
	return m.navigate(b)
}
func (m *model) switchTab(k string) tea.Cmd {
	next := 1 - m.tab
	switch k {
	case "1", "2":
		next = int(k[0] - '1')
	}
	if next == m.tab {
		return nil
	}
	m.tabs[m.tab] = m.location()
	if m.pending != nil {
		m.tabs[m.tab] = *m.pending
	}
	if m.tab == 1 && m.scope != active {
		m.tabs[1] = bookmark{}
	}
	m.scope = active
	m.tab = next
	return m.navigate(m.tabs[next])
}
