package tui

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"torrentcheap-tui/internal/api"
)

type transferFilter int

const (
	all transferFilter = iota
	active
	completed
	failed
)

var filterNames = []string{"All", "Active", "Completed", "Failed"}

func category(r api.Row) transferFilter {
	if r.Completed {
		return completed
	}
	if r.Failed {
		return failed
	}
	return active
}
func (m *model) selectFilter(f transferFilter) {
	m.scope = f
	m.pos, m.top = 0, 0
	m.setFilter(m.filter)
}

func (m model) filterLine(w int) string {
	_, _, dim, focus := themes[m.theme].styles()
	counts := [4]int{len(m.rows)}
	for _, r := range m.rows {
		counts[category(r)]++
	}
	var labels []string
	for i, name := range filterNames {
		if i == int(active) || w >= 62 {
			name += fmt.Sprintf(" (%d)", counts[i])
		}
		if transferFilter(i) == m.scope {
			name = focus.Render("[" + name + "]")
		} else {
			name = dim.Render(" " + name + " ")
		}
		labels = append(labels, name)
	}
	line := strings.Join(labels, "")
	if ansi.StringWidth(line) > w {
		for i, name := range filterNames {
			if transferFilter(i) == m.scope {
				labels[i] = focus.Render("[" + name + "]")
			} else {
				labels[i] = dim.Render(" " + name + " ")
			}
		}
		line = strings.Join(labels, "")
	}
	suffix := "Live • 10s"
	if m.filter != "" {
		suffix = "/ " + clean(m.filter)
	}
	if space := w - ansi.StringWidth(line); space > 3 {
		suffix = ansi.Truncate(suffix, space-1, "…")
		line += strings.Repeat(" ", space-ansi.StringWidth(suffix)) + dim.Render(suffix)
	}
	return line
}
