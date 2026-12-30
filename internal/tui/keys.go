package tui

import tea "github.com/charmbracelet/bubbletea"

func normalizeKey(k string) string {
	switch k {
	case "O", "P", "A", "N", "M", "U", "T", "R", "C", "E", "X", "Q", "J", "K", "F":
		return string(k[0] + ('a' - 'A'))
	}
	return k
}

func (m model) key(v tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	k := v.String()
	if m.panel != "" && k != "ctrl+c" {
		if m.panel == "account" {
			return m.accountKey(k)
		}
		if m.panel == "logout" {
			return m.logoutKey(k)
		}
		if m.panel == "update" {
			return m.updateKey(k)
		}
		if m.panel == "whatsnew" {
			return m.whatsNewKey(k)
		}
		if m.panel == "sort" {
			m.sortKey(k)
			return m, nil
		}
		if m.panel == "actions" || m.panel == "confirm" {
			return m.actionKey(k)
		}
		if m.panel == "drive" {
			return m.driveKey(k)
		}
		if m.panel == "cloud" {
			return m.cloudKey(k)
		}
		if m.panel == "pickfiles" {
			return m.pickFilesKey(k)
		}
		m.panelKey(k)
		return m, nil
	}
	if k == "ctrl+c" || (k == "q" || k == "Q") && m.mode == "" {
		return m, tea.Quit
	}
	if m.busy {
		if !m.loading || m.acting {
			return m, nil
		}
		if m.mode != "" {
			m.afterLoad = tea.KeyMsg{}
			if k == "enter" && m.mode != "Filter" && m.input.Value() != "" {
				m.afterLoad = v
				return m, nil
			}
			return m.inputKey(v)
		}
		if !m.allowDuringLoad(v) {
			return m, nil
		}
	}
	if m.mode != "" {
		return m.inputKey(v)
	}
	k = normalizeKey(k)
	m.note = ""
	if m.move(k) {
		return m, nil
	}
	if k == "H" || k == "f" {
		scope := completed
		if k == "f" {
			scope = failed
		}
		if m.tab == 1 && m.scope == scope {
			scope = active
		}
		cmd = m.showTransfers(scope)
		return m, cmd
	}
	if m.tab == 1 && m.scope != active && (k == "2" || m.filter == "" && (k == "left" || k == "esc" || k == "backspace" || k == "h")) {
		cmd = m.showTransfers(active)
		return m, cmd
	}
	a := m.visible()
	switch k {
	case "o", " ":
		m.panel = "actions"
		m.choice = 0
	case "x", "delete":
		if len(a) > 0 && (m.tab != 1 || !a[m.pos].Failed) {
			m.panel = "confirm"
			m.choice = 0
		}
	case "n":
		if m.tab == 0 {
			cmd = m.edit("Folder")
		}
	case "e":
		if m.tab == 0 && len(a) > 0 {
			cmd = m.edit("Rename")
			m.input.SetValue(clean(a[m.pos].Name))
			m.input.CursorEnd()
		}
	case "s":
		if m.tab == 0 {
			m.panel = "sort"
			m.draft = m.orders[0]
		}
	case "p":
		if m.token != "" {
			m.panel = "account"
			m.choice = 0
			cmd = m.refreshStorage(false)
		}
	case "L":
		if m.token != "" {
			m.panel = "logout"
			m.choice = 0
		}
	case "u":
		m.panel = "update"
		if m.updates.candidate.Tag == "" {
			cmd = m.checkAgain(true)
		}
	case "t":
		m.panel = "themes"
	case "?":
		m.panel = "help"
	case "m":
		m.compact = !m.compact
	case "tab", "shift+tab", "ctrl+right", "ctrl+left", "1", "2":
		cmd = m.switchTab(k)
	case "r":
		cmd = tea.Batch(m.load(false), m.refreshStorage(true))
	case "/":
		cmd = m.edit("Filter")
	case "a":
		cmd = m.edit("Magnet")
	case "esc", "backspace", "left", "h":
		if m.tab == 0 && len(m.stack) > 0 && k != "esc" {
			cmd = m.parent(len(m.stack) - 1)
		} else if m.filter != "" {
			b := m.location()
			b.filter = ""
			m.restoreLocation(b)
			return m, nil
		} else if m.tab == 0 {
			cmd = m.parent(len(m.stack) - 1)
		}
	case "D", "S":
		if m.tab == 0 && len(a) > 0 {
			f := a[m.pos]
			if !f.Ready() {
				m.note = notReadyNote
				return m, nil
			}
			m.acting = true
			m.busy = true
			if k == "S" {
				cmd = m.startS3Save(f)
			} else {
				cmd = m.startDriveSave(f)
			}
		}
	case "enter", "right", "l", "c", "d":
		if len(a) > 0 && (m.tab != 0 || a[m.pos].File) && (k == "right" || k == "l" || k == "enter" && m.tab != 0) {
			m.panel = "actions"
			m.choice = 0
		} else if len(a) > 0 && m.tab == 0 {
			f := a[m.pos]
			if !f.File && k == "c" {
				m.note = "Open folder, select a file, press [c]"
				return m, nil
			}
			if !f.File && k != "d" {
				m.parents = append(m.parents, m.location())
				m.stack = append(m.stack, f)
				cmd = m.load(true)
			} else if k == "c" || k == "enter" || k == "d" {
				if !f.Ready() {
					m.note = notReadyNote
					return m, nil
				}
				m.acting = true
				m.busy = true
				cmd = m.download(f, k == "d")
			}
		}
	}
	if !m.busy {
		m.clamp(len(m.visible()))
	}
	return m, cmd
}
