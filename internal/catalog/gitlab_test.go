package catalog

import (
	"database/sql"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestGitLabUpgrade(t *testing.T) {
	data := t.TempDir()
	file := filepath.Join(data, "catalog.db")
	cfg := Config{Data: data, Root: data, Git: repository.Config{Root: data, Gitea: "https://git.example.test"}}
	db, e := sql.Open("sqlite", file)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(strings.Replace(schema, "'github','gitlab','gitea'", "'github','gitea'", 1)); e != nil {
		t.Fatal(e)
	}
	g := gitAccounts{db: db, cfg: cfg}
	for _, id := range []string{"github", "gitea"} {
		if err := g.save(g.provider(id), gitSecret{"demo", "example-" + id}, true); err != nil {
			t.Fatal(err)
		}
		if _, e = db.Exec("INSERT INTO forge_policy VALUES(?,1,0,1)", id); e != nil {
			t.Fatal(e)
		}
	}
	db.Close()
	db, e = Open(file)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	g.db = db
	for _, id := range []string{"github", "gitea"} {
		a, s, e := g.read(g.provider(id))
		if e != nil || !a.Saved || !a.Automatic || s.Token != "example-"+id || !a.Policy.Pulls || !a.Policy.Reruns || a.Policy.Comments {
			t.Fatal("lost credential or policy", id)
		}
	}
	h, e := Handler(db, fstest.MapFS{}, addr, cfg)
	if e != nil {
		t.Fatal(e)
	}
	b := owner(t, h, data)
	const path = "settings/git/gitlab"
	b.do("PUT", path, `{"origin":"https://github.com","token":"fake-gitlab"}`, 400)
	b.do("PUT", path, `{"origin":"https://gitlab.com","token":"fake-gitlab"}`, 204)
	b.do("PATCH", path, `{"origin":"https://gitlab.com","automatic":true,"policy":{"pulls":true}}`, 204)
	if strings.Contains(b.do("GET", "settings/git", "", 200), "fake-gitlab") {
		t.Fatal("token in metadata")
	}
	for source, want := range map[string]string{"https://gitlab.com/org/sub/app.git": "fake-gitlab", "https://github.com/org/app": "example-github", "https://git.example.test/org/app": "example-gitea"} {
		r := repository.Request{Source: source}
		if e := g.apply(cfg.Git, &r); e != nil || r.Token != want {
			t.Fatal("provider mismatch")
		}
	}
	b.do("PUT", path, `{"origin":"https://gitlab.com","token":"new-fake"}`, 204)
	if a, _, e := g.read(g.provider("gitlab")); e != nil || a.Policy.Pulls {
		t.Fatal("policy not reset")
	}
	b.do("DELETE", path, "", 204)
	if a, _, e := g.read(g.provider("gitlab")); e != nil || a.Saved {
		t.Fatal("credential not deleted")
	}
}
