package tui

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"torrentcheap-tui/internal/api"
)

func changed(r api.Row) int64 {
	for _, value := range []string{r.ModifiedDateTime, r.CreatedDateTime} {
		if value == "" {
			continue
		}
		if len(value) == 19 && value[10] == ' ' {
			if t, err := time.Parse("2006-01-02 15:04:05", value); err == nil {
				return t.UnixNano()
			}
		}
		value = strings.Replace(value, " ", "T", 1)
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02"} {
			if t, err := time.Parse(layout, value); err == nil {
				return t.UnixNano()
			}
		}
	}
	return 0
}

// Sort indexes so comparisons and swaps don't copy entire file records.
func (m *model) orderRows(ids []int, order sortOrder) {
	if order.field == 0 || len(ids) < 2 {
		return
	}
	if m.tab == 0 && order.field == 3 && m.index.dates == nil {
		m.index.dates = make([]int64, len(m.rows))
		for i := range m.rows {
			m.index.dates[i] = changed(m.rows[i])
		}
	}
	slices.SortFunc(ids, func(i, j int) int {
		a, b := &m.rows[i], &m.rows[j]
		v := 0
		switch order.field {
		case 1:
			v = strings.Compare(m.index.names[i], m.index.names[j])
		case 2:
			v = cmp.Compare(a.SizeInBytes, b.SizeInBytes)
		case 3:
			if m.tab == 0 {
				v = cmp.Compare(m.index.dates[i], m.index.dates[j])
			} else {
				v = cmp.Compare(a.Progress, b.Progress)
			}
		case 4:
			if m.tab == 1 {
				v = cmp.Compare(a.DownloadSpeedBytes, b.DownloadSpeedBytes)
			} else if a.File != b.File {
				if a.File {
					v = 1
				} else {
					v = -1
				}
			}
		}
		if order.desc {
			v = -v
		}
		if v == 0 {
			v = strings.Compare(m.index.names[i], m.index.names[j])
		}
		if v == 0 {
			return cmp.Compare(i, j)
		}
		return v
	})
}
