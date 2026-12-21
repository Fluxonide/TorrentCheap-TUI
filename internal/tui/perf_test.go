package tui

import (
	"fmt"
	"testing"
	"torrentcheap-tui/internal/api"
)

func BenchmarkLibrary(b *testing.B) {
	m := benchmarkModel()
	for _, name := range []string{"Scroll", "Filter", "NameSort", "DateSort"} {
		b.Run(name, func(b *testing.B) {
			n := m
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				switch name {
				case "Scroll":
					n.move("down")
					if n.pos == len(n.rows)-1 {
						n.move("home")
					}
					_ = n.View()
				case "Filter":
					n.setFilter([]string{"travel photos 00", "travel photos 001"}[i%2])
				case "NameSort", "DateSort":
					field := 1
					if name == "DateSort" {
						field = 3
					}
					n.orders[0] = sortOrder{field, i%2 == 0}
					n.setFilter("")
				}
			}
		})
	}
}
func benchmarkModel() model {
	m := navModel()
	m.w, m.h = 120, 36
	m.cache = make(rowCache, m.h)
	m.rows = make([]api.Row, 5000)
	for i := range m.rows {
		j := i * 3011 % len(m.rows)
		m.rows[i] = api.Row{Name: fmt.Sprintf("Travel.Photos.%05d.Summer_Archive.zip", j), File: true, ModifiedDateTime: fmt.Sprintf("2026-05-%02d 12:00:00", j%28+1), SizeInBytes: int64(j) * 1000}
	}
	return m
}

func TestRowCacheMatchesFreshRender(t *testing.T) {
	m := benchmarkModel()
	check := func() {
		fresh := m
		fresh.cache = nil
		if m.View() != fresh.View() {
			t.Fatal("cached view is stale")
		}
	}
	check()
	m.move("down")
	check()
	m.rows[0].DownloadingStatus = "ACTIVE"
	m.rows[0].Progress = 0.5
	check()
	m.rows[0].Name = "New name"
	m.rows[0].SizeInBytes = 1 << 30
	check()
	m.w = 60
	check()
	m.theme = 2
	check()
	m.setFilter("Travel photos")
	check()
	m.orders[0] = sortOrder{field: 1}
	m.setFilter("")
	check()
}

func TestIndexRefresh(t *testing.T) {
	m := navModel()
	m.orders[0] = sortOrder{field: 3}
	m.setFilter("folder")
	m = step(m, reply{loaded: true, rows: []api.Row{
		{Name: "Folder.Z", ModifiedDateTime: "2026-02-01"},
		{Name: "Renamed"},
		{Name: "Folder.A", ModifiedDateTime: "2026-03-01"},
	}})
	if got := m.visible(); len(got) != 2 || got[0].Name != "Folder.Z" {
		t.Fatal("stale search or date index")
	}
}

func TestUnchangedProgressReusesRows(t *testing.T) {
	rows := []api.Row{{UserFileHash: "id", File: true, Progress: .2}}
	update := rows[0]
	changes := map[string]*api.Row{"id": &update}
	if &mergeProgress(rows, changes)[0] != &rows[0] {
		t.Fatal("copied unchanged rows")
	}
	update.Progress = .5
	got := mergeProgress(rows, changes)
	if got[0].Progress != .5 || rows[0].Progress != .2 {
		t.Fatal("progress snapshot mutated")
	}
}
