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
