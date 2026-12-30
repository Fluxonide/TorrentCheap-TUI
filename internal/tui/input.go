package tui

import (
	"torrentcheap-tui/internal/api"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

func (m *model) edit(mode string) tea.Cmd {
	m.mode = mode
	m.input = textinput.New()
	m.input.Width = max(12, m.w-24)
	m.input.Prompt = "› "
	if mode == "Magnet" {
		m.input.Placeholder = "Paste a magnet or URL"
	}
	if mode == "Password" {
		m.input.EchoMode = textinput.EchoPassword
	}
	if mode == "Email" {
		m.input.SetValue(m.email)
	}
	if mode == "Filter" {
		m.pending = nil
		m.beforeSearch = m.location()
		m.input.SetValue(m.filter)
		m.input.CursorEnd()
	}
	return m.input.Focus()
}

func (m model) inputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	k := msg.String()
	if m.mode == "Filter" {
		switch k {
		case "up", "down", "pgup", "pgdown":
			m.move(k)
			return m, nil
		case "esc":
			m.restoreLocation(m.beforeSearch)
		}
	}
	if m.mode == "Magnet" {
		m.note = ""
	}
	if k == "tab" && (m.mode == "Email" || m.mode == "Password") {
		m.remember = !m.remember
		return m, nil
	}
	if k == "esc" {
		switch m.mode {
		case "Email":
			return m, tea.Quit
		case "Password":
			cmd = m.edit("Email")
		default:
			m.mode = ""
			m.input.Reset()
		}
	} else if k == "enter" {
		s := m.input.Value()
		m.note = ""
		switch m.mode {
		case "Email":
			if strings.TrimSpace(s) != "" {
				m.email = strings.TrimSpace(s)
				cmd = m.edit("Password")
			}
		case "Password":
			if s != "" {
				m.mode = ""
				m.input = textinput.Model{}
				m.acting = true
				m.busy = true
				cmd = func() tea.Msg { t, e := api.Login(m.email, s); return reply{auth: t, err: e} }
			}
		case "Filter":
			m.updateFilter()
			m.mode = ""
		case "Rename", "Folder":
			s = strings.TrimSpace(s)
			if s == "" || s == "." || s == ".." || strings.ContainsAny(s, "/\\") || clean(s) != s {
				m.note = "Enter a valid name"
				break
			}
			rename := m.mode == "Rename"
			id := ""
			if rename {
				rows := m.visible()
				if m.pos < 0 || m.pos >= len(rows) {
					m.mode = ""
					m.input.Reset()
					break
				}
				id = rows[m.pos].UserFileHash
			} else if len(m.stack) > 0 {
				id = m.stack[len(m.stack)-1].UserFileHash
			}
			m.mode = ""
			m.input.Reset()
			m.acting = true
			m.busy = true
			cmd = m.withSession(func(token string) reply {
				if rename {
					return reply{reload: true, err: api.Rename(token, id, s)}
				}
				return reply{reload: true, err: api.NewFolder(token, id, s)}
			})
		case "Magnet":
			s = strings.TrimSpace(s)
			if s == "" {
				m.note = "Paste a magnet or URL"
				break
			}
			m.acting = true
			m.busy = true
			pick := m.pickFiles
			cmd = m.withSession(func(token string) reply {
				if pick && api.IsMagnet(s) {
					meta, err := api.GetMetaDetails(token, s)
					if err != nil {
						return reply{err: err}
					}
					if len(meta.Files) > 0 {
						return reply{meta: &meta, metaSource: s, submitted: true}
					}
				}
				e := api.AddSource(token, s)
				return reply{note: "Queued • [2] Tasks", err: e, reload: m.tab == 1 && m.scope == active, submitted: true}
			})
		}
	} else {
		m.input, cmd = m.input.Update(msg)
		m.updateFilter()
	}
	return m, cmd
}
