package tui

import (
	"torrentcheap-tui/internal/api"

	"fmt"
	l "github.com/charmbracelet/lipgloss"
	"strings"
)

func (m model) content(a []api.Row, w int) ([]string, string) {
	mint, _, muted, focus := themes[m.theme].styles()
	n := m.pageSize()
	start := viewport(m.top, m.pos, len(a), n)
	lines := []string{}
	if m.hero() {
		lines = m.dashboard(w)
	}
	detail := ""
	if m.cards() {
		for i := start; i < min(start+n, len(a)); i++ {
			if i > start {
				lines = append(lines, "")
			}
			lines = append(lines, themes[m.theme].transferCard(a[i], w, i == m.pos)...)
		}
		if len(a) == 0 {
			msg := "No active downloads"
			if m.scope == failed {
				msg = "No failed downloads"
			}
			if m.filter != "" {
				msg = "No matches"
			}
			if m.busy && !m.refreshing {
				msg = "Checking downloads…"
			}
			lines = append(lines, " "+muted.Render(msg))
		}
		for len(lines) < m.bodyHeight() {
			lines = append(lines, "")
		}
		if len(a) > 1 {
			detail = fmt.Sprintf("%d / %d   %s", m.pos+1, len(a), a[m.pos].Name)
		}
	} else {
		label := "State"
		if w >= 65 {
			label = "      Progress"
		}
		lines = append(lines, " "+muted.Render(fit("  Name", w-16-len(label))+"        Size  "+label+"  "))
		for i := start; i < start+n; i++ {
			line := ""
			if i < len(a) {
				f := a[i]
				icon := "  "
				label := f.Name
				if m.tab == 0 && !f.File {
					label += "/"
				}
				p := min(1., max(0., f.Progress))
				status := fmt.Sprintf("%4.0f%%", p*100)
				if f.Completed {
					p = 1
				}
				if p >= 1 {
					status = "ready"
				}
				if w >= 65 {
					b := int(p * 8)
					status = strings.Repeat("━", b) + strings.Repeat("┄", 8-b) + " " + status
				}
				if i == m.pos {
					icon = "▸ "
				}
				name := fit(icon+label, w-l.Width(status)-16)
				bytes := fmt.Sprintf("%12s  ", size(f.SizeInBytes))
				if i == m.pos {
					line = focus.Render(name + bytes + status + " ⋮")
					detail = f.Name
					if m.tab != 0 {
						detail = "Completed   " + detail
					}
				} else {
					line = name + muted.Render(bytes) + mint.Render(status) + " ⋮"
				}
			} else if i == 0 && !m.busy {
				line = muted.Render("  No items here")
			}
			lines = append(lines, " "+line)
		}
	}
	return lines, detail
}
