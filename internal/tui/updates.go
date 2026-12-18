package tui

import (
	"time"
	"torrentcheap-tui/internal/update"

	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
)

type updateState struct {
	candidate                       update.Candidate
	checking, installing, installed bool
	message                         string
	checked                         time.Time
}
type checkedUpdate struct {
	candidate update.Candidate
	err       error
}
type installedUpdate struct{ err error }

func checkRelease(version string) tea.Cmd {
	return func() tea.Msg {
		c, err := update.Check(version)
		return checkedUpdate{c, err}
	}
}

func (m *model) checkAgain(manual bool) tea.Cmd {
	u := &m.updates
	if u.checking || u.installing || u.installed || (!manual && time.Since(u.checked) < 6*time.Hour) {
		return nil
	}
	u.checking = true
	return checkRelease(m.version)
}

func (m model) updateNotice() string {
	u := m.updates
	if m.mode != "" || u.candidate.Tag == "" {
		return ""
	}
	if u.installed {
		return "[u] Restart for " + u.candidate.Tag
	}
	return "[u] Update available " + u.candidate.Tag
}

func (m model) updateKey(k string) (tea.Model, tea.Cmd) {
	u := &m.updates
	if u.installing {
		return m, nil
	}
	switch k {
	case "esc", "left":
		m.panel = ""
	case "q":
		return m, tea.Quit
	case "enter":
		if !u.checking && !u.installed && u.candidate.Tag != "" {
			u.installing = true
			c, version := u.candidate, m.version
			return m, func() tea.Msg { return installedUpdate{c.Install(version)} }
		}
	}
	return m, nil
}

func (m model) updateDialog() string {
	a, b, d, _ := themes[m.theme].styles()
	u := m.updates
	status, buttons := u.message, "[Esc] Close"
	switch {
	case u.checking:
		status = "Checking GitHub…"
	case u.installing:
		status, buttons = "Downloading and verifying…", ""
	case u.installed:
		status, buttons = "Restart torrentcheap to use "+u.candidate.Tag, "[q] Quit   [Esc] Close"
	case u.candidate.Tag != "":
		status = "Available  " + u.candidate.Tag
		if u.message != "" {
			status += "\n" + u.message
		}
		buttons = "[Enter] Install   [Esc] Later"
	}
	box := l.NewStyle().Border(l.RoundedBorder()).BorderForeground(l.Color(themes[m.theme].secondary)).Padding(1, 2).Width(min(56, m.w-6))
	body := a.Render("TorrentCheap updates") + "\n\n" + d.Render("Running    "+m.version) + "\n" + b.Render(status) + "\n\n" + a.Render(buttons)
	return l.Place(m.w, m.h, l.Center, l.Center, box.Render(body))
}

func (m *model) receiveUpdate(v checkedUpdate) {
	u := &m.updates
	u.checking = false
	u.checked = time.Now()
	if v.err != nil {
		u.message = v.err.Error()
	} else {
		u.candidate = v.candidate
		u.message = ""
		if v.candidate.Tag == "" {
			u.message = "You're up to date."
		}
	}
}
