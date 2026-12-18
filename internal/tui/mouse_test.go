package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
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
		click("t theme")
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
		click("Transfers")
		if m.tab != 1 {
			t.Fatal("tab")
		}
	}
}
