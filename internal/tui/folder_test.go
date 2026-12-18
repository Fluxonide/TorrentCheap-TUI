package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

func TestNestedFolderControls(t *testing.T) {
	m := navModel()
	m.w, m.h = 48, 16
	for _, id := range []string{"first", "second"} {
		m = step(step(m, tea.KeyEnter), reply{loaded: true, rows: []api.Row{{Name: id, UserFileHash: id, FullyDownloaded: new(true)}}})
	}
	m.orders[0] = sortOrder{field: 3}
	menu := step(m, "o")
	if !strings.Contains(menu.View(), "Download folder ZIP") || len(strings.Split(menu.View(), "\n")) > m.h {
		t.Fatal(menu.View())
	}
	if next := step(menu, "h"); len(next.stack) != 1 || !next.busy {
		t.Fatal("parent action")
	}
	m.setFilter("second")
	for _, k := range []tea.KeyType{tea.KeyLeft, tea.KeyBackspace} {
		if next := step(m, k); len(next.stack) != 1 || !next.busy {
			t.Fatal("filtered parent")
		}
	}
	m = step(m, tea.KeyEsc)
	if m.filter != "" || len(m.stack) != 2 {
		t.Fatal("clear filter")
	}
	m = step(m, reply{loaded: true})
	if strings.Contains(step(m, "o").View(), "Delete from cloud") {
		t.Fatal("empty folder actions")
	}
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	y := len(lines) - 2
	i := strings.Index(lines[y], "[←] Back")
	if i < 0 {
		t.Fatal(lines[y])
	}
	m = step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: i + 2, Y: y})
	if len(m.stack) != 1 || !m.busy {
		t.Fatal("footer back")
	}
}

func TestFolderActionDuringLoad(t *testing.T) {
	m := step(step(navModel(), tea.KeyEnter), "o")
	if !m.busy || m.panel != "" {
		t.Fatal("premature menu")
	}
	m = step(m, reply{loaded: true, rows: []api.Row{{Name: "Doc", File: true, DownloadingStatus: "ACTIVE", Progress: 1}}})
	if m.panel != "actions" || !strings.Contains(m.View(), "Download in browser") {
		t.Fatal("lost actions key")
	}
}
