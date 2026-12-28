package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

// Use the same set of labels for rendering and mouse hit testing.
func (m model) footerRows(rows []api.Row) [2][]option {
	var buttons [2][]option
	width := m.contentWidth()
	add := func(line int, key, label string) {
		cost := ansi.StringWidth(label)
		for _, item := range buttons[line] {
			cost += 2 + ansi.StringWidth(item.label)
		}
		if cost <= width {
			buttons[line] = append(buttons[line], option{key, label})
		}
	}
	if m.mode != "" {
		submit := "[Enter] Apply"
		if m.mode == "Magnet" {
			submit = "[Enter] Queue"
			if width >= 43 {
				add(1, "ctrl+v", "[Ctrl+V] Paste")
			} else {
				add(1, "ctrl+v", "[⌃V] Paste")
			}
		}

		add(1, "enter", submit)
		add(1, "esc", "[Esc] Cancel")
		return buttons
	}
	home := m.tab == 0 && len(m.stack) == 0
	if home {
		label := "[a] Add magnet or URL"
		if ansi.StringWidth(label+"  [o] Actions  "+m.sortLabel()) > width {
			label = "[a] Add"
		}
		add(0, "a", label)
	}
	inside := m.tab == 0 && len(m.stack) > 0
	if inside {
		add(0, "h", "[←] Back")
	} else if !home && m.filter != "" {
		add(0, "esc", "[Esc] Clear")
	} else if m.tab == 1 && m.scope != active {
		add(0, "esc", "[←] Back")
	}
	add(0, "o", "[o] Actions")
	if m.tab == 0 {
		add(0, "s", m.sortLabel())
	} else if m.tab == 1 {
		if m.scope != completed {
			add(0, "H", "[H] History")
		}
		if m.scope != failed {
			add(0, "f", "[f] Failed")
		}
	}
	if home && m.filter != "" {
		add(0, "esc", "[Esc] Clear")
	} else if !home && m.tab == 0 && m.pos >= 0 && m.pos < len(rows) {
		if rows[m.pos].File && rows[m.pos].Ready() {
			add(0, "d", "[d] Download")
		} else if !rows[m.pos].File {
			add(0, "enter", "[Enter] Open")
		}
	}
	add(1, "/", "[/] Find")
	add(1, "t", "[t] Theme")
	if width >= 53 {
		add(1, "m", "[m] Mode")
	}
	add(1, "r", "[r] Sync")
	add(1, "?", "[?] Help")
	add(1, "q", "[q] Quit")
	return buttons
}

func (m model) footer(rows []api.Row) (string, string) {
	primary, accent, dim, _ := themes[m.theme].styles()
	var lines [2]string
	for i, buttons := range m.footerRows(rows) {
		var labels []string
		for _, btn := range buttons {
			label := btn.label
			if key, desc, ok := strings.Cut(label, " "); ok {
				if i == 0 {
					label = primary.Render(key) + " " + desc
				} else {
					label = accent.Render(key) + " " + dim.Render(desc)
				}
			}
			labels = append(labels, label)
		}
		lines[i] = strings.Join(labels, "  ")
	}
	if m.mode != "" {
		label := m.mode
		if label == "Magnet" {
			label = "Magnet / URL"
		}
		lines[0] = label + "  " + m.input.View()
		if m.loading && m.afterLoad.Type != 0 {
			lines[1] = dim.Render("Waiting for sync…  [Esc] Cancel")
		}
		if m.mode == "Filter" {
			lines[1] = "[↑↓] Move   " + lines[1]
		}
	}
	return lines[0], lines[1]
}
