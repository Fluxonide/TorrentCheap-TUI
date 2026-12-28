package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const accountLabel = "[p] Account"

func (m model) accountOptions() []option {
	mode := "Off"
	if m.compact {
		mode = "On"
	}
	return []option{
		{"t", "Theme  ·  " + themes[m.theme].name},
		{"m", "Compact mode  ·  " + mode},
		{"D", "Google Drive"},
		{"u", "Check for updates"},
		{"L", "Log out"},
	}
}

func (m model) accountView() string {
	a, b, dim, focus := themes[m.theme].styles()
	width := min(m.w-10, 52)
	s := m.storage.usage
	slots, limit := "—", "—"
	if s.MaxTaskSlots > 0 {
		slots = fmt.Sprintf("%d / %d", s.UsedTaskSlots, s.MaxTaskSlots)
	}
	if s.MaxTaskTryTimeMins > 0 {
		limit = eta(int64(s.MaxTaskTryTimeMins) * 60)
	}
	row := func(label, value string) string { return dim.Render(fit(label, 19)) + fmt.Sprintf("%14s", value) }
	status := "[r] Refresh"
	if m.storage.loading {
		status = "Refreshing…"
	} else if m.storage.failed {
		status = "Sync failed  [r] Retry"
	}
	lines := []string{
		a.Render("My account"), b.Render(ansi.Truncate(clean(m.email), width, "…")), "",
		m.storageLine(width), row("Download slots", slots), row("Task time limit", limit),
	}
	if s.MaxDriveUploadSlots > 0 {
		lines = append(lines, row("Drive slots", fmt.Sprintf("%d / %d", s.UsedDriveUploadSlots, s.MaxDriveUploadSlots)))
	}
	if m.storage.linkReady {
		dl := m.storage.link
		if !dl.Allowed {
			lines = append(lines, row("Direct links", "Disabled"))
		} else if dl.MaxBytes > 0 {
			lines = append(lines, row("Direct links", formatAllowance(dl.RemainingBytes)+" left"))
			if reset := formatResetDate(dl.ResetAt); reset != "" && (s.MaxDriveUploadSlots == 0 || m.h > 16) {
				lines = append(lines, row("Direct reset", reset))
			}
		}
	}
	lines = append(lines, dim.Render(strings.Repeat("─", width)))
	for i, opt := range m.accountOptions() {
		text := fmt.Sprintf("[%s] %s", opt.key, opt.label)
		line := fit("  "+text, 33)
		if m.choice == i {
			line = focus.Render(fit("▸ "+text, 33))
		}
		lines = append(lines, line)
	}
	lines = append(lines, "", dim.Render(status+"   [Esc] Back"))
	if excess := len(lines) + 2 - m.h; excess > 0 {
		// Drop optional blank spacer lines on short terminals so the panel fits.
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
	return m.framedPanel(width, lines)
}

func (m model) accountKey(k string) (tea.Model, tea.Cmd) {
	opts := m.accountOptions()
	if k == "enter" || k == "right" {
		k = opts[m.choice].key
	}
	var cmd tea.Cmd
	switch k {
	case "p", "esc", "q", "left", "backspace":
		m.panel = ""
	case "up", "k", "shift+tab":
		m.choice = (m.choice + len(opts) - 1) % len(opts)
	case "down", "j", "tab":
		m.choice = (m.choice + 1) % len(opts)
	case "r":
		cmd = m.refreshStorage(true)
	case "m":
		m.compact = !m.compact
		m.clamp(len(m.visible()))
	case "d", "D":
		m.panel = ""
		m.acting = true
		m.busy = true
		cmd = m.checkDrive()
	case "t", "u", "l", "L":
		if k == "l" {
			k = "L"
		}
		m.panel = ""
		return m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	}
	return m, cmd
}
