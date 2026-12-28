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
			if tab == 0 {
				line := lines[len(lines)-2]
				x := ansi.StringWidth(strings.Split(line, "[s] Sort by")[0]) + 1
				next := step(m, tea.MouseMsg{Button: tea.MouseButtonLeft, X: x, Y: len(lines) - 2})
				if next.panel != "sort" {
					t.Fatal("sort click missed", width)
				}
			}
		}
	}
}

func TestAddButton(t *testing.T) {
	for _, w := range []int{48, 60, 81, 120} {
		for tab := 0; tab < 2; tab++ {
			m := model{w: w, h: 24, tab: tab, token: "demo"}
			m.orders[m.sortIndex()] = sortOrder{field: 3, desc: true}
			text := ansi.Strip(m.View())
			if strings.Contains(text, "[a] Add") != (tab == 0) || strings.Contains(text, m.sortLabel()) != (tab == 0) || strings.Contains(text, "[d] Download") {
				t.Fatal(text)
			}
			lines := strings.Split(text, "\n")
			y := len(lines) - 2
			x := strings.Index(lines[y], "[o] Actions")
			m = step(m, tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft})
			if m.panel != "actions" {
				t.Fatal("actions click", w, tab)
			}
			for i, line := range strings.Split(ansi.Strip(m.View()), "\n") {
				if strings.Contains(line, "Add magnet or URL") {
					y = i
					x = ansi.StringWidth(strings.Split(line, "URL")[0])
					break
				}
			}
			m = step(m, tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft})
			if m.mode != "Magnet" || m.busy {
				t.Fatal("add click", w, tab)
			}
			m = step(m, "https://example.org/file")
			lines = strings.Split(ansi.Strip(m.View()), "\n")
			y = len(lines) - 1
			x = strings.Index(lines[y], "[Esc] Cancel")
			m = step(m, tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft})
			if m.mode != "" || m.busy {
				t.Fatal("cancel click", w, tab)
			}
			if step(m, "a").mode != "Magnet" {
				t.Fatal("add hotkey")
			}
		}
	}
}

func TestTasksFooterHistoryAndFailed(t *testing.T) {
	m := model{w: 80, h: 24, tab: 1, token: "demo"}
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	y := len(lines) - 2
	for _, want := range []string{"[H] History", "[f] Failed"} {
		if !strings.Contains(lines[y], want) {
			t.Fatalf("missing %q in tasks footer: %q", want, lines[y])
		}
	}
	x := strings.Index(lines[y], "[H] History")
	next := step(m, tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft})
	if next.tab != 1 || next.scope != completed {
		t.Fatalf("expected History scope on click, got tab=%d scope=%d", next.tab, next.scope)
	}
}
