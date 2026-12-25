package tui

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
)

func TestIdleSubmission(t *testing.T) {
	// Don't touch the desktop keyring during simulated renewals.
	t.Setenv("PATH", t.TempDir())
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	for _, tc := range []struct {
		name                  string
		first, refresh, retry int
		wantCalls             int
		wantMode              string
	}{
		{"expired access", 401, 200, 200, 3, ""},
		{"forbidden expired token", 403, 200, 200, 3, ""},
		{"expired refresh", 401, 401, 0, 2, "Password"},
		{"retry rejected", 401, 200, 401, 3, "Password"},
		{"server busy", 503, 0, 0, 1, "Magnet"},
		{"connection lost", 0, 0, 0, 1, "Magnet"},
		{"refresh offline", 401, 0, 0, 2, "Magnet"},
		{"retry failed", 401, 200, 500, 3, "Magnet"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := navModel()
			m.refresh = "old-refresh"
			m.email = "test@example.invalid"
			const link = "https://example.invalid/file"
			calls := 0
			http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls > tc.wantCalls {
					t.Fatal("unexpected extra request")
				}
				body, _ := io.ReadAll(r.Body)
				response := `{"result":true}`
				code := tc.first
				if calls == 2 {
					if r.URL.Path != "/api/auth/refresh-token" || string(body) != `{"refresh":"old-refresh"}` {
						t.Fatal("incorrect refresh")
					}
					response = `{"result":{"access":"fresh","refresh":"rotated"}}`
					code = tc.refresh
				} else {
					token := "test"
					if calls == 3 {
						token = "fresh"
						code = tc.retry
					}
					if r.URL.Path != "/api/tasks/accept-user-task" || r.Header.Get("Authorization") != "Bearer "+token || string(body) != `{"link":"https://example.invalid/file"}` {
						t.Fatal("incorrect submission")
					}
				}
				if code == 0 {
					return nil, errors.New("offline")
				}
				return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(response))}, nil
			})
			m = step(step(m, "a"), link)
			next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			m = step(next.(model), cmd())
			if calls != tc.wantCalls || m.mode != tc.wantMode || m.busy {
				t.Fatalf("calls=%d mode=%q busy=%v", calls, m.mode, m.busy)
			}
			if m.mode == "Magnet" && m.input.Value() != link {
				t.Fatal("lost input")
			}
			if tc.refresh == 200 && m.mode != "Password" && (m.token != "fresh" || m.refresh != "rotated") {
				t.Fatal("lost renewed credentials")
			}
			if m.mode == "" && (!strings.Contains(m.toast.text, "Queued") || len(m.rows) == 0) {
				t.Fatalf("unexpected state: toast=%q rows=%d", m.toast.text, len(m.rows))
			}
			if m.mode == "" && m.toast.text == "" {
				t.Fatal("lost confirmation or file list")
			}
		})
	}
}

func TestUnauthorizedPreservesGenerationAndCompact(t *testing.T) {
	m := navModel()
	m.compact = true
	m.generation = 4
	m = step(m, reply{err: api.ErrUnauthorized})
	if m.mode != "Password" || !m.compact || m.generation <= 4 {
		t.Fatalf("mode=%q compact=%v generation=%d", m.mode, m.compact, m.generation)
	}
}
