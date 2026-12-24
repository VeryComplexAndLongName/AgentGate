package repository

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanRejectsStaleRevision(t *testing.T) {
	state := Result{Branch: "main", Head: "actual", Project: &ProjectCheck{State: "ready", Author: "Test <test@localhost>", Changes: []string{"test-plan"}}}
	op := Operation{Confirm: true, Branch: "main", Head: "stale", Change: "test-plan", Agent: "codex"}
	got := PreviewPlan(t.Context(), op, state, func(context.Context, string) (string, error) { t.Fatal("Unexpected provider call"); return "", nil })
	if !strings.Contains(got.Error, "revision") {
		t.Fatal(got)
	}
}

func TestPlanContext(t *testing.T) {
	dir := t.TempDir()
	change := filepath.Join(dir, "openspec", "changes", "test-plan")
	if err := os.MkdirAll(change, 0700); err != nil {
		t.Fatal(err)
	}
	proposal := filepath.Join(change, "proposal.md")
	if err := os.WriteFile(proposal, []byte("A proposal"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := planContext(dir, "test-plan"); err != nil || !strings.Contains(got, "A proposal") {
		t.Fatal(got, err)
	}
	if err := os.Symlink(proposal, filepath.Join(change, "tasks.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := planContext(dir, "test-plan"); err == nil {
		t.Fatal("Accepted a symbolic link")
	}
	if _, err := planContext(dir, "../test-plan"); err == nil {
		t.Fatal("Accepted a relative path")
	}
}
