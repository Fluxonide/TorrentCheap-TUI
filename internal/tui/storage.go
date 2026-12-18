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
	updated         time.Time
	loading, failed bool
}
type storageResult struct {
	token string
	usage api.Storage
	err   error
}

func (m *model) refreshStorage(force bool) tea.Cmd {
	if m.token == "" || m.storage.loading || (!force && time.Since(m.storage.updated) < time.Minute) {
		return nil
	}
	m.storage.loading = true
	token := m.token
	return func() tea.Msg {
		usage, err := api.StorageUsage(token)
		return storageResult{token, usage, err}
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
