package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
	"strings"
	"torrentcheap-tui/internal/api"
)

type option struct{ key, label string }

func (m model) options() []option {
	items := []option{{"a", "Add magnet or URL"}}
	rows := m.visible()
	if m.tab == 0 {
		items = append(items, option{"n", "New folder"})
		if len(rows) > 0 {
			items = append(items, option{"d", "Download in browser"}, option{"c", "Copy download link"}, option{"e", "Rename"}, option{"x", "Delete from cloud"})
		}
	} else if len(rows) > 0 {
		if m.tab == 2 {
			items = append(items, option{"x", "Remove history entry"})
		} else if !rows[m.pos].Failed {
			items = append(items, option{"x", "Stop transfer"})
		}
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
		warning := []string{"Delete this file from the cloud?", "Stop this transfer?", "Remove only this history entry?"}[m.tab]
		if m.tab == 0 && !m.visible()[m.pos].File {
			warning = "Delete folder and ALL its contents?"
		}
		lines = append(lines, b.Render(warning), "", sel.Render(" Esc cancel ")+"    "+b.Render("[y] Confirm"))
	} else {
		for i, o := range m.options() {
			line := fit("  ["+o.key+"]  "+o.label, w)
			if i == m.choice {
				line = sel.Render(line)
			}
			lines = append(lines, line)
		}
		lines = append(lines, "", d.Render("↑↓ choose   Enter select   Esc close"))
	}
	box := l.NewStyle().Border(l.RoundedBorder()).BorderForeground(l.Color(themes[m.theme].secondary)).Padding(0, 2).Width(w + 4)
	return l.Place(m.w, m.h, l.Center, l.Center, box.Render(strings.Join(lines, "\n")))
}

func (m model) actionKey(k string) (tea.Model, tea.Cmd) {
	if k == "esc" || k == "q" || k == "n" && m.panel == "confirm" {
		m.panel = ""
		return m, nil
	}
	if m.panel == "confirm" {
		if k != "y" {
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
				err = api.RemoveTask(m.token, f.TaskID, m.tab == 2)
			}
			return reply{err: err, reload: true}
		}
	}
	opts := m.options()
	switch k {
	case "j", "down":
		m.choice = (m.choice + 1) % len(opts)
	case "k", "up":
		m.choice = (m.choice + len(opts) - 1) % len(opts)
	default:
		if k == "enter" {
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
