package tui

import "strings"

type sortOption struct{ label string }

var fileSorts = []sortOption{{"Default"}, {"Name"}, {"Size"}, {"Last changed"}, {"Type"}}

func (m model) sortOptions() []sortOption { return fileSorts }

func (m model) sortIndex() int { return 0 }

type sortOrder struct {
	field int
	desc  bool
}

func (m model) sortLabel() string {
	order := m.orders[m.sortIndex()]
	if order.field == 0 {
		return "[s] Sort by"
	}
	arrow := " ↑"
	if order.desc {
		arrow = " ↓"
	}
	return "[s] " + m.sortOptions()[order.field].label + arrow
}

func (m *model) sortKey(k string) {
	n := len(m.sortOptions())
	switch k {
	case "down", "j", "tab":
		m.draft.field = (m.draft.field + 1) % n
	case "up", "k", "shift+tab":
		m.draft.field = (m.draft.field + n - 1) % n
	case "home":
		m.draft.field = 0
	case "end":
		m.draft.field = n - 1
	case "left":
		m.draft.desc = false
	case "right":
		m.draft.desc = true
	case "enter":
		m.orders[m.sortIndex()] = m.draft
		if err := m.saveOrder(); err != nil {
			m.note = "Sort applied but could not save preference"
		}
		m.pos, m.top = 0, 0
		m.setFilter(m.filter)
		m.panel = ""
	case "esc", "q", "s":
		m.panel = ""
	}
}

func (m model) sortDialog() string {
	a, _, dim, focus := themes[m.theme].styles()
	w := min(44, m.w-10)
	lines := []string{a.Render("Sort by"), ""}
	for i, o := range m.sortOptions() {
		line := fit("  "+o.label, min(22, w))
		if i == m.draft.field {
			line = focus.Render(fit("▸ "+o.label, min(22, w)))
		}
		lines = append(lines, line)
	}
	dirs := []string{"↑ Ascending", "↓ Descending"}
	for i, label := range dirs {
		if m.draft.field != 0 && m.draft.desc == (i == 1) {
			dirs[i] = focus.Render("▸ " + label)
		} else {
			dirs[i] = dim.Render("  " + label)
		}
	}
	lines = append(lines, "", strings.Join(dirs, "    "), "", dim.Render("[←→] Order [Enter] Apply [Esc] Cancel"))
	return m.framedPanel(w, lines)
}
