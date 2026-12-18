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
	query := strings.ToLower(strings.TrimSpace(m.filter))
	if query == "" {
		return m.rows
	}
	phrase := searchPhrase(query)
	var matches []api.Row
	for _, r := range m.rows {
		name := strings.ToLower(r.Name)
		if strings.Contains(name, query) || (phrase != "" && strings.Contains(searchPhrase(name), phrase)) {
			matches = append(matches, r)
		}
	}
	return matches
}
