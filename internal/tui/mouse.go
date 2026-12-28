package tui

import (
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
	if ev.Action != tea.MouseActionPress || m.w < 48 || m.h < 16 || (m.busy && !m.loading) {
		return m, nil
	}
	press := func(k string) (tea.Model, tea.Cmd) {
		key := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		switch k {
		case "enter":
			key = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			key = tea.KeyMsg{Type: tea.KeyEsc}
		case "ctrl+v":
			key = tea.KeyMsg{Type: tea.KeyCtrlV}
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
	if m.panel != "" {
		return m.panelClick(lines, x, y, line, press)
	}
	if m.token == "" {
		if hit(line, "[x] Remember login", x) || hit(line, "[ ] Remember login", x) {
			m.remember = !m.remember
		}
		return m, nil
	}
	if left, box := m.toastBox(); x >= left && x < m.w-2 && y >= len(lines)-len(box) {
		m.toast.text = ""
		return m, nil
	}
	if y >= len(lines)-2 {
		for _, button := range m.footerRows(m.visible())[y-len(lines)+2] {
			if hit(line, button.label, x) {
				return press(button.key)
			}
		}
		return m, nil
	}
	if m.mode != "" {
		return m, nil
	}
	if y == len(lines)-3 && hit(line, m.updateNotice(), x) {
		return press("u")
	}
	top := m.tabRow() + 3
	if y == m.tabRow() {
		for _, label := range tabLabels {
			if hit(line, " "+label+" ", x) || hit(line, label, x) {
				return press(label[1:2])
			}
		}
	}
	if y == 0 && (hit(line, accountLabel, x) || hit(line, "[p]", x)) {
		return press("p")
	}
	if y == 0 && hit(line, logoutLabel, x) {
		return press("L")
	}
	if y == 0 && hit(line, "● "+themes[m.theme].name, x) {
		return press("t")
	}
	if y == top-2 && m.tab == 1 && m.scope != active && hit(line, "[←] Back", x) {
		return press("2")
	}
	if y == top-2 && m.tab == 0 {
		_, targets := m.breadcrumbs(m.countLabel(len(m.visible())))
		for _, target := range targets {
			if x-len(gutter) >= target.start && x-len(gutter) < target.end {
				if len(m.stack) == 0 {
					return press("esc")
				}
				cmd := m.parent(target.depth)
				return m, cmd
			}
		}
		return m, nil
	}
	if y < top || y >= top+m.bodyHeight() || x < len(gutter) || x >= m.w-len(gutter) {
		return m, nil
	}
	offset := y - top - 1
	if m.cards() {
		offset = y - top
		if offset < 0 || offset%5 == 4 {
			return m, nil
		}
		offset /= 5
	}
	rows := m.visible()
	n := m.pageSize()
	index := viewport(m.top, m.pos, len(rows), n) + offset
	if offset < 0 || offset >= n || index >= len(rows) {
		return m, nil
	}
	m.pos = index
	if !m.cards() && x >= m.w-len(gutter)-2 {
		return press("o")
	}
	if m.tab == 0 && !rows[index].File {
		return press("enter")
	}
	return m, nil
}
