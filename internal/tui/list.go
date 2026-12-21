package tui

import (
	"fmt"

	"torrentcheap-tui/internal/api"
)

func (m model) content(a []api.Row, w int) []string {
	mint, _, muted, focus := themes[m.theme].styles()
	n := m.pageSize()
	start := viewport(m.top, m.pos, len(a), n)
	lines := make([]string, 0, max(0, m.bodyHeight()))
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
			lines = append(lines, muted.Render(msg))
		}
		for len(lines) < m.bodyHeight() {
			lines = append(lines, "")
		}
	} else {
		stateWidth := 11
		if w >= 65 {
			stateWidth = 16
		}
		sizeWidth := 12
		if w < 60 {
			sizeWidth = 10
		}
		sizeColumn := func(value string) string { return fmt.Sprintf("%*s  ", sizeWidth, value) }
		nameWidth := w - sizeWidth - 4 - stateWidth
		lines = append(lines, muted.Render(fit("  Name", nameWidth)+sizeColumn("Size")+fmt.Sprintf("%*s", stateWidth, "Status")+"  "))
		for i := start; i < start+n; i++ {
			line := ""
			if i < len(a) {
				f := a[i]
				slot, key := m.cachedRow(i, w, &f)
				if slot != nil && slot.key == key {
					lines = append(lines, slot.line)
					continue
				}
				icon := "  "
				label := f.Name
				if m.tab == 0 && !f.File {
					label += "/"
				}
				status := fileStatus(f, stateWidth)
				if i == m.pos {
					icon = "▸ "
				}
				name := fit(icon+label, nameWidth)
				bytes := sizeColumn(size(f.SizeInBytes))
				if i == m.pos {
					line = focus.Render(name + bytes + status + " ⋮")
				} else {
					style := mint
					if f.Ready() || f.Completed {
						style = muted
					}
					line = name + muted.Render(bytes) + style.Render(status) + " ⋮"
				}
				if slot != nil {
					*slot = renderedRow{key, line}
				}
			} else if i == 0 && m.loading {
				line = muted.Render("  Loading files…")
			} else if i == 0 && !m.busy {
				label := "No items here"
				if m.filter != "" {
					label = "No matches"
				}
				line = muted.Render("  " + label)
			}
			lines = append(lines, line)
		}
	}
	return lines
}
