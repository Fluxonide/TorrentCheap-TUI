package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

func TestTransferFilters(t *testing.T) {
	rows := []api.Row{{Name: "Running"}, {Name: "Broken", Failed: true}, {Name: "Finished", Completed: true}}
	m := step(navModel(), "H")
	m = step(m, reply{loaded: true, rows: rows})
	if m.tab != 1 || m.scope != completed || len(m.visible()) != 1 || m.visible()[0].Name != "Finished" {
		t.Fatal("H shortcut")
	}
	for _, want := range []transferFilter{failed, all, active, completed} {
		m = step(m, tea.KeyRight)
		if m.scope != want {
			t.Fatal("wrong scope")
		}
		if want == all {
			if len(m.visible()) != 3 {
				t.Fatal("missing transfers")
			}
		} else if len(m.visible()) != 1 || category(m.visible()[0]) != want {
			t.Fatal("wrong result")
		}
	}
	m = step(m, tea.KeyLeft)
	if m.scope != active {
		t.Fatal("previous filter")
	}
	m = step(m, tea.KeyTab)
	if m.tab != 0 {
		t.Fatal("expected files")
	}
}

func TestTransferFilterClicks(t *testing.T) {
	m := navModel()
	m.tab = 1
	for _, w := range []int{48, 100} {
		m.w = w
		for _, m.compact = range []bool{true, false} {
			for i, name := range filterNames {
				lines := strings.Split(ansi.Strip(m.View()), "\n")
				y := 4
				if m.compact {
					y = 2
				}
				x := strings.Index(lines[y], name)
				if x < 0 {
					t.Fatal(lines[y])
				}
				m = step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: x, Y: y})
				if int(m.scope) != i {
					t.Fatal(name)
				}
			}
		}
	}
}
