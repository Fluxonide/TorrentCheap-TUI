package tui

import (
	"fmt"
	"strings"
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const driveSettingsURL = "https://torrentcheap.com/home/me/settings"

type driveState struct {
	target       api.Row
	conn         api.DriveConnection
	preview      api.DrivePreview
	needsConnect bool
	isS3         bool
}

type driveReply struct {
	target       api.Row
	conn         api.DriveConnection
	preview      api.DrivePreview
	needsConnect bool
	isS3         bool
}

func (m model) checkDrive() tea.Cmd {
	return m.startDriveSave(api.Row{})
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
			return reply{drive: &driveReply{target: f, needsConnect: true}}
		}
		if f.UserFileHash == "" {
			return reply{note: "Google Drive connected (" + clean(conn.Email) + ")"}
		}
		preview, err := api.PreviewDriveSave(token, conn.ID, f.UserFileHash)
		if err != nil {
			return reply{err: err}
		}
		return reply{drive: &driveReply{target: f, conn: conn, preview: preview}}
	})
}

func (m model) startS3Save(f api.Row) tea.Cmd {
	return m.withSession(func(token string) reply {
		conns, err := api.S3Status(token)
		if err != nil {
			return reply{err: err}
		}
		if !conns.Available {
			return reply{note: "S3 storage unavailable on this account"}
		}
		s, ok := api.ActiveS3(conns)
		if !ok {
			return reply{drive: &driveReply{target: f, needsConnect: true, isS3: true}}
		}
		conn := api.DriveConnection{ID: s.ID, Email: s.Label()}
		if f.UserFileHash == "" {
			return reply{note: "S3 storage connected (" + clean(conn.Email) + ")"}
		}
		preview, err := api.PreviewS3Save(token, s.ID, f.UserFileHash)
		if err != nil {
			return reply{err: err}
		}
		return reply{drive: &driveReply{target: f, conn: conn, preview: preview, isS3: true}}
	})
}

func (m model) driveDialog() string {
	a, b, d, sel := themes[m.theme].styles()
	w := min(54, m.w-10)
	fullName, shortName := "Google Drive", "Drive"
	if m.drive.isS3 {
		fullName, shortName = "S3 storage", "S3"
	}
	if m.drive.needsConnect {
		lines := []string{
			a.Render("Connect " + fullName),
			d.Render("No active " + fullName + " connection found."),
			"",
			b.Render("Link " + fullName + " in Settings, then press [r]."),
			"",
		}
		buttons := []string{"[Esc] Cancel", "[o] Open Settings"}
		for i, label := range buttons {
			if i == m.choice {
				buttons[i] = sel.Render("▸ " + label + " ")
			} else {
				buttons[i] = b.Render("  " + label + " ")
			}
		}
		lines = append(lines, strings.Join(buttons, "    "), "", d.Render("[r] Re-check  [←→] Choose  [Enter] Select"))
		return m.framedPanel(w, lines)
	}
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
	acctLabel := "Account"
	if m.drive.isS3 {
		acctLabel = "Storage"
	}
	lines := []string{
		a.Render("Save to " + fullName),
		d.Render(strings.TrimRight(fit(m.drive.target.Name, w), " ")),
		"",
		row(acctLabel, dest),
		row("Payload", filesLabel+" · "+size(p.Bytes)),
	}
	if p.DriveFree > 0 || !m.drive.isS3 {
		lines = append(lines, row(shortName+" free", size(p.DriveFree)))
	}
	if p.SlotsMax > 0 || !m.drive.isS3 {
		lines = append(lines, row(shortName+" slots", fmt.Sprintf("%d / %d used", p.SlotsUsed, p.SlotsMax)))
	}
	lines = append(lines, "")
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
		if m.drive.needsConnect {
			return m.openDriveSettings()
		}
	case "o":
		if m.drive.needsConnect {
			return m.openDriveSettings()
		}
		return m, nil
	case "r":
		if m.drive.needsConnect {
			m.acting = true
			m.busy = true
			m.panel = ""
			if m.drive.isS3 {
				return m, m.startS3Save(m.drive.target)
			}
			return m, m.startDriveSave(m.drive.target)
		}
		return m, nil
	case "y":
		if m.drive.needsConnect {
			return m.openDriveSettings()
		}
	default:
		return m, nil
	}
	if m.drive.needsConnect {
		return m, nil
	}
	connID := m.drive.conn.ID
	fileID := m.drive.target.UserFileHash
	isS3 := m.drive.isS3
	m.acting = true
	m.busy = true
	m.panel = ""
	return m, m.withSession(func(token string) reply {
		var (
			res api.DriveSaveResult
			err error
		)
		shortName := "Drive"
		if isS3 {
			shortName = "S3"
			res, err = api.SaveToS3(token, connID, fileID)
		} else {
			res, err = api.SaveToDrive(token, connID, fileID)
		}
		if err != nil {
			return reply{err: err}
		}
		label := fmt.Sprintf("Saved to %s (%d files) • [2] Tasks", shortName, res.Files)
		if res.Files == 1 {
			label = fmt.Sprintf("Saved to %s (1 file) • [2] Tasks", shortName)
		}
		return reply{note: label, reload: m.tab == 1 && m.scope == active}
	})
}

func (m model) openDriveSettings() (tea.Model, tea.Cmd) {
	if openBrowser(driveSettingsURL) != nil {
		m.note = "Browser unavailable • open " + driveSettingsURL
		return m, nil
	}
	m.note = "Opened Settings • connect Drive then press [r]"
	return m, nil
}

func (m model) driveClick(lines []string, x, y int, line string, press func(string) (tea.Model, tea.Cmd)) (tea.Model, tea.Cmd) {
	left := strings.Index(line, "│")
	if left < 0 || x <= left || x >= left+min(54, m.w-10)+5 {
		return press("esc")
	}
	if m.drive.needsConnect {
		if strings.Contains(line, "[Esc] Cancel") && hit(line, "[o] Open Settings", x) {
			return press("o")
		}
		if hit(line, "[Esc] Cancel", x) {
			return press("esc")
		}
		if hit(line, "[r] Re-check", x) {
			return press("r")
		}
		return m, nil
	}
	if strings.Contains(line, "[Esc] Cancel") && hit(line, "[y] Save", x) {
		return press("y")
	}
	if hit(line, "[Esc] Cancel", x) {
		return press("esc")
	}
	return m, nil
}
