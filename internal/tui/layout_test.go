package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

func TestSharedMargins(t *testing.T) {
	for _, width := range []int{48, 60, 80, 120} {
		for _, compact := range []bool{false, true} {
			m := navModel()
			m.w, m.compact = width, compact
			for _, tab := range []int{0, 1} {
				m.tab = tab
				lines := strings.Split(ansi.Strip(m.View()), "\n")
				bottom := len(lines) - 4
				for _, y := range []int{0, m.tabRow(), m.tabRow() + 1, m.tabRow() + 2, bottom} {
					line := lines[y]
					if !strings.HasPrefix(line, gutter) || ansi.StringWidth(line) != width-len(gutter) {
						t.Fatalf("width %d row %d: %q", width, y, line)
					}
				}
				if tab == 0 {
					click := step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: width - len(gutter) - 1, Y: m.tabRow() + 4})
					if click.panel != "actions" {
						t.Fatal("missed row menu")
					}
				}
			}
		}
	}
}

func TestDeepPathClick(t *testing.T) {
	m := navModel()
	m.w = 48
	m.stack = []api.Row{{Name: strings.Repeat("a", 50)}, {Name: "資料"}, {Name: "Today"}}
	m.parents = make([]bookmark, len(m.stack))
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	y := m.tabRow() + 1
	path := lines[y]
	if !strings.Contains(path, "… / 資料 / Today") {
		t.Fatal(path)
	}
	x := ansi.StringWidth(strings.Split(path, "資料")[0]) + 1
	next := step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: x, Y: y})
	if len(next.stack) != 2 {
		t.Fatal("wrong breadcrumb")
	}
}

func TestCenteredDialogs(t *testing.T) {
	for _, width := range []int{48, 81, 120} {
		m := navModel()
		m.w = width
		m.rows[0].Name = "資料.zip"
		m.rows[0].File = true
		for panel, title := range map[string]string{"confirm": "Confirm action", "actions": "Actions", "sort": "Sort by", "help": "Keyboard shortcuts", "update": "TorrentCheap updates", "themes": "Themes"} {
			m.panel = panel
			found := false
			for _, line := range strings.Split(ansi.Strip(m.View()), "\n") {
				if !strings.Contains(line, title) && !strings.Contains(line, "資料.zip") && !strings.Contains(line, "Delete this file") && !strings.Contains(line, "[y] Confirm") {
					continue
				}
				found = true
				_, inside, _ := strings.Cut(line, "│")
				inside, _, _ = strings.Cut(inside, "│")
				left := len(inside) - len(strings.TrimLeft(inside, " "))
				right := len(inside) - len(strings.TrimRight(inside, " "))
				if left-right > 2 || right-left > 2 {
					t.Fatalf("off center: %s", line)
				}
			}
			if !found {
				t.Fatal(panel)
			}
		}
	}
}
