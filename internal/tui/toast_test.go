package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestToastOverlay(t *testing.T) {
	for _, compact := range []bool{false, true} {
		m := navModel()
		m.w, m.h, m.compact = 48, 16, compact
		before := m.View()
		m = step(m, reply{note: "Download link copied"})
		lines := strings.Split(ansi.Strip(m.View()), "\n")
		y := len(lines) - 2
		if !strings.Contains(lines[y], "Download link copied") || ansi.StringWidth(lines[y]) != m.w-2 {
			t.Fatal(lines)
		}
		if strings.Contains(lines[y], "●") || !strings.HasSuffix(lines[y+1], "╯") {
			t.Fatal("expected plain notification at bottom edge")
		}
		if !strings.HasPrefix(before, strings.Join(strings.Split(m.View(), "\n")[:len(lines)-3], "\n")) {
			t.Fatal("content above notification changed")
		}
		m = step(m, tea.MouseMsg{X: m.w - 7, Y: y, Button: tea.MouseButtonLeft})
		if m.View() != before {
			t.Fatal("click should only dismiss toast")
		}
		m = step(m, reply{note: "Copied"})
		id := expireToast(m.toast.id)
		m = step(m, reply{note: "Copied"})
		m = step(m, id)
		if m.toast.text == "" {
			t.Fatal("expired newer toast")
		}
		m = step(m, expireToast(m.toast.id))
		if m.View() != before {
			t.Fatal("expiry did not restore list")
		}
	}
}
