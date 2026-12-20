package tui

import (
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestLive(t *testing.T) {
	if os.Getenv("TC_TEST_PASSWORD") == "" {
		t.Skip()
	}
	token, e := api.Login(os.Getenv("TC_EMAIL"), os.Getenv("TC_TEST_PASSWORD"))
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 3; i++ {
		a, e := api.List(token.Access, i, "")
		if e != nil {
			t.Fatal(e)
		}
		t.Log(i, len(a))
		if i == 0 && len(a) > 0 && !a[0].File {
			if _, e = api.List(token.Access, 0, a[0].UserFileHash); e != nil {
				t.Fatal(e)
			}
		}
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestActions(t *testing.T) {
	oldOpen := openBrowser
	defer func() { openBrowser = oldOpen }()
	openBrowser = func(string) error { return nil }
	oldCopy := copyLink
	defer func() { copyLink = oldCopy }()
	copyLink = func(string) error { return nil }
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	for _, path := range []string{"initiate-download", "initiate-zip-download", "accept-user-task"} {
		called := false
		http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
			called = true
			if !strings.HasSuffix(r.URL.Path, path) || r.Header.Get("Authorization") != "Bearer demo" {
				t.Fatal("bad request")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"result":"https://example.com/file"}`))}, nil
		})
		m := model{token: "demo", w: 80, h: 24, rows: []api.Row{{File: path == "initiate-download", UserFileHash: "test", DownloadingStatus: "ACTIVE", Progress: 1, FullyDownloaded: new(true)}}}
		key := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")}
		if path == "initiate-zip-download" {
			key.Runes = []rune("d")
		}
		if path == "accept-user-task" {
			m.edit("Magnet")
			m.input.SetValue("magnet:?xt=urn:btih:demo")
			key = tea.KeyMsg{Type: tea.KeyEnter}
		}
		_, cmd := m.Update(key)
		if v := cmd().(reply); v.err != nil || !called {
			t.Fatal(v.err)
		}
	}
}

func TestView(t *testing.T) {
	for _, w := range []int{48, 80, 132} {
		m := model{token: "demo", w: w, h: 24, rows: []api.Row{{Name: strings.Repeat("界", 150) + "\x1b\n"}}}
		if lipgloss.Width(m.View()) > w || lipgloss.Height(m.View()) > 24 {
			t.Fatal(w)
		}
	}
}

func TestTransfers(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"result":{"activeTasks":[{"taskName":"Example","taskStatus":"DOWNLOADING","totalDoneBytes":1980000000,"totalSizeBytes":3513182401,"progress":56.4,"downloadSpeedBytes":389939,"etaSeconds":3900}],"failedTasks":[{}]}}`))}, nil
	})
	rows, err := api.List("demo", 1, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []int{48, 80, 132} {
		for h := 16; h <= 34; h++ {
			m := model{token: "demo", tab: 1, w: w, h: h, rows: rows}
			v := m.View()
			for _, part := range []string{"Active (1)", "Downloading", "1.8 GB / 3.3 GB", "56.4%", "↓ 380.8 KB/s", "ETA: 1h 5m", "━", "┄"} {
				if !strings.Contains(v, part) {
					t.Fatalf("missing %s in %s", part, v)
				}
			}
			if lipgloss.Width(v) > w || lipgloss.Height(v) > h {
				t.Fatal(w, h, v)
			}
		}
	}
}
