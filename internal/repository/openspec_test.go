package repository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalAuthor(t *testing.T) {
	g := checkout{ctx: t.Context(), path: t.TempDir()}
	if _, err := g.git("init", "--quiet"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.git("config", "--local", "user.name", "Existing Author"); err != nil {
		t.Fatal(err)
	}
	if err := g.setAuthor(); err != nil {
		t.Fatal(err)
	}
	if err := g.setAuthor(); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"user.name": "Existing Author", "user.email": "agentgate@localhost"} {
		got, err := g.git("config", "--local", "--get-all", key)
		if err != nil || strings.TrimSpace(got) != want {
			t.Fatal(key, got, err)
		}
	}
}

func TestProjectCheck(t *testing.T) {
	g := checkout{ctx: t.Context(), path: t.TempDir()}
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
	if err := os.WriteFile(filepath.Join(root, "agent-harness.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	state("ready")
	if !g.inspectProject().Project.Harness {
		t.Fatal("Expected the OpenSpec harness")
	}
	if changes := g.inspectProject().Project.Changes; len(changes) != 1 || changes[0] != "test-change" {
		t.Fatal(changes)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(g.path, "agent-harness.json")); err == nil {
		state("invalid")
	}
}
