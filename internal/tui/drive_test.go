package tui

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSaveToGoogleDriveFlow(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })

	var calls []string
	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+string(body))
		switch r.URL.Path {
		case "/api/drive/connections":
			return &http.Response{
				StatusCode: 200,
				Body: io.NopCloser(strings.NewReader(
					`{"status":"SUCCESS","result":{"available":true,"connections":[{"id":51,"email":"demo@gmail.com","status":"ACTIVE","destination":"TorrentCheap"}]}}`,
				)),
			}, nil
		case "/api/drive/saves/preview":
			return &http.Response{
				StatusCode: 200,
				Body: io.NopCloser(strings.NewReader(
					`{"status":"SUCCESS","result":{"files":2,"bytes":796381053,"driveFree":5442587886001,"slotsUsed":1,"slotsMax":2}}`,
				)),
			}, nil
		case "/api/drive/saves":
			return &http.Response{
				StatusCode: 200,
				Body: io.NopCloser(strings.NewReader(
					`{"status":"SUCCESS","result":{"taskId":"task-123","files":2}}`,
				)),
			}, nil
		case "/api/content/list-my-files-at":
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader(`{"status":"SUCCESS","result":{"files":[]}}`)),
			}, nil
		}
		t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		return nil, nil
	})

	m := navModel()
	ready := true
	m.rows[0].FullyDownloaded = &ready
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("D")})
	m = step(next.(model), cmd())
	if m.panel != "drive" || m.drive.conn.ID != 51 || m.drive.preview.Files != 2 {
		t.Fatalf("expected drive dialog, got panel=%q drive=%+v", m.panel, m.drive)
	}
	view := m.View()
	if !strings.Contains(view, "Save to Google Drive") || !strings.Contains(view, "demo@gmail.com") || !strings.Contains(view, "1 / 2 used") {
		t.Fatalf("unexpected drive dialog view:\n%s", view)
	}

	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	m = step(next.(model), cmd())
	if m.panel != "" || !strings.Contains(m.toast.text, "Saved to Drive (2 files)") {
		t.Fatalf("unexpected state after save: panel=%q toast=%q", m.panel, m.toast.text)
	}
	if len(calls) != 3 || !strings.Contains(calls[2], `"connectionId":51`) || !strings.Contains(calls[2], `"fileIds":["`) {
		t.Fatalf("unexpected API calls: %#v", calls)
	}
}

func TestSaveToGoogleDriveNoConnection(t *testing.T) {
	original := http.DefaultTransport
	origBrowser := openBrowser
	t.Cleanup(func() {
		http.DefaultTransport = original
		openBrowser = origBrowser
	})

	connected := false
	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/api/drive/connections":
			if !connected {
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`{"status":"SUCCESS","result":{"available":true,"connections":[]}}`)),
				}, nil
			}
			return &http.Response{
				StatusCode: 200,
				Body: io.NopCloser(strings.NewReader(
					`{"status":"SUCCESS","result":{"available":true,"connections":[{"id":51,"email":"demo@gmail.com","status":"ACTIVE","destination":"TorrentCheap"}]}}`,
				)),
			}, nil
		case "/api/drive/saves/preview":
			return &http.Response{
				StatusCode: 200,
				Body: io.NopCloser(strings.NewReader(
					`{"status":"SUCCESS","result":{"files":1,"bytes":1024,"driveFree":5000,"slotsUsed":0,"slotsMax":2}}`,
				)),
			}, nil
		}
		t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		return nil, nil
	})

	opened := ""
	openBrowser = func(link string) error {
		opened = link
		return nil
	}

	m := navModel()
	ready := true
	m.rows[0].FullyDownloaded = &ready
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("D")})
	m = step(next.(model), cmd())
	if m.panel != "drive" || !m.drive.needsConnect || !strings.Contains(m.View(), "Connect Google Drive") {
		t.Fatalf("expected connect drive dialog, got panel=%q drive=%+v", m.panel, m.drive)
	}

	m = step(m, "o")
	if opened != driveSettingsURL {
		t.Fatalf("expected browser opened to %q, got %q", driveSettingsURL, opened)
	}

	connected = true
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	m = step(next.(model), cmd())
	if m.panel != "drive" || m.drive.needsConnect || m.drive.conn.ID != 51 {
		t.Fatalf("expected drive save dialog after re-check, got panel=%q drive=%+v", m.panel, m.drive)
	}
}

func TestSaveToGoogleDriveRequiresReady(t *testing.T) {
	m := navModel()
	m.rows[0].DownloadingStatus = "DOWNLOADING"
	m.rows[0].Progress = 0.5
	m = step(m, "D")
	if m.busy || m.toast.text != notReadyNote {
		t.Fatalf("expected notReadyNote, got busy=%v toast=%q", m.busy, m.toast.text)
	}
}

func TestDriveUploadTaskCard(t *testing.T) {
	card := themes[0].transferCard(api.Row{
		Name:               "ubuntu-26.04.1-desktop-amd64.iso",
		TaskType:           "DRIVE_UPLOAD",
		TaskStatus:         "UPLOADING",
		SizeInBytes:        1024 * 1024 * 100,
		TotalDoneBytes:     1024 * 1024 * 50,
		Progress:           0.5,
		DownloadSpeedBytes: 1024 * 1024 * 12,
		ETASeconds:         4,
		FilesSaved:         1,
		FilesTotal:         2,
		DriveEmail:         "demo@gmail.com",
	}, 90, false)
	joined := strings.Join(card, "\n")
	if !strings.Contains(joined, "↑ 12.0 MB/s") || !strings.Contains(joined, "1/2 files") || !strings.Contains(joined, "demo@gmail.com") {
		t.Fatalf("unexpected drive upload card:\n%s", joined)
	}
}
