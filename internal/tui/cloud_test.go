package tui

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestSaveToS3Flow(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/api/s3/connections":
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"status":"SUCCESS","result":{"available":true,"storages":[{"id":7,"name":"Backblaze","bucket":"my-bucket","status":"ACTIVE"}]}}`,
			))}, nil
		case "/api/s3/saves/preview":
			if !strings.Contains(string(b), `"connectionId":7`) {
				t.Fatalf("unexpected s3 preview body: %s", b)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"status":"SUCCESS","result":{"files":2,"bytes":2048,"slotsUsed":0,"slotsMax":2}}`,
			))}, nil
		case "/api/s3/saves":
			if !strings.Contains(string(b), `"connectionId":7`) {
				t.Fatalf("unexpected s3 save body: %s", b)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"status":"SUCCESS","result":{"taskId":"task-7","files":2}}`,
			))}, nil
		default:
			t.Fatalf("unexpected request: %s %s", r.URL.Path)
			return nil, nil
		}
	})

	m := model{
		w: 80, h: 24, token: "demo",
		rows: []api.Row{{Name: "Album", UserFileHash: "hash1", File: false, FullyDownloaded: new(true)}},
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("S")})
	m = next.(model)
	m = step(m, cmd())
	if m.panel != "drive" || !m.drive.isS3 {
		t.Fatalf("expected S3 save dialog, got panel=%q isS3=%v", m.panel, m.drive.isS3)
	}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Save to S3 storage") || !strings.Contains(view, "Backblaze (my-bucket)") {
		t.Fatalf("unexpected S3 dialog view:\n%s", view)
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	m = next.(model)
	m = step(m, cmd())
	if m.panel != "" || !strings.Contains(m.toast.text, "Saved to S3 (2 files)") {
		t.Fatalf("expected S3 saved toast, got panel=%q toast=%q", m.panel, m.toast.text)
	}
