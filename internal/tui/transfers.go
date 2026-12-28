package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

func (m model) bodyHeight() int {
	height := m.h - m.tabRow() - 8
	if m.warning != "" {
		height--
	}
	return height
}
func (m model) cards() bool { return m.tab == 1 && m.scope != completed }
func (m model) pageSize() int {
	if m.cards() {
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
	status := strings.TrimSpace(strings.ToLower(strings.ReplaceAll(clean(f.TaskStatus), "_", " ")))
	if status == "" {
		status = "pending"
		if f.Failed {
			status = "failed"
		}
	}
	if r := []rune(status); len(r) > 0 {
		status = strings.ToUpper(string(r[0])) + string(r[1:])
	}
	p := min(1., max(0., f.Progress))
	barW := max(1, w-10)
	filled := int(p * float64(barW))
	bar := mint.Render(strings.Repeat("━", filled)) + muted.Render(strings.Repeat("┄", barW-filled))
	total := "—"
	if f.SizeInBytes > 0 {
		total = transferSize(f.SizeInBytes)
	}
	amount := transferSize(f.TotalDoneBytes) + " / " + total
	metrics := "↓ " + transferSize(f.DownloadSpeedBytes) + "/s    ETA: " + eta(f.ETASeconds)
	if f.TaskType == "DRIVE_UPLOAD" {
		metrics = "↑ " + transferSize(f.DownloadSpeedBytes) + "/s    ETA: " + eta(f.ETASeconds)
		if f.FilesTotal > 1 {
			metrics += fmt.Sprintf("    %d/%d files", f.FilesSaved, f.FilesTotal)
		}
		if f.DriveEmail != "" {
			metrics += "    → " + clean(f.DriveEmail)
		}
	}
	if f.Completed {
		metrics = "Completed • [x] Remove history entry"
		if f.TaskType == "DRIVE_UPLOAD" && f.DriveEmail != "" {
			metrics = "Saved to Drive (" + clean(f.DriveEmail) + ") • [x] Remove history entry"
		}
	} else if f.Failed {
		metrics = "Failed"
		if reason := strings.TrimSpace(clean(f.InactivatedReason)); reason != "" {
			metrics += " • " + reason
		}
	}
	return []string{name, "  " + iris.Render(fit(status, w-2-ansi.StringWidth(amount))) + amount, "  " + bar + mint.Render(fmt.Sprintf("  %5.1f%%", p*100)), "  " + muted.Render(ansi.Truncate(metrics, w-2, "…"))}
}
