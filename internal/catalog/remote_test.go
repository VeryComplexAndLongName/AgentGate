package catalog

import (
	"encoding/json"
	"fmt"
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

func testRemote(t *testing.T, socket string) (string, http.Handler) {
	t.Helper()
	dir := t.TempDir()
	db, e := Open(filepath.Join(dir, "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	h, e := Handler(db, fstest.MapFS{}, addr, Config{Data: dir, Root: dir, Socket: socket, Git: repository.Config{Socket: socket}, admission: func(string, string) string { return "" }})
	if e != nil {
		t.Fatal(e)
	}
	return dir, h
}

type browser struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (b *browser) do(method, path, body string, want int) string {
	b.t.Helper()
	r := httptest.NewRequest(method, "http://"+addr+"/api/v1/"+path, strings.NewReader(body))
	r.Header.Set("X-AgentGate", "1")
	if b.cookie != nil {
		r.AddCookie(b.cookie)
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	if w.Code != want {
		b.t.Fatalf("%s %s got %d: %s", method, path, w.Code, w.Body.String())
	}
	if list := w.Result().Cookies(); len(list) > 0 {
		b.cookie = list[0]
	}
	return w.Body.String()
}
func owner(t *testing.T, h http.Handler, dir string) *browser {
	b := &browser{t: t, h: h}
	code, err := os.ReadFile(setupPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"name":"owner","password":"testing-only-123","code":%q}`, strings.TrimSpace(string(code)))
	b.do("POST", "auth/setup", body, 200)
	if !b.cookie.HttpOnly || b.cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("unsafe cookie")
	}
	if _, err = os.Stat(setupPath(dir)); !os.IsNotExist(err) {
		t.Fatal("setup file retained")
	}
	b.do("POST", "auth/setup", body, 403)
	return b
}
func TestSessions(t *testing.T) {
	dir, h := testRemote(t, "")
	call(t, h, "GET", "workspaces", "", 401)
	call(t, h, "POST", "auth/setup", "{}", 403)
	b := owner(t, h, dir)
	viewer := &browser{t: t, h: h}
	creds := `{"name":"reader","password":"viewer-testing"}`
	b.do("POST", "users", creds, 201)
	viewer.do("POST", "auth/login", creds, 200)
	viewer.do("GET", "workspaces", "", 200)
	viewer.do("GET", "resources", "", 403)
	viewer.do("GET", "workspaces/1/openspec", "", 403)
	b.do("GET", "resources", "", 200)
	b.do("POST", "workspaces/1/git", `{"action":"openspec-init"}`, 400)
	for _, p := range []string{"users", "chats", "codex", "folders"} {
		viewer.do("GET", p, "", 403)
	}
	viewer.do("POST", "workspaces", "{}", 403)
	viewer.do("POST", "users", creds, 403)
	viewer.do("PATCH", "users/1", `{"disabled":true}`, 403)
	viewer.do("DELETE", "users/2", "", 403)
	viewer.do("POST", "chats/1/interrupt", "{}", 403)
	viewer.do("GET", "tasks", "", 403)
	viewer.do("POST", "tasks/stop", `{"ids":[1]}`, 403)
	viewer.do("POST", "tasks/1/stop", "{}", 403)
	viewer.do("POST", "chats/1/decision", "{}", 403)
	viewer.do("POST", "workspaces/1/git", `{"action":"status"}`, 403)
	b.do("POST", "workspaces/1/git", `{"action":"status","directory":"/tmp"}`, 400)
	viewer.do("GET", "settings/deepseek", "", 403)
	viewer.do("PUT", "settings/deepseek", "{}", 403)
	viewer.do("POST", "settings/deepseek/copy", "{}", 403)
	viewer.do("DELETE", "settings/deepseek", "", 403)
	viewer.do("GET", "settings/git", "", 403)
	viewer.do("PUT", "settings/git/github", "{}", 403)
	viewer.do("DELETE", "settings/git/github", "", 403)
	viewer.do("POST", "settings/git/github/copy", "{}", 403)
	viewer.do("POST", "settings/git/github/check", "{}", 403)
	viewer.do("POST", "clone", "{}", 403)
	viewer.do("GET", "clone", "", 403)
	b.do("POST", "clone", `{"source":"https://invalid.test/a/b"}`, 400)
	b.do("POST", "clone", `{"source":"https://github.com/a/test.db"}`, 409)
	b.do("PATCH", "users/1", `{"disabled":true}`, 404)
	b.do("PATCH", "users/2", `{"disabled":true}`, 204)
	viewer.do("GET", "agents", "", 401)
	viewer.do("POST", "auth/login", creds, 401)
	b.do("PATCH", "users/2", `{"disabled":false}`, 204)
	viewer.do("POST", "auth/login", creds, 200)
	b.do("PATCH", "users/2", `{"password":"new-pass-test"}`, 204)
	viewer.do("GET", "agents", "", 401)
	b.do("DELETE", "users/2", "", 204)
	b.do("POST", "auth/password", `{"current":"testing-only-123","password":"testing-only-456"}`, 204)
	b.do("GET", "users", "", 401)
	b.do("POST", "auth/login", `{"name":"owner","password":"testing-only-456"}`, 200)
	b.do("POST", "auth/logout", "", 204)
	b.do("GET", "chats", "", 401)
	for range 10 {
		b.do("POST", "auth/setup", "{}", 403)
	}
	b.do("POST", "auth/setup", "{}", 429)
}

func TestDetachedTurn(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "s")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Skipf("Unix socket unavailable: %v", err)
	}
	defer ln.Close()
	dir, h := testRemote(t, socket)
	b := owner(t, h, dir)
	b.do("POST", "workspaces", fmt.Sprintf(`{"path":%q,"agent":"codex"}`, t.TempDir()), 400)
	project := filepath.Join(dir, "repo")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	b.do("POST", "workspaces", fmt.Sprintf(`{"path":%q,"agent":"codex"}`, project), 201)
	go func() {
		for range 3 {
			conn, e := ln.Accept()
			if e != nil {
				return
			}
			_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
			fakeWorker(conn)
			conn.Close()
		}
	}()
	body := `{"workspace":1,"message":"test","model":"test","effort":"high"}`
	b.do("POST", "chats", body, 202)
	phone := &browser{t: t, h: h}
	phone.do("POST", "auth/login", `{"name":"owner","password":"testing-only-123"}`, 200)
	if phone.cookie.Value == b.cookie.Value {
		t.Fatal("expected independent sessions")
	}
	if phone.do("GET", "chats", "", 200) != b.do("GET", "chats", "", 200) {
		t.Fatal("different conversation lists")
	}
	wait := func(status string) string {
		for range 200 {
			s := b.do("GET", "chats/1/events", "", 200)
			if strings.Contains(s, status) {
				return s
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("missing %s: %s", status, b.do("GET", "chats/1/events", "", 200))
		return ""
	}
	var feed struct{ Pending struct{ ID string } }
	if err = json.Unmarshal([]byte(wait(`"kind":"command"`)), &feed); err != nil {
		t.Fatal(err)
	}
	b.do("POST", "chats/1/messages", body, 409)
	b.do("POST", "chats", body, 202)
	if !strings.Contains(phone.do("GET", "tasks?status=queued", "", 200), `"id":2`) {
		t.Fatal("missing queued task")
	}
	phone.do("POST", "tasks/2/stop", "{}", 204)
	b.do("POST", "tasks/2/stop", "{}", 409)
	b.do("POST", "tasks/stop", `{"ids":[2]}`, 204)
	b.do("POST", "workspaces/1/git", `{"action":"commit"}`, 409)
	b.do("DELETE", "workspaces/1", "", 409)
	b.do("POST", "chats/1/decision", `{"id":"stale","accept":true}`, 409)
	decision := fmt.Sprintf(`{"id":%q,"accept":true}`, feed.Pending.ID)
	if !strings.Contains(phone.do("GET", "chats/1/events", "", 200), feed.Pending.ID) {
		t.Fatal("missing pending approval on second device")
	}
	phone.do("POST", "chats/1/decision", decision, 204)
	b.do("POST", "chats/1/decision", decision, 409)
	if !strings.Contains(wait(`"status":"completed"`), "done") {
		t.Fatal("lost assistant reply")
	}
	if phone.do("GET", "chats/1/events", "", 200) != b.do("GET", "chats/1/events", "", 200) {
		t.Fatal("different conversation histories")
	}
	b.do("POST", "chats/1/messages", body, 202)
	wait(`"pending":{"id"`)
	phone.do("POST", "tasks/1/stop", "{}", 409)
	if !strings.Contains(phone.do("GET", "tasks?status=running", "", 200), `"id":3`) {
		t.Fatal("missing second launch")
	}
	b.do("POST", "auth/logout", "", 204)
	phone.do("POST", "tasks/3/stop", "{}", 204)
	b.do("POST", "auth/login", `{"name":"owner","password":"testing-only-123"}`, 200)
	wait(`"status":"interrupted"`)
	b.do("DELETE", "workspaces/1", "", 204)
	b.do("GET", "chats/1/events", "", 404)
}

func fakeWorker(conn net.Conn) {
	type obj = map[string]any
	d, en := json.NewDecoder(conn), json.NewEncoder(conn)
	emit := func(method string, params obj) { _ = en.Encode(obj{"method": method, "params": params}) }
	for {
		var p struct {
			Method         string
			ID             int
			Result, Params obj
		}
		if d.Decode(&p) != nil {
			return
		}
		result := obj{}
		switch p.Method {
		case "initialize":
		case "initialized":
			continue
		case "account/read":
			result["account"] = obj{"type": "chatgpt"}
		case "model/list":
			result["data"] = []obj{{"model": "test", "supportedReasoningEfforts": []obj{{"reasoningEffort": "high"}}}}
		case "thread/start", "thread/resume":
			if p.Method == "thread/resume" && p.Params["threadId"] != "thread" {
				return
			}
			result = obj{"thread": obj{"id": "thread"}, "modelProvider": "openai", "approvalPolicy": "on-request", "approvalsReviewer": "user", "sandbox": obj{"type": "workspaceWrite"}}
		case "turn/start":
			if p.Params["effort"] != "high" {
				return
			}
			_ = en.Encode(obj{"id": p.ID, "result": obj{"turn": obj{"id": "turn"}}})
			_ = en.Encode(obj{"id": 78, "method": "item/commandExecution/requestApproval", "params": obj{"command": "go test"}})
			continue
		case "":
			if p.ID != 78 || p.Result["decision"] != "accept" {
				return
			}
			emit("item/agentMessage/delta", obj{"delta": "do"})
			emit("item/completed", obj{"item": obj{"id": "a", "type": "agentMessage", "text": "done"}})
			emit("turn/completed", obj{"turn": obj{"id": "turn", "status": "completed"}})
			return
		case "turn/interrupt":
			emit("turn/completed", obj{"turn": obj{"id": "turn", "status": "interrupted"}})
			return
		default:
			return
		}
		_ = en.Encode(obj{"id": p.ID, "result": result})
	}
}
func TestWorkerRegistration(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "s")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Skip(err)
	}
	defer ln.Close()
	dir, h := testRemote(t, socket)
	b := owner(t, h, dir)
	body := `{"source":"https://github.com/team/demo","token":"fake-private-secret"}`
	ln.(*net.UnixListener).SetDeadline(time.Now().Add(5 * time.Second))
	b.do("POST", "clone", body, 202)
	conn, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	var req struct{ Source, Folder string }
	if err = json.NewDecoder(conn).Decode(&req); err != nil || req.Source != "https://github.com/team/demo.git" || req.Folder != "demo" {
		t.Fatal("invalid job")
	}
	b.do("POST", "clone", body, 409)
	if e := os.Mkdir(filepath.Join(dir, "demo"), 0750); e != nil {
		t.Fatal(e)
	}
	if e := json.NewEncoder(conn).Encode(""); e != nil {
		t.Fatal(e)
	}
	for range 200 {
		s := b.do("GET", "clone", "", 200)
		if strings.Contains(s, "fake-private-secret") {
			t.Fatal("leaked credential")
		}
		if strings.Contains(s, `"state":"completed"`) {
			if !strings.Contains(b.do("GET", "workspaces", "", 200), `"agent":"codex"`) {
				t.Fatal("missing registration")
			}
			b.do("POST", "clone", body, 409)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("job incomplete")
}
