// Package testkit holds shared test helpers. Copy it into your project
// (for example internal/testkit) and import it from tests.
package testkit

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// Golden compares got with the artifact at testdata/e2e/<name>, relative to
// the test's package directory. Run with UPDATE_GOLDEN=1 (make e2e-update)
// to write the artifact instead. got must be deterministic: strip or
// normalize timestamps, random IDs and anything order-dependent first.
func Golden(t testing.TB, name string, got []byte) {
	t.Helper()
	if !filepath.IsLocal(name) {
		t.Fatalf("golden name %q must be a relative path inside testdata/e2e", name)
	}
	path := filepath.Join("testdata", "e2e", filepath.FromSlash(name))

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create golden dir: %v", err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("write golden file: %v", err)
		}
		t.Logf("updated %s", path)
		return
	}

	want, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing golden file %s: run make e2e-update to create it, then review it", path)
	}
	if err != nil {
		t.Fatalf("read golden file: %v", err)
	}
	if !bytes.Equal(want, got) {
		t.Errorf("%s differs from output.\n--- want\n%s\n--- got\n%s\nIf the change is intended, run make e2e-update and review the diff.", path, want, got)
	}
}

// GoldenJSON marshals v as indented JSON (map keys sorted) and compares it
// with the artifact at testdata/e2e/<name>.
func GoldenJSON(t testing.TB, name string, v any) {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshal golden JSON: %v", err)
	}
	Golden(t, name, append(b, '\n'))
}
