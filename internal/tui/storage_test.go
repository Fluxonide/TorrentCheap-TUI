package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"torrentcheap-tui/internal/api"
)

func TestStorageMeter(t *testing.T) {
	m := model{token: "test"}
	m.receiveStorage(storageResult{token: "test", usage: api.Storage{UsedSpaceBytes: 99965363814, MaxSpaceBytes: 100 << 30}})
	for _, w := range []int{42, 74, 120} {
		line := m.storageLine(w)
		if ansi.StringWidth(line) > w || !strings.Contains(ansi.Strip(line), "93.1 / 100 GB · 93%") {
			t.Fatal(line)
		}
	}
	if m.refreshStorage(false) != nil {
		t.Fatal("unnecessary refresh")
	}
}

func TestStorageAboveList(t *testing.T) {
	m := navModel()
	for _, m.w = range []int{48, 90} {
		for _, m.compact = range []bool{false, true} {
			view := ansi.Strip(m.View())
			if strings.Count(view, "Disk") != 1 || strings.Index(view, "Disk") > strings.Index(view, "Folder.00") {
				t.Fatal(view)
			}
		}
	}
}

func TestDirectLinkLine(t *testing.T) {
	m := navModel()
	m.receiveStorage(storageResult{
		token: "test",
		usage: api.Storage{MaxSpaceBytes: 100 << 30, UsedSpaceBytes: 50 << 30},
		link: api.LinkAllowance{
			Allowed:        true,
			MaxBytes:       100 << 30,
			RemainingBytes: 100 << 30,
			ResetAt:        "2027-01-01T00:00:00Z",
		},
	})
	if got := ansi.Strip(m.directLinkLine(60)); got != "Direct 100.0 GB left · resets 1 Jan 2027" {
		t.Fatalf("unexpected full line: %q", got)
	}
	if got := ansi.Strip(m.directLinkLine(30)); got != "Direct 100.0 GB · 1 Jan 2027" {
		t.Fatalf("unexpected medium line: %q", got)
	}
	if got := ansi.Strip(m.directLinkLine(20)); got != "Direct 100.0 GB" {
		t.Fatalf("unexpected short line: %q", got)
	}
	m.w = 90
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Direct 100.0 GB left · resets 1 Jan 2027") {
		t.Fatalf("expected direct link line in header: %s", view)
	}
}
