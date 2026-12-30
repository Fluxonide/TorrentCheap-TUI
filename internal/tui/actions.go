package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"torrentcheap-tui/internal/api"
)

type option struct{ key, label string }

func (m model) options() []option {
	var items []option
	rows := m.visible()
	hasSel := m.pos >= 0 && m.pos < len(rows)
	if m.tab == 0 {
		if hasSel {
			if rows[m.pos].File && rows[m.pos].Ready() {
				items = append(items, option{"d", "Download in browser"}, option{"c", "Copy download link"}, option{"D", "Save to Google Drive"}, option{"S", "Save to S3 storage"})
			} else if !rows[m.pos].File {
				items = append(items, option{"l", "Open folder"})
				if rows[m.pos].Ready() {
					items = append(items, option{"d", "Download folder ZIP"}, option{"D", "Save to Google Drive"}, option{"S", "Save to S3 storage"})
				}
			}
		}
		if len(m.stack) > 0 {
			items = append(items, option{"h", "Parent folder"})
		}
		items = append(items, option{"n", "New folder"})
	} else if hasSel {
		if rows[m.pos].Completed {
			items = append(items, option{"x", "Remove history entry"})
		} else if !rows[m.pos].Failed {
			items = append(items, option{"x", "Stop transfer"})
		}
	}
	items = append(items, option{"a", "Add magnet or URL"})
	if m.tab == 0 && hasSel {
		items = append(items, option{"e", "Rename"}, option{"x", "Delete from cloud"})
	}
	return append(items, option{"r", "Refresh"})
}

func (m model) actionDialog() string {
	a, b, d, sel := themes[m.theme].styles()
	w := min(54, m.w-10)
	name := "No selection"
	rows := m.visible()
	hasSel := m.pos >= 0 && m.pos < len(rows)
	if hasSel {
		name = rows[m.pos].Name
	}
	lines := []string{a.Render("Actions"), d.Render(strings.TrimRight(fit(name, w), " ")), ""}
	if m.panel == "confirm" {
		lines[0] = a.Render("Confirm action")
		warning := "Delete this file from the cloud?"
		if m.tab == 1 {
			warning = "Stop this transfer?"
			if hasSel && rows[m.pos].Completed {
				warning = "Remove only this history entry?"
			}
		}
		if m.tab == 0 && hasSel && !rows[m.pos].File {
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
			line := fit("  ["+o.key+"]  "+o.label, min(30, w))
			if i == m.choice {
				line = sel.Render("▸ " + line[2:])
			}
			lines = append(lines, line)
		}
		lines = append(lines, "", d.Render("[↑↓] Move [Enter] Select [Esc] Close"))
	}
	if excess := len(lines) + 2 - m.h; excess > 0 {
		compact := make([]string, 0, len(lines))
		for _, line := range lines {
			if line == "" && excess > 0 {
				excess--
				continue
			}
			compact = append(compact, line)
		}
		lines = compact
	}
	return m.framedPanel(w, lines)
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
		rows := m.visible()
		if m.pos < 0 || m.pos >= len(rows) {
			m.panel = ""
			return m, nil
		}
		f := rows[m.pos]
		m.acting = true
		m.busy = true
		m.panel = ""
		return m, m.withSession(func(token string) reply {
			var err error
			if m.tab == 0 {
				err = api.DeleteFile(token, f.UserFileHash)
			} else {
				err = api.RemoveTask(token, f.TaskID, f.Completed)
			}
			return reply{err: err, reload: true}
		})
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
