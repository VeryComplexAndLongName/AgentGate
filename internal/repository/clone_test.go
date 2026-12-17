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
}
