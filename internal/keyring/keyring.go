package keyring

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"torrentcheap-tui/internal/api"
)

func keyring(action, data string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	args := []string{action}
	if action == "store" {
		args = append(args, "--label=TorrentCheap TUI session")
	}
	args = append(args, "application", "torrentcheap-tui")
	c := exec.CommandContext(ctx, "secret-tool", args...)
	c.Stdin = strings.NewReader(data)
	return c.Output()
}

func sessionPath() string {
	d, err := os.UserConfigDir()
	if err != nil || d == "" {
		return ""
	}
	return filepath.Join(d, "torrentcheap-tui", "session.json")
}

func saveSessionFile(b []byte) error {
	p := sessionPath()
	if p == "" {
		return errors.New("Config directory unavailable")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0600)
}

func removeSessionFile() error {
	p := sessionPath()
	if p == "" {
		return nil
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func validSession(b []byte, email string) (api.Session, bool) {
	var s api.Session
	if json.Unmarshal(b, &s) != nil || s.Access == "" {
		return api.Session{}, false
	}
	if email != "" && !strings.EqualFold(email, s.Email) {
		return api.Session{}, false
	}
	return s, true
}

func Save(s api.Session) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err = keyring("store", string(b)); err == nil {
		_ = removeSessionFile()
		return nil
	}
	return saveSessionFile(b)
}

func Restore(email string) api.Session {
	if b, err := keyring("lookup", ""); err == nil {
		if s, ok := validSession(b, email); ok {
			return s
		}
	}
	if p := sessionPath(); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			if s, ok := validSession(b, email); ok {
				return s
			}
		}
	}
	return api.Session{Email: email}
}

func Clear() error {
	fErr := removeSessionFile()
	if _, kErr := keyring("clear", ""); kErr != nil {
		// Only report a keyring error if a keyring entry is actually still readable.
		if _, lErr := keyring("lookup", ""); lErr == nil {
			return kErr
		}
	}
	return fErr
}
