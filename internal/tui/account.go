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
	row := func(label, value string) string { return dim.Render(fit(label, 21)) + fmt.Sprintf("%12s", value) }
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
	case "D":
		m.panel = ""
		m.busy = true
		cmd = m.checkDrive()
	case "t", "u", "L":
		m.panel = ""
		return m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	}
	return m, cmd
}
