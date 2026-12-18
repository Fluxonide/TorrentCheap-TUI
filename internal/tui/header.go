package tui

import (
	l "github.com/charmbracelet/lipgloss"
	"strings"
)

func (m model) header(w int, title, tabs, badge string) string {
	accent, _, _, _ := themes[m.theme].styles()
	align := func(left, right string) string {
		return left + strings.Repeat(" ", max(1, w-l.Width(left)-l.Width(right))) + right
	}
	middle := "\n\n "
	if m.compact {
		middle = "\n "
	} else if w >= l.Width(title)+l.Width(badge)+13 && w >= l.Width(tabs)+21 {
		title = accent.Render(logo[0]) + "  " + title
		middle = "\n " + accent.Render(logo[1]) + "\n "
		tabs = accent.Render(logo[2]) + " " + tabs
	}
	return align(title, badge) + middle + align(tabs, m.storageLine(w-l.Width(tabs)-1))
}

// The ring and arrows from logo.svg, sampled on a 20 × 12 braille grid.
var logo = []string{"⠀⠀⣠⡴⠶⠶⢶⣶⢦⡄", "⢀⣴⣿⣰⣍⣙⠏⣿⠟⠁", "⠘⠷⠿⠷⠶⠶⠞⠋⠀⠀"}
