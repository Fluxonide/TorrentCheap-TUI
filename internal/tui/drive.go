package tui

import (
	"fmt"
	"strings"
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type driveState struct {
	target  api.Row
	conn    api.DriveConnection
	preview api.DrivePreview
}

type driveReply struct {
	target  api.Row
	conn    api.DriveConnection
	preview api.DrivePreview
}

func (m model) startDriveSave(f api.Row) tea.Cmd {
	return m.withSession(func(token string) reply {
		conns, err := api.DriveStatus(token)
		if err != nil {
			return reply{err: err}
		}
		if !conns.Available {
			return reply{note: "Google Drive unavailable on this account"}
		}
		conn, ok := api.ActiveDrive(conns)
		if !ok {
			return reply{note: "Connect Google Drive on torrentcheap.com Settings"}
		}
		preview, err := api.PreviewDriveSave(token, conn.ID, f.UserFileHash)
		if err != nil {
			return reply{err: err}
		}
		return reply{drive: &driveReply{target: f, conn: conn, preview: preview}}
	})
}

func (m model) driveDialog() string {
	a, b, d, sel := themes[m.theme].styles()
	w := min(54, m.w-10)
	p := m.drive.preview
	filesLabel := fmt.Sprintf("%d files", p.Files)
	if p.Files == 1 {
		filesLabel = "1 file"
	}
	dest := clean(m.drive.conn.Email)
	if m.drive.conn.Destination != "" {
		dest += " (" + clean(m.drive.conn.Destination) + ")"
	}
	row := func(label, value string) string {
		return d.Render(fit(label, 14)) + b.Render(ansi.Truncate(value, max(10, w-14), "…"))
	}
	lines := []string{
		a.Render("Save to Google Drive"),
		d.Render(strings.TrimRight(fit(m.drive.target.Name, w), " ")),
		"",
		row("Account", dest),
		row("Payload", filesLabel+" · "+size(p.Bytes)),
		row("Drive free", size(p.DriveFree)),
		row("Drive slots", fmt.Sprintf("%d / %d used", p.SlotsUsed, p.SlotsMax)),
		"",
	}
	buttons := []string{"[Esc] Cancel", "[y] Save"}
	for i, label := range buttons {
		if i == m.choice {
			buttons[i] = sel.Render("▸ " + label + " ")
		} else {
			buttons[i] = b.Render("  " + label + " ")
		}
	}
	lines = append(lines, strings.Join(buttons, "    "), "", d.Render("[←→] Choose  [Enter] Select"))
	return m.framedPanel(w, lines)
}

func (m model) driveKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc", "q", "n":
		m.panel = ""
		return m, nil
	case "left", "up", "home":
		m.choice = 0
		return m, nil
	case "right", "down", "end":
		m.choice = 1
		return m, nil
	case "tab", "shift+tab":
		m.choice = 1 - m.choice
		return m, nil
	case "enter":
		if m.choice == 0 {
			m.panel = ""
			return m, nil
		}
	case "y":
	default:
		return m, nil
	}
	connID := m.drive.conn.ID
	fileID := m.drive.target.UserFileHash
	m.busy = true
	m.panel = ""
	return m, m.withSession(func(token string) reply {
		res, err := api.SaveToDrive(token, connID, fileID)
		if err != nil {
			return reply{err: err}
		}
		label := fmt.Sprintf("Saved to Drive (%d files) • [2] Tasks", res.Files)
		if res.Files == 1 {
			label = "Saved to Drive (1 file) • [2] Tasks"
		}
		return reply{note: label, reload: m.tab == 1 && m.scope == active}
	})
}

func (m model) driveClick(lines []string, x, y int, line string, press func(string) (tea.Model, tea.Cmd)) (tea.Model, tea.Cmd) {
	left := strings.Index(line, "│")
	if left < 0 || x <= left || x >= left+min(54, m.w-10)+5 {
		return press("esc")
	}
	if strings.Contains(line, "[Esc] Cancel") && hit(line, "[y] Save", x) {
		return press("y")
	}
	if hit(line, "[Esc] Cancel", x) {
		return press("esc")
	}
	return m, nil
}
