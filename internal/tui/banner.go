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

// Larger 26 × 16 braille sampling of logo.svg for the sign-in screen.
var signInLogo = []string{
	"⠀⠀⠀⠀⣀⣤⣤⣤⣀⣀⣀⡀⠀",
	"⠀⠀⢀⣾⠋⠤⠒⣤⡝⣷⣼⠟⠀",
	"⠀⣰⠟⢿⣜⠛⠤⠒⣠⡿⠁⠀⠀",
	"⠀⠈⠛⠛⠉⠛⠛⠛⠉⠀⠀⠀⠀",
}

func (m model) signInBrand(width int, title string) string {
	a, _, dim, _ := themes[m.theme].styles()
	rows := m.banner()
	art := logo
	if !m.compact && l.Width(signInLogo[0])+2+l.Width(rows[0]) <= width {
		art = signInLogo
		title = rows[0] + "\n" + rows[1] + "\n" + dim.Render(m.version)
	}
	icon := a.Render(strings.Join(art, "\n"))
	return l.JoinHorizontal(l.Center, icon, "  ", title)
}
