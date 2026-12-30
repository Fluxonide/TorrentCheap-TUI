package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

type storageState struct {
	usage           api.Storage
	link            api.LinkAllowance
	linkReady       bool
	updated         time.Time
	loading, failed bool
}
type storageResult struct {
	token       string
	usage       api.Storage
	err         error
	link        api.LinkAllowance
	linkErr     error
	settings    api.UserSettings
	settingsErr error
}

func (m *model) refreshStorage(force bool) tea.Cmd {
	if m.token == "" || m.storage.loading || (!force && time.Since(m.storage.updated) < time.Minute) {
		return nil
	}
	m.storage.loading = true
	token := m.token
	return func() tea.Msg {
		type linkReply struct {
			link api.LinkAllowance
			err  error
		}
		type settingsReply struct {
			settings api.UserSettings
			err      error
		}
		ch := make(chan linkReply, 1)
		sch := make(chan settingsReply, 1)
		go func() {
			link, err := api.DirectLinkAllowance(token)
			ch <- linkReply{link, err}
		}()
		go func() {
			s, err := api.GetSettings(token)
			sch <- settingsReply{s, err}
		}()
		usage, err := api.StorageUsage(token)
		lr := <-ch
		sr := <-sch
		return storageResult{token, usage, err, lr.link, lr.err, sr.settings, sr.err}
	}
}

func (m *model) receiveStorage(v storageResult) {
	m.storage.loading = false
	if v.token != m.token {
		return
	}
	m.storage.updated = time.Now()
	m.storage.failed = v.err != nil
	if v.err == nil {
		m.storage.usage = v.usage
	}
	if v.linkErr == nil {
		m.storage.link = v.link
		m.storage.linkReady = true
	}
	if v.settingsErr == nil {
		m.pickFiles = v.settings.PickFilesEnabled()
		m.settingsLoaded = true
	}
}

func (m model) storageLine(w int) string {
	a, _, dim, _ := themes[m.theme].styles()
	s := m.storage.usage
	if s.MaxSpaceBytes <= 0 {
		if m.storage.failed {
			return dim.Render("Disk —")
		}
		return dim.Render("Disk …")
	}
	const gb = 1 << 30
	ratio := min(1., max(0., float64(s.UsedSpaceBytes)/float64(s.MaxSpaceBytes)))
	percent := int(math.Round(100 * ratio))
	pct := fmt.Sprintf("%d%%", percent)
	if m.storage.failed {
		pct += "*"
	}
	if percent >= 90 {
		a = color("#FF807F").Bold(true)
	} else if percent >= 70 {
		a = color("#EEC16A")
	}
	space := fmt.Sprintf("%.1f / %.0f GB", float64(s.UsedSpaceBytes)/gb, float64(s.MaxSpaceBytes)/gb)
	if len(space)+3+len(pct) > w {
		space = fmt.Sprintf("%.1f GB", float64(s.UsedSpaceBytes)/gb)
	}
	if len(space)+3+len(pct) > w {
		return a.Render(pct)
	}
	label := space + dim.Render(" · ") + a.Render(pct)
	if n := min(10, w-ansi.StringWidth(label)-2); n >= 6 {
		filled := int(math.Round(float64(n) * ratio))
		return a.Render(strings.Repeat("━", filled)) + dim.Render(strings.Repeat("┄", n-filled)) + "  " + label
	}
	return label
}

func formatResetDate(raw string) string {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return t.UTC().Format("2 Jan 2006")
}

func formatAllowance(b int64) string {
	const gb = 1 << 30
	if b >= gb {
		return fmt.Sprintf("%.1f GB", float64(b)/gb)
	}
	return size(b)
}

func (m model) directLinkLine(w int) string {
	if !m.storage.linkReady || w < 16 {
		return ""
	}
	a, _, dim, _ := themes[m.theme].styles()
	l := m.storage.link
	if !l.Allowed {
		text := "Direct links off"
		if len(text) <= w {
			return dim.Render(text)
		}
		return ""
	}
	if l.MaxBytes <= 0 {
		return ""
	}
	valStyle := a
	if l.RemainingBytes <= 0 {
		valStyle = color("#FF807F").Bold(true)
	} else if float64(l.UsedBytes+l.ReservedBytes)/float64(l.MaxBytes) >= 0.85 {
		valStyle = color("#EEC16A")
	}
	left := formatAllowance(l.RemainingBytes)
	reset := formatResetDate(l.ResetAt)
	if reset != "" {
		full := "Direct " + left + " left · resets " + reset
		if len(full) <= w {
			return dim.Render("Direct ") + valStyle.Render(left+" left") + dim.Render(" · resets "+reset)
		}
		med := "Direct " + left + " · " + reset
		if len(med) <= w {
			return dim.Render("Direct ") + valStyle.Render(left) + dim.Render(" · "+reset)
		}
	}
	short := "Direct " + left
	if len(short) <= w {
		return dim.Render("Direct ") + valStyle.Render(left)
	}
	return ""
}
