package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Releases is where base's releases are published. self-update is the
// only command that reads it, and the only one that uses the network.
const Releases = "https://github.com/treehousetim/agent-base/releases"

// maxDownload is far above the size of a release archive.
const maxDownload = 64 << 20

func binaryName() string {
	if runtime.GOOS == "windows" {
		return "base.exe"
	}
	return "base"
}

func installLine() string {
	if runtime.GOOS == "windows" {
		return "irm " + Releases + "/latest/download/install.ps1 | iex"
	}
	return `/bin/sh -c "$(curl -fsSL ` + Releases + `/latest/download/install.sh)"`
}

// selfUpdate replaces the running binary with the latest release's, after
// checking the download against the release's checksums. Any failure
// leaves the installed file as it was.
func (a *App) selfUpdate() error {
	if a.Releases == "" || a.Exe == "" {
		return errors.New("self-update isn't available in this build")
	}
	if _, ok := parseVersion(a.Version); !ok {
		return fmt.Errorf("this build (%s) isn't a release, so it can't update itself. Install a release with:\n  %s", a.Version, installLine())
	}
	latest, err := latestRelease(a.Releases + "/latest")
	if err != nil {
		return err
	}
	if !newer(latest, a.Version) {
		fmt.Fprintf(a.Out, "base %s is the latest release.\n", a.Version)
		return nil
	}

	ext := "tar.gz"
	if runtime.GOOS == "windows" {
		ext = "zip"
	}
	name := fmt.Sprintf("agent-base_%s_%s_%s.%s", strings.TrimPrefix(latest, "v"), runtime.GOOS, runtime.GOARCH, ext)
	from := a.Releases + "/download/" + latest + "/"
	sums, err := fetch(from + "checksums.txt")
	if err != nil {
		return err
	}
	archive, err := fetch(from + name)
	if err != nil {
		return err
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == name {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("%s isn't listed in the checksums of %s", name, latest)
	}
	if got := sha256.Sum256(archive); hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("the checksum of %s doesn't match. Nothing was installed", name)
	}
	binary, err := extract(archive, binaryName())
	if err != nil {
		return err
	}
	if err := replaceFile(a.Exe, binary); err != nil {
		return fmt.Errorf("couldn't replace %s: %w. Install it again with:\n  %s", a.Exe, err, installLine())
	}
	fmt.Fprintf(a.Out, "Updated base from %s to %s at %s.\nRun \"base upgrade\" in a project to bring its modules up to date.\n", a.Version, latest, a.Exe)
	return nil
}

var client = &http.Client{Timeout: 60 * time.Second}

// latestRelease reads the version from where url redirects to: the page
// of the newest release, whose address ends in its tag.
func latestRelease(url string) (string, error) {
	noFollow := &http.Client{
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := noFollow.Head(url)
	if err != nil {
		return "", fmt.Errorf("couldn't reach %s: %w", url, err)
	}
	resp.Body.Close()
	version := path.Base(resp.Header.Get("Location"))
	if _, ok := parseVersion(version); !ok {
		return "", fmt.Errorf("couldn't find the latest release at %s", url)
	}
	return version, nil
}

func fetch(url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("couldn't download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("couldn't download %s: %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, fmt.Errorf("couldn't download %s: %w", url, err)
	}
	if len(b) > maxDownload {
		return nil, fmt.Errorf("%s is larger than a release should be", url)
	}
	return b, nil
}

// extract returns the file called name from a .zip or .tar.gz archive.
func extract(archive []byte, name string) ([]byte, error) {
	var found []byte
	if zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive))); err == nil {
		for _, f := range zr.File {
			if path.Base(f.Name) != name || f.FileInfo().IsDir() {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			found, err = io.ReadAll(io.LimitReader(rc, maxDownload))
			rc.Close()
			if err != nil {
				return nil, err
			}
		}
	} else {
		gz, err := gzip.NewReader(bytes.NewReader(archive))
		if err != nil {
			return nil, fmt.Errorf("the release archive can't be read: %w", err)
		}
		tr := tar.NewReader(gz)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("the release archive can't be read: %w", err)
			}
			if h.Typeflag != tar.TypeReg || path.Base(h.Name) != name {
				continue
			}
			if found, err = io.ReadAll(io.LimitReader(tr, maxDownload)); err != nil {
				return nil, err
			}
		}
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("the release archive holds no %s", name)
	}
	return found, nil
}

// replaceFile writes content beside target and renames it into place, so
// target is always either the old file or the whole new one.
func replaceFile(target string, content []byte) error {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".base-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return os.Rename(tmp.Name(), target)
	}
	// Windows won't replace a running program, but it will rename one.
	old := target + ".old"
	os.Remove(old)
	if err := os.Rename(target, old); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		os.Rename(old, target)
		return err
	}
	return nil
}
