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
	changed := make(map[string]*api.Row, len(v.rows))
	for i := range v.rows {
		changed[v.rows[i].UserFileHash] = &v.rows[i]
	}
	// Progress doesn't affect file sorting or search. Only copy a snapshot
	// when a displayed state actually changes.
	m.rows = mergeProgress(m.rows, changed)
	m.matches = mergeProgress(m.matches, changed)
	if m.toast.text == notReadyNote {
		if a := m.visible(); m.pos < len(a) && a[m.pos].Ready() {
			m.toast.text = ""
		}
	}
}

func mergeProgress(rows []api.Row, changes map[string]*api.Row) []api.Row {
	var result []api.Row
	for i := range rows {
		r := &rows[i]
		u := changes[r.UserFileHash]
		if u == nil || (r.Progress == u.Progress && r.DownloadingStatus == u.DownloadingStatus && r.Ready() == u.Ready() && r.Unknown() == u.Unknown()) {
			continue
		}
		if result == nil {
			result = slices.Clone(rows)
		}
		result[i].Progress = u.Progress
		result[i].DownloadingStatus = u.DownloadingStatus
		result[i].FullyDownloaded = u.FullyDownloaded
	}
	if result == nil {
		return rows
	}
	return result
}
