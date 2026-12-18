package tui

import (
	"torrentcheap-tui/internal/api"

	"fmt"
	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"net/url"
)

func (m model) key(v tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	k := v.String()
	if m.panel != "" && k != "ctrl+c" {
		m.panelKey(k)
		return m, nil
	}
	if k == "ctrl+c" || k == "q" && m.mode == "" {
		return m, tea.Quit
	}
	if m.busy {
		return m, nil
	}
	if m.mode != "" {
		return m.inputKey(v)
	}
	m.note = ""
	a := m.visible()
	switch k {
	case "t":
		m.panel = "themes"
	case "?":
		m.panel = "help"
	case "m":
		m.compact = !m.compact
	case "tab", "1", "2", "3":
		m.tab = (m.tab + 1) % 3
		if k != "tab" {
			m.tab = int(k[0] - '1')
		}
		m.stack = nil
		m.samples = nil
		cmd = m.load(true)
	case "r":
		cmd = m.load(false)
	case "/":
		cmd = m.edit("Filter")
	case "a":
		cmd = m.edit("Magnet")
	case "esc", "backspace", "left", "h":
		if m.filter != "" {
			m.filter = ""
			m.pos = 0
		} else if len(m.stack) > 0 {
			m.stack = m.stack[:len(m.stack)-1]
			cmd = m.load(true)
		}
	case "up", "k":
		m.pos--
	case "down", "j":
		m.pos++
	case "pgdown":
		m.pos += m.pageSize()
	case "pgup":
		m.pos -= m.pageSize()
	case "g", "home":
		m.pos = 0
	case "G", "end":
		m.pos = len(a) - 1
	case "enter", "right", "l", "c":
		if len(a) > 0 && m.tab == 0 {
			f := a[m.pos]
			if !f.File && k != "c" {
				m.stack = append(m.stack, f)
				cmd = m.load(true)
			} else if k == "c" || k == "enter" {
				m.busy = true
				cmd = func() tea.Msg {
					link, e := api.DownloadLink(m.token, f)
					if e == nil {
						u, err := url.Parse(link)
						if err != nil || u.Scheme != "https" || u.Host == "" {
							e = fmt.Errorf("Invalid download URL")
						} else if copyLink(link) != nil {
							e = fmt.Errorf("Clipboard unavailable • install wl-clipboard or xclip")
						}
					}
					return reply{note: "Download link copied", err: e}
				}
			}
		}
	}
	if !m.busy {
		m.pos = max(0, min(m.pos, len(a)-1))
	}
	return m, cmd
}

var copyLink = clipboard.WriteAll
