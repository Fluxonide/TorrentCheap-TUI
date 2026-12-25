package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

// Hold the list reply until after the simulated user interaction.
func TestAddDuringStartup(t *testing.T) {
	for _, mouse := range []bool{false, true} {
		m := navModel()
		m.load(true)
		if mouse {
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			y := len(lines) - 2
			m = step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: strings.Index(lines[y], "[a] Add"), Y: y})
		} else {
			m = step(m, "a")
		}
		if m.mode != "Magnet" || !m.input.Focused() || !strings.Contains(m.View(), "Magnet / URL") || strings.Contains(m.View(), "Queuing download") {
			t.Fatal("Add must open immediately")
		}
		const url = "https://example.invalid/test"
		m = step(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(url), Paste: true})
		if m.input.Value() != url {
			t.Fatal("lost paste")
		}
		m = step(m, reply{loaded: true, generation: m.generation})
		if m.mode != "Magnet" || !m.input.Focused() || m.input.Value() != url || m.busy {
			t.Fatal("sync interrupted input")
		}
	}
}

func TestSubmitDuringLoad(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		m := navModel()
		m.load(true)
		m = step(step(step(m, "a"), "https://example.invalid"), tea.KeyEnter)
		if !strings.Contains(m.View(), "Waiting for sync") {
			t.Fatal("missing pending state")
		}
		if cancel {
			m = step(m, tea.KeyEsc)
		}
		m = step(m, reply{loaded: true, generation: m.generation})
		if m.busy == cancel || m.afterLoad.Type != 0 {
			t.Fatal("wrong submit state")
		}
	}
}

func TestSwitchWhileLoading(t *testing.T) {
	m := navModel()
	m.load(true)
	old := m.generation
	m = step(m, "2")
	m = step(m, reply{loaded: true, generation: old, rows: []api.Row{{Name: "old"}}})
	if m.tab != 1 || !m.loading || len(m.rows) != 0 {
		t.Fatal("stale response applied")
	}
	m = step(step(m, "/"), "demo")
	m = step(m, reply{loaded: true, generation: m.generation, rows: []api.Row{{Name: "demo"}, {Name: "other"}}})
	if m.filter != "demo" || len(m.visible()) != 1 {
		t.Fatal("lost filter during sync")
	}
}

func TestActionsDuringRefresh(t *testing.T) {
	m := navModel()
	m.load(true)
	if next := step(m, "L"); next.panel != "logout" {
		t.Fatalf("key L during initial load: panel = %q, want logout", next.panel)
	}
	for _, k := range []string{"o", "O", " ", "x", "X", "e", "E", "L"} {
		m := navModel()
		m.load(false)
		next := step(m, k)
		wantPanel := map[string]string{"o": "actions", "O": "actions", " ": "actions", "x": "confirm", "X": "confirm", "L": "logout"}[k]
		if wantPanel != "" && next.panel != wantPanel {
			t.Fatalf("key %q during refresh: panel = %q, want %q", k, next.panel, wantPanel)
		}
		if (k == "e" || k == "E") && next.mode != "Rename" {
			t.Fatalf("key %q during refresh: mode = %q, want Rename", k, next.mode)
		}
	}
	if next := step(navModel(), "O"); next.panel != "actions" {
		t.Fatalf("uppercase O: panel = %q, want actions", next.panel)
	}
}
