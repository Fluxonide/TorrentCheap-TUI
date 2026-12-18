package tui

import (
	"strings"

	l "github.com/charmbracelet/lipgloss"
)

// The two-line wordmark is reserved for the sign-in screen.
var torrent = [2]string{
	"▀█▀ █▀█ █▀█ █▀█ █▀▀ █▄ █ ▀█▀",
	" █  █▄█ █▀▄ █▀▄ ██▄ █ ▀█  █ ",
}
var cheap = [2]string{
	"█▀▀ █ █ █▀▀ ▄▀█ █▀█",
	"█▄▄ █▀█ ██▄ █▀█ █▀▀",
}

func (m model) banner() [2]string {
	a, b, _, _ := themes[m.theme].styles()
	var rows [2]string
	for i := range rows {
		rows[i] = a.Render(torrent[i]) + "  " + b.Render(cheap[i])
	}
	return rows
}

func (m model) signInBrand(width int, title string) string {
	a, _, dim, _ := themes[m.theme].styles()
	icon := a.Render(strings.Join(logo, "\n"))
	rows := m.banner()
	if !m.compact && l.Width(icon)+2+l.Width(rows[0]) <= width {
		title = rows[0] + "\n" + rows[1] + "\n" + dim.Render(m.version)
	}
	return l.JoinHorizontal(l.Center, icon, "  ", title)
}
