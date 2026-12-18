package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"io"
	"net/http"
	"strings"
	"testing"
	"torrentcheap-tui/internal/api"
)

func TestPendingItems(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	done := false
	http.DefaultTransport = transport(func(req *http.Request) (*http.Response, error) {
		var data string
		switch req.URL.Path {
		case "/api/content/list-my-files-at":
			data = `{"files":[{"name":"folder","userFileHash":"dir","file":false,"progress":1,"downloadingStatus":"ACTIVE"},{"name":"file","userFileHash":"f","file":true,"progress":0.05653,"downloadingStatus":"IN_PROGRESS"}]}`
		case "/api/content/get-my-folders-download-status":
			data = `[{"userFileHash":"dir","fullyDownloaded":false}]`
			if done {
				data = strings.Replace(data, "false", "true", 1)
			}
		case "/api/content/get-my-files-progress":
			data = `[{"userFileHash":"f","progress":1,"downloadingStatus":"ACTIVE"}]`
		default:
			t.Fatalf("unexpected request %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"result":` + data + `}`))}, nil
	})
	rows, err := api.List("demo", 0, "")
	if err != nil || len(rows) != 2 {
		t.Fatal(err)
	}
	m := model{w: 90, h: 24, token: "demo", rows: rows}
	if strings.Count(m.View(), "In progress") != 1 || !strings.Contains(m.View(), "5.7%") || !strings.Contains(m.View(), "━┄") {
		t.Fatal(m.View())
	}
	for i, f := range rows {
		m.pos = i
		if _, err = api.DownloadLink("demo", f); err != api.ErrNotReady {
			t.Fatal(err)
		}
		for _, key := range []string{"c", "d"} {
			next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
			if cmd != nil || next.(model).busy {
				t.Fatal("link requested")
			}
		}
		for _, o := range m.options() {
			if o.key == "c" || o.key == "d" {
				t.Fatal(o)
			}
		}
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		t.Fatal("Enter generated link")
	}
	m.setFilter("file")
	done = true
	cmd := m.pollProgress()
	m = step(m, cmd())
	if !m.rows[0].Ready() || !m.visible()[0].Ready() || m.pollProgress() != nil {
		t.Fatal("did not finish")
	}
	m.pos = 0
	if _, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Fatal("link still disabled")
	}
}
