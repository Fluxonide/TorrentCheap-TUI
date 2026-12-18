package tui

import "github.com/charmbracelet/x/ansi"

// The rendered path and the click targets share terminal-cell coordinates.
type crumb struct{ start, end, depth int }

func (m model) breadcrumbs(count string) (string, []crumb) {
	width := m.contentWidth() - ansi.StringWidth(count) - 2
	query := ""
	if m.filter != "" {
		query = "   / " + ansi.Truncate(clean(m.filter), max(1, min(width/3, width-25)), "…")
	}
	width -= ansi.StringWidth(query)
	path := "My files"
	targets := []crumb{{0, len(path), 0}}
	first := len(m.stack)
	remaining := width - len(path)
	for first > 0 {
		cost := 3 + ansi.StringWidth(clean(m.stack[first-1].Name))
		reserve := 0
		if first > 1 {
			reserve = 4
		}
		if cost+reserve > remaining && first < len(m.stack) {
			break
		}
		remaining -= cost
		first--
	}
	if first > 0 {
		path += " / …"
	}
	for i := first; i < len(m.stack); i++ {
		path += " / "
		start := ansi.StringWidth(path)
		path += ansi.Truncate(clean(m.stack[i].Name), width-start, "…")
		targets = append(targets, crumb{start, ansi.StringWidth(path), i + 1})
	}
	return fit(path+query, m.contentWidth()-ansi.StringWidth(count)), targets
}
