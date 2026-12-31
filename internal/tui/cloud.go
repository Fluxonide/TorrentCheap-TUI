package tui

import (
	"strings"
	"sync"
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type cloudState struct {
	loading     bool
	fromAccount bool
	drive       string
	onedrive    string
	s3          string
}

type cloudReply struct {
	drive    string
	onedrive string
	s3       string
}

func (m model) checkCloud() tea.Cmd {
	return m.withSession(func(token string) reply {
		var wg sync.WaitGroup
		var res cloudReply
		wg.Add(3)
		go func() {
			defer wg.Done()
			conns, err := api.DriveStatus(token)
			switch {
			case err != nil:
				res.drive = "Unavailable"
			case !conns.Available:
				res.drive = "Unavailable"
			default:
				if c, ok := api.ActiveDrive(conns); ok {
					res.drive = "Connected (" + clean(c.Email) + ")"
				} else {
					res.drive = "Not connected"
				}
			}
		}()
		go func() {
			defer wg.Done()
			conns, err := api.OneDriveStatus(token)
			switch {
			case err != nil:
				res.onedrive = "Unavailable"
			case !conns.Available:
				res.onedrive = "Unavailable"
			default:
				if c, ok := api.ActiveOneDrive(conns); ok {
					res.onedrive = "Connected (" + clean(c.Email) + ")"
				} else {
					res.onedrive = "Not connected"
				}
			}
		}()
		go func() {
			defer wg.Done()
			conns, err := api.S3Status(token)
			switch {
			case err != nil:
				res.s3 = "Unavailable"
			case !conns.Available:
				res.s3 = "Unavailable"
			default:
				if s, ok := api.ActiveS3(conns); ok {
					res.s3 = "Connected (" + clean(s.Label()) + ")"
				} else {
					res.s3 = "Not connected"
				}
			}
		}()
		wg.Wait()
		return reply{cloud: &res}
	})
}

func (m model) cloudDialog() string {
	a, b, d, _ := themes[m.theme].styles()
	w := min(58, max(36, m.w-8))
	row := func(label, value string) string {
		if value == "" {
			value = "Checking…"
		}
		return d.Render(fit(label, 14)) + b.Render(ansi.Truncate(value, max(10, w-14), "…"))
	}
	footer := "[r] Refresh   [o] Open Settings   [Esc] Back"
	if m.cloud.loading {
		footer = "Checking connections…   [Esc] Back"
	}
	lines := []string{
		a.Render("Cloud storage"),
		d.Render("Manage connected destinations in Settings."),
		"",
		row("Google Drive", m.cloud.drive),
		row("OneDrive", m.cloud.onedrive),
		row("S3 storage", m.cloud.s3),
		"",
		d.Render(footer),
	}
	return m.framedPanel(w, lines)
}

func (m model) cloudKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc", "q", "left", "backspace":
		if m.cloud.fromAccount {
			m.panel = "account"
		} else {
			m.panel = ""
		}
	case "r":
		if m.cloud.loading {
			return m, nil
		}
		m.cloud = cloudState{loading: true, fromAccount: m.cloud.fromAccount}
		m.acting = true
		m.busy = true
		return m, m.checkCloud()
	case "o":
		if openBrowser(driveSettingsURL) != nil {
			m.note = "Browser unavailable • open " + driveSettingsURL
			return m, nil
		}
		m.note = "Opened Settings • connect storage then press [r]"
	}
	return m, nil
}

func (m model) cloudClick(line string, x int, press func(string) (tea.Model, tea.Cmd)) (tea.Model, tea.Cmd) {
	if !strings.Contains(line, "│") {
		return press("esc")
	}
	switch {
	case hit(line, "[r] Refresh", x):
		return press("r")
	case hit(line, "[o] Open Settings", x):
		return press("o")
	case hit(line, "[Esc] Back", x):
		return press("esc")
	}
	return m, nil
}
