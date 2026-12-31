package tui

import (
	"strings"
	"testing"
	"torrentcheap-tui/internal/update"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestUpdatePrompt(t *testing.T) {
	m := model{w: 80, h: 24, token: "test", version: "v1.0.0"}
	next, _ := m.Update(checkedUpdate{candidate: update.Candidate{Tag: "v1.1.0"}})
	m = next.(model)
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	y := len(lines) - 3
	x := strings.Index(lines[y], "[u] Update available v1.1.0")
	if x < 0 {
		t.Fatal("missing notice")
	}
	next, cmd := m.mouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = next.(model)
	if cmd != nil || m.panel != "update" {
		t.Fatal("expected confirmation")
	}
	next, cmd = m.key(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(model)
	if cmd != nil || m.panel != "" || m.updateNotice() == "" {
		t.Fatal("expected deferral")
	}
	next, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	next, cmd = next.(model).key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd != nil || next.(model).panel != "" {
		t.Fatal("expected q before install to close update modal")
	}
	next, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	next, cmd = next.(model).key(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || !next.(model).updates.installing {
		t.Fatal("expected install")
	}
	next, _ = next.Update(installedUpdate{})
	if !strings.Contains(next.View(), "Restart torrentcheap") {
		t.Fatal("missing restart prompt")
	}
}

func TestWhatsNewBanner(t *testing.T) {
	m := model{
		w: 80, h: 18, token: "test", version: "v1.1.0", panel: "whatsnew",
		updates: updateState{
			justUpdatedFrom:  "v1.0.0",
			justUpdatedNotes: "## What's Changed\n### Features\n- Instant tab switching cache\n- New OpenCode-style update banner\n### Fixes & Improvements\n- Fix scroll clamp after switching tabs\n- Guard empty task list",
		},
	}
	view := ansi.Strip(m.View())
	for _, want := range []string{"TorrentCheap Updated", "v1.0.0", "v1.1.0", "What's new", "Features", "• Instant tab switching cache", "[↑/↓] Scroll"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q in:\n%s", want, view)
		}
	}
	scrolled, _ := m.key(tea.KeyMsg{Type: tea.KeyDown})
	scrolled, _ = scrolled.(model).key(tea.KeyMsg{Type: tea.KeyDown})
	if !strings.Contains(ansi.Strip(scrolled.View()), "Guard empty task list") {
		t.Fatalf("expected scroll to reveal later items:\n%s", ansi.Strip(scrolled.View()))
	}
	next, _ := scrolled.(model).key(tea.KeyMsg{Type: tea.KeyEnter})
	if next.(model).panel != "" {
		t.Fatalf("expected whatsnew banner to dismiss on Enter, got panel=%q", next.(model).panel)
	}
}

func TestFormatReleaseNotesSkipsImages(t *testing.T) {
	raw := "![Release v1.0.0-rc.8](https://example.com/banner.png)\n<img src=\"https://example.com/banner.png\" />\n- Add cloud storage panel"
	lines := formatReleaseNotes(raw, 60)
	if len(lines) != 1 || lines[0] != "• Add cloud storage panel" {
		t.Fatalf("expected only bullet line, got %#v", lines)
	}
}
