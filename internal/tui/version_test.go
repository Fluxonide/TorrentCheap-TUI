package tui

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestVersionInTitle(t *testing.T) {
	for _, width := range []int{48, 54, 80} {
		for _, compact := range []bool{false, true} {
			for _, token := range []string{"", "demo"} {
				m := model{w: width, h: 24, version: "v1.0.0-rc.1", compact: compact, token: token}
				if token == "" {
					m.edit("Email")
				}
				if !strings.Contains(ansi.Strip(m.View()), "TorrentCheap v1.0.0-rc.1") {
					t.Fatalf("missing version at width %d", width)
				}
			}
		}
	}
}
