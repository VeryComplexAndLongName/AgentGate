package catalog

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	chatagent "github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

func TestManagedGitRequiresFreshApproval(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires git")
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected transfer"); w.WriteHeader(403) }))
	defer upstream.Close()
	root, data := t.TempDir(), t.TempDir()
	root, _ = filepath.EvalSymlinks(root)
	dir := filepath.Join(root, "project")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatal(e, string(b))
		}
	}
	git("init", "-b", "main", dir)
	git("-C", dir, "-c", "user.name=Test", "-c", "user.email=user@example.test", "commit", "-qm", "start", "--allow-empty")
	git("-C", dir, "remote", "add", "origin", upstream.URL+"/a/b")
	db, err := Open(filepath.Join(data, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := Config{Data: data, Root: root, Git: repository.Config{Root: root, Gitea: upstream.URL}}
	accounts := &gitAccounts{db: db, cfg: cfg}
	save := func(enabled bool) {
		if err := accounts.save(accounts.provider("gitea"), gitSecret{"demo", "private-example"}, enabled); err != nil {
			t.Fatal(err)
		}
	}
	run := &active{}
	s := &chats{run: run, accounts: accounts, cfg: cfg, db: db}
	r := chatagent.Request{Folder: dir, Event: func(k, b string) error {
		if strings.Contains(b, "private-example") {
			t.Error("exposed credential")
		}
		return nil
	}}
	save(false)
	if _, ok := s.agentGit(t.Context(), run, r, "check", "origin"); ok {
		t.Fatal("disabled credential")
	}
	save(true)
	for _, choice := range []string{"deny", "disable", "branch"} {
		result := make(chan string, 1)
		go func() { v, _ := s.agentGit(t.Context(), run, r, "push", "origin"); result <- v }()
		deadline := time.Now().Add(20 * time.Second)
		for {
			s.mu.Lock()
			p, ch := run.gitPending, run.gitDecision
			s.mu.Unlock()
			if p != nil {
				if !strings.Contains(p.Detail, "Branch: main") || !strings.Contains(p.Detail, upstream.URL+"/a/b") {
					t.Fatal("missing destination")
				}
				switch choice {
				case "disable":
					save(false)
				case "branch":
					git("-C", dir, "switch", "-c", "other")
				}
				ch <- choice != "deny"
				break
			}
			select {
			case msg := <-result:
				t.Fatal(msg)
			case <-time.After(20 * time.Millisecond):
			}
			if time.Now().After(deadline) {
				t.Fatal("no approval")
			}
		}
		msg := <-result
		if !strings.Contains(strings.ToLower(msg), map[string]string{"deny": "denied", "disable": "changed", "branch": "changed"}[choice]) {
			t.Fatal(msg)
		}
		save(true)
	}
}
