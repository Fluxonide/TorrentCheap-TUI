package keyring

import (
	"context"
	"encoding/json"
	"os/exec"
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

func Save(s api.Session) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	_, err = keyring("store", string(b))
	return err
}

func Restore(email string) api.Session {
	var s api.Session
	b, err := keyring("lookup", "")
	if err != nil || json.Unmarshal(b, &s) != nil || email != "" && !strings.EqualFold(email, s.Email) {
		return api.Session{Email: email}
	}
	return s
}

func Clear() error { _, err := keyring("clear", ""); return err }
