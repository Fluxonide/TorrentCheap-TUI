package tui

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"torrentcheap-tui/internal/api"
)

func navModel() model {
	m := model{w: 80, h: 20, token: "test"}
	for i := 0; i < 40; i++ {
		name := fmt.Sprintf("Folder.%02d", i)
		m.rows = append(m.rows, api.Row{Name: name, UserFileHash: name})
	}
	return m
}
func step(m model, msg tea.Msg) model {
	if key, ok := msg.(tea.KeyType); ok {
		msg = tea.KeyMsg{Type: key}
	}
	if s, ok := msg.(string); ok {
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
	next, _ := m.Update(msg)
	return next.(model)
}

func TestViewport(t *testing.T) {
	m := navModel()
	for i := 0; i < 40; i++ {
		if m.top != max(0, i-m.pageSize()+1) || m.pos != i {
			t.Fatalf("row %d cursor %d top %d", i, m.pos, m.top)
		}
		lines := strings.Split(ansi.Strip(m.View()), "\n")
		line := lines[m.tabRow()+4+i-m.top]
		if !strings.Contains(line, "▸") || !strings.Contains(line, m.rows[i].Name) {
			t.Fatal(line)
		}
		m = step(m, tea.KeyDown)
	}
	if m.pos != 39 {
		t.Fatal("end")
	}
	m = step(m, tea.KeyHome)
	m = step(m, tea.KeyPgDown)
	if m.top != m.pageSize() || m.pos != m.top {
		t.Fatal("page down")
	}
	m = step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: 10, Y: m.tabRow() + 5})
	if len(m.stack) != 1 || m.stack[0].Name != "Folder.10" {
		t.Fatal("mouse after scroll")
	}
}
func TestReturnAndRefresh(t *testing.T) {
	m := navModel()
	rows := m.rows
	m = step(m, tea.KeyEnd)
	m = step(m, tea.KeyRight)
	m = step(m, reply{loaded: true, rows: rows[:3]})
	m = step(m, tea.KeyDown)
	m = step(m, tea.KeyTab)
	m = step(m, reply{loaded: true})
	m = step(m, tea.KeyShiftTab)
	m = step(m, reply{loaded: true, rows: rows[:3]})
	if m.pos != 1 || len(m.stack) != 1 {
		t.Fatal("lost tab")
	}
	m = step(m, tea.KeyLeft)
	m = step(m, reply{loaded: true, rows: rows})
	if m.pos != 39 || m.top != 31 {
		t.Fatal("lost folder position")
	}
	m = step(m, reply{loaded: true, rows: rows[8:]})
	if m.pos != 31 {
		t.Fatal("reordered selection")
	}
	m = step(m, tea.WindowSizeMsg{Width: 65, Height: 16})
	if m.top != 27 {
		t.Fatal("resize")
	}
}
func TestFilterKeys(t *testing.T) {
	m := step(navModel(), tea.KeyEnd)
	for _, k := range []string{"/", "folder 1"} {
		m = step(m, k)
	}
	if len(m.visible()) != 10 {
		t.Fatal("live filter")
	}
	m = step(m, tea.KeyDown)
	m = step(m, tea.KeyLeft)
	if m.pos != 1 || m.input.Position() != 7 {
		t.Fatal("caret")
	}
	m = step(m, tea.KeyEsc)
	if m.pos != 39 || m.filter != "" {
		t.Fatal("cancel")
	}
	m = step(step(step(step(m, "/"), "folder 1"), tea.KeyDown), tea.KeyEnter)
	if m.visible()[m.pos].Name != "Folder.11" {
		t.Fatal("apply")
	}
	m = step(m, tea.KeyEsc)
	if m.pos != 11 {
		t.Fatal("clear")
	}
}
func TestRefreshArrows(t *testing.T) {
	m := navModel()
	m.tab = 1
	m = step(m, tick{})
	m = step(m, tea.KeyDown)
	m = step(m, reply{loaded: true, rows: m.rows[1:]})
	if m.pos != 0 || m.rows[m.pos].Name != "Folder.01" {
		t.Fatal("selection changed during refresh")
	}
}

func TestSingleSelectionArrow(t *testing.T) {
	m := navModel()
	for _, tab := range []int{0, 1} {
		m.tab = tab
		if tab == 1 {
			m.scope = completed
			for i := range m.rows {
				m.rows[i].Completed = true
			}
		}
		lines := m.content(m.rows, 74)
		want := "▸ Folder.00"
		if tab == 0 {
			want += "/"
		}
		if !strings.Contains(ansi.Strip(lines[1]), want) {
			t.Fatal(lines[1])
		}
	}
}

func TestFilesUseDetailRow(t *testing.T) {
	for _, compact := range []bool{false, true} {
		m := navModel()
		m.compact = compact
		for _, file := range []bool{false, true} {
			m.rows[0].File = file
			view := m.View()
			if strings.Count(view, m.rows[0].Name) != 1 || strings.Count(view, "\n")+1 != m.h-1 {
				t.Fatal(view)
			}
			last := m.pageSize() - 1
			m.rows[last].File = true
			clicked := step(m, tea.MouseMsg{X: 4, Y: m.h - 6, Button: tea.MouseButtonLeft})
			if clicked.pos != last {
				t.Fatalf("last row click selected %d, want %d", clicked.pos, last)
			}
		}
	}
}

func TestTabSwitchCache(t *testing.T) {
	m := navModel()
	m.load(true)
	files := []api.Row{{Name: "Alpha", UserFileHash: "a"}, {Name: "Beta", UserFileHash: "b"}}
	m = step(m, reply{loaded: true, generation: m.generation, listKey: listKey{tab: 0}, rows: files})
	m = step(m, tea.KeyDown)
	if m.pos != 1 {
		t.Fatalf("expected pos 1 on files tab, got %d", m.pos)
	}

	// First switch to Tasks is a cache miss.
	m = step(m, "2")
	if m.tab != 1 || len(m.rows) != 0 || m.refreshing {
		t.Fatalf("expected empty initial load on tasks tab, got len=%d refreshing=%v", len(m.rows), m.refreshing)
	}
	tasks := []api.Row{{Name: "TaskOne", TaskID: []byte(`"t1"`)}}
	m = step(m, reply{loaded: true, generation: m.generation, listKey: listKey{tab: 1}, rows: tasks})

	// Switching back to Files shows cached rows and restores selection immediately.
	m = step(m, "1")
	if m.tab != 0 || !m.refreshing || len(m.rows) != 2 || m.pos != 1 || m.rows[m.pos].Name != "Beta" {
		t.Fatalf("expected instant cached files at pos 1, got tab=%d refreshing=%v len=%d pos=%d", m.tab, m.refreshing, len(m.rows), m.pos)
	}

	// Switching back to Tasks is also instant from cache.
	m = step(m, "2")
	if m.tab != 1 || !m.refreshing || len(m.rows) != 1 || m.rows[0].Name != "TaskOne" {
		t.Fatalf("expected instant cached tasks, got tab=%d refreshing=%v len=%d", m.tab, m.refreshing, len(m.rows))
	}
}
