package tui

import (
	"strings"
	"testing"
	"torrentcheap-tui/internal/update"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestUpdatePrompt(t *testing.T) {
	m := model{w: 80, h: 24, token: "test", version: "v1.0.0"}
	next, _ := m.Update(checkedUpdate{candidate: update.Candidate{Tag: "v1.1.0"}})
	m = next.(model)
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	y := len(lines) - 3
	x := strings.Index(lines[y], "[u] Update available v1.1.0")
	if x < 0 {
		t.Fatal("missing notice")
	}
	next, cmd := m.mouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = next.(model)
	if cmd != nil || m.panel != "update" {
		t.Fatal("expected confirmation")
	}
	next, cmd = m.key(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(model)
	if cmd != nil || m.panel != "" || m.updateNotice() == "" {
		t.Fatal("expected deferral")
	}
	next, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	next, cmd = next.(model).key(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || !next.(model).updates.installing {
		t.Fatal("expected install")
	}
	next, _ = next.Update(installedUpdate{})
	if !strings.Contains(next.View(), "Restart torrentcheap") {
		t.Fatal("missing restart prompt")
	}
}
