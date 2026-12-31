package tui

import (
	"errors"
	"fmt"
	l "github.com/charmbracelet/lipgloss"
	"os"
	"path/filepath"
	"strings"
)

type palette struct{ name, primary, secondary, dim, ink string }

var themes = []palette{
	{"atelier", "#69C49B", "#5EBFD1", "#96ADA9", "#102722"},
	{"linear", "#A5A1FF", "#66E0BD", "#9599B4", "#141526"},
	{"nord", "#88C0D0", "#EBCB8B", "#93A4BD", "#242D3B"},
	{"dracula", "#BD93F9", "#FF79C6", "#99A4CB", "#282A36"},
	{"catppuccin", "#89DCEB", "#CBA6F7", "#A6ADC8", "#1E1E2E"},
	{"tokyo-night", "#7AA2F7", "#BB9AF7", "#929FC5", "#1A1B26"},
	{"rose-pine", "#9CCFD8", "#EBBCBA", "#A39EBA", "#191724"},
	{"one-dark", "#61AFEF", "#98C379", "#949BA8", "#282C34"},
	{"gruvbox", "#FABD2F", "#B8BB26", "#BDAE93", "#282828"},
	{"forest", "#50D890", "#42C8C6", "#92B4A0", "#10281F"},
	{"kanagawa", "#7E9CD8", "#E6C384", "#A6A69C", "#1F1F28"},
	{"everforest", "#A7C080", "#E69875", "#9DAFA4", "#2D353B"},
	{"monochrome", "#ECECEC", "#BBBBBB", "#999999", "#141414"},
	{"ansi", "6", "3", "7", "0"},
	{"solarized", "#2AA198", "#B58900", "#93A1A1", "#002B36"},
	{"monokai", "#A6E22E", "#F92672", "#ADAFA4", "#272822"},
	{"ayu", "#FFB454", "#59C2FF", "#99A4B3", "#0D1017"},
	{"github", "#58A6FF", "#56D364", "#A1ABB7", "#0D1117"},
	{"ocean", "#65DBFF", "#609BFF", "#92AACA", "#0F1B2D"},
	{"sunset", "#FF9470", "#FFD277", "#C5A2AF", "#271821"},
	{"paper", "#005A77", "#983156", "#586773", "#FFFFFF"},
}

func (p palette) styles() (l.Style, l.Style, l.Style, l.Style) {
	return color(p.primary).Bold(true), color(p.secondary).Bold(true), color(p.dim), color(p.ink).Background(l.Color(p.primary)).Bold(true)
}

func themePath() string {
	d, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	return filepath.Join(d, "torrentcheap-tui", "theme")
}

func readTheme() int {
	b, _ := os.ReadFile(themePath())
	for i, p := range themes {
		if strings.TrimSpace(string(b)) == p.name {
			return i
		}
	}
	return 0
}

func saveTheme(i int) error {
	f := themePath()
	if f == "" {
		return errors.New("Config directory unavailable")
	}
	if e := os.MkdirAll(filepath.Dir(f), 0700); e != nil {
		return e
	}
	return os.WriteFile(f, []byte(themes[i].name+"\n"), 0600)
}

