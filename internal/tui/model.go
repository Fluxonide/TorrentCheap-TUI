package tui

import (
	"torrentcheap-tui/internal/keyring"

	"torrentcheap-tui/internal/api"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"time"
)

type model struct {
	cache                            rowCache
	lists                            map[listKey][]api.Row
	index                            rowIndex
	toast                            toast
	updates                          updateState
	generation                       uint64
	polling                          bool
	afterLoad                        tea.KeyMsg
	loading, acting                  bool
	orders                           [len(sortViews)]sortOrder
	draft                            sortOrder
	scope                            transferFilter
	storage                          storageState
	drive                            driveState
	cloud                            cloudState
	pick                             pickFilesState
	pickFiles, settingsLoaded        bool
	matches                          []api.Row
	top, themeTop                    int
	parents                          []bookmark
	tabs                             [2]bookmark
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
	refresh, warning                 string
	w, h, tab, pos                   int
	input                            textinput.Model
	mode, email, token, filter, note string
	rows, stack                      []api.Row
	busy, remember                   bool
}
type tick time.Time
type reply struct {
	generation uint64
	listKey    listKey
	submitted  bool
	reload     bool
	auth       api.Session
	note       string
	rows       []api.Row
	loaded     bool
	drive      *driveReply
	cloud      *cloudReply
	settings   *api.UserSettings
	meta       *api.MetaDetails
	metaSource string
	err        error
}

func timer() tea.Cmd { return tea.Tick(10*time.Second, func(t time.Time) tea.Msg { return tick(t) }) }
func (m model) Init() tea.Cmd {
	var exp tea.Cmd
	if m.toast.id != 0 {
		exp = expireNotification(m.toast.id)
	}
	if m.token != "" {
		return tea.Batch(timer(), exp, checkRelease(m.version), m.listCommand())
	}
	return tea.Batch(timer(), exp, checkRelease(m.version), textinput.Blink)
}

func (m model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		m.cache = make(rowCache, min(256, max(0, m.h)))
	case logoutResult:
		return m.signedOut(v)
	case storageResult:
		m.receiveStorage(v)
	case progressUpdate:
		m.applyProgress(v)
	case checkedUpdate:
		m.receiveUpdate(v)
	case installedUpdate:
		m.updates.installing = false
		m.updates.installed = v.err == nil
		if v.err != nil {
			m.updates.message = clean(v.err.Error())
		}
	case tick:
		if m.tab == 1 && m.scope == active && !m.busy && m.mode == "" && m.panel == "" {
			cmd = m.load(false)
		}
		cmd = tea.Batch(timer(), cmd, m.refreshStorage(false), m.pollProgress(), m.checkAgain(false))
		return m, cmd
	case reply:
		if v.loaded && v.generation != 0 && v.generation != m.generation {
			return m, nil
		}
		queued := m.afterLoad
		m.afterLoad = tea.KeyMsg{}
		if v.loaded {
			m.loading = false
			m.refreshing = false
		} else {
			m.acting = false
		}
		m.busy = m.loading || m.acting
		m.note = v.note
		if v.submitted && v.err == nil {
			m.mode = ""
			m.input.Reset()
		}
		signedIn := m.token == "" && v.auth.Access != "" && v.err == nil
		if v.auth.Access != "" {
			m.token, m.refresh, m.email = v.auth.Access, v.auth.Refresh, v.auth.Email
			if m.remember && keyring.Save(v.auth) != nil {
				m.warning = "Session could not be saved"
			}
		}
		if v.err == api.ErrUnauthorized && m.token != "" {
			m = model{updates: m.updates, orders: m.orders, compact: m.compact, version: m.version, theme: m.saved, saved: m.saved, w: m.w, h: m.h, email: m.email, remember: m.remember, generation: m.generation + 1, note: "Session expired • sign in again"}
			cmd = m.edit("Password")
			return m, cmd
		}
		if v.err != nil {
			m.note = clean(v.err.Error())
			if m.token == "" {
				cmd = m.edit("Password")
			}
		} else if signedIn {
			cmd = m.load(true)
		} else if v.settings != nil {
			m.pickFiles = v.settings.PickFilesEnabled()
			m.settingsLoaded = true
		} else if v.meta != nil {
			m.openPickFiles(v.metaSource, *v.meta)
		} else if v.drive != nil {
			m.drive = driveState{target: v.drive.target, conn: v.drive.conn, preview: v.drive.preview, needsConnect: v.drive.needsConnect, isS3: v.drive.isS3}
			m.panel = "drive"
			m.choice = 1
		} else if v.cloud != nil {
			if m.panel == "cloud" {
				m.cloud = cloudState{fromAccount: m.cloud.fromAccount, drive: v.cloud.drive, onedrive: v.cloud.onedrive, s3: v.cloud.s3}
			}
		} else if v.reload {
			cmd = tea.Batch(m.load(false), m.refreshStorage(true))
		} else if v.loaded {
			b := m.location()
			if m.pending != nil {
				b = *m.pending
				m.pending = nil
			}
			m.index = rowIndex{}
			m.rows = v.rows
			if m.lists == nil {
				m.lists = make(map[listKey][]api.Row)
			}
			key := v.listKey
			if key == (listKey{}) && (m.tab != 0 || len(m.stack) > 0 || m.scope == completed) {
				key = m.currentListKey()
			}
			m.lists[key] = v.rows
			if m.cache == nil {
				m.cache = make(rowCache, min(256, max(0, m.h)))
			}
			m.restoreLocation(b)
			if m.panel == "confirm" && len(m.visible()) == 0 {
				m.panel = ""
			}
			cmd = m.refreshStorage(false)
			if queued.Type != 0 && !m.acting {
				next, action := m.key(queued)
				return next, tea.Batch(cmd, action)
			}

		}
	case tea.MouseMsg:
		return m.mouse(v)
	case tea.KeyMsg:
		return m.key(v)
	default:
		if m.mode != "" && (!m.busy || m.loading) {
			m.input, cmd = m.input.Update(msg)
			m.updateFilter()
		}
	}
	return m, cmd
}
