package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestVersionInTitle(t *testing.T) {
	for _, width := range []int{48, 54, 72, 80} {
		for _, compact := range []bool{false, true} {
			for _, token := range []string{"", "demo"} {
				m := model{w: width, h: 24, version: "v1.0.0-rc.1", compact: compact, token: token}
				if token == "" {
					m.edit("Email")
				}
				view := ansi.Strip(m.View())
				if token == "" && width >= 80 && !compact {
					for i := range torrent {
						if !strings.Contains(view, torrent[i]+"  "+cheap[i]) {
							t.Fatalf("missing banner row %d", i)
						}
					}
					if !strings.Contains(view, m.version) {
						t.Fatal("missing banner version")
					}
				} else if !strings.Contains(view, "TorrentCheap v1.0.0-rc.1") {
					t.Fatalf("missing version at width %d", width)
				}
			}
		}
	}
}

func TestHomeLogoLayout(t *testing.T) {
	for _, width := range []int{72, 80, 120} {
		m := navModel()
		m.w = width
		m.version = "v1.0.0-rc.1"
		lines := strings.Split(ansi.Strip(m.View()), "\n")
		if !strings.Contains(lines[6], m.rows[0].Name) {
			t.Fatal("logo displaced file rows")
		}
		for _, line := range lines[:5] {
			if ansi.StringWidth(line) > width {
				t.Fatal(line)
			}
		}
		for i, row := range logo {
			if !strings.Contains(lines[i], row) || strings.Contains(lines[i], torrent[0]) {
				t.Fatal("expected small logo", lines[i])
			}
		}
		x := strings.Index(lines[m.tabRow()], tabLabels[1])
		if x < 0 {
			t.Fatal("missing downloads tab")
		}
		x = ansi.StringWidth(lines[m.tabRow()][:x])
		if step(m, tea.MouseMsg{X: x, Y: m.tabRow(), Button: tea.MouseButtonLeft}).tab != 1 {
			t.Fatal("tab click missed")
		}
	}
}

func TestSharedHeader(t *testing.T) {
	for _, width := range []int{54, 80, 120} {
		for _, compact := range []bool{false, true} {
			m := navModel()
			m.w, m.compact = width, compact
			brand := func() string { return strings.Join(strings.Split(ansi.Strip(m.View()), "\n")[:m.tabRow()], "\n") }
			want, row := brand(), m.tabRow()
			m.tab = 1
			if brand() != want || m.tabRow() != row {
				t.Fatal("Downloads changed branding")
			}
			m.tab = 0
			m.stack = m.rows[:1]
			if brand() != want || m.tabRow() != row {
				t.Fatal("folder changed branding")
			}
		}
	}
}
