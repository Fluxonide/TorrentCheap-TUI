package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

func TestSort(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := navModel()
	m.rows = []api.Row{
		{Name: "Zulu", File: true, SizeInBytes: 1, CreatedDateTime: "2026-01-01 12:00:00", Progress: .9, DownloadSpeedBytes: 1},
		{Name: "alpha", SizeInBytes: 3, ModifiedDateTime: "2026-02-01T12:00:00Z", Progress: .1, DownloadSpeedBytes: 5},
	}
	for _, test := range []struct {
		tab, field int
		first      string
	}{
		{0, 1, "alpha"}, {0, 2, "Zulu"}, {0, 3, "Zulu"}, {0, 4, "alpha"}, {1, 3, "alpha"}, {1, 4, "Zulu"},
	} {
		m.tab = test.tab
		m = step(step(m, "s"), tea.KeyHome)
		for i := 0; i < test.field; i++ {
			m = step(m, tea.KeyDown)
		}
		m = step(step(m, tea.KeyLeft), tea.KeyEnter)
		if m.visible()[0].Name != test.first {
			t.Fatal(test)
		}
		m = step(step(step(m, "s"), tea.KeyRight), tea.KeyEnter)
		if m.visible()[1].Name != test.first {
			t.Fatal(test)
		}
		m = step(step(step(m, "s"), tea.KeyHome), tea.KeyEsc)
		if m.visible()[1].Name != test.first {
			t.Fatal("cancel changed order")
		}
		m = step(step(step(m, "s"), tea.KeyHome), tea.KeyEnter)
		if m.visible()[0].Name != "Zulu" {
			t.Fatal("server order lost")
		}
	}
}
func TestSortClicks(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := navModel()
	for _, label := range []string{"[s] Sort by", "Name", "Descending", "[Enter] Apply"} {
		found := false
		for y, line := range strings.Split(ansi.Strip(m.View()), "\n") {
			if i := strings.Index(line, label); i >= 0 {
				m = step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: ansi.StringWidth(line[:i]) + 1, Y: y})
				found = true
				break
			}
		}
		if !found {
			t.Fatal(label)
		}
	}
	if m.visible()[0].Name != "Folder.39" {
		t.Fatal("descending")
	}
	m.setFilter("folder 1")
	if m.visible()[0].Name != "Folder.19" {
		t.Fatal("filtered order")
	}
}

func TestRememberSort(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := navModel()
	m = step(step(step(step(m, "s"), tea.KeyDown), tea.KeyRight), tea.KeyEnter)
	m.tab = 1
	m = step(step(step(m, "s"), tea.KeyEnd), tea.KeyEnter)
	m = step(step(step(m, "s"), tea.KeyHome), tea.KeyEsc)
	saved := readOrders()
	if saved[0] != (sortOrder{field: 1, desc: true}) || saved[1].field != 4 || saved != m.orders {
		t.Fatal(saved)
	}
	m = step(step(step(m, "s"), tea.KeyHome), tea.KeyEnter)
	if readOrders()[1].field != 0 {
		t.Fatal("default not restored")
	}
}
