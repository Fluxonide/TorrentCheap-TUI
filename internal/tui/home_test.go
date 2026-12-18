package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestHomeAdd(t *testing.T) {
	for _, width := range []int{48, 80, 120} {
		for _, compact := range []bool{false, true} {
			m := navModel()
			m.w, m.compact = width, compact
			m.setFilter("empty result")
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			y := len(lines) - 2
			x := strings.Index(lines[y], "[a] Add")
			if x < 0 || !strings.Contains(lines[y], "[o] Actions") || !strings.Contains(lines[y], "[s] Sort by") {
				t.Fatal(lines[y])
			}
			m = step(m, tea.MouseMsg{X: x + 1, Y: y, Button: tea.MouseButtonLeft})
			if m.mode != "Magnet" || m.busy {
				t.Fatal("add click")
			}
			m = step(m, "invalid")
			next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("missing submit command")
			}
			m = step(next.(model), reply{submitted: true, err: errors.New("Invalid URL")})
			if m.mode != "Magnet" || m.input.Value() != "invalid" || m.busy {
				t.Fatal("lost input")
			}
			m = step(m, tea.KeyEsc)
			if m.mode != "" || m.filter != "empty result" || m.note != "" {
				t.Fatal("cancel")
			}
		}
	}
}
