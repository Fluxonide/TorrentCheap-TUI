package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

func TestRememberLoginToggleAndPersistence(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("PATH", t.TempDir())

	m := New("", "v1.0.0").(*selectable).model
	if !m.remember || m.mode != "Email" {
		t.Fatalf("expected remember=true and Email mode, got remember=%v mode=%q", m.remember, m.mode)
	}
	if !strings.Contains(ansi.Strip(m.View()), "[x] Remember login") {
		t.Fatal("missing checked remember toggle")
	}

	// Tab toggles remember off without altering email input.
	m = step(m, tea.KeyTab)
	if m.remember || !strings.Contains(ansi.Strip(m.View()), "[ ] Remember login") {
		t.Fatal("Tab did not toggle remember off")
	}

	// Clicking the checkbox toggles remember back on.
	for y, line := range strings.Split(ansi.Strip(m.View()), "\n") {
		if i := strings.Index(line, "[ ] Remember login"); i >= 0 {
			m = step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: ansi.StringWidth(line[:i]) + 1, Y: y})
			break
		}
	}
	if !m.remember {
		t.Fatal("mouse click did not toggle remember on")
	}

	// Signing in with remember=false skips saving.
	m.remember = false
	m = step(m, reply{auth: api.Session{Email: "user@example.com", Access: "acc", Refresh: "ref"}})
	sessionFile := filepath.Join(cfg, "torrentcheap-tui", "session.json")
	if _, err := os.Stat(sessionFile); !os.IsNotExist(err) {
		t.Fatalf("did not expect session file when remember=false, err=%v", err)
	}

	// Signing in with remember=true saves and auto-restores on next launch.
	m = New("", "v1.0.0").(*selectable).model
	m = step(m, reply{auth: api.Session{Email: "user@example.com", Access: "acc2", Refresh: "ref2"}})
	if _, err := os.Stat(sessionFile); err != nil {
		t.Fatalf("expected session file when remember=true: %v", err)
	}

	restarted := New("", "v1.0.0").(*selectable).model
	if restarted.token != "acc2" || restarted.refresh != "ref2" || restarted.email != "user@example.com" || restarted.mode != "" {
		t.Fatalf("expected auto-restored session on startup, got token=%q email=%q mode=%q", restarted.token, restarted.email, restarted.mode)
	}
}
