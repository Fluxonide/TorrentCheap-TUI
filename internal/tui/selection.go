package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Delay clicks until release so a drag never activates the underlying control.
type selectable struct {
	model
	down       bool
	start, end tea.MouseMsg
	snapshot   []string
}

func (s *selectable) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		s.clearSelection()
	case tea.MouseMsg:
		if v.Action == tea.MouseActionPress {
			s.clearSelection()
			if v.Button == tea.MouseButtonLeft {
				s.down = true
				s.start = v
				return s, nil
			}
		} else if s.down {
			switch v.Action {
			case tea.MouseActionMotion, tea.MouseActionRelease:
				if v.Action == tea.MouseActionRelease {
					s.down = false
				}
				if v.X != s.start.X || v.Y != s.start.Y || s.snapshot != nil {
					if s.mode == "Password" {
						return s, nil
					}
					if s.snapshot == nil {
						s.snapshot = strings.Split(s.model.View(), "\n")
					}
					s.end = v
					return s, nil
				}
				if s.down {
					return s, nil
				}
				msg = s.start
			}
		}
	case tea.KeyMsg:
		if s.snapshot != nil {
			switch v.String() {
			case "esc":
				s.clearSelection()
				return s, nil
			case "ctrl+c", "y":
				_, text := s.selection()
				s.clearSelection()
				if text == "" {
					return s, nil
				}
				return s, func() tea.Msg { return selectionCopied{copyLink(text)} }
			}
		}
		s.clearSelection()
	case selectionCopied:
		s.toast.id++
		s.toast.text = "Selection copied"
		if v.err != nil {
			s.toast.text = "Clipboard unavailable • try Shift+drag"
		}
		return s, expireNotification(s.toast.id)
	}
	next, cmd := s.model.Update(msg)
	s.model = next.(model)
	if s.token == "" && s.mode == "Password" {
		s.clearSelection()
	}
	return s, cmd
}

type selectionCopied struct{ err error }

func (s *selectable) clearSelection() {
	s.down = false
	s.snapshot = nil
}

func (s *selectable) View() string {
	if s.snapshot == nil {
		return s.model.View()
	}
	screen, _ := s.selection()
	return screen
}

// Use terminal cells rather than byte offsets for ANSI styles and wide text.
func (s *selectable) selection() (string, string) {
	a, b := s.start, s.end
	if a.Y > b.Y || a.Y == b.Y && a.X > b.X {
		a, b = b, a
	}
	lines := append([]string(nil), s.snapshot...)
	highlight := l.NewStyle().Reverse(true)
	var parts []string
	for y := max(0, a.Y); y <= b.Y && y < len(lines); y++ {
		line := lines[y]
		width := ansi.StringWidth(line)
		left, right := 0, width
		if y == a.Y {
			left = min(width, max(0, a.X))
		}
		if y == b.Y {
			right = min(width, max(0, b.X+1))
		}
		selected := ansi.Cut(ansi.Strip(line), left, right)
		parts = append(parts, strings.TrimRight(selected, " "))
		lines[y] = ansi.Cut(line, 0, left) + highlight.Render(selected) + ansi.Cut(line, right, width)
	}
	return strings.Join(lines, "\n"), strings.Join(parts, "\n")
}
