package tui

import (
	"io"
	"net/http"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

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
