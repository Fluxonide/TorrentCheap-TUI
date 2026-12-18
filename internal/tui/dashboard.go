package tui

import (
	"torrentcheap-tui/internal/api"

	"fmt"
	l "github.com/charmbracelet/lipgloss"
	"strings"
)

// The ring and arrows from logo.svg, sampled on a 20 × 12 braille grid.
var logo = []string{"⠀⠀⣠⡴⠶⠶⢶⣶⢦⡄", "⢀⣴⣿⣰⣍⣙⠏⣿⠟⠁", "⠘⠷⠿⠷⠶⠶⠞⠋⠀⠀"}

func (m model) hero() bool {
	return m.tab == 1 && m.scope == active && len(m.visible()) > 0 && !m.compact && m.h >= 22 && m.w >= 66
}
func rate(rows []api.Row) int64 {
	var speed int64
	for _, f := range rows {
		if category(f) == active {
			speed += f.DownloadSpeedBytes
		}
	}
	return speed
}

func (m model) dashboard(w int) []string {
	a, b, d, _ := themes[m.theme].styles()
	digits := strings.Fields(transferSize(rate(m.rows)))
	glyphs := map[rune]string{'0': "┏━┓┃ ┃┗━┛", '1': " ╻  ┃  ╹ ", '2': "╺━┓┏━┛┗━╸", '3': "╺━┓ ━┫╺━┛", '4': "╻ ╻┗━┫  ╹", '5': "┏━╸┗━┓╺━┛", '6': "┏━╸┣━┓┗━┛", '7': "╺━┓  ┃  ╹", '8': "┏━┓┣━┫┗━┛", '9': "┏━┓┗━┫╺━┛", '.': "       ▪ "}
	lines := []string{"", "", ""}
	for _, c := range digits[0] {
		r := []rune(glyphs[c])
		for j := range lines {
			lines[j] += string(r[3*j:3*j+3]) + " "
		}
	}
	var peak int64
	for _, v := range m.samples {
		peak = max(peak, v)
	}
	width := w - 34
	graph := ""
	for _, v := range m.samples[max(0, len(m.samples)-width):] {
		graph += string([]rune("▁▂▃▄▅▆▇█")[int(7*float64(v)/float64(max(1, peak)))])
	}
	right := []string{b.Render("Download speed") + d.Render("   peak "+transferSize(peak)+"/s"), d.Render(strings.Repeat("·", width-l.Width(graph))) + a.Render(graph), d.Render(fmt.Sprintf("%d samples   ·   newest on right", min(width, len(m.samples))))}
	for i := range lines {
		label := ""
		if i == 2 {
			label = "↓ " + digits[1] + "/s"
		}
		lines[i] = "   " + a.Render(fit(lines[i]+label, 31)) + right[i]
	}
	return append(lines, "")
}
