package tui

import (
	"fmt"
	"strings"
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type pickFilesState struct {
	source   string
	meta     api.MetaDetails
	selected []bool
	pos, top int
}

func (m *model) openPickFiles(source string, meta api.MetaDetails) {
	selected := make([]bool, len(meta.Files))
	for i := range selected {
		selected[i] = true
	}
	m.pick = pickFilesState{
		source:   source,
		meta:     meta,
		selected: selected,
	}
	m.note = ""
	m.panel = "pickfiles"
}

func (m pickFilesState) summary() (count int, bytes int64) {
	for i, f := range m.meta.Files {
		if i < len(m.selected) && m.selected[i] {
			count++
			bytes += f.SizeBytes
		}
	}
	return count, bytes
}

func (m pickFilesState) allSelected() bool {
	if len(m.meta.Files) == 0 {
		return false
	}
	for i := range m.meta.Files {
		if i >= len(m.selected) || !m.selected[i] {
			return false
		}
	}
	return true
}

func (m pickFilesState) pageSize(termH int) int {
	return max(4, min(14, termH-12))
}

func (m pickFilesState) displayPrefix() string {
	if len(m.meta.Files) == 0 {
		return ""
	}
	first := m.meta.Files[0].Path
	slash := strings.IndexByte(first, '/')
	if slash <= 0 {
		return ""
	}
	prefix := first[:slash+1]
	for _, f := range m.meta.Files[1:] {
		if !strings.HasPrefix(f.Path, prefix) {
			return ""
		}
	}
	return prefix
}

func (m model) pickFilesDialog() string {
	a, b, dim, focus := themes[m.theme].styles()
	width := min(100, max(36, m.w-8))
	files := m.pick.meta.Files
	displayPfx := m.pick.displayPrefix()
	page := m.pick.pageSize(m.h)
	top := viewport(m.pick.top, m.pick.pos, len(files), page)
	end := min(len(files), top+page)

	title := m.pick.meta.Name
	if title == "" {
		title = "Torrent files"
	}
	selCount, selBytes := m.pick.summary()
	summary := fmt.Sprintf("%d / %d files · %s", selCount, len(files), size(selBytes))
	if len(files) > page {
		summary += fmt.Sprintf("   (%d–%d)", top+1, end)
	}

	lines := []string{
		a.Render("Pick files before downloading"),
		b.Render(ansi.Truncate(clean(title), width, "…")),
		dim.Render(summary),
		dim.Render(strings.Repeat("─", width)),
	}

	sizeW := 10
	nameW := max(12, width-sizeW-7)
	for i := top; i < end; i++ {
		f := files[i]
		mark := "[ ]"
		if i < len(m.pick.selected) && m.pick.selected[i] {
			mark = "[x]"
		}
		prefix := "  "
		if i == m.pick.pos {
			prefix = "▸ "
		}
		row := prefix + mark + " " + fit(strings.TrimPrefix(f.Path, displayPfx), nameW) + " " + fmt.Sprintf("%*s", sizeW, size(f.SizeBytes))
		if i == m.pick.pos {
			row = focus.Render(row)
		}
		lines = append(lines, row)
	}

	errText := m.note
	if errText == "" {
		errText = m.toast.text
	}
	if errText != "" {
		lines = append(lines, "", a.Render(fit(errText, width)))
	} else {
		lines = append(lines, "")
	}
	hint := "[Space] Toggle  [a] All/None  [Enter] Download  [Esc] Cancel"
	if width < 58 {
		hint = "[Space] Toggle  [a] All  [Enter] Go  [Esc] Back"
	}
	lines = append(lines, dim.Render(hint))
	return m.framedPanel(width, lines)
}

func (m model) pickFilesKey(k string) (tea.Model, tea.Cmd) {
	files := m.pick.meta.Files
	n := len(files)
	page := m.pick.pageSize(m.h)
	switch k {
	case "esc", "q":
		m.panel = ""
		m.note = ""
		return m, nil
	case "up", "k":
		if m.pick.pos > 0 {
			m.pick.pos--
			m.pick.top = viewport(m.pick.top, m.pick.pos, n, page)
		}
	case "down", "j":
		if m.pick.pos < n-1 {
			m.pick.pos++
			m.pick.top = viewport(m.pick.top, m.pick.pos, n, page)
		}
	case "pgup":
		m.pick.pos = max(0, m.pick.pos-page)
		m.pick.top = viewport(m.pick.top, m.pick.pos, n, page)
	case "pgdown":
		m.pick.pos = min(max(0, n-1), m.pick.pos+page)
		m.pick.top = viewport(m.pick.top, m.pick.pos, n, page)
	case "home":
		m.pick.pos = 0
		m.pick.top = viewport(m.pick.top, m.pick.pos, n, page)
	case "end":
		m.pick.pos = max(0, n-1)
		m.pick.top = viewport(m.pick.top, m.pick.pos, n, page)
	case " ", "x":
		if m.pick.pos >= 0 && m.pick.pos < len(m.pick.selected) {
			m.pick.selected[m.pick.pos] = !m.pick.selected[m.pick.pos]
			m.note = ""
		}
	case "a", "A":
		next := !m.pick.allSelected()
		for i := range m.pick.selected {
			m.pick.selected[i] = next
		}
		m.note = ""
	case "enter":
		var chosen []api.MetaFile
		for i, f := range files {
			if i < len(m.pick.selected) && m.pick.selected[i] {
				chosen = append(chosen, f)
			}
		}
		if len(chosen) == 0 {
			m.note = "Select at least one file"
			return m, nil
		}
		magnet := m.pick.meta.CorrectedMagnet
		if magnet == "" {
			magnet = m.pick.source
		}
		m.panel = ""
		m.note = ""
		m.acting = true
		m.busy = true
		return m, m.withSession(func(token string) reply {
			err := api.AddMagnetFiles(token, magnet, chosen)
			return reply{note: "Queued • [2] Tasks", err: err, reload: m.tab == 1 && m.scope == active}
		})
	}
	return m, nil
}
