// Package update discovers and verifies prebuilt TorrentCheap releases.
package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"time"

	"golang.org/x/mod/semver"
)

const repo = "Fluxonide/TorrentCheap-TUI"

var tagPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$`)
var digestPattern = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

type Release struct {
	Tag               string `json:"tag_name"`
	Draft, Prerelease bool
	Assets            []Asset
	Body              string `json:"body"`
}
type Asset struct {
	Name, Digest string
	Size         int64
}
type Candidate struct {
	Tag   string
	Notes string
	asset Asset
}

func valid(tag string) bool {
	return len(tag) <= 48 && tagPattern.MatchString(tag) && semver.IsValid(tag)
}
func assetName() string {
	name := "torrentcheap-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func validAsset(a Asset) bool {
	return a.Name == assetName() && digestPattern.MatchString(a.Digest) && a.Size > 0 && a.Size <= 128<<20
}

func pick(current string, releases []Release) (Candidate, error) {
	best := current
	var asset Asset
	var notes string
	sawNewer := false
	for _, r := range releases {
		if r.Draft || !valid(r.Tag) || r.Prerelease != (semver.Prerelease(r.Tag) != "") || semver.Compare(r.Tag, best) <= 0 {
			continue
		}
		if semver.Prerelease(current) == "" && r.Prerelease {
			continue
		}
		sawNewer = true
		for _, a := range r.Assets {
			if validAsset(a) {
				best = r.Tag
				asset = a
				notes = r.Body
				break
			}
		}
	}
	if best == current {
		if sawNewer {
			return Candidate{}, errors.New("No verified build for this platform")
		}
		return Candidate{}, nil
	}
	return Candidate{Tag: best, Notes: notes, asset: asset}, nil
}

func fetch(url string, timeout time.Duration) (io.ReadCloser, error) {
	client := http.Client{Timeout: timeout, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 6 {
			return errors.New("invalid release redirect")
		}
		return nil
	}}
	res, err := client.Get(url)
	if err != nil {
		return nil, errors.New("Cannot reach GitHub")
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("GitHub returned HTTP %d", res.StatusCode)
	}
	return res.Body, nil
}

func Check(current string) (Candidate, error) {
	if !valid(current) {
		return Candidate{}, errors.New("Updates require a versioned build")
	}
	body, err := fetch("https://api.github.com/repos/"+repo+"/releases?per_page=100", 12*time.Second)
	if err != nil {
		return Candidate{}, err
	}
	defer body.Close()
	var releases []Release
	if json.NewDecoder(io.LimitReader(body, 16<<20)).Decode(&releases) != nil {
		return Candidate{}, errors.New("Invalid release list")
	}
	return pick(current, releases)
}
