package tui

import (
	"torrentcheap-tui/internal/api"

	"github.com/charmbracelet/lipgloss"
	"testing"
)

func TestPaletteSelection(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := model{panel: "themes"}
	m.panelKey("j")
	m.panelKey("esc")
	if m.theme != 0 || m.panel != "" {
		t.Fatal("cancel")
	}
	m.panel = "themes"
	m.panelKey("up")
	m.panelKey("enter")
	if readTheme() != len(themes)-1 {
		t.Fatal("saved theme")
	}
}

func TestLayout(t *testing.T) {
	for _, w := range []int{48, 54, 66, 80, 144} {
		for _, h := range []int{16, 22, 24, 35} {
			for _, panel := range []string{"", "themes", "help", "actions", "confirm", "sort"} {
				for tab := 0; tab < 2; tab++ {
					m := model{w: w, h: h, token: "demo", tab: tab, panel: panel, rows: make([]api.Row, 30), samples: []int64{1, 2, 3}}
					for _, compact := range []bool{true, false} {
						m.compact = compact
						v := m.View()
						if lipgloss.Width(v) > w || lipgloss.Height(v) > h {
							t.Fatalf("%d×%d %s tab %d got %d×%d", w, h, panel, tab, lipgloss.Width(v), lipgloss.Height(v))
						}
					}
				}
			}
		}
	}
}
