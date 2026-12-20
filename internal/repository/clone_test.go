package repository

import (
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGiteaOrigin(t *testing.T) {
	cfg := Config{Gitea: "https://git.example.test", Relay: "https://127.0.0.1:18789", CA: "ca.pem"}
	for _, origin := range []string{"https://git.example.test:3000", "http://localhost:3000", "http://192.0.2.1:80", "https://[::1]:443"} {
		next := cfg.WithGitea(origin)
		if next.Check() != nil || next.Relay != "" || next.CA != "" || next.Gitea != origin {
			t.Errorf("override failed for %q", origin)
		}
	}
	for _, origin := range []string{"https://github.com:443", "https://github.com.", "http://user:pass@git.test", "http://bad..test", "ftp://git.test", "http://git.test:", "https://git.test:0", "http://git.test:99999", "https://git.test/path", "http://git.test?x", "http://git.test#x", "http://git.test:123:456", "http://[bogus]"} {
		if cfg.WithGitea(origin).Check() == nil {
			t.Errorf("accepted %q", origin)
		}
	}
}

func TestBoundaries(t *testing.T) {
	c := Config{Root: t.TempDir(), Gitea: "https://git.example.test:3000"}
	for _, source := range []string{"https://example.test/owner/repo", "https://github.com.evil/a/b", "https://github.com/a/../b", "https://user:token@github.com/org/repo", "https://github.com/a/b?password=x", "https://github.com/a/%2e", "https://github.com/a/-x", "file:///etc", "git@github.com:a/b", "https://github.com/org/repo/sub", "http://git.example.test:3000/a/b"} {
		if c.Normalize(&Request{Source: source}) == nil {
			t.Errorf("accepted %q", source)
		}
	}
	for _, folder := range []string{"../test", ".git", "dir/name", "dir\\name", "/tmp", "--help", "C:evil"} {
		if c.Normalize(&Request{Source: GitHub + "/a/b", Folder: folder}) == nil {
			t.Errorf("accepted folder %q", folder)
		}
	}
	r := Request{Source: GitHub + "/team/project"}
	if c.Normalize(&r) != nil || r.Source != GitHub+"/team/project.git" || r.Folder != "project" {
		t.Fatal("normalization")
	}
	if err := os.Mkdir(filepath.Join(c.Root, "project"), 0700); err != nil {
		t.Fatal(err)
	}
	if c.Clone(r) == nil {
		t.Fatal("existing directory")
	}
	if _, err := os.Stat(filepath.Join(c.Root, "project")); err != nil {
		t.Fatal("existing directory lost")
	}
}
func TestCloneOverSmartHTTP(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires git")
	}
	root := t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatalf("%v %s", e, out)
		}
		return strings.TrimSpace(string(out))
	}
	dir := filepath.Join(root, "org", "demo.git")
	run("init", "--quiet", dir)
	if e := os.WriteFile(filepath.Join(dir, "example.txt"), []byte("ok"), 0600); e != nil {
		t.Fatal(e)
	}
	run("-C", dir, "add", "example.txt")
	run("-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.test", "commit", "-qm", "test")
	backend := filepath.Join(run("--exec-path"), "git-http-backend")
	if _, e := os.Stat(backend); e != nil {
		backend += ".exe"
		if _, e = os.Stat(backend); e != nil {
			t.Skip("requires git-http-backend")
		}
	}
	git := &cgi.Handler{Path: backend, Dir: root, Env: []string{"GIT_PROJECT_ROOT=" + filepath.ToSlash(root), "GIT_HTTP_EXPORT_ALL=1"}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		if u != "owner" || p != "test-read-token" {
			w.WriteHeader(403)
			return
		}
		git.ServeHTTP(w, r)
	}))
	defer server.Close()
	c := Config{Root: t.TempDir(), Gitea: server.URL}
	req := Request{Source: server.URL + "/org/demo", Username: "owner", Token: "invalid-test-token"}
	if err := c.Clone(req); err == nil || strings.Contains(err.Error(), req.Token) {
		t.Fatal("bad token handling")
	}
	if _, err := os.Stat(filepath.Join(c.Root, "demo")); !os.IsNotExist(err) {
		t.Fatal("partial clone")
	}
	req.Token = "test-read-token"
	if err := c.Clone(req); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(c.Root, "demo", "example.txt"))
	if err != nil || string(data) != "ok" {
		t.Fatal("checkout failed")
	}
	config, err := os.ReadFile(filepath.Join(c.Root, "demo", ".git", "config"))
	if err != nil || !strings.Contains(string(config), req.Source+".git") || strings.Contains(string(config), "Authorization") || strings.Contains(string(config), req.Token) {
		t.Fatal("unexpected saved remote")
	}

	run("-C", dir, "config", "http.receivepack", "true")
	run("-C", dir, "config", "receive.denyCurrentBranch", "updateInstead")
	checkout := filepath.Join(c.Root, "demo")
	op := Operation{Directory: checkout, Action: "status"}
	status := c.Run(op)
	if status.Error != "" || len(status.Files) != 0 || len(status.Remotes) != 1 || !status.Remotes[0].Known {
		t.Fatalf("status: %+v", status)
	}
	op.Head = status.Head
	op.Branch = status.Branch
	op.Action = "branch"
	op.Name = "feature/one"
	branch := c.Run(op)
	if branch.Error != "" || branch.Branch != op.Name {
		t.Fatalf("branch: %+v", branch)
	}
	if c.Run(op).Error == "" {
		t.Fatal("accepted stale branch")
	}
	op.Branch = branch.Branch
	op.Action = "addRemote"
	op.Remote = "another"
	op.URL = server.URL + "/org/demo.git"
	if v := c.Run(op); v.Error != "" || len(v.Remotes) != 2 {
		t.Fatalf("remote: %+v", v)
	}
	for _, path := range []string{"selected file", "unrelated"} {
		if err := os.WriteFile(filepath.Join(checkout, path), []byte("body"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run("-C", checkout, "add", "unrelated")
	op.Action = "diff"
	op.Paths = []string{"selected file"}
	if v := c.Run(op); !strings.Contains(v.Diff, "+body") {
		t.Fatalf("diff: %+v", v)
	}
	op.Action = "commit"
	op.Message = "Selected"
	op.Name = "Test"
	op.Email = "test@example.test"
	selected := c.Run(op)
	if selected.Error != "" || selected.Head == op.Head || len(selected.Files) != 1 {
		t.Fatalf("commit: %+v", selected)
	}
	if run("-C", checkout, "diff", "--cached", "--name-only") != "unrelated" {
		t.Fatal("index changed")
	}
	if run("-C", checkout, "show", "--format=", "--name-only", "HEAD") != "selected file" {
		t.Fatal("wrong commit")
	}
	op.Action = "push"
	op.Remote = "origin"
	op.Username = req.Username
	op.Token = req.Token
	op.Head = selected.Head
	if c.Run(op).Error == "" {
		t.Fatal("missing confirmation")
	}
	op.Confirm = true
	if v := c.Run(op); v.Error != "" || run("-C", dir, "rev-parse", "refs/heads/feature/one") != selected.Head {
		t.Fatalf("push: %+v", v)
	}
	op.Action = "pull"
	if c.Run(op).Error == "" {
		t.Fatal("dirty pull accepted")
	}
	run("-C", checkout, "restore", "--staged", "unrelated")
	if err := os.Remove(filepath.Join(checkout, "unrelated")); err != nil {
		t.Fatal(err)
	}
	run("-C", dir, "switch", "feature/one")
	remoteChange := func(text string) {
		if err := os.WriteFile(filepath.Join(dir, "example.txt"), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		run("-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.test", "commit", "-am", text)
	}
	remoteChange("advanced")
	pulled := c.Run(op)
	if pulled.Error != "" || pulled.Head != run("-C", dir, "rev-parse", "HEAD") {
		t.Fatalf("pull: %+v", pulled)
	}
	remoteChange("advanced again")
	op.Action = "commit"
	op.Head = pulled.Head
	op.Paths = []string{"selected file"}
	if err := os.Remove(filepath.Join(checkout, "selected file")); err != nil {
		t.Fatal(err)
	}
	deleted := c.Run(op)
	if deleted.Error != "" {
		t.Fatal(deleted.Error)
	}
	op.Head = deleted.Head
	op.Action = "push"
	if c.Run(op).Error == "" {
		t.Fatal("overwrote remote changes")
	}
	op.Action = "pull"
	if c.Run(op).Error == "" || run("-C", checkout, "rev-parse", "HEAD") != deleted.Head {
		t.Fatal("merged divergent history")
	}
	op.Action = "switch"
	op.Name = status.Branch
	if v := c.Run(op); v.Error != "" || v.Branch != op.Name {
		t.Fatalf("switch: %+v", v)
	}
	run("-C", checkout, "config", "url.https://untrusted.invalid/.insteadOf", server.URL)
	if c.Run(op).Error == "" {
		t.Fatal("unsafe config allowed")
	}
}
