package tui

import (
	"fmt"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

var tabLabels = [...]string{"[1] Files", "[2] Tasks"}

func (m model) View() string {
	if m.w < 48 || m.h < 16 {
		return " Resize to 48 × 16 or larger • [Ctrl+C] exits"
	}
	if m.panel == "account" {
		return m.accountView()
	}
	if m.panel == "logout" {
		return m.logoutDialog()
	}
	if m.panel == "update" {
		return m.updateDialog()
	}
	if m.panel == "whatsnew" {
		return m.whatsNewDialog()
	}
	w := m.contentWidth()
	if m.panel == "actions" || m.panel == "confirm" {
		return m.actionDialog()
	}
	if m.panel == "drive" {
		return m.driveDialog()
	}
	if m.panel == "cloud" {
		return m.cloudDialog()
	}
	if m.panel == "pickfiles" {
		return m.pickFilesDialog()
	}
	if m.panel == "sort" {
		return m.sortDialog()
	}
	if m.panel != "" {
		return m.dialog()
	}
	mint, iris, muted, pill := themes[m.theme].styles()
	title := mint.Render("Torrent") + iris.Render("Cheap") + muted.Render(" "+m.version)
	note := m.note
	if note == "" {
		note = m.warning
	}
	if m.busy && m.token == "" {
		note = "◌  Connecting…"
	}
	if m.token == "" {
		width := min(58, w)
		if !m.compact && w >= 68 {
			width = 68
		}
		box := l.NewStyle().Border(l.RoundedBorder()).BorderForeground(l.Color(themes[m.theme].secondary)).Padding(1, 2).Width(width)
		m.input.Width = min(50, w-9)
		remember := "[ ] Remember login"
		if m.remember {
			remember = "[x] Remember login"
		}
		hint := "[Enter] Next  [Tab] Remember  [Ctrl+C] Quit"
		if m.mode == "Password" {
			hint = "[Enter] Sign in  [Tab] Remember  [Esc] Back  [Ctrl+C] Quit"
		}
		return l.Place(m.w, m.h, l.Center, l.Center, box.Render(m.signInBrand(width-4, title)+"\n\n"+iris.Render("Sign in   /   "+m.mode)+"\n"+m.input.View()+"\n"+muted.Render(remember)+"\n\n"+mint.Render(note)+"\n"+muted.Render(hint)))
	}
	tabs := ""
	for i, s := range tabLabels {
		if i > 0 {
			tabs += " "
		}
		if i == m.tab {
			tabs += pill.Padding(0, 1).Render(s)
		} else {
			tabs += muted.Padding(0, 1).Render(s)
		}
	}
	badge := iris.Render("● ") + muted.Render(themes[m.theme].name)
	if m.acting || (m.loading && !m.refreshing) {
		badge = iris.Render("◌ syncing")
	}
	head := m.header(w, title, tabs, badge)
	divider := muted.Render(strings.Repeat("─", w))
	a := m.visible()
	if m.tab == 1 {
		head += "\n" + m.transferHeading(w, len(a))
	} else {
		count := m.countLabel(len(a))
		path, _ := m.breadcrumbs(count)
		head += "\n" + iris.Render(path) + muted.Render(count)
	}
	lines := m.content(a, w)
	sub, help := m.footer(a)

	center := func(line string) string {
		line = ansi.Truncate(line, w, "…")
		return strings.Repeat(" ", max(0, (m.w-l.Width(line))/2)) + line
	}
	footer := []string{gutter + divider}
	if m.warning != "" {
		footer = append(footer, gutter+mint.Render(fit(m.warning, w)))
	}
	notice := iris.Render(m.updateNotice())
	if m.updates.installed {
		notice = mint.Render(m.updateNotice())
	}
	footer = append(footer, center(notice), center(sub), center(help))
	m.overlayToast(footer)
	return strings.Join([]string{
		gutter + strings.ReplaceAll(head, "\n", "\n"+gutter), gutter + divider, gutter + strings.Join(lines, "\n"+gutter),
		strings.Join(footer, "\n"),
	}, "\n")
}

func (m model) countLabel(n int) string {
	if n == 0 {
		return "0 items"
	}
	return fmt.Sprintf("%d / %d", m.pos+1, n)
}
