package tui

import (
	"fmt"
	"strings"
	"time"
	"torrentcheap-tui/internal/update"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type updateState struct {
	candidate                       update.Candidate
	checking, installing, installed bool
	justUpdatedFrom                 string
	justUpdatedNotes                string
	justUpdatedTop                  int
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
		if u.installed {
			return m, tea.Quit
		}
		m.panel = ""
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

func (m model) whatsNewKey(k string) (tea.Model, tea.Cmd) {
	u := &m.updates
	width := min(62, max(38, m.w-8))
	page := max(4, m.h-14)
	total := len(formatReleaseNotes(u.justUpdatedNotes, width-4))
	maxTop := max(0, total-page)
	switch k {
	case "up", "k":
		u.justUpdatedTop = max(0, u.justUpdatedTop-1)
	case "down", "j":
		u.justUpdatedTop = min(maxTop, u.justUpdatedTop+1)
	case "pgup":
		u.justUpdatedTop = max(0, u.justUpdatedTop-page)
	case "pgdown":
		u.justUpdatedTop = min(maxTop, u.justUpdatedTop+page)
	case "enter", "esc", " ", "q":
		m.panel = ""
	}
	return m, nil
}

func (m model) whatsNewDialog() string {
	a, b, d, pill := themes[m.theme].styles()
	u := m.updates
	width := min(62, max(38, m.w-8))
	inner := width - 4
	page := max(4, m.h-14)
	notes := formatReleaseNotes(u.justUpdatedNotes, inner)
	if len(notes) == 0 {
		notes = []string{"Release " + m.version + " is installed."}
	}
	top := min(u.justUpdatedTop, max(0, len(notes)-page))
	end := min(len(notes), top+page)
	heading := "What's new"
	if len(notes) > page {
		heading = b.Render("What's new") + "  " + d.Render(fmt.Sprintf("%d–%d / %d", top+1, end, len(notes)))
	} else {
		heading = b.Render(heading)
	}
	lines := []string{
		a.Render("✓  TorrentCheap Updated"),
		"",
		d.Render(u.justUpdatedFrom) + "  " + a.Render("→") + "  " + pill.Padding(0, 1).Render(m.version),
		"",
		heading,
	}
	for _, line := range notes[top:end] {
		pad := max(0, inner-ansi.StringWidth(line))
		rendered := d.Render(line + strings.Repeat(" ", pad))
		if !strings.HasPrefix(line, "• ") && !strings.HasPrefix(line, "  ") && len(notes) > 1 {
			rendered = b.Render(line + strings.Repeat(" ", pad))
		}
		lines = append(lines, rendered)
	}
	footer := "[Enter / Esc] Continue"
	if len(notes) > page {
		footer = "[↑/↓] Scroll   [Enter / Esc] Continue"
	}
	lines = append(lines, "", a.Render(footer))
	return m.framedPanel(width, lines)
}

func formatReleaseNotes(raw string, width int) []string {
	var out []string
	w := max(20, width)
	for _, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, ">") || strings.HasPrefix(s, "---") || strings.HasPrefix(s, "**Full Changelog**") ||
			strings.HasPrefix(s, "![") || strings.HasPrefix(strings.ToLower(s), "<img") {
			continue
		}
		if strings.HasPrefix(s, "#") {
			h := strings.TrimSpace(strings.TrimLeft(s, "# "))
			if strings.EqualFold(h, "Commit History") {
				break
			}
			if strings.HasPrefix(strings.ToLower(h), "what's changed") {
				continue
			}
			if h != "" {
				out = append(out, ansi.Truncate(h, w, "…"))
			}
			continue
		}
		bullet := strings.HasPrefix(s, "- ") || strings.HasPrefix(s, "* ")
		if bullet {
			s = "• " + strings.TrimSpace(s[2:])
		}
		s = stripMarkdown(s)
		if s == "" {
			continue
		}
		out = append(out, wrapNoteLine(s, w, bullet)...)
	}
	return out
}

func wrapNoteLine(s string, width int, bullet bool) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	indent := ""
	if bullet {
		indent = "  "
	}
	for _, word := range words[1:] {
		if ansi.StringWidth(cur)+1+ansi.StringWidth(word) <= width {
			cur += " " + word
			continue
		}
		lines = append(lines, cur)
		cur = indent + word
	}
	return append(lines, cur)
}

func stripMarkdown(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "`", "")
	for {
		open := strings.IndexByte(s, '[')
		mid := -1
		if open >= 0 {
			mid = strings.Index(s[open:], "](")
		}
		if open < 0 || mid < 0 {
			break
		}
		end := strings.IndexByte(s[open+mid+2:], ')')
		if end < 0 {
			break
		}
		s = s[:open] + s[open+1:open+mid] + s[open+mid+2+end+1:]
	}
	return s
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
