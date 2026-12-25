package keyring

import (
	"os"
	"path/filepath"
	"testing"
	"torrentcheap-tui/internal/api"
)

func TestFallbackSessionStorage(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("PATH", t.TempDir())

	want := api.Session{Email: "user@example.com", Access: "acc", Refresh: "ref"}
	if err := Save(want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	p := filepath.Join(cfg, "torrentcheap-tui", "session.json")
	info, err := os.Stat(p)
	if err != nil {
		t.Fatalf("missing session file: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("mode = %o, want 0600", info.Mode().Perm())
	}

	if got := Restore(""); got != want {
		t.Fatalf("Restore(\"\") = %+v, want %+v", got, want)
	}
	if got := Restore("USER@example.com"); got != want {
		t.Fatalf("Restore(case-insensitive) = %+v, want %+v", got, want)
	}
	if got := Restore("other@example.com"); got != (api.Session{Email: "other@example.com"}) {
		t.Fatalf("Restore(mismatch) = %+v", got)
	}

	if err := Clear(); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("expected session file removed, got err=%v", err)
	}
	if got := Restore(""); got != (api.Session{}) {
		t.Fatalf("Restore after Clear = %+v", got)
	}
}
