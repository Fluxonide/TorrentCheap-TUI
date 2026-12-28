package update

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChannels(t *testing.T) {
	a := []Asset{{assetName(), "sha256:" + strings.Repeat("0", 64), 10}}
	releases := []Release{
		{"v2.0.0", true, false, a, ""},
		{"v1.2.0-rc.10", false, true, a, ""},
		{"v1.2.0-rc.2", false, true, a, ""},
		{"v1.1.0", false, false, a, ""},
	}
	for current, want := range map[string]string{"v1.0.0": "v1.1.0", "v1.1.0": "", "v1.2.0-rc.2": "v1.2.0-rc.10", "v1.2.0-rc.10": ""} {
		c, err := pick(current, releases)
		if err != nil || c.Tag != want {
			t.Errorf("%s got %s, %v", current, c.Tag, err)
		}
	}
	c, err := pick("v1.1.0-rc.1", releases[3:])
	if err != nil || c.Tag != "v1.1.0" {
		t.Fatal(c, err)
	}
	a[0].Digest = ""
	if _, err = pick("v1.0.0", releases); err == nil {
		t.Fatal("accepted missing checksum")
	}
	good := []Asset{{assetName(), "sha256:" + strings.Repeat("1", 64), 10}}
	mixed := []Release{
		{"v1.3.0", false, false, nil, ""},
		{"v1.2.0", false, false, good, ""},
	}
	if c, err = pick("v1.0.0", mixed); err != nil || c.Tag != "v1.2.0" {
		t.Fatalf("expected fallback to v1.2.0, got %+v, %v", c, err)
	}
}

func TestVerifiedReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "torrentcheap")
	if err := os.WriteFile(path, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	a := Asset{assetName(), fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("new"))), 3}
	for _, data := range []string{"ne", "bad", "new!", "new"} {
		err := replace(path, info, a, strings.NewReader(data))
		want := "old"
		if data == "new" {
			want = "new"
		}
		b, readErr := os.ReadFile(path)
		if (err == nil) != (data == "new") || readErr != nil || string(b) != want {
			t.Fatal(data, err, readErr, string(b))
		}
	}
}

func TestConsumeJustUpdated(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	recordJustUpdated("v1.0.0", "v1.1.0", "- Faster tab switching\n- New update banner")
	if got, _ := ConsumeJustUpdated("v1.0.0"); got != "" {
		t.Fatalf("unexpected match for old version: %q", got)
	}
	recordJustUpdated("v1.0.0", "v1.1.0", "- Faster tab switching\n- New update banner")
	from, notes := ConsumeJustUpdated("v1.1.0")
	if from != "v1.0.0" || !strings.Contains(notes, "Faster tab switching") {
		t.Fatalf("got (%q, %q), want (v1.0.0, notes)", from, notes)
	}
	if got, _ := ConsumeJustUpdated("v1.1.0"); got != "" {
		t.Fatalf("expected one-time consume, got %q", got)
	}
}
