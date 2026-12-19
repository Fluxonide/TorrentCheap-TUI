package tui

import (
	"strings"

	l "github.com/charmbracelet/lipgloss"
)

const gutter = "   "

func (m model) contentWidth() int { return m.w - 2*len(gutter) }

func (m model) framedPanel(width int, lines []string) string {
	padding := 0
	if len(lines)+4 <= m.h {
		padding = 1
	}
	box := l.NewStyle().Align(l.Center).Border(l.RoundedBorder()).BorderForeground(l.Color(themes[m.theme].secondary)).Padding(padding, 2).Width(width + 4)
	return l.Place(m.w, m.h, l.Center, l.Center, box.Render(strings.Join(lines, "\n")))
}
