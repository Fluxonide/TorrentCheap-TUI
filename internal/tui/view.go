package tui

import (
	"fmt"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func (m model) View() string {
	if m.w < 48 || m.h < 16 {
		return " Resize to 48 × 16 or larger • Ctrl+C exits"
	}
	w := m.w - 6
	if m.panel == "actions" || m.panel == "confirm" {
		return m.actionDialog()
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
		return l.Place(m.w, m.h, l.Center, l.Center, box.Render(l.JoinHorizontal(l.Center, brand, "  "+title)+"\n\n"+iris.Render("Sign in   /   "+m.mode)+"\n"+m.input.View()+"\n\n"+mint.Render(note)+"\n"+muted.Render("Enter continue   Esc back   Ctrl+C quit")))
	}
	tabs := ""
	for i, s := range []string{"1 Files", "2 Transfers", "3 History"} {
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
	path := []string{"My files", "Live • every 10s", "Recent completions"}[m.tab]
	if m.tab == 1 {
		active := 0
		for _, v := range a {
			if !v.Failed {
				active++
			}
		}
		path = fmt.Sprintf("Active (%d)", active)
		if active < len(a) {
			path += fmt.Sprintf("   Failed (%d)", len(a)-active)
		}
	}
	if m.tab == 0 {
		for _, f := range m.stack {
			path += " / " + f.Name
		}
	}
	if m.filter != "" {
		path += "   / " + m.filter
	}
	count := m.countLabel(len(a))
	head += gap + iris.Render(fit(path, w-len(count))) + muted.Render(count)
	lines, detail := m.content(a, w)
	help := "a add  / find  t theme  m mode  ? help  q quit"
	if w < 47 {
		help = "a add  / find  t theme  ? help  q quit"
	}
	if w >= 72 {
		help = "↑↓ move   / find   a add   r sync   m mode   t theme   ? help   q quit"
	}
	sub := "o actions  d download  x delete  ← back"
	if w >= 60 {
		sub = "o actions  d download  c ZIP/link  e rename  x delete  ← back"
	}
	if m.tab == 1 {
		sub = "o actions  Tab switch view"
		if len(a) > 0 && !a[m.pos].Failed {
			sub += "  x stop"
		}
	}
	if m.tab == 2 {
		sub = "o actions  x remove entry  Tab switch view"
	}
	if m.mode != "" {
		sub = m.mode + "  " + m.input.View()
		help = "Enter apply   Esc cancel"
		if m.mode == "Filter" {
			help = "↑↓ move   Enter apply   Esc cancel"
		}
		if m.mode == "Magnet" {
			sub = "Magnet / URL  " + m.input.View()
			help = "Enter queue all files   Esc cancel"
		}
	}
	if note != "" {
		detail = note
	}
	return strings.Join([]string{
		" " + head, " " + divider, strings.Join(lines, "\n"), " " + divider,
		" " + mint.Render(fit(detail, w)), "", " " + ansi.Truncate(sub, w, "…"),
		" " + muted.Render(ansi.Truncate(help, w, "…")),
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
