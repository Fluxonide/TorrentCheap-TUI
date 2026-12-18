package tui

import (
	"torrentcheap-tui/internal/keyring"

	"torrentcheap-tui/internal/api"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"time"
)

type model struct {
	storage                          storageState
	matches                          []api.Row
	top, themeTop                    int
	parents                          []bookmark
	tabs                             [3]bookmark
	pending                          *bookmark
	beforeSearch                     bookmark
	refreshing                       bool
	choice                           int
	version                          string
	lastWheel                        time.Time
	wheelButton                      tea.MouseButton
	theme, saved                     int
	panel                            string
	compact                          bool
	samples                          []int64
	refresh, warning                 string
	w, h, tab, pos                   int
	input                            textinput.Model
	mode, email, token, filter, note string
	rows, stack                      []api.Row
	busy                             bool
}
type tick time.Time
type reply struct {
	reload bool
	auth   api.Session
	note   string
	rows   []api.Row
	loaded bool
	err    error
}

func timer() tea.Cmd { return tea.Tick(10*time.Second, func(t time.Time) tea.Msg { return tick(t) }) }
func (m model) Init() tea.Cmd {
	if m.token != "" {
		return tea.Batch(timer(), m.load(true))
	}
	return tea.Batch(timer(), textinput.Blink)
}

func (m *model) load(reset bool) tea.Cmd {
	if reset {
		m.pending = nil
		m.rows, m.matches = nil, nil
		m.filter = ""
		m.pos, m.top = 0, 0
	}
	m.busy = true
	m.refreshing = !reset && len(m.rows) > 0
	id := ""
	if m.tab == 0 && len(m.stack) > 0 {
		id = m.stack[len(m.stack)-1].UserFileHash
	}
	token, tab := m.token, m.tab
	auth := api.Session{Email: m.email, Access: token, Refresh: m.refresh}
	return func() tea.Msg {
		a, e := api.List(token, tab, id)
		v := reply{rows: a, loaded: true, err: e}
		if e == api.ErrUnauthorized && auth.Refresh != "" {
			fresh, err := api.Renew(auth)
			if err == nil {
				v.auth = fresh
				v.rows, v.err = api.List(fresh.Access, tab, id)
			}
		}
		return v
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = v.Width
		m.h = v.Height
		m.input.Width = max(12, m.w-24)
		if m.token == "" {
			m.input.Width = min(m.input.Width, 50)
		}
		m.themeTop = viewport(m.themeTop, m.theme, len(themes), m.h-8)
		m.clamp(len(m.visible()))
	case storageResult:
		m.receiveStorage(v)
	case tick:
		if m.tab == 1 && !m.busy && m.mode == "" && m.panel == "" {
			cmd = m.load(false)
		}
		return m, tea.Batch(timer(), cmd, m.refreshStorage(false))
	case reply:
		m.busy, m.refreshing = false, false
		m.note = v.note
		if v.auth.Access != "" && (v.err == nil || v.loaded) {
			m.token, m.refresh, m.email = v.auth.Access, v.auth.Refresh, v.auth.Email
			if keyring.Save(v.auth) != nil {
				m.warning = "Keyring unavailable • session not saved"
			}
		}
		if v.err == api.ErrUnauthorized && m.token != "" {
			m = model{version: m.version, theme: m.saved, saved: m.saved, w: m.w, h: m.h, email: m.email, note: "Session expired • sign in again"}
			cmd = m.edit("Password")
			return m, cmd
		}
		if v.err != nil {
			m.note = clean(v.err.Error())
			if m.token == "" {
				cmd = m.edit("Password")
			}
		} else if v.auth.Access != "" && !v.loaded {
			cmd = m.load(true)
		} else if v.reload {
			cmd = tea.Batch(m.load(false), m.refreshStorage(true))
		} else if v.loaded {
			b := m.location()
			if m.pending != nil {
				b = *m.pending
				m.pending = nil
			}
			m.rows = v.rows
			m.restoreLocation(b)
			cmd = m.refreshStorage(false)
			if m.tab == 1 {
				m.samples = append(m.samples, rate(v.rows))
				if len(m.samples) > 180 {
					m.samples = m.samples[1:]
				}
			}

		}
	case tea.MouseMsg:
		return m.mouse(v)
	case tea.KeyMsg:
		return m.key(v)
	default:
		if m.mode != "" && !m.busy {
			m.input, cmd = m.input.Update(msg)
			m.updateFilter()
		}
	}
	return m, cmd
}
