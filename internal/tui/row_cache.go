package tui

import "torrentcheap-tui/internal/api"

// Keep only a screenful of rendered rows. Cache keys contain display values,
// not pointers into the full file list. Only the UI loop accesses this cache.
type rowCache []renderedRow
type renderedRow struct {
	key  rowKey
	line string
}
type rowKey struct {
	name, status                                string
	size                                        int64
	progress                                    float64
	width, theme                                int
	folder, ready, unknown, completed, selected bool
}

func (m model) cachedRow(i, width int, f *api.Row) (*renderedRow, rowKey) {
	if len(m.cache) == 0 {
		return nil, rowKey{}
	}
	return &m.cache[i%len(m.cache)], rowKey{
		name: f.Name, status: f.DownloadingStatus, size: f.SizeInBytes, progress: f.Progress,
		width: width, theme: m.theme, folder: m.tab == 0 && !f.File, ready: f.Ready(), unknown: f.Unknown(), completed: f.Completed, selected: i == m.pos,
	}
}
