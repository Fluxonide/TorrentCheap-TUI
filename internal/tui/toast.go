package tui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type toast struct {
	text string
	id   uint64
}
type expireToast uint64

// Keep notifications independent of selection changes and background refreshes.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if id, ok := msg.(expireToast); ok {
		if uint64(id) == m.toast.id {
			m.toast.text = ""
		}
		return m, nil
	}
	next, cmd := m.update(msg)
	m = next.(model)
	if m.token == "" {
		return m, cmd
	}
	text := m.note
	m.note = ""
	if text == "" {
		return m, cmd
	}
	m.toast.text = clean(text)
	m.toast.id++
	return m, tea.Batch(cmd, expireNotification(m.toast.id))
}

func expireNotification(id uint64) tea.Cmd {
	return tea.Tick(4*time.Second, func(time.Time) tea.Msg { return expireToast(id) })
}

func (m model) toastBox() (int, []string) {
	if m.busy && !m.loading && m.mode == "Magnet" {
		m.toast.text = "Queuing download…"
	}
	if m.toast.text == "" {
		return m.w, nil
	}
	p := themes[m.theme]
	accent := l.Color(p.secondary)
	text := ansi.Truncate(m.toast.text, min(52, m.w-8), "…")
	box := l.NewStyle().Border(l.RoundedBorder()).BorderForeground(accent).Foreground(accent).Bold(true).Padding(0, 1).Render(text)
	return m.w - 2 - l.Width(box), strings.Split(box, "\n")
}

func (m model) overlayToast(lines []string) {
	x, box := m.toastBox()
	for i, row := range box {
		y := len(lines) - len(box) + i
		if y < 0 {
			continue
		}
		prefix := ansi.Truncate(lines[y], x, "")
		lines[y] = prefix + strings.Repeat(" ", max(0, x-l.Width(prefix))) + row
	}
}
