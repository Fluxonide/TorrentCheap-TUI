package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"
	"torrentcheap-tui/internal/api"
)

func TestPointer(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, compact := range []bool{false, true} {
		m := model{w: 90, h: 26, token: "demo", compact: compact, rows: []api.Row{{Name: "Folder"}, {Name: "Doc", File: true}}}
		click := func(label string) {
			for y, s := range strings.Split(m.View(), "\n") {
				line := ansi.Strip(s)
				if i := strings.Index(line, label); i >= 0 {
					next, _ := m.Update(tea.MouseMsg{X: ansi.StringWidth(line[:i]) + 1, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
					m = next.(model)
					return
				}
			}
			t.Fatal("label missing", label)
		}
		click("Doc")
		if m.pos != 1 || m.busy {
			t.Fatal("file selection")
		}
		click("[t] Theme")
		click("nord")
		if m.theme != 2 || m.panel != "" {
			t.Fatal("theme")
		}
		click("Folder")
		if len(m.stack) != 1 || !m.busy {
			t.Fatal("folder")
		}
		m.busy = false
		next, _ := m.mouse(tea.MouseMsg{Button: tea.MouseButtonRight})
		m = next.(model)
		if len(m.stack) != 0 {
			t.Fatal("back")
		}
		m.busy = false
		click("Tasks")
		if m.tab != 1 {
			t.Fatal("tab")
		}
	}
}

func TestWheelBurst(t *testing.T) {
	m := model{w: 80, h: 24, token: "demo", rows: make([]api.Row, 10)}
	burst := func(button tea.MouseButton, want int) {
		t.Helper()
		for i := 0; i < 3; i++ {
			next, _ := m.Update(tea.MouseMsg{Button: button, Action: tea.MouseActionPress})
			m = next.(model)
		}
		if m.pos != want {
			t.Fatalf("position %d, want %d", m.pos, want)
		}
	}
	burst(tea.MouseButtonWheelDown, 1)
	m.lastWheel = m.lastWheel.Add(-50 * time.Millisecond)
	burst(tea.MouseButtonWheelDown, 2)
	burst(tea.MouseButtonWheelUp, 1)
}

func TestTabPillPaddingClick(t *testing.T) {
	m := model{w: 90, h: 26, token: "demo"}
	y := m.tabRow()
	line := ansi.Strip(strings.Split(m.View(), "\n")[y])
	i := strings.Index(line, " [2] Tasks ")
	if i < 0 {
		t.Fatalf("missing padded tab in %q", line)
	}
	x := ansi.StringWidth(line[:i]) // left padding cell of [2] Tasks
	next, _ := m.Update(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if next.(model).tab != 1 {
		t.Fatalf("expected tab 1 when clicking pill padding at x=%d", x)
	}
}
