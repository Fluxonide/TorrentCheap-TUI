package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
	"strings"
	"torrentcheap-tui/internal/api"
)

type option struct{ key, label string }

func (m model) options() []option {
	var items []option
	rows := m.visible()
	if m.tab == 0 {
		if len(rows) > 0 {
			if rows[m.pos].File && rows[m.pos].Ready() {
				items = append(items, option{"d", "Download in browser"}, option{"c", "Copy download link"})
			} else if !rows[m.pos].File {
				items = append(items, option{"l", "Open folder"})
				if rows[m.pos].Ready() {
					items = append(items, option{"d", "Download folder ZIP"}, option{"c", "Copy ZIP link"})
				}
			}
		}
		if len(m.stack) > 0 {
			items = append(items, option{"h", "Parent folder"})
		}
		items = append(items, option{"n", "New folder"})
	} else if len(rows) > 0 {
		if rows[m.pos].Completed {
			items = append(items, option{"x", "Remove history entry"})
		} else if !rows[m.pos].Failed {
			items = append(items, option{"x", "Stop transfer"})
		}
	}
	items = append(items, option{"a", "Add magnet or URL"})
	if m.tab == 0 && len(rows) > 0 {
		items = append(items, option{"e", "Rename"}, option{"x", "Delete from cloud"})
	}
	return append(items, option{"r", "Refresh"})
}

func (m model) actionDialog() string {
	a, b, d, sel := themes[m.theme].styles()
	w := min(54, m.w-10)
	name := "No selection"
	if rows := m.visible(); len(rows) > 0 {
		name = rows[m.pos].Name
	}
	lines := []string{a.Render("Actions"), d.Render(fit(name, w)), ""}
	if m.panel == "confirm" {
		warning := "Delete this file from the cloud?"
		if m.tab == 1 {
			warning = "Stop this transfer?"
			if m.visible()[m.pos].Completed {
				warning = "Remove only this history entry?"
			}
		}
		if m.tab == 0 && !m.visible()[m.pos].File {
			warning = "Delete folder and ALL its contents?"
		}
		buttons := []string{"[Esc] Cancel", "[y] Confirm"}
		for i, label := range buttons {
			if i == m.choice {
				buttons[i] = sel.Render("▸ " + label + " ")
			} else {
				buttons[i] = b.Render("  " + label + " ")
			}
		}
		lines = append(lines, b.Render(warning), "", strings.Join(buttons, "    "), "", d.Render("[←→] Choose  [Enter] Select"))
	} else {
		for i, o := range m.options() {
			line := fit("  ["+o.key+"]  "+o.label, w)
			if i == m.choice {
				line = sel.Render("▸ " + line[2:])
			}
			lines = append(lines, line)
		}
		lines = append(lines, "", d.Render("[↑↓] Move [Enter] Select [Esc] Close"))
	}
	box := l.NewStyle().Border(l.RoundedBorder()).BorderForeground(l.Color(themes[m.theme].secondary)).Padding(0, 2).Width(w + 4)
	return l.Place(m.w, m.h, l.Center, l.Center, box.Render(strings.Join(lines, "\n")))
}

func (m model) actionKey(k string) (tea.Model, tea.Cmd) {
	if k == "esc" || (k == "left" && m.panel != "confirm") || k == "q" || k == "n" && m.panel == "confirm" {
		m.panel = ""
		return m, nil
	}
	if m.panel == "confirm" {
		switch k {
		case "left", "up", "home":
			m.choice = 0
		case "right", "down", "end":
			m.choice = 1
		case "tab", "shift+tab":
			m.choice = 1 - m.choice
		case "enter":
			if m.choice == 0 {
				m.panel = ""
				return m, nil
			}
		}
		if k != "y" && k != "enter" {
			return m, nil
		}
		f := m.visible()[m.pos]
		m.busy = true
		m.panel = ""
		return m, func() tea.Msg {
			var err error
			if m.tab == 0 {
				err = api.DeleteFile(m.token, f.UserFileHash)
			} else {
				err = api.RemoveTask(m.token, f.TaskID, f.Completed)
			}
			return reply{err: err, reload: true}
		}
	}
	opts := m.options()
	switch k {
	case "home", "pgup":
		m.choice = 0
	case "end", "pgdown":
		m.choice = len(opts) - 1
	case "j", "down", "tab":
		m.choice = (m.choice + 1) % len(opts)
	case "k", "up", "shift+tab":
		m.choice = (m.choice + len(opts) - 1) % len(opts)
	default:
		if k == "enter" || k == "right" {
			k = opts[m.choice].key
		}
		for _, o := range opts {
			if o.key == k {
				m.panel = ""
				return m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
			}
		}
	}
	return m, nil
}
