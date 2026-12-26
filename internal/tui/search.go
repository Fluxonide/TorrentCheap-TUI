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
	return m.matchRows()
}

// Derived keys are created only when needed and discarded on a new listing.
type rowIndex struct {
	names, phrases []string
	dates          []int64
}

func (m *model) matchRows() []api.Row {
	query := strings.ToLower(strings.TrimSpace(m.filter))
	var order sortOrder
	if m.tab == 0 {
		order = m.orders[0]
	}
	if query == "" && m.tab == 0 && order.field == 0 {
		return m.rows
	}
	if (query != "" || order.field != 0) && m.index.names == nil {
		m.index.names = make([]string, len(m.rows))
		for i := range m.rows {
			m.index.names[i] = strings.ToLower(m.rows[i].Name)
		}
	}
	phrase := searchPhrase(query)
	if phrase != "" && m.index.phrases == nil {
		m.index.phrases = make([]string, len(m.rows))
		for i, name := range m.index.names {
			m.index.phrases[i] = searchPhrase(name)
		}
	}
	ids := make([]int, 0, len(m.rows))
	for i := range m.rows {
		if m.tab == 1 && category(m.rows[i]) != m.scope {
			continue
		}
		if query == "" || strings.Contains(m.index.names[i], query) || (phrase != "" && strings.Contains(m.index.phrases[i], phrase)) {
			ids = append(ids, i)
		}
	}
	m.orderRows(ids, order)
	matches := make([]api.Row, len(ids))
	for i, id := range ids {
		matches[i] = m.rows[id]
	}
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
		m.matches = m.matchRows()
	}
}
