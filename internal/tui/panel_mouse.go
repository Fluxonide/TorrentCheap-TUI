package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

func (m model) panelClick(lines []string, x, y int, line string, press func(string) (tea.Model, tea.Cmd)) (tea.Model, tea.Cmd) {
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
			if strings.Contains(line, "Esc cancel") && hit(line, "[y] Confirm", x) {
				return press("y")
			}
			if hit(line, "Esc cancel", x) {
				return press("esc")
			}
			return m, nil
		}
		for _, o := range m.options() {
			if strings.Contains(line, "["+o.key+"]  "+o.label) {
				return press(o.key)
			}
		}
		return m, nil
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
		if hit(line, "Esc cancel", x) {
			return press("esc")
		}
		return m, nil
	}
	return m, nil
}
