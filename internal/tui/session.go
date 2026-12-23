package tui

import (
	"torrentcheap-tui/internal/api"

	tea "github.com/charmbracelet/bubbletea"
)

// Only replay an operation after an explicit authentication rejection.
// A timeout may mean that a write already went through.
func (m model) withSession(run func(string) reply) tea.Cmd {
	session := api.Session{Email: m.email, Access: m.token, Refresh: m.refresh}
	return func() tea.Msg {
		result := run(session.Access)
		if result.err != api.ErrUnauthorized || session.Refresh == "" {
			return result
		}
		fresh, err := api.Renew(session)
		if err != nil {
			result.err = err
			return result
		}
		result = run(fresh.Access)
		// A rotated refresh token must survive even if the retry fails.
		result.auth = fresh
		return result
	}
}
