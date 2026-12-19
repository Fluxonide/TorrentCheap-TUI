package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestLogout(t *testing.T) {
	for _, width := range []int{48, 80, 120} {
		m := navModel()
		m.w = width
		m.email, m.refresh = "user@example.com", "refresh"
		m.version = "v1.0.0-rc.2"
		m.theme, m.saved = 2, 2
		click := func(m model, label string) model {
			for y, line := range strings.Split(ansi.Strip(m.View()), "\n") {
				if i := strings.Index(line, label); i >= 0 {
					return step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: ansi.StringWidth(line[:i]) + 1, Y: y})
				}
			}
			t.Fatal("missing", label)
			return m
		}
		prompt := click(m, logoutLabel)
		if prompt.panel != "logout" || prompt.choice != 0 {
			t.Fatal("expected cancel default")
		}
		if next := step(prompt, tea.KeyEnter); next.panel != "" || next.token != m.token {
			t.Fatal("cancel")
		}
		if !click(prompt, "[y] Log out").busy {
			t.Fatal("confirmation click")
		}
		prompt = step(step(m, "L"), tea.KeyRight)
		pending, cmd := prompt.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if cmd == nil || !pending.(model).busy {
			t.Fatal("expected logout command")
		}
		// Inject the result without touching the user's keyring.
		next := step(pending.(model), logoutResult{})
		if next.token != "" || next.refresh != "" || next.email != "" || len(next.rows) > 0 || next.mode != "Email" || next.theme != 2 || next.version != m.version {
			t.Fatal("session reset")
		}
		if failed := step(pending.(model), logoutResult{errors.New("locked")}); failed.token != "" || !strings.Contains(failed.note, "may remain") {
			t.Fatal("missing keyring warning")
		}
		if typing := step(step(m, "/"), "L"); typing.panel != "" || typing.input.Value() != "L" {
			t.Fatal("intercepted typing")
		}
	}
}
