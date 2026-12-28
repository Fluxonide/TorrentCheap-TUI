package tui

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"torrentcheap-tui/internal/api"
)

type transferFilter int

const (
	active transferFilter = iota
	completed
	failed
)

func category(r api.Row) transferFilter {
	if r.Completed {
		return completed
	}
	if r.Failed {
		return failed
	}
	return active
}

func (m *model) showTransfers(scope transferFilter) tea.Cmd {
	if m.tab == 0 {
		m.tabs[0] = m.location()
		if m.pending != nil {
			m.tabs[0] = *m.pending
		}
	}
	m.tab, m.scope = 1, scope
	m.tabs[1] = bookmark{}
	return m.load(true)
}

func (m model) transferHeading(w, n int) string {
	_, accent, dim, _ := themes[m.theme].styles()
	label := []string{"Active", "Completed", "Failed"}[m.scope]
	if n > 0 {
		label += fmt.Sprintf(" (%d)", n)
	}
	if m.filter != "" {
		label += " / " + m.filter
	}
	suffix := ""
	if m.scope != active {
		suffix = "[←] Back"
	} else if n > 0 {
		suffix = "Live • 10s"
	}
	if n > 0 && m.pos >= 0 && m.pos < n {
		pos := fmt.Sprintf("%d / %d", m.pos+1, n)
		if suffix != "" {
			suffix = pos + "  " + suffix
		} else {
			suffix = pos
		}
	}
	return accent.Render(fit(label, w-len([]rune(suffix)))) + dim.Render(suffix)
}
