package repository

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStageWriteRequiresUnchangedFiles(t *testing.T) {
	dir := t.TempDir()
	change := filepath.Join(dir, "openspec", "changes", "demo")
	if err := os.MkdirAll(change, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "openspec", "specs"), 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(file, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	s := Stage{Kind: "apply", Change: "demo", Paths: []string{"test.txt"}}
	before, err := s.snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.Base = stageHash(before)
	after := "replacement"
	s.Edits = []Edit{{Path: "test.txt", After: &after}}
	op := Operation{Stage: &s, Confirm: true}
	g := checkout{ctx: t.Context(), path: dir}
	if err = os.WriteFile(file, []byte("other work"), 0600); err != nil {
		t.Fatal(err)
	}
	if g.writeStage(op).Error == "" {
		t.Fatal("Stale approval")
	}
	if data, _ := os.ReadFile(file); string(data) != "other work" {
		t.Fatal("Lost an edit")
	}
	if err = os.WriteFile(file, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if result := g.writeStage(op); result.Error != "" {
		t.Fatal(result.Error)
	}
	if data, _ := os.ReadFile(file); string(data) != after {
		t.Fatal("Missing replacement")
	}
	if g.writeStage(op).Error == "" {
		t.Fatal("Replayed approval")
	}
}

func TestStageFileScope(t *testing.T) {
	for _, path := range []string{"../test.md", ".git/config.md", "private/.env.txt", "node_modules/app.js", "/etc/test.txt", "a\\b.md", "openspec/specs/demo/spec.md"} {
		if stageFile(path) {
			t.Fatal(path)
		}
	}
	s := Stage{Kind: "apply", Change: "demo", Paths: []string{"src/allowed.ts"}}
	if !s.allows("src/allowed.ts") || s.allows("src/other.ts") {
		t.Fatal("Bad scope")
	}
}

func TestStageRollback(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "existing.txt"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	replacement := "new"
	if err := installEdits(dir, []Edit{{Path: "new.txt", After: &replacement}, {Path: "existing.txt", After: &replacement}}); err == nil {
		t.Fatal("Unexpected overwrite")
	}
	if _, err := os.Stat(filepath.Join(dir, "new.txt")); !os.IsNotExist(err) {
		t.Fatal("Partial change")
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "existing.txt")); string(data) != "keep" {
		t.Fatal("Original lost")
	}
}

func TestVerifyIncludesPackageInputsInApproval(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"openspec", "pkg"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/demo")
	write("pkg/feature.go", "package pkg")
	write("pkg/feature_test.go", "package pkg")
	write("pkg/private.txt", "unused")
	s := Stage{Kind: "verify", Change: "demo", Paths: []string{"pkg/feature.go"}}
	files, err := s.snapshot(dir)
	if err != nil || len(files) != 3 || files["pkg/feature_test.go"] == "" {
		t.Fatal("Expected Go files and module metadata only", err)
	}
	s.Base = stageHash(files)
	write("pkg/feature_test.go", "package pkg\n// Changed")
	updated, err := s.snapshot(dir)
	if err != nil || s.Base == stageHash(updated) {
		t.Fatal("Changed test must invalidate approval")
	}
	s.Paths = append(s.Paths, "other.go")
	if _, err := s.snapshot(dir); err == nil {
		t.Fatal("Expected a single package")
	}
}
