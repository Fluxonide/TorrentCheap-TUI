package tui

import (
	"io"
	"net/http"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestPickFilesFlow(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	var submittedBody string
	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		switch {
		case strings.HasSuffix(r.URL.Path, "/api/tasks/get-meta-details"):
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"status":"SUCCESS","result":{"name":"Big Buck Bunny","totalSizeBytes":276445467,"correctedMagnet":"magnet:?xt=urn:btih:dd8255ecdc7ca55fb0bbf81323d87062db1f6d1c&dn=Big+Buck+Bunny","files":[{"path":"Big Buck Bunny/Big Buck Bunny.en.srt","sizeBytes":140},{"path":"Big Buck Bunny/Big Buck Bunny.mp4","sizeBytes":276134947},{"path":"Big Buck Bunny/poster.jpg","sizeBytes":310380}]}}`,
			))}, nil
		case strings.HasSuffix(r.URL.Path, "/api/tasks/accept-user-task"):
			submittedBody = string(b)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"SUCCESS","result":true}`))}, nil
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
			return nil, nil
		}
	})

	m := model{token: "demo", w: 80, h: 24, pickFiles: true, settingsLoaded: true}
	m.edit("Magnet")
	m.input.SetValue("magnet:?xt=urn:btih:dd8255ecdc7ca55fb0bbf81323d87062db1f6d1c")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)
	m = step(m, cmd())

	if m.panel != "pickfiles" || len(m.pick.meta.Files) != 3 {
		t.Fatalf("expected pickfiles panel with 3 files, got panel=%q files=%d", m.panel, len(m.pick.meta.Files))
	}

	// Verify dialog fits on both minimum (48x16) and standard (80x24) terminal sizes.
	for _, size := range [][2]int{{48, 16}, {80, 24}} {
		m.w, m.h = size[0], size[1]
		view := ansi.Strip(m.View())
		if l.Width(view) > m.w || l.Height(view) > m.h {
			t.Fatalf("pickfiles overflow at %dx%d:\n%s", m.w, m.h, view)
		}
		if !strings.Contains(view, "Big Buck Bunny.mp4") {
			t.Fatalf("expected stripped filename visible at %dx%d:\n%s", m.w, m.h, view)
		}
	}

	// Toggle all off -> Enter should warn and stay open.
	m = step(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	m = step(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.panel != "pickfiles" || m.toast.text != "Select at least one file" {
		t.Fatalf("expected empty-selection warning, got panel=%q toast=%q", m.panel, m.toast.text)
	}

	// Move to second file (Big Buck Bunny.mp4), select it, and submit.
	m = step(m, tea.KeyMsg{Type: tea.KeyDown})
	m = step(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)
	if m.panel != "" {
		t.Fatalf("expected panel closed on submit, got %q", m.panel)
	}
	m = step(m, cmd())
	if !strings.Contains(submittedBody, `"files":[{"path":"Big Buck Bunny/Big Buck Bunny.mp4","sizeBytes":276134947}]`) {
		t.Fatalf("unexpected accept-user-task payload: %s", submittedBody)
	}
}

func TestAccountTogglePickFiles(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "PUT" || !strings.HasSuffix(r.URL.Path, "/api/user-settings/settings") {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), `"selectFilesWhenDownloading":"Y"`) {
			t.Fatalf("unexpected PUT body: %s", b)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
			`{"status":"SUCCESS","result":{"selectFilesWhenDownloading":"Y"}}`,
		))}, nil
	})

	m := model{token: "demo", w: 80, h: 24, panel: "account", settingsLoaded: true, pickFiles: false}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	m = next.(model)
	m = step(m, cmd())
	if !m.pickFiles {
		t.Fatal("expected pickFiles enabled after toggle")
	}
}
