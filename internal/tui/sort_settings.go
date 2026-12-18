package tui

import (
	"os"
	"path/filepath"
	"strings"
)

var sortViews = [...]string{"files", "downloads", "history", "failed"}

func sortPath(i int) (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "torrentcheap-tui", "sort-"+sortViews[i]), nil
}

// Save the field name rather than its position so menu changes are safe.
func (m model) saveOrder() error {
	path, err := sortPath(m.sortIndex())
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	direction := "asc"
	if m.draft.desc {
		direction = "desc"
	}
	return os.WriteFile(path, []byte(m.sortOptions()[m.draft.field].label+"\t"+direction+"\n"), 0600)
}

func readOrders() (orders [len(sortViews)]sortOrder) {
	for i := range sortViews {
		path, err := sortPath(i)
		if err != nil {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		field, direction, ok := strings.Cut(strings.TrimSpace(string(data)), "\t")
		if !ok || (direction != "asc" && direction != "desc") {
			continue
		}
		view := model{}
		if i > 0 {
			view.tab = 1
			view.scope = transferFilter(i - 1)
		}
		for j, opt := range view.sortOptions() {
			if opt.label == field {
				orders[i] = sortOrder{field: j, desc: direction == "desc"}
				break
			}
		}
	}
	return orders
}
