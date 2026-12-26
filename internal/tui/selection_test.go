package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"testing"
)

func TestSelectInsteadOfOpening(t *testing.T) {
	s := &selectable{model: navModel()}
	old := copyLink
	defer func() { copyLink = old }()
	copied := ""
	copyLink = func(text string) error { copied = text; return nil }
	y := s.tabRow() + 4
	mouse := func(action tea.MouseAction, x int) {
		s.Update(tea.MouseMsg{Action: action, Button: tea.MouseButtonLeft, X: x, Y: y})
	}
	before := s.View()
	mouse(tea.MouseActionPress, 5)
	mouse(tea.MouseActionMotion, 10)
	mouse(tea.MouseActionRelease, 10)
	if len(s.stack) > 0 || s.snapshot == nil || ansi.Strip(s.View()) != ansi.Strip(before) {
		t.Fatal("drag triggered folder or changed layout")
	}
	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	s.Update(cmd())
	if copied != "Folder" || s.snapshot != nil {
		t.Fatalf("got %q", copied)
	}
	mouse(tea.MouseActionPress, 5)
	mouse(tea.MouseActionMotion, 10)
	mouse(tea.MouseActionRelease, 10)
	_, quitCmd := s.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if quitCmd == nil || quitCmd() != tea.Quit() {
		t.Fatal("ctrl+c did not quit")
	}
	mouse(tea.MouseActionPress, 6)
	mouse(tea.MouseActionRelease, 6)
	if len(s.stack) != 1 {
		t.Fatal("normal click missed")
	}
}

func TestReverseSelection(t *testing.T) {
	s := &selectable{model: navModel(), snapshot: []string{"prefix \x1b[31m資料\x1b[0m  ", "second line"}, start: tea.MouseMsg{X: 5, Y: 1}, end: tea.MouseMsg{X: 7, Y: 0}}
	_, text := s.selection()
	if text != "資料\nsecond" {
		t.Fatalf("got %q", text)
	}
	s.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if s.snapshot != nil {
		t.Fatal("esc did not clear selection")
	}
}

func TestOSC52Sequence(t *testing.T) {
	t.Setenv("TMUX", "")
	if got := osc52Sequence("hello"); got != "\x1b]52;c;aGVsbG8=\a" {
		t.Fatalf("unexpected osc52: %q", got)
	}
	t.Setenv("TMUX", "/tmp/tmux-1000/default,1,0")
	if got := osc52Sequence("hello"); got != "\x1bPtmux;\x1b\x1b]52;c;aGVsbG8=\a\x1b\\" {
		t.Fatalf("unexpected tmux osc52: %q", got)
	}
}
