package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

func (m model) panelClick(lines []string, x, y int, line string, press func(string) (tea.Model, tea.Cmd)) (tea.Model, tea.Cmd) {
	if m.panel == "account" {
		for _, opt := range m.accountOptions() {
			if hit(line, "["+opt.key+"] "+opt.label, x) {
				return press(opt.key)
			}
		}
		if hit(line, "[r] Refresh", x) || hit(line, "[r] Retry", x) {
			return press("r")
		}
		if hit(line, "[Esc] Back", x) {
			return press("esc")
		}
		return m, nil
	}
	if m.panel == "logout" {
		switch {
		case hit(line, "[y] Log out", x):
			return press("y")
		case hit(line, "[Esc] Cancel", x):
			return press("esc")
		case hit(line, "[Enter] Select", x):
			return press("enter")
		}
		return m, nil
	}
	if m.panel == "whatsnew" {
		return press("enter")
	}
	if m.panel == "update" {
		if hit(line, "[Enter] Install", x) {
			return press("enter")
		}
		if hit(line, "[Esc] Later", x) || hit(line, "[Esc] Close", x) {
			return press("esc")
		}
		if hit(line, "[q] Quit", x) {
			return press("q")
		}
		return m, nil
	}
	if m.panel == "pickfiles" {
		if !strings.Contains(line, "│") {
			return press("esc")
		}
		switch {
		case hit(line, "[Space] Toggle", x):
			return press(" ")
		case hit(line, "[a] All/None", x), hit(line, "[a] All", x):
			return press("a")
		case hit(line, "[Enter] Download", x), hit(line, "[Enter] Go", x):
			return press("enter")
		case hit(line, "[Esc] Cancel", x), hit(line, "[Esc] Back", x):
			return press("esc")
		}
		top := 0
		for top < len(lines) && !strings.Contains(lines[top], "╭") {
			top++
		}
		// Header occupies 5 lines inside the frame (title, torrent name, summary, divider) + 1 border + 1 padding = 6 lines.
		rowIdx := y - (top + 6)
		files := m.pick.meta.Files
		page := m.pick.pageSize(m.h)
		vpTop := viewport(m.pick.top, m.pick.pos, len(files), page)
		if rowIdx >= 0 && rowIdx < min(page, len(files)-vpTop) {
			m.pick.pos = vpTop + rowIdx
			m.pick.selected[m.pick.pos] = !m.pick.selected[m.pick.pos]
			m.note = ""
		}
		return m, nil
	}
	if m.panel == "sort" {
		if !strings.Contains(line, "│") {
			return press("esc")
		}
		for i, o := range m.sortOptions() {
			if hit(line, o.label, x) {
				m.draft.field = i
				return m, nil
			}
		}
		switch {
		case hit(line, "↑ Ascending", x):
			m.sortKey("left")
		case hit(line, "↓ Descending", x):
			m.sortKey("right")
		case hit(line, "[Enter] Apply", x):
			m.sortKey("enter")
		case hit(line, "[Esc] Cancel", x):
			m.sortKey("esc")
		}
		return m, nil
	}
	if m.panel == "actions" || m.panel == "confirm" {
		left := strings.Index(line, "│")
		if left < 0 || x <= left || x >= left+min(54, m.w-10)+5 {
			return press("esc")
		}
		// Ignore the item name, which may itself contain button text.
		top := 0
		for top < len(lines) && !strings.Contains(lines[top], "╭") {
			top++
		}
		if y-top < 4 {
			return m, nil
		}
		if m.panel == "confirm" {
			if strings.Contains(line, "[Esc] Cancel") && hit(line, "[y] Confirm", x) {
				return press("y")
			}
			if hit(line, "[Esc] Cancel", x) {
				return press("esc")
			}
			return m, nil
		}
		if hit(line, "[Esc] Close", x) {
			return press("esc")
		}
		if hit(line, "[Enter] Select", x) {
			return press("enter")
		}
		for _, o := range m.options() {
			if strings.Contains(line, "["+o.key+"]  "+o.label) {
				return press(o.key)
			}
		}
		return m, nil
	}
	if m.panel == "drive" {
		return m.driveClick(lines, x, y, line, press)
	}
	if m.panel == "cloud" {
		return m.cloudClick(line, x, press)
	}
	if m.panel == "help" {
		return press("esc")
	}
	if m.panel == "themes" {
		left := strings.Index(line, "│")
		if left < 0 || x <= left || x >= left+min(m.w-10, 56)+5 {
			return press("esc")
		}
		if strings.Contains(line, "██") {
			for i, p := range themes {
				if strings.Contains(line, " "+p.name+" ") {
					m.theme = i
					m.panelKey("enter")
					return m, nil
				}
			}
		}
		if hit(line, "[Esc] Cancel", x) {
			return press("esc")
		}
		return m, nil
	}
	return m, nil
}
