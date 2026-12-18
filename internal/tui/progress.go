package tui

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"slices"
	"strings"
	"torrentcheap-tui/internal/api"
)

func fileStatus(f api.Row, width int) string {
	var label string
	switch {
	case f.Completed || f.Ready():
		label = "✓ Ready"
	case f.Unknown():
		label = "Unknown"
	case !f.File:
		label = "In progress"
	case f.DownloadingStatus == "FAILED":
		label = "Failed"
	case f.Progress >= 1:
		label = "Finalizing"
	default:
		pct := min(99.9, max(0., 100*f.Progress))
		label = fmt.Sprintf("%.1f%%", pct)
		if width >= 16 {
			filled := int(pct*9/100 + 0.5)
			if pct > 0 {
				filled = max(1, min(8, filled))
			}
			label = strings.Repeat("━", filled) + strings.Repeat("┄", 9-filled) + fmt.Sprintf(" %6s", label)
		}
	}
	return fmt.Sprintf("%*s", width, label)
}

const notReadyNote = "Download link unavailable until ready"

type progressUpdate struct {
	generation uint64
	rows       []api.Row
	err        error
}

func (m *model) pollProgress() tea.Cmd {
	if m.tab != 0 || m.busy || m.polling || m.panel != "" || m.mode != "" {
		return nil
	}
	var pending []api.Row
	for _, r := range m.rows {
		if !r.Ready() {
			pending = append(pending, r)
		}
	}
	if len(pending) == 0 {
		return nil
	}
	m.polling = true
	token, generation := m.token, m.generation
	return func() tea.Msg {
		err := api.RefreshProgress(token, pending)
		return progressUpdate{generation, pending, err}
	}
}

func (m *model) applyProgress(v progressUpdate) {
	if v.generation != m.generation {
		return
	}
	m.polling = false
	// Menu choices are positional. Defer changes while an action is selected.
	if v.err != nil || m.panel != "" || m.mode != "" || m.busy {
		return
	}
	changed := make(map[string]api.Row, len(v.rows))
	for _, r := range v.rows {
		changed[r.UserFileHash] = r
	}
	m.rows = slices.Clone(m.rows)
	for i, r := range m.rows {
		if update, ok := changed[r.UserFileHash]; ok {
			m.rows[i] = update

		}
	}
	m.setFilter(m.filter)
	if m.toast.text == notReadyNote {
		if a := m.visible(); m.pos < len(a) && a[m.pos].Ready() {
			m.toast.text = ""
		}
	}
}
