package catalog

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

func TestCheckSavedConnection(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected write")
		}
		switch r.URL.RequestURI() {
		case "/api/v1/user":
			if r.Header.Get("Authorization") != "token test-only" {
				t.Error("missing identity credential")
			}
			w.Write([]byte(`{"login":"demo","private":"test-only"}`))
		case "/api/v1/repos/team/app", "/api/v1/repos/team/app/pulls?limit=1&per_page=1", "/api/v1/repos/team/app/actions/runs?limit=1&per_page=1", "/api/v1/repos/team/app/branches?limit=1&per_page=1", "/api/v1/repos/team/app/issues/comments?limit=1&per_page=1":
			w.Write([]byte("[]"))
		case "/team/app.git/info/refs?service=git-upload-pack":
			u, p, _ := r.BasicAuth()
			if u != "demo" || p != "test-only" {
				t.Error("wrong git credential")
			}
			w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		case "/team/app.git/info/refs?service=git-receive-pack":
			http.Error(w, "test-only", 403)
		default:
			t.Error("unexpected URL")
		}
	}))
	defer upstream.Close()
	data := t.TempDir()
	db, e := Open(filepath.Join(data, "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h, e := Handler(db, fstest.MapFS{}, addr, Config{Data: data, Git: repository.Config{Gitea: upstream.URL}})
	if e != nil {
		t.Fatal(e)
	}
	b := owner(t, h, data)
	const path = "settings/git/gitea/check"
	origin := `{"origin":"` + upstream.URL + `"`
	b.do("POST", path, origin+"}", 404)
	b.do("PUT", "settings/git/gitea", origin+`,"username":"demo","token":"test-only","automatic":false}`, 204)
	b.do("POST", path, `{"origin":"https://github.com"}`, 400)
	b.do("POST", "settings/git/github/check", origin+"}", 400)
	for _, bad := range []string{"https://foreign.test/o/r", "../repo", "o/r?query", "o/r/x", "o/%2e", "o/r#tag", upstream.URL + "/"} {
		b.do("POST", path, origin+`,"repository":"`+bad+`"}`, 400)
	}
	for _, repo := range []string{"team/app", upstream.URL + "/team/app.git"} {
		got := b.do("POST", path, origin+`,"repository":"`+repo+`"}`, 200)
		if !strings.Contains(got, `"token":"valid","read":"allowed","write":"denied"`) || !strings.Contains(got, `"groups"`) || strings.Contains(got, "test-only") {
			t.Fatal("unexpected access response")
		}
	}
	if !strings.Contains(b.do("GET", "settings/git", "", 200), `"automatic":false`) {
		t.Fatal("unexpected update")
	}
}

func TestSavedCredentials(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	file := filepath.Join(data, "test.db")
	cfg := Config{Data: data, Root: root, Git: repository.Config{Root: root, Gitea: "https://git.example.test"}}
	db, e := Open(file)
	if e != nil {
		t.Fatal(e)
	}
	h, e := Handler(db, fstest.MapFS{}, addr, cfg)
	if e != nil {
		t.Fatal(e)
	}
	b := owner(t, h, data)
	const settings = "settings/git"
	const gh = settings + "/github"
	const gt = settings + "/gitea"
	const copyBody = `{"origin":"https://github.com","password":"testing-only-123"}`
	call(t, h, "GET", settings, "", 401)
	call(t, h, "POST", gh+"/copy", copyBody, 403)
	b.do("PUT", gh, `{"origin":"https://untrusted.test","token":"fake-github"}`, 400)
	b.do("PUT", gt, `{"origin":"https://git.example.test","token":"fake-gitea"}`, 400)
	b.do("PUT", gh, `{"origin":"https://github.com","token":"fake-github","username":"dev"}`, 204)
	b.do("PUT", gt, `{"origin":"https://git.example.test","token":"fake-gitea","username":"other"}`, 204)
	b.do("POST", gh+"/copy", `{"origin":"https://github.com","password":"bad"}`, 403)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	raw, e := os.ReadFile(file)
	if e != nil || bytes.Contains(raw, []byte("fake-")) {
		t.Fatal("secret found in database or database missing")
	}
	db, e = Open(file)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	b.h, e = Handler(db, fstest.MapFS{}, addr, cfg)
	if e != nil {
		t.Fatal(e)
	}
	meta := b.do("GET", settings, "", 200)
	if strings.Contains(meta, "fake-") || strings.Contains(meta, "token") || !strings.Contains(meta, "dev") {
		t.Fatal("bad metadata")
	}
	if !strings.Contains(b.do("POST", gh+"/copy", copyBody, 200), "fake-github") {
		t.Fatal("copy after restart")
	}
	b.do("PUT", gh, `{"origin":"https://github.com","token":"new-test-token"}`, 204)
	if !strings.Contains(b.do("POST", gh+"/copy", copyBody, 200), "new-test-token") {
		t.Fatal("replacement")
	}
	accounts := gitAccounts{db: db, cfg: cfg}
	check := func(source, override, want string, ok bool) {
		t.Helper()
		r := repository.Request{Source: source, Token: override}
		if err := accounts.apply(accounts.gitConfig(), &r); (err == nil) != ok || r.Token != want {
			t.Fatal("credential selection mismatch")
		}
	}
	const github = "https://github.com/team/demo"
	check(github, "", "new-test-token", true)
	check(github, "one-time", "one-time", true)
	check(github, "", "new-test-token", true)
	check("https://git.example.test/team/demo", "", "fake-gitea", true)
	check("https://github.com.invalid/team/demo", "", "", false)
	check("https://github.com@untrusted.test/team/demo", "", "", false)
	b.do("PATCH", gh, `{"origin":"https://github.com","automatic":false}`, 204)
	check(github, "", "", true)
	b.do("PATCH", gh, `{"origin":"https://github.com","automatic":true}`, 204)
	check(github, "", "new-test-token", true)
	accounts.cfg.Git.Gitea = "https://replacement.test"
	check("https://replacement.test/team/demo", "", "", false)
	if _, e = db.Exec("UPDATE git_credentials SET encrypted=(SELECT encrypted FROM git_credentials WHERE provider='gitea') WHERE provider='github'"); e != nil {
		t.Fatal(e)
	}
	check(github, "", "", false)
	b.do("POST", gh+"/copy", copyBody, 409)
	b.do("DELETE", gh, "", 204)
	check(github, "", "", true)
	for range 5 {
		b.do("POST", gt+"/copy", `{"password":"wrong"}`, 403)
	}
	b.do("POST", gt+"/copy", `{"password":"wrong"}`, 429)
}

func TestGiteaSettings(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	db, err := Open(filepath.Join(data, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := Config{Data: data, Root: root, Git: repository.Config{Root: root, Gitea: "https://git.example.test", Relay: "https://127.0.0.1:18789", CA: "ca.pem"}}
	h, err := Handler(db, fstest.MapFS{}, addr, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b := owner(t, h, data)
	const endpoint = "settings/gitea"
	const change = `{"previous":"https://git.example.test","origin":"http://other.test:3000"}`
	call(t, h, "PUT", endpoint, change, 403)
	b.do("PUT", "settings/git/gitea", `{"origin":"https://git.example.test","username":"demo","token":"old-test"}`, 204)
	b.do("PUT", endpoint, `{"previous":"https://git.example.test","origin":"https://test:65536"}`, 400)
	b.do("PUT", endpoint, change, 204)
	b.do("PUT", endpoint, change, 409)
	b.h, err = Handler(db, fstest.MapFS{}, addr, cfg)
	if err != nil {
		t.Fatal(err)
	}
	info := b.do("GET", "clone", "", 200)
	if !strings.Contains(info, `"gitea":"http://other.test:3000"`) || !strings.Contains(info, `"relay":false`) {
		t.Fatal(info)
	}
	meta := b.do("GET", "settings/git", "", 200)
	if !strings.Contains(meta, `"unavailable":true`) || strings.Contains(meta, "old-test") || strings.Contains(meta, "demo") {
		t.Fatal("old credential visible")
	}
	b.do("POST", "clone", `{"source":"https://git.example.test/o/r"}`, 400)
	b.do("POST", "clone", `{"source":"http://other.test:3000/o/r"}`, 400)
	b.do("PUT", endpoint, `{"previous":"http://other.test:3000","origin":""}`, 204)
	if !strings.Contains(b.do("GET", "clone", "", 200), `"relay":true`) || !strings.Contains(b.do("GET", "settings/git", "", 200), "demo") {
		t.Fatal("default not restored")
	}
}

func TestTransferCredentials(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "c")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	dir, h := testRemote(t, socket)
	b := owner(t, h, dir)
	b.do("PUT", "settings/git/github", `{"origin":"https://github.com","token":"test-only-secret","username":"demo"}`, 204)
	b.do("PUT", "settings/gitea", `{"previous":"","origin":"https://custom.test:8443"}`, 204)
	l.(*net.UnixListener).SetDeadline(time.Now().Add(10 * time.Second))
	jobs := make(chan string, 3)
	go func() {
		defer close(jobs)
		for range 3 {
			conn, e := l.Accept()
			if e != nil {
				return
			}
			conn.SetDeadline(time.Now().Add(5 * time.Second))
			var data struct {
				Username, Token, Gitea string
				Operation              *repository.Operation
			}
			if json.NewDecoder(conn).Decode(&data) != nil {
				conn.Close()
				return
			}
			action := "clone"
			if data.Operation != nil {
				action = data.Operation.Action
				data.Username, data.Token = data.Operation.Username, data.Operation.Token
				json.NewEncoder(conn).Encode(repository.Result{})
			} else {
				os.Mkdir(filepath.Join(dir, "demo"), 0750)
				json.NewEncoder(conn).Encode("")
			}
			conn.Close()
			if data.Username != "demo" || data.Token != "test-only-secret" {
				action = "missing credential"
			}
			if data.Gitea != "https://custom.test:8443" {
				action = "missing configured origin"
			}
			jobs <- action
		}
	}()
	b.do("POST", "clone", `{"source":"https://github.com/org/demo"}`, 202)
	if <-jobs != "clone" {
		t.Fatal("clone")
	}
	for range 200 {
		s := b.do("GET", "clone", "", 200)
		if strings.Contains(s, "completed") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, action := range []string{"pull", "push"} {
		response := b.do("POST", "workspaces/1/git", `{"action":"`+action+`","url":"https://github.com/org/demo.git","confirm":true}`, 200)
		if strings.Contains(response, "test-only-secret") || <-jobs != action {
			t.Fatal(action)
		}
	}

}
