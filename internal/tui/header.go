package tui

import (
	l "github.com/charmbracelet/lipgloss"
	"strings"
)

func (m model) tabRow() int {
	if m.compact {
		return 1
	}
	return 2
}

func (m model) header(w int, title, tabs, badge string) string {
	align := func(left, right string) string {
		return left + strings.Repeat(" ", max(1, w-l.Width(left)-l.Width(right))) + right
	}
	middle := "\n"
	if !m.compact {
		middle = "\n\n"
		// Reserve a fixed badge width so refreshes cannot shift the logo or tabs.
		inset := l.Width(logo[0]) + 2
		if w >= inset+max(l.Width(title)+16, l.Width(tabs)+15) {
			accent, _, dim, _ := themes[m.theme].styles()
			title = accent.Render(logo[0]) + "  " + title
			mid := accent.Render(logo[1])
			dl := m.directLinkLine(w - l.Width(mid) - 2)
			const tagline = "Cloud seedbox · magnet to Drive"
			if l.Width(mid)+2+len(tagline)+2+l.Width(dl) <= w {
				mid += "  " + dim.Render(tagline)
			}
			if dl != "" {
				mid = align(mid, dl)
			}
			middle = "\n" + mid + "\n"
			tabs = accent.Render(logo[2]) + "  " + tabs
		}
	}
	if m.mode == "" && (m.refreshing || !m.busy) {
		_, _, dim, _ := themes[m.theme].styles()
		controls := accountLabel + "  " + logoutLabel
		space := w - l.Width(title) - 1
		if l.Width(badge)+3+len(controls) <= space {
			badge += "   " + dim.Render(controls)
		} else if len(controls) <= space {
			badge = dim.Render(controls)
		} else {
			badge = dim.Render("[p] " + logoutLabel)
		}
	}
	return align(title, badge) + middle + align(tabs, m.storageLine(w-l.Width(tabs)-2))
}

// The ring and arrows from logo.svg, sampled on a 24 × 12 braille grid.
var logo = []string{"⠀⠀⠀⣠⠤⠶⠶⠤⣤⠤⣤⠀", "⠀⣀⣼⡇⡴⣉⣉⠞⢸⡟⠋⠀", "⠀⠛⠒⠛⠒⠶⠶⠒⠋⠀⠀⠀"}
