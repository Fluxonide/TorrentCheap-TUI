package tui

import (
	"cmp"
	"slices"
	"strings"
	"time"

	l "github.com/charmbracelet/lipgloss"
	"torrentcheap-tui/internal/api"
)

type sortOption struct {
	label   string
	compare func(a, b api.Row) int
}

func changed(r api.Row) int64 {
	for _, value := range []string{r.ModifiedDateTime, r.CreatedDateTime} {
		value = strings.Replace(value, " ", "T", 1)
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02"} {
			if t, err := time.Parse(layout, value); err == nil {
				return t.UnixNano()
			}
		}
	}
	return 0
}

func nameOrder(a, b api.Row) int {
	return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
}
func (m model) sortOptions() []sortOption {
	opts := []sortOption{{"Default", nil}, {"Name", nameOrder}, {"Size", func(a, b api.Row) int { return cmp.Compare(a.SizeInBytes, b.SizeInBytes) }}}
	if m.tab == 0 {
		return append(opts, sortOption{"Last changed", func(a, b api.Row) int { return cmp.Compare(changed(a), changed(b)) }},
			sortOption{"Type", func(a, b api.Row) int {
				if a.File == b.File {
					return 0
				}
				if a.File {
					return 1
				}
				return -1
			}})
	}
	if m.scope == active {
		opts = append(opts, sortOption{"Progress", func(a, b api.Row) int { return cmp.Compare(a.Progress, b.Progress) }}, sortOption{"Speed", func(a, b api.Row) int { return cmp.Compare(a.DownloadSpeedBytes, b.DownloadSpeedBytes) }})
	}
	return opts
}

func (m model) sortIndex() int {
	if m.tab == 0 {
		return 0
	}
	return 1 + int(m.scope)
}
func (m model) orderRows(rows []api.Row) {
	order := m.orders[m.sortIndex()]
	if order.field == 0 {
		return
	}
	compare := m.sortOptions()[order.field].compare
	slices.SortStableFunc(rows, func(a, b api.Row) int {
		v := compare(a, b)
		if order.desc {
			v = -v
		}
		if v == 0 {
			return nameOrder(a, b)
		}
		return v
	})
}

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
		line := fit("  "+o.label, w)
		if i == m.draft.field {
			line = focus.Render(fit("▸ "+o.label, w))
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
	box := l.NewStyle().Border(l.RoundedBorder()).BorderForeground(l.Color(themes[m.theme].secondary)).Padding(0, 2).Width(w + 4)
	return l.Place(m.w, m.h, l.Center, l.Center, box.Render(strings.Join(lines, "\n")))
}
