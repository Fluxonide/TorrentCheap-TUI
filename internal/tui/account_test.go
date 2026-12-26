package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

func TestAccount(t *testing.T) {
	for _, width := range []int{48, 54, 80, 120} {
		m := navModel()
		m.version = "v1.0.0-rc.2"
		m.w, m.h = width, 16
		m.email = "example@example.invalid"
		m.storage.updated = time.Now()
		m.storage.usage = api.Storage{MaxSpaceBytes: 100 << 30, UsedSpaceBytes: 50 << 30, MaxTaskSlots: 5, UsedTaskSlots: 2, MaxTaskTryTimeMins: 2880}
		m.storage.linkReady = true
		m.storage.link = api.LinkAllowance{Allowed: true, MaxBytes: 100 << 30, RemainingBytes: 100 << 30, ResetAt: "2027-01-01T00:00:00Z"}
		click := func(m model, label string) model {
			for y, line := range strings.Split(ansi.Strip(m.View()), "\n") {
				if i := strings.Index(line, label); i >= 0 {
					return step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: ansi.StringWidth(line[:i]) + 1, Y: y})
				}
			}
			t.Fatal("missing", label)
			return m
		}
		page := click(m, "[p]")
		view := ansi.Strip(page.View())
		for _, text := range []string{"My account", m.email, "2 / 5", "48h", "50%", "100.0 GB left", "1 Jan 2027"} {
			if !strings.Contains(view, text) {
				t.Fatal(view)
			}
		}
		if l.Width(view) > width || l.Height(view) > m.h {
			t.Fatal("overflow", view)
		}
		if !step(step(page, tea.KeyDown), tea.KeyEnter).compact {
			t.Fatal("toggle")
		}
		if click(page, "[t] Theme").panel != "themes" {
			t.Fatal("theme")
		}
		if step(page, "L").panel != "logout" {
			t.Fatal("logout")
		}
		if click(page, "[Esc] Back").panel != "" {
			t.Fatal("close")
		}
		if step(m, "p").panel != "account" {
			t.Fatal("keyboard")
		}
		m.storage.usage.MaxDriveUploadSlots = 2
		if l.Height(ansi.Strip(step(m, "p").View())) > m.h {
			t.Fatal("account overflow with drive slots and direct links")
		}
	}
}
