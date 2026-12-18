package tui

import (
	"fmt"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

var tabLabels = [...]string{"[1] Files", "[2] Downloads"}

func (m model) View() string {
	if m.w < 48 || m.h < 16 {
		return " Resize to 48 × 16 or larger • [Ctrl+C] exits"
	}
	if m.panel == "update" {
		return m.updateDialog()
	}
	w := m.w - 6
	if m.panel == "actions" || m.panel == "confirm" {
		return m.actionDialog()
	}
	if m.panel == "sort" {
		return m.sortDialog()
	}
	if m.panel != "" {
		return m.dialog()
	}
	mint, iris, muted, focus := themes[m.theme].styles()
	title := mint.Render("TorrentCheap") + muted.Render(" "+m.version)
	brand := mint.Render(logo[0] + "\n" + logo[1] + "\n" + logo[2])
	note := m.note
	if note == "" {
		note = m.warning
	}
	if m.busy && m.token == "" {
		note = "◌  Connecting…"
	}
	if m.token == "" {
		box := l.NewStyle().Border(l.RoundedBorder()).BorderForeground(l.Color(themes[m.theme].secondary)).Padding(1, 2).Width(min(58, w))
		m.input.Width = min(50, w-9)
		return l.Place(m.w, m.h, l.Center, l.Center, box.Render(l.JoinHorizontal(l.Center, brand, "  "+title)+"\n\n"+iris.Render("Sign in   /   "+m.mode)+"\n"+m.input.View()+"\n\n"+mint.Render(note)+"\n"+muted.Render("[Enter] Next  [Esc] Back  [Ctrl+C] Quit")))
	}
	tabs := ""
	for i, s := range tabLabels {
		if i == m.tab {
			tabs += focus.Render(" " + s + " ")
		} else {
			tabs += muted.Render(" " + s + " ")
		}
	}
	badge := iris.Render("● ") + muted.Render(themes[m.theme].name)
	if m.busy {
		badge = iris.Render("◌ syncing")
	}
	head := m.header(w, title, tabs, badge)
	divider := muted.Render(strings.Repeat("─", w))
	gap := "\n\n "
	if m.compact {
		gap = "\n "
	}
	a := m.visible()
	if m.tab == 1 {
		head += gap + m.transferHeading(w, len(a))
	} else {
		path := "My files"
		for _, f := range m.stack {
			path += " / " + f.Name
		}
		if m.filter != "" {
			path += "   / " + m.filter
		}
		count := m.countLabel(len(a))
		head += gap + iris.Render(fit(path, w-len(count))) + muted.Render(count)
	}
	lines, detail := m.content(a, w)
	sub, help := m.footer(a)
	if m.warning != "" {
		detail = m.warning
	}
	center := func(line string) string {
		line = ansi.Truncate(line, w, "…")
		return strings.Repeat(" ", max(0, (m.w-l.Width(line))/2)) + line
	}
	footer := []string{" " + divider, " " + mint.Render(fit(detail, w)), center(iris.Render(m.updateNotice())), center(sub), center(help)}
	m.overlayToast(footer)
	return strings.Join([]string{
		" " + head, " " + divider, strings.Join(lines, "\n"),
		strings.Join(footer, "\n"),
	}, "\n")
}

func (m model) countLabel(n int) string {
	if m.tab == 1 {
		return "Live • 10s"
	}

	if n == 0 {
		return "0 items"
	}
	return fmt.Sprintf("%d / %d", m.pos+1, n)
}
