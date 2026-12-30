package api

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAddSourceMagnetVariants(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	for _, magnet := range []string{
		"magnet:?xt=urn:btih:0123456789abcdef",
		"magnet:?dn=Ubuntu&xt=urn:btih:0123456789abcdef",
		"MAGNET:?dn=Test&xt=urn:btih:0123456789abcdef",
	} {
		called := false
		http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(r.Body)
			if !strings.HasSuffix(r.URL.Path, "accept-user-task") || !strings.Contains(string(b), `"magnetURL"`) {
				t.Fatalf("unexpected request %s %s", r.URL.Path, b)
			}
			called = true
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"result":true}`))}, nil
		})
		if err := AddSource("tok", magnet); err != nil {
			t.Fatalf("%q: %v", magnet, err)
		}
		if !called {
			t.Fatalf("%q: request not sent", magnet)
		}
	}

	if err := AddSource("tok", "magnet:?dn=MissingHash"); err == nil {
		t.Fatal("expected error for magnet without xt=urn:")
	}
}

func TestTaskHistoryPaginationAndFields(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	pages := 0
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		pages++
		if pages == 1 {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"status":"SUCCESS","result":{"hasMoreCompleted":true,"completedTasks":[{"taskId":1,"taskName":"First","createdDate":"2026-01-01 10:00:00","inactivatedReason":"Tracker error"}]}}`,
			))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
			`{"status":"SUCCESS","result":{"hasMoreCompleted":false,"completedTasks":[{"taskId":2,"taskName":"Second"}]}}`,
		))}, nil
	})

	rows, err := List("tok", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if pages != 2 || len(rows) != 2 || rows[0].Name != "First" || rows[1].Name != "Second" {
		t.Fatalf("unexpected pagination result: pages=%d rows=%+v", pages, rows)
	}
	if rows[0].CreatedDateTime != "2026-01-01 10:00:00" || rows[0].InactivatedReason != "Tracker error" {
		t.Fatalf("unexpected mapped fields: %+v", rows[0])
	}
}

func TestGetEnvelopeError(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
			`{"status":"FAILED","appsErrorMessages":[{"errorMessage":"Rate limited"}]}`,
		))}, nil
	})
	if _, err := StorageUsage("tok"); err == nil || err.Error() != "Rate limited" {
		t.Fatalf("StorageUsage err = %v", err)
	}
	if _, err := DriveStatus("tok"); err == nil || err.Error() != "Rate limited" {
		t.Fatalf("DriveStatus err = %v", err)
	}
}

func TestGetSettingsAndTogglePickFiles(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch {
		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/api/user-settings/settings"):
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"status":"SUCCESS","result":{"selectFilesWhenDownloading":"Y"}}`,
			))}, nil
		case r.Method == "PUT" && strings.HasSuffix(r.URL.Path, "/api/user-settings/settings"):
			b, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(b), `"selectFilesWhenDownloading":"N"`) {
				t.Fatalf("unexpected PUT body: %s", b)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"status":"SUCCESS","result":{"selectFilesWhenDownloading":"N"}}`,
			))}, nil
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			return nil, nil
		}
	})

	s, err := GetSettings("tok")
	if err != nil || !s.PickFilesEnabled() {
		t.Fatalf("GetSettings = %+v, err = %v", s, err)
	}
	s, err = SetPickFilesBeforeDownloading("tok", false)
	if err != nil || s.PickFilesEnabled() {
		t.Fatalf("SetPickFilesBeforeDownloading = %+v, err = %v", s, err)
	}
}

func TestGetMetaDetailsAndAddMagnetFiles(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()

	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		switch {
		case strings.HasSuffix(r.URL.Path, "/api/tasks/get-meta-details"):
			if !strings.Contains(string(b), `"magnet":"magnet:?xt=urn:btih:abc"`) {
				t.Fatalf("unexpected meta body: %s", b)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"status":"SUCCESS","result":{"name":"Sample","totalSizeBytes":300,"correctedMagnet":"magnet:?xt=urn:btih:abc&dn=Sample","files":[{"path":"Sample/a.mkv","sizeBytes":200},{"path":"Sample/b.srt","sizeBytes":100}]}}`,
			))}, nil
		case strings.HasSuffix(r.URL.Path, "/api/tasks/accept-user-task"):
			if !strings.Contains(string(b), `"files":[{"path":"Sample/a.mkv","sizeBytes":200}]`) {
				t.Fatalf("unexpected accept body: %s", b)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"SUCCESS","result":true}`))}, nil
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
			return nil, nil
		}
	})

	meta, err := GetMetaDetails("tok", "magnet:?xt=urn:btih:abc")
	if err != nil || meta.Name != "Sample" || len(meta.Files) != 2 {
		t.Fatalf("GetMetaDetails = %+v, err = %v", meta, err)
	}
	if err := AddMagnetFiles("tok", meta.CorrectedMagnet, []MetaFile{meta.Files[0]}); err != nil {
		t.Fatalf("AddMagnetFiles err = %v", err)
	}
}
