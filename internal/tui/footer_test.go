package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestCenteredShortcuts(t *testing.T) {
	m := navModel()
	for _, width := range []int{48, 81, 120} {
		m = step(m, tea.WindowSizeMsg{Width: width, Height: 24})
		for tab := 0; tab < 2; tab++ {
			m.tab = tab
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			for _, line := range lines[len(lines)-2:] {
				text := strings.TrimSpace(line)
				if strings.Index(line, text) != (width-ansi.StringWidth(text))/2 {
					t.Fatal(line)
				}
			}
			line := lines[len(lines)-2]
			x := ansi.StringWidth(strings.Split(line, "s Sort by")[0]) + 1
			next := step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: x, Y: len(lines) - 2})
			if next.panel != "sort" {
				t.Fatal("sort click missed", width)
			}
		}
	}
}
