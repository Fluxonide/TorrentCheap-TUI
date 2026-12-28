package tui

import (
	"strings"
	"time"
	"torrentcheap-tui/internal/update"

	tea "github.com/charmbracelet/bubbletea"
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
		return "✓ Updated " + m.version + " → " + u.candidate.Tag + " · [u] Restart for " + u.candidate.Tag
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
	a, b, d, pill := themes[m.theme].styles()
	u := m.updates
	heading, status, buttons := "TorrentCheap updates", u.message, "[Esc] Close"
	switch {
	case u.checking:
		heading, status = "Checking for updates", "Querying GitHub releases…"
	case u.installing:
		heading, status, buttons = "Installing update", "Downloading and verifying…", ""
	case u.installed:
		heading = "✓  Update installed"
		status = "Restart torrentcheap to use " + u.candidate.Tag
		buttons = "[q] Quit   [Esc] Close"
	case u.candidate.Tag != "":
		heading = "◆  Update available"
		status = "A new release is ready"
		if u.message != "" {
			status += "\n" + u.message
		}
		buttons = "[Enter] Install   [Esc] Later"
	}

	versionLine := d.Render("Running " + m.version)
	if u.candidate.Tag != "" {
		versionLine = d.Render(m.version) + "  " + a.Render("→") + "  " + pill.Padding(0, 1).Render(u.candidate.Tag)
	}
	lines := []string{
		a.Render(heading),
		"",
		versionLine,
		b.Render(status),
	}
	if buttons != "" {
		lines = append(lines, "", a.Render(buttons))
	}
	return m.framedPanel(min(54, m.w-10), lines)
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
