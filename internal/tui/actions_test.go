package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"io"
	"net/http"
	"strings"
	"testing"
	"torrentcheap-tui/internal/api"
)

func TestManagement(t *testing.T) {
	old, oldOpen := http.DefaultTransport, openBrowser
	defer func() { http.DefaultTransport = old; openBrowser = oldOpen }()
	opened := false
	openBrowser = func(link string) error { opened = link == "https://example.com/file"; return nil }
	for _, tc := range []struct {
		tab                    int
		key, input, path, body string
	}{
		{0, "x", "", "delete-user-files", `{"userFileHashes":["abc"]}`},
		{1, "x", "", "stop-task", `{"taskId":42}`},
		{1, "x", "", "delete-task-history", `{"taskIds":[42]}`},
		{0, "n", "Foo", "create-folder", `{"name":"Foo","parentUserFileHash":null}`},
		{0, "e", "Foo", "rename-user-file", `{"newName":"Foo","userFileHash":"abc"}`},
		{0, "a", "https://example.com/test", "accept-user-task", `{"link":"https://example.com/test"}`},
		{0, "d", "", "initiate-download", `{"selectedID":"abc"}`},
	} {
		called := false
		http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(r.Body)
			if !strings.HasSuffix(r.URL.Path, tc.path) || string(b) != tc.body {
				t.Fatalf("%s %s", r.URL.Path, b)
			}
			called = true
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"result":"https://example.com/file"}`))}, nil
		})
		m := model{w: 80, h: 24, tab: tc.tab, token: "demo", rows: []api.Row{{Completed: tc.path == "delete-task-history", File: true, DownloadingStatus: "ACTIVE", Progress: 1, UserFileHash: "abc", TaskID: []byte("42")}}}
		if tc.path == "delete-task-history" {
			m.scope = completed
		}
		press := func(s string) tea.Cmd {
			k := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
			if s == "enter" {
				k.Type = tea.KeyEnter
			}
			next, cmd := m.Update(k)
			m = next.(model)
			return cmd
		}
		press("o")
		cmd := press(tc.key)
		if tc.key == "x" {
			if cmd != nil || m.panel != "confirm" || press("enter") != nil {
				t.Fatal("missing confirmation")
			}
			if m.panel != "" {
				t.Fatal("Enter should cancel by default")
			}
			press("x")
			press("n")
			if m.panel != "" {
				t.Fatal("cancel")
			}
			press("x")
			m = step(m, tea.KeyRight)
			cmd = press("enter")
		}
		if tc.input != "" {
			m.input.SetValue(tc.input)
			cmd = press("enter")
		}
		if cmd == nil {
			t.Fatal(tc.path)
		}
		r := cmd().(reply)
		if !called || r.err != nil {
			t.Fatal(tc.path, r.err)
		}
	}
	if !opened {
		t.Fatal("browser download")
	}
}

func TestConfirmNavigation(t *testing.T) {
	m := navModel()
	m = step(m, "o")
	m = step(m, tea.KeyEnd)
	m = step(m, tea.KeyUp)
	m = step(m, tea.KeyEnter)
	for _, k := range []tea.KeyType{tea.KeyRight, tea.KeyLeft, tea.KeyDown, tea.KeyUp, tea.KeyTab, tea.KeyShiftTab} {
		want := 1 - m.choice
		next, cmd := m.Update(tea.KeyMsg{Type: k})
		m = next.(model)
		if m.choice != want || cmd != nil || m.panel != "confirm" {
			t.Fatalf("unexpected focus after %v", k)
		}
		label := []string{"▸ [Esc] Cancel", "▸ [y] Confirm"}[want]
		if !strings.Contains(m.View(), label) {
			t.Fatal(label)
		}
	}
	m = step(step(step(m, tea.KeyRight), tea.KeyEsc), "x")
	if m.choice != 0 || m.panel != "confirm" {
		t.Fatal("must reopen with Cancel selected")
	}
}

func TestRefreshAndActionConcurrency(t *testing.T) {
	m := model{w: 80, h: 24, token: "demo", rows: []api.Row{{Name: "File", File: true, DownloadingStatus: "ACTIVE", Progress: 1, UserFileHash: "abc"}}}
	m.load(false)
	m = step(m, "x")
	if m.panel != "confirm" {
		t.Fatal("expected confirm panel during refresh")
	}
	m = step(m, reply{generation: m.generation, loaded: true, rows: nil})
	if m.panel != "" {
		t.Fatal("confirm panel should close when selection disappears")
	}
	_ = m.actionDialog()

	// Rename queued during refresh when rows become empty must not panic.
	m = model{w: 80, h: 24, token: "demo", rows: []api.Row{{Name: "File", File: true, UserFileHash: "abc"}}}
	m.load(false)
	m = step(m, "e")
	m.input.SetValue("NewName")
	m = step(m, tea.KeyEnter)
	m = step(m, reply{generation: m.generation, loaded: true, rows: nil})
	if m.mode != "" || m.acting {
		t.Fatal("rename should abort cleanly when target disappears")
	}

	// Action + refresh in flight: busy stays true until both finish.
	m = model{w: 80, h: 24, token: "demo", rows: []api.Row{{Name: "File", File: true, DownloadingStatus: "ACTIVE", Progress: 1, UserFileHash: "abc"}}}
	m.load(false)
	m = step(m, "d")
	if !m.loading || !m.acting || !m.busy {
		t.Fatal("expected both loading and acting")
	}
	m = step(m, reply{note: "Download sent to browser"})
	if m.acting || !m.loading || !m.busy {
		t.Fatal("busy must remain true while list refresh is still in flight")
	}
	m = step(m, reply{generation: m.generation, loaded: true, rows: m.rows})
	if m.loading || m.busy {
		t.Fatal("busy should clear after both finish")
	}
}

func TestTransferCardEdgeCases(t *testing.T) {
	if lines := themes[0].transferCard(api.Row{Name: "Task", TaskStatus: "   "}, 8, false); len(lines) != 4 {
		t.Fatalf("unexpected narrow card: %#v", lines)
	}
	lines := themes[0].transferCard(api.Row{Name: "Task", TaskStatus: "   "}, 40, false)
	if len(lines) != 4 || !strings.Contains(lines[1], "Pending") {
		t.Fatalf("unexpected card: %#v", lines)
	}
	failedLines := themes[0].transferCard(api.Row{Name: "Bad", Failed: true, InactivatedReason: "Tracker timeout"}, 60, false)
	if !strings.Contains(failedLines[3], "Failed • Tracker timeout") {
		t.Fatalf("expected failure reason in card: %#v", failedLines)
	}
}

func TestUIUXImprovements(t *testing.T) {
	// Tasks heading includes cursor position.
	m := model{w: 80, h: 24, token: "demo", tab: 1, scope: failed, pos: 1}
	head := m.transferHeading(60, 3)
	if !strings.Contains(head, "Failed (3)") || !strings.Contains(head, "2 / 3") {
		t.Fatalf("unexpected heading: %q", head)
	}

	// Context-aware help dialog.
	m.tab = 0
	m.rows = []api.Row{{Name: "Ready.mkv", File: true, DownloadingStatus: "ACTIVE", Progress: 1}}
	m.pos = 0
	m.panel = "help"
	if v := m.View(); !strings.Contains(v, "[D] Drive") || !strings.Contains(v, "[S] S3") {
		t.Fatal("root files help missing Drive or S3 shortcut")
	}
	m.tab = 1
	m.scope = completed
	m.rows = []api.Row{{Name: "T1", Completed: true}}
	m.pos = 0
	if v := m.View(); strings.Contains(v, "[s] Sort by") || !strings.Contains(v, "Remove history entry") {
		t.Fatalf("unexpected tasks help: %s", v)
	}

	// Sign-in footer hints differ by step.
	login := model{w: 80, h: 24, mode: "Email"}
	if v := login.View(); strings.Contains(v, "[Esc] Back") || !strings.Contains(v, "[Enter] Next") {
		t.Fatalf("unexpected email hint: %s", v)
	}
	login.mode = "Password"
	if v := login.View(); !strings.Contains(v, "[Esc] Back") || !strings.Contains(v, "[Enter] Sign in") {
		t.Fatalf("unexpected password hint: %s", v)
	}

	// Lowercase 'f' opens Failed tasks; lowercase 'd'/'l' work in Account panel.
	fm := model{w: 80, h: 24, token: "demo"}
	fm = step(fm, "f")
	if fm.tab != 1 || fm.scope != failed {
		t.Fatalf("expected Failed tasks on lowercase f, got tab=%d scope=%d", fm.tab, fm.scope)
	}
	am := model{w: 80, h: 24, token: "demo", panel: "account"}
	am = step(am, "l")
	if am.panel != "logout" {
		t.Fatalf("expected logout panel on lowercase l in account, got %q", am.panel)
	}
}