func (m model) dialog() string {
	p := themes[m.theme]
	a, b, d, sel := p.styles()
	w := min(m.w-10, 56)
	body := []string{a.Render("Keyboard shortcuts"), "",
		"[Tab] [⇧Tab]  Switch tabs",
		"[H] History   [f] Failed tasks",
		"[↑] [↓]       Move selection",
		"[→] [←]       Open or go back",
		"[o] Actions   [s] Sort by   [/] Find",
	}
	if m.tab == 0 && len(m.stack) == 0 {
		if rows := m.visible(); m.pos >= 0 && m.pos < len(rows) {
			row := rows[m.pos]
			if row.File && row.Ready() {
				body = append(body, "[c] Copy link [d] Download [D] Drive [S] S3")
			} else if !row.File && row.Ready() {
				body = append(body, "[d] Download ZIP  [D] Drive  [S] S3")
			}
			body = append(body, "[n] New folder  [e] Rename  [x] Delete")
		} else {
			body = append(body, "[n] New folder")
		}
	}
	body = append(body,
		"[a]           Add magnet or URL",
		"[m] Compact   [p] My account",
		"[t] Themes  [u] Updates  [L] Log out",
		"[r] Refresh   [q] Quit   [Esc] Close",
	)
	if m.tab == 1 {
		body = []string{a.Render("Keyboard shortcuts"), "",
			"[Tab] [⇧Tab]  Switch tabs",
			"[H] History   [f] Failed tasks",
			"[↑] [↓]       Move selection",
			"[o]           Actions for selection",
			"[/]           Filter this list",
			"[a]           Add magnet or URL",
		}
		if rows := m.visible(); m.pos >= 0 && m.pos < len(rows) {
			if rows[m.pos].Completed {
				body = append(body, "[x]           Remove history entry")
			} else if !rows[m.pos].Failed {
				body = append(body, "[x]           Stop transfer")
			}
		}
		body = append(body,
			"[m] Compact   [p] My account",
			"[t] Themes  [u] Updates  [L] Log out",
			"[r] Refresh   [q] Quit   [Esc] Close",
		)
	}
	if m.tab == 0 && len(m.stack) > 0 {
		body = []string{a.Render("Folder shortcuts"), "",
			"[←] [Backspace] Parent folder",
			"[Esc] Clear filter or go back",
			"[o] Actions    [s] Sort by",
			"[n] New folder [/] Find",
		}
		if rows := m.visible(); m.pos >= 0 && m.pos < len(rows) {
			row := rows[m.pos]
			if row.File && row.Ready() {
				body = append(body, "[c] Copy link [d] Download [D] Drive [S] S3")
			} else if !row.File {
				hint := "[Enter] Open folder"
				if row.Ready() {
					hint = "[d] Download ZIP  [D] Drive  [S] S3"
				}
				body = append(body, hint)
			}
			body = append(body, "[e] Rename     [x] Delete")
		}
		body = append(body, "[a] Queue download on account", "[r] Sync  [Tab] Tabs  [p] My account", "[t] Theme  [m] Compact  [L] Log out", "[u] Updates   [q] Quit   [Esc] Close")
	}
	if m.panel == "themes" {
		n := min(len(themes), m.h-8)
		start := viewport(m.themeTop, m.theme, len(themes), n)
		body = []string{a.Render("Themes") + d.Render(fmt.Sprintf("    %02d / %02d", m.theme+1, len(themes))), "", a.Render("  ↓  ") + a.Render(strings.Repeat("━", min(20, w-15))) + d.Render("┄┄┄┄") + b.Render("  72%"), ""}
		for i := start; i < start+n; i++ {
			x, y, z, _ := themes[i].styles()
			name := fit("  "+themes[i].name, min(20, w-12))
			if i == m.theme {
				name = sel.Render(fit("› "+themes[i].name, min(20, w-12)))
			}
			mark := "  "
			if i == m.saved {
				mark = " ✓"
			}
			body = append(body, name+"  "+x.Render("██")+" "+y.Render("██")+" "+z.Render("██")+mark)
		}
		body = append(body, "", d.Render("[↑↓] Preview [Enter] Save [Esc] Cancel"))
	} else {
		// Keep the key columns aligned while centering the shortcut list as a group.
		width := l.Width(strings.Join(body[2:], "\n"))
		for i := 2; i < len(body); i++ {
			body[i] = fit(body[i], width)
		}
	}
	return m.framedPanel(w, body)
}

func (m *model) panelKey(k string) {
	if m.panel == "help" {
		m.panel = ""
		return
	}
	switch k {
	case "home":
		m.theme = 0
	case "end":
		m.theme = len(themes) - 1
	case "pgdown":
		m.theme = min(len(themes)-1, m.theme+max(1, m.h-8))
	case "pgup":
		m.theme = max(0, m.theme-max(1, m.h-8))
	case "down", "j", "tab", "right":
		m.theme = (m.theme + 1) % len(themes)
	case "up", "k", "shift+tab", "left":
		m.theme = (m.theme + len(themes) - 1) % len(themes)
	case "enter":
		m.panel = ""
		if saveTheme(m.theme) != nil {
			m.note = "Could not save theme"
		} else {
			m.saved = m.theme
			m.note = "Theme saved • " + themes[m.theme].name
		}
	case "esc", "q", "t":
		m.panel = ""
		m.theme = m.saved
	}
	m.themeTop = viewport(m.themeTop, m.theme, len(themes), m.h-8)
}
