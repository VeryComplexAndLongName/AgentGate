package repository

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectCheck(t *testing.T) {
	g := checkout{path: t.TempDir()}
	state := func(want string) {
		t.Helper()
		if got := g.inspectProject().Project.State; got != want {
			t.Fatalf("expected %s, got %s", want, got)
		}
	}
	state("missing")
	root := filepath.Join(g.path, "openspec")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	state("invalid")
	for _, name := range []string{"specs", "changes/archive", "changes/test-change"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	state("ready")
	if changes := g.inspectProject().Project.Changes; len(changes) != 1 || changes[0] != "test-change" {
		t.Fatal(changes)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(g.path, "agent-harness.json")); err == nil {
		state("invalid")
	}
}
