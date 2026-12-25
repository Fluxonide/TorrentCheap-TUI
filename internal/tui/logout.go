package tui

import (
	"strings"
	"torrentcheap-tui/internal/keyring"

	tea "github.com/charmbracelet/bubbletea"
)

const logoutLabel = "[L] Log out"

type logoutResult struct{ err error }

func (m model) logoutDialog() string {
	a, b, dim, focus := themes[m.theme].styles()
	lines := []string{a.Render("Log out of TorrentCheap?"), "", dim.Render("Remove the saved session on this device."), dim.Render("Cloud downloads will keep running."), ""}
	if m.busy {
		lines = append(lines, b.Render("Signing out…"))
	} else {
		buttons := []string{"[Esc] Cancel", "[y] Log out"}
		for i, label := range buttons {
			if i == m.choice {
				buttons[i] = focus.Render("▸ " + label + " ")
			} else {
				buttons[i] = b.Render("  " + label + " ")
			}
		}
		lines = append(lines, strings.Join(buttons, "    "), "", dim.Render("[←→] Choose  [Enter] Select"))
	}
	return m.framedPanel(min(50, m.w-10), lines)
}

func (m model) logoutKey(k string) (tea.Model, tea.Cmd) {
	if m.busy {
		return m, nil
	}
	switch k {
	case "esc", "q", "n":
		m.panel = ""
	case "left", "up", "home":
		m.choice = 0
	case "right", "down", "end":
		m.choice = 1
	case "tab", "shift+tab":
		m.choice = 1 - m.choice
	case "enter", "y":
		if k == "enter" && m.choice == 0 {
			m.panel = ""
			return m, nil
		}
		m.busy = true
		return m, func() tea.Msg { return logoutResult{keyring.Clear()} }
	}
	return m, nil
}

func (m model) signedOut(result logoutResult) (tea.Model, tea.Cmd) {
	next := model{w: m.w, h: m.h, theme: m.saved, saved: m.saved, orders: m.orders, compact: m.compact, version: m.version, updates: m.updates, remember: true, generation: m.generation + 1, note: "Signed out"}
	if result.err != nil {
		next.note = "Signed out here. Saved session may remain."
	}
	cmd := next.edit("Email")
	return next, cmd
}
