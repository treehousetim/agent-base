package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// release is a fake releases site holding one version.
type release struct {
	version string // "" means there is no latest release
	binary  []byte
	sums    string // "" means the right checksum; otherwise served as given
	noSums  bool
	noBin   bool // the archive holds some other file
	hits    []string
}

func archiveName(version string) string {
	ext := "tar.gz"
	if runtime.GOOS == "windows" {
		ext = "zip"
	}
	return fmt.Sprintf("agent-base_%s_%s_%s.%s", strings.TrimPrefix(version, "v"), runtime.GOOS, runtime.GOARCH, ext)
}

func (r *release) archive(t *testing.T) []byte {
	t.Helper()
	name := binaryName()
	if r.noBin {
		name = "README.md"
	}
	var buf bytes.Buffer
	if runtime.GOOS == "windows" {
		zw := zip.NewWriter(&buf)
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(r.binary)
		zw.Close()
		return buf.Bytes()
	}
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(r.binary))})
	tw.Write(r.binary)
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func (r *release) serve(t *testing.T) string {
	t.Helper()
	archive := r.archive(t)
	sum := sha256.Sum256(archive)
	sums := hex.EncodeToString(sum[:]) + "  " + archiveName(r.version) + "\n"
	if r.sums != "" {
		sums = r.sums
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.hits = append(r.hits, req.URL.Path)
		switch req.URL.Path {
		case "/latest":
			if r.version == "" {
				http.NotFound(w, req)
				return
			}
			http.Redirect(w, req, "/tag/"+r.version, http.StatusFound)
		case "/download/" + r.version + "/checksums.txt":
			if r.noSums {
				http.NotFound(w, req)
				return
			}
			w.Write([]byte(sums))
		case "/download/" + r.version + "/" + archiveName(r.version):
			w.Write(archive)
		default:
			http.NotFound(w, req)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// installed puts a fake base binary in a new folder and returns its path.
func installed(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), binaryName())
	if err := os.WriteFile(exe, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

func selfUpdate(t *testing.T, version, releases, exe string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	app := &App{Modules: fsV1, Version: version, Dir: t.TempDir(), Out: &out, Err: &out, Releases: releases, Exe: exe}
	return app.Run([]string{"self-update"}), out.String()
}

func mustBe(t *testing.T, exe, want string) {
	t.Helper()
	got, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("installed file is %q, want %q", got, want)
	}
	entries, _ := os.ReadDir(filepath.Dir(exe))
	for _, e := range entries {
		if e.Name() != filepath.Base(exe) && !strings.HasSuffix(e.Name(), ".old") {
			t.Errorf("leftover file %s", e.Name())
		}
	}
}

func TestSelfUpdateReplacesTheBinary(t *testing.T) {
	r := &release{version: "v0.0.2", binary: []byte("new binary")}
	exe := installed(t)
	code, out := selfUpdate(t, "v0.0.1", r.serve(t), exe)
	if code != 0 || !strings.Contains(out, "v0.0.1") || !strings.Contains(out, "v0.0.2") {
		t.Errorf("exit %d\n%s", code, out)
	}
	mustBe(t, exe, "new binary")
	if info, _ := os.Stat(exe); runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		t.Errorf("not executable: %v", info.Mode())
	}
}

func TestSelfUpdateWhenAlreadyLatest(t *testing.T) {
	for _, current := range []string{"v0.0.2", "v0.0.3"} {
		r := &release{version: "v0.0.2", binary: []byte("new binary")}
		exe := installed(t)
		code, out := selfUpdate(t, current, r.serve(t), exe)
		if code != 0 || !strings.Contains(out, "latest") {
			t.Errorf("%s: exit %d\n%s", current, code, out)
		}
		mustBe(t, exe, "old binary")
		if len(r.hits) != 1 {
			t.Errorf("%s: downloaded anyway: %v", current, r.hits)
		}
	}
}

func TestSelfUpdateFailuresLeaveTheBinaryAlone(t *testing.T) {
	wrong := strings.Repeat("0", 64) + "  " + archiveName("v0.0.2") + "\n"
	other := strings.Repeat("0", 64) + "  some-other-file.tar.gz\n"
	cases := map[string]*release{
		"wrong checksum":       {version: "v0.0.2", binary: []byte("new"), sums: wrong},
		"archive not in sums":  {version: "v0.0.2", binary: []byte("new"), sums: other},
		"no checksums file":    {version: "v0.0.2", binary: []byte("new"), noSums: true},
		"archive without base": {version: "v0.0.2", binary: []byte("new"), noBin: true},
		"no latest release":    {},
		"empty binary":         {version: "v0.0.2", binary: nil},
	}
	for name, r := range cases {
		exe := installed(t)
		code, out := selfUpdate(t, "v0.0.1", r.serve(t), exe)
		if code != 1 || !strings.HasPrefix(out, "base: ") {
			t.Errorf("%s: exit %d\n%s", name, code, out)
		}
		mustBe(t, exe, "old binary")
	}

	exe := installed(t)
	if code, _ := selfUpdate(t, "v0.0.1", "http://127.0.0.1:1", exe); code != 1 {
		t.Errorf("unreachable: exit %d", code)
	}
	mustBe(t, exe, "old binary")
}

func TestSelfUpdateRefusesABuildThatIsNotARelease(t *testing.T) {
	r := &release{version: "v0.0.2", binary: []byte("new binary")}
	exe := installed(t)
	code, out := selfUpdate(t, "dev", r.serve(t), exe)
	if code != 1 || !strings.Contains(out, "install.") {
		t.Errorf("exit %d\n%s", code, out)
	}
	mustBe(t, exe, "old binary")
	if len(r.hits) != 0 {
		t.Errorf("used the network: %v", r.hits)
	}
}

func TestSelfUpdateInAFolderItCannotWrite(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs a folder the test can't write to")
	}
	r := &release{version: "v0.0.2", binary: []byte("new binary")}
	exe := installed(t)
	dir := filepath.Dir(exe)
	os.Chmod(dir, 0o555)
	defer os.Chmod(dir, 0o755)
	code, out := selfUpdate(t, "v0.0.1", r.serve(t), exe)
	if code != 1 || !strings.Contains(out, "install.sh") {
		t.Errorf("exit %d\n%s", code, out)
	}
	mustBe(t, exe, "old binary")
}

func TestOnlySelfUpdateUsesTheNetwork(t *testing.T) {
	r := &release{version: "v0.0.2", binary: []byte("new binary")}
	url := r.serve(t)
	exe := installed(t)
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "go"}, {"add", "ui"}, {"list"}, {"status"}, {"diff"}, {"upgrade"}, {"remove", "ui"}, {"start"}, {"version"}, {"help"}} {
		var out bytes.Buffer
		app := &App{Modules: fsV1, Version: "v0.0.1", Dir: dir, Out: &out, Err: &out, Releases: url, Exe: exe}
		app.Run(args)
	}
	if len(r.hits) != 0 {
		t.Errorf("a command other than self-update used the network: %v", r.hits)
	}
	mustBe(t, exe, "old binary")
}
