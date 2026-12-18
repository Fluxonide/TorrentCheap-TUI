package tui

import (
	"torrentcheap-tui/internal/api"

	"fmt"
	"strings"
)

func (m model) bodyHeight() int {
	if m.compact {
		return m.h - 10
	}
	return m.h - 12
}
func (m model) cards() bool { return m.tab == 1 && m.scope != completed }
func (m model) pageSize() int {
	if m.cards() {
		if m.hero() {
			return max(1, (m.bodyHeight()-3)/5)
		}
		return max(1, (m.bodyHeight()+1)/5)
	}
	return max(1, m.bodyHeight()-1)
}

func eta(s int64) string {
	switch {
	case s <= 0:
		return "—"
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %ds", s/60, s%60)
	default:
		return fmt.Sprintf("%dh %dm", s/3600, s/60%60)
	}
}

func transferSize(n int64) string { return strings.Replace(size(n), "iB", "B", 1) }
func (theme palette) transferCard(f api.Row, w int, selected bool) []string {
	mint, iris, muted, focus := theme.styles()
	name := fit("  "+f.Name, w)
	if selected {
		name = focus.Render(fit("▸ "+f.Name, w))
	}
	if f.Completed {
		f.Progress = 1
		f.TaskStatus = "Completed"
		f.TotalDoneBytes = f.SizeInBytes
	}
	status := strings.ToLower(strings.ReplaceAll(clean(f.TaskStatus), "_", " "))
	if status == "" {
		status = "pending"
		if f.Failed {
			status = "failed"
		}
	}
	r := []rune(status)
	status = strings.ToUpper(string(r[0])) + string(r[1:])
	p := min(1., max(0., f.Progress))
	filled := int(p * float64(w-10))
	bar := mint.Render(strings.Repeat("█", filled)) + muted.Render(strings.Repeat("░", w-10-filled))
	total := "—"
	if f.SizeInBytes > 0 {
		total = transferSize(f.SizeInBytes)
	}
	amount := transferSize(f.TotalDoneBytes) + " / " + total
	metrics := "↓ " + transferSize(f.DownloadSpeedBytes) + "/s    ETA: " + eta(f.ETASeconds)
	if f.Completed {
		metrics = "Completed • [x] Remove history entry"
	} else if f.Failed {
		metrics = "Failed"
	}
	return []string{" " + name, "   " + iris.Render(fit(status, w-2-len(amount))) + amount, "   " + bar + mint.Render(fmt.Sprintf("  %5.1f%%", p*100)), "   " + muted.Render(metrics)}
}
