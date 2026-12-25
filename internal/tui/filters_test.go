package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
	"torrentcheap-tui/internal/api"
)

func TestActiveTransfersOnly(t *testing.T) {
	rows := []api.Row{{Name: "Broken", Failed: true}, {Name: "Finished", Completed: true}}
	m := step(navModel(), "2")
	m = step(m, reply{loaded: true, rows: rows})
	view := m.View()
	if !strings.Contains(view, "No active downloads") || strings.Contains(view, "Finished") || strings.Contains(view, "Broken") {
		t.Fatal(view)
	}
	rows = append(rows, api.Row{Name: "Running", TaskStatus: "DOWNLOADING"})
	m = step(m, reply{loaded: true, rows: rows})
	if len(m.visible()) != 1 || m.visible()[0].Name != "Running" {
		t.Fatal("active only")
	}
	for _, k := range []string{"H", "F"} {
		m = step(step(m, k), reply{loaded: true, rows: rows})
		if len(m.visible()) != 1 || m.scope == active {
			t.Fatal(k)
		}
		m = step(step(m, tea.KeyEsc), reply{loaded: true, rows: rows})
		if m.scope != active {
			t.Fatal("back")
		}
	}
	m = step(step(m, "H"), reply{loaded: true, rows: rows})
	m = step(step(m, "1"), reply{loaded: true})
	m = step(step(m, "2"), reply{loaded: true, rows: rows})
	if m.scope != active {
		t.Fatal("history must not reopen")
	}
}

func TestDownloadsStartAtFirstRow(t *testing.T) {
	m := navModel()
	m.tab = 1
	m.w, m.h = 100, 28
	lines := m.content(m.visible(), 94)
	if !strings.Contains(lines[0], m.rows[0].Name) {
		t.Fatal("first download displaced")
	}
	next := step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: 4, Y: 11})
	if next.pos != 1 {
		t.Fatal("second download click missed")
	}
}

func TestShowTransfersPreservesPendingTab0Bookmark(t *testing.T) {
	m := navModel()
	want := bookmark{pos: 2, top: 1, filter: "abc", id: "row-2"}
	m.pending = &want
	m.showTransfers(completed)
	if m.tabs[0] != want {
		t.Fatalf("got %+v, want %+v", m.tabs[0], want)
	}
}
