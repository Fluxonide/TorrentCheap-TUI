package tui

import (
	"strings"
	"unicode"

	"torrentcheap-tui/internal/api"
)

func searchPhrase(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || r == '.' || r == '_' || unicode.Is(unicode.Pd, r)
	})
	return strings.Join(words, " ")
}

func (m model) visible() []api.Row {
	if m.matches != nil {
		return m.matches
	}
	query := strings.ToLower(strings.TrimSpace(m.filter))
	if query == "" && m.tab == 0 && m.orders[0].field == 0 {
		return m.rows
	}
	phrase := searchPhrase(query)
	matches := make([]api.Row, 0)
	for _, r := range m.rows {
		if m.tab == 1 && category(r) != m.scope {
			continue
		}
		name := strings.ToLower(r.Name)
		if strings.Contains(name, query) || (phrase != "" && strings.Contains(searchPhrase(name), phrase)) {
			matches = append(matches, r)
		}
	}
	m.orderRows(matches)
	return matches
}

func (m *model) updateFilter() {
	if m.mode == "Filter" && m.input.Value() != m.filter {
		m.setFilter(m.input.Value())
		m.pos, m.top = 0, 0
	}
}

// A list snapshot is immutable until the next load. Reuse the matches for
// cursor movement, mouse hit testing, and redraws between edits.
func (m *model) setFilter(value string) {
	m.filter = value
	m.matches = nil
	if strings.TrimSpace(value) != "" || m.tab == 1 || m.orders[0].field != 0 {
		m.matches = m.visible()
	}
}
