package tui

import (
	"testing"
	"torrentcheap-tui/internal/api"
)

func TestSearchSeparators(t *testing.T) {
	m := model{rows: []api.Row{{Name: "you.can.see.everything"}, {Name: "YOU_-Can See"}, {Name: "you cannot"}, {Name: "youcan"}, {Name: "can you"}}}
	for query, want := range map[string]int{"you can": 3, " YOU   can SEE ": 2, "you.can.see": 2, "you-can-see": 2, "you_can_see": 2, ".": 1, "": 5, "can you": 1} {
		m.filter = query
		if got := len(m.visible()); got != want {
			t.Errorf("%q: got %d, want %d", query, got, want)
		}
	}
}
