//go:build e2e

package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/e2e")

// golden compares got with the file testdata/e2e/<name>, or rewrites the
// file when the test is run with -update.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "e2e", name)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs from the golden file.\ngot:\n%s\nwant:\n%s", name, got, want)
	}
}

// TestE2ECliLifecycle takes one project through its life with base: set
// up on one version, edited by hand, upgraded to the next version, and
// trimmed. The artifacts are the full transcript and the final AGENTS.md.
func TestE2ECliLifecycle(t *testing.T) {
	p := newProject(t)
	p.write("AGENTS.md", "# My project\n\nNotes that belong to me.\n")

	var transcript strings.Builder
	step := func(modules fstest.MapFS, version string, args ...string) {
		code, out := p.run(modules, version, args...)
		fmt.Fprintf(&transcript, "$ base %s    (base %s)\n%s[exit %d]\n\n", strings.Join(args, " "), version, out, code)
	}

	step(fsV1, "v0.0.1", "init", "go")
	step(fsV1, "v0.0.1", "add", "ui")
	step(fsV1, "v0.0.1", "status")

	// The person edits one module by hand.
	p.write("AGENTS.md", strings.Replace(p.read("AGENTS.md"), "- No emoji.", "- No emoji.\n- My own rule.", 1))
	transcript.WriteString("(the person adds a rule to the ui module by hand)\n\n")

	step(fsV2, "v0.0.2", "status")
	step(fsV2, "v0.0.2", "diff")
	step(fsV2, "v0.0.2", "upgrade")
	step(fsV2, "v0.0.2", "add", "php", "cobol")
	step(fsV2, "v0.0.2", "add", "php")
	step(fsV2, "v0.0.2", "remove", "ui")
	step(fsV2, "v0.0.2", "remove", "--force", "ui")
	step(fsV2, "v0.0.2", "list")
	step(fsV2, "v0.0.2", "status")

	golden(t, "lifecycle.transcript.txt", transcript.String())
	golden(t, "lifecycle.AGENTS.md", p.read("AGENTS.md"))
}
