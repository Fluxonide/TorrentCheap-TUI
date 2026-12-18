package update

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"golang.org/x/mod/semver"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func (c Candidate) Install(current string) error {
	if !valid(current) || !valid(c.Tag) || semver.Compare(c.Tag, current) <= 0 || c.asset.Name != assetName() || !digestPattern.MatchString(c.asset.Digest) {
		return errors.New("Invalid update")
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	body, err := fetch("https://github.com/"+repo+"/releases/download/"+c.Tag+"/"+c.asset.Name, 3*time.Minute)
	if err != nil {
		return err
	}
	defer body.Close()
	return replace(path, info, c.asset, body)
}

// Stage on the same filesystem. A failed or partial download never replaces the executable.
func replace(path string, original os.FileInfo, a Asset, src io.Reader) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".torrentcheap-update-*")
	if err != nil {
		return errors.New("Cannot write to install directory")
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(src, a.Size+1))
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil || n != a.Size {
		return errors.New("Incomplete update download")
	}
	if fmt.Sprintf("sha256:%x", h.Sum(nil)) != a.Digest {
		return errors.New("Update checksum mismatch")
	}
	if err = os.Chmod(tmp, original.Mode().Perm()); err != nil {
		return err
	}
	now, err := os.Stat(path)
	if err != nil || !os.SameFile(original, now) {
		return errors.New("Installation changed. Restart and retry")
	}
	if runtime.GOOS != "windows" {
		return os.Rename(tmp, path)
	}
	// Windows keeps the running executable locked. Move it aside first.
	backup := tmp + ".previous"
	if err = os.Rename(path, backup); err != nil {
		return err
	}
	if err = os.Rename(tmp, path); err != nil {
		return errors.Join(err, os.Rename(backup, path))
	}
	return nil
}
