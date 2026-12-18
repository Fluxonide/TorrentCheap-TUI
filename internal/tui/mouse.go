package tui

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"time"
)

// Match labels in the rendered line so centering and compact mode share hit targets.
func hit(line, label string, x int) bool {
	i := strings.Index(line, label)
	if i < 0 {
		return false
	}
	left := ansi.StringWidth(line[:i])
	return x >= left && x < left+ansi.StringWidth(label)
}

func (m model) mouse(ev tea.MouseMsg) (tea.Model, tea.Cmd) {
	if ev.Action != tea.MouseActionPress || m.w < 48 || m.h < 16 || m.busy {
		return m, nil
	}
	press := func(k string) (tea.Model, tea.Cmd) {
		key := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		switch k {
		case "enter":
			key = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			key = tea.KeyMsg{Type: tea.KeyEsc}
		case "tab":
			key = tea.KeyMsg{Type: tea.KeyTab}
		}
		return m.key(key)
	}
	switch ev.Button {
	case tea.MouseButtonRight:
		if m.mode != "Email" {
			return press("esc")
		}
		return m, nil
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
		if m.mode != "" || m.panel == "help" {
			return m, nil
		}
		// Some terminals emit several wheel reports for one physical notch.
		now := time.Now()
		if ev.Button == m.wheelButton && now.Sub(m.lastWheel) < 25*time.Millisecond {
			return m, nil
		}
		m.lastWheel, m.wheelButton = now, ev.Button
		if ev.Button == tea.MouseButtonWheelUp {
			return press("k")
		}
		return press("j")
	case tea.MouseButtonLeft:
	default:
		return m, nil
	}
	x, y := ev.X, ev.Y
	lines := strings.Split(m.View(), "\n")
	if y < 0 || y >= len(lines) {
		return m, nil
	}
	line := ansi.Strip(lines[y])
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
					return press("enter")
				}
			}
		}
		if hit(line, "Esc cancel", x) {
			return press("esc")
		}
		return m, nil
	}
	if m.token == "" {
		return m, nil
	}
	if y >= len(lines)-2 {
		if m.mode != "" && y != len(lines)-1 {
			return m, nil
		}
		for _, action := range [][2]string{
			{"Enter open/copy", "enter"}, {"c ZIP/link", "c"}, {"← back", "esc"}, {"Tab switch view", "tab"}, {"Esc clear filter", "esc"},
			{"a add", "a"}, {"/ find", "/"}, {"t theme", "t"}, {"m mode", "m"}, {"? help", "?"}, {"r sync", "r"}, {"q quit", "q"},
			{"Enter apply", "enter"}, {"Enter queue all files", "enter"}, {"Esc cancel", "esc"},
		} {
			if hit(line, action[0], x) {
				return press(action[1])
			}
		}
		return m, nil
	}
	if m.mode != "" {
		return m, nil
	}
	top := 6
	if m.compact {
		top = 4
	}
	if y == top-4 || (m.compact && y == 1) {
		for _, label := range []string{"1 Files", "2 Transfers", "3 History"} {
			if hit(line, " "+label+" ", x) {
				return press(label[:1])
			}
		}
	}
	if y == 0 && hit(line, "● "+themes[m.theme].name, x) {
		return press("t")
	}
	if y == top-2 && m.tab == 0 {
		if hit(line, "My files", x) {
			return press("1")
		}
		start := 1 + len("My files")
		for i, f := range m.stack {
			start += 3
			end := start + ansi.StringWidth(clean(f.Name))
			if x >= start && x < end && x < 1+ansi.StringWidth(strings.TrimRight(line, " "))-len(fmt.Sprintf("%d items", len(m.visible()))) {
				m.stack = m.stack[:i+1]
				cmd := m.load(true)
				return m, cmd
			}
			start = end
		}
		return m, nil
	}
	if y < top || y >= top+m.bodyHeight() || x < 1 || x > m.w-6 {
		return m, nil
	}
	offset := y - top - 1
	if m.tab == 1 {
		offset = y - top
		if m.hero() {
			offset -= 4
		}
		if offset < 0 || offset%5 == 4 {
			return m, nil
		}
		offset /= 5
	}
	rows := m.visible()
	n := m.pageSize()
	index := max(0, min(m.pos-n/2, len(rows)-n)) + offset
	if offset < 0 || offset >= n || index >= len(rows) {
		return m, nil
	}
	m.pos = index
	if m.tab == 0 && !rows[index].File {
		return press("enter")
	}
	return m, nil
}
