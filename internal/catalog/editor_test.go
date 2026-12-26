package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/editor"
)

func TestOwnerEditorConnection(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	available := true
	cfg := Config{Data: dir, Root: dir, editorReady: func() bool { return true }, ownerProjectReady: func() bool { return available }, admission: func(string, string) string { return "waiting" }}
	h, err := Handler(db, fstest.MapFS{}, addr, cfg)
	if err != nil {
		t.Fatal(err)
	}
	admin := owner(t, h, dir)
	folder := filepath.Join(dir, "project")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	admin.do("POST", "workspaces", fmt.Sprintf(`{"path":%q,"agent":"codex"}`, folder), 201)
	admin.do("PUT", "settings/openai", `{"token":"test-project-key"}`, 204)
	admin.do("POST", "chats", `{"workspace":1,"message":"default"}`, 202)
	admin.do("POST", "chats/1/interrupt", "{}", 204)
	admin.do("POST", "chats", `{"workspace":1,"message":"project","connection":"project"}`, 202)
	admin.do("POST", "chats/2/interrupt", "{}", 204)
	admin.do("POST", "chats/2/messages", `{"message":"switch","connection":"subscription"}`, 400)
	admin.do("POST", "chats", `{"workspace":1,"message":"wrong","provider":"deepseek","connection":"project"}`, 400)
	var count int
	if err := db.QueryRow("SELECT count(*) FROM project_chats WHERE chat=2").Scan(&count); err != nil || count != 1 {
		t.Fatal("explicit project route missing", err)
	}
	if err := db.QueryRow("SELECT count(*) FROM project_chats WHERE chat=1").Scan(&count); err != nil || count != 0 {
		t.Fatal("default used project billing", err)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(admin.cookie)
	login := sessionID(r)
	auth := &access{db: db}
	u, err := auth.currentDigest(login)
	if err != nil {
		t.Fatal(err)
	}
	jobs := &chats{auth: auth, db: db, cfg: cfg, accounts: &gitAccounts{db: db, cfg: cfg}}
	g := jobs.editorGateway(addr)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	handle := g.agentHandler(&editorSession{ctx: ctx, cancel: cancel, editorGrant: editorGrant{user: u, login: login, agents: true, workspace: 1, project: g.project(u, 1)}})
	if info := handle(editor.Prompt{Action: "providers"}); !info.Owner || !info.ProjectAvailable || len(info.Providers) != 2 {
		t.Fatal(info)
	}
	socket := filepath.Join(t.TempDir(), "s")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Skipf("Unix socket unavailable: %v", err)
	}
	defer ln.Close()
	jobs.cfg.Socket = socket
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			defer conn.Close()
			fakeWorker(conn)
		}
	}()
	models := handle(editor.Prompt{Action: "models"})
	if models.Error != "" || len(models.Models) != 1 || models.Models[0].Model != "test" || len(models.Models[0].Levels) != 1 || models.Models[0].Levels[0].Effort != "high" {
		t.Fatal(models)
	}
	for _, choice := range []editor.Prompt{
		{Action: "preference", Provider: "codex", Model: "test", Effort: "high"},
		{Action: "preference", Provider: "deepseek", Model: "deepseek-v4-pro", Effort: "low"},
	} {
		if reply := handle(choice); !reply.Saved {
			t.Fatal(reply)
		}
	}
	if reply := handle(editor.Prompt{Action: "preference", Provider: "codex", Model: "test", Effort: "invalid"}); reply.Saved {
		t.Fatal(reply)
	}
	if !strings.Contains(admin.do("GET", "preferences/models", "", 200), "deepseek-v4-pro") {
		t.Fatal("missing editor preference")
	}
	admin.do("PUT", "preferences/models", `{"provider":"deepseek","model":"deepseek-v4-pro","effort":"max"}`, 204)
	if !handle(editor.Prompt{Action: "agent", Provider: "codex"}).Saved || !strings.Contains(admin.do("GET", "preferences/models", "", 200), `"agent":"codex"`) {
		t.Fatal("missing editor agent")
	}
	admin.do("PUT", "preferences/agent", `{"agent":"deepseek"}`, 204)
	admin.do("PUT", "preferences/agent", `{"agent":"invalid"}`, 400)
	reopened := g.agentHandler(&editorSession{ctx: ctx, cancel: cancel, editorGrant: editorGrant{user: u, login: login, agents: true, workspace: 1, project: g.project(u, 1)}})
	info := reopened(editor.Prompt{Action: "providers"})
	if info.Agent != "deepseek" {
		t.Fatal(info)
	}
	prefs := info.Preferences
	if prefs["codex"].Model != "test" || prefs["codex"].Effort != "high" || prefs["deepseek"].Model != "deepseek-v4-pro" || prefs["deepseek"].Effort != "max" || len(jobs.modelPreferences(u.ID+1)) != 0 {
		t.Fatal(prefs)
	}
	p := editor.Prompt{Action: "send", Provider: "codex", Message: "hello", Model: "test", Effort: "high"}
	for _, choice := range []string{"", "subscription", "project"} {
		p.Connection = choice
		p.Chat = 0
		reply := handle(p)
		if reply.Status != "queued" || reply.Chat == 0 {
			t.Fatal(reply)
		}
		var project bool
		if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM project_chats WHERE chat=?)", reply.Chat).Scan(&project); err != nil || project != (choice == "project") {
			t.Fatal("unexpected project route", choice, err)
		}
		p.Chat = reply.Chat
		p.Connection = "project"
		if reply := handle(p); reply.Error == "" {
			t.Fatal("accepted a connection override during chat")
		}
		jobs.mu.Lock()
		jobs.interrupt(p.Chat)
		jobs.mu.Unlock()
		p.Connection = ""
		if reply := handle(p); reply.Status != "queued" || reply.Chat != p.Chat {
			t.Fatal(reply)
		}
		jobs.mu.Lock()
		turn := jobs.queue[0]
		route := turn.projectAPI
		jobs.interrupt(p.Chat)
		jobs.mu.Unlock()
		if turn.model != p.Model || turn.effort != p.Effort {
			t.Fatal("lost model or effort")
		}
		if route != project {
			t.Fatal("route changed on continuation")
		}
	}
	p.Chat = 0
	available = false
	p.Connection = "project"
	if reply := handle(p); reply.Error == "" || reply.Chat != 0 {
		t.Fatal("unavailable project route accepted")
	}
	if info := handle(editor.Prompt{Action: "providers"}); info.ProjectAvailable {
		t.Fatal(info)
	}
	p.Connection = "invalid"
	if reply := handle(p); reply.Error == "" {
		t.Fatal("accepted invalid connection")
	}
	if key, _, err := jobs.accounts.providerKey(true); err != nil || key != "test-project-key" {
		t.Fatal("key changed")
	}
}

func TestEditorAccess(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ready := false
	handlers := make(chan func(editor.Prompt) editor.Reply, 1)
	stopped := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("credentials forwarded")
		}
		w.Header().Set("Set-Cookie", "untrusted=value")
		fmt.Fprint(w, r.URL.RequestURI())
	}))
	defer upstream.Close()
	cfg := Config{Data: dir, Root: dir, isolationReady: func() bool { return true }, admission: func(string, string) string { return "Waiting for capacity." }, editorReady: func() bool { return ready },
		startEditor: func(ctx context.Context, project editor.Project, dev bool) (*editor.Worker, error) {
			if !dev || !project.Trusted || project.Folder != filepath.Join(dir, "developers", "2", "mine", "project") {
				t.Fatal("wrong workspace")
			}
			return &editor.Worker{ServeAgents: func(handle func(editor.Prompt) editor.Reply) { handlers <- handle }, Dial: func(ctx context.Context) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "tcp", upstream.Listener.Addr().String())
			}, Close: func() { close(stopped) }}, nil
		}}
	h, err := Handler(db, fstest.MapFS{}, addr, cfg)
	if err != nil {
		t.Fatal(err)
	}
	admin := owner(t, h, dir)
	folder := filepath.Join(dir, "admin")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	admin.do("POST", "workspaces", fmt.Sprintf(`{"path":%q,"agent":"codex"}`, folder), 201)
	admin.do("POST", "workspaces/1/editor", "{}", 409)
	ready = true
	const credentials = `{"name":"dev","password":"testing-only-123","role":"developer"}`
	admin.do("POST", "users", credentials, 201)
	dev := &browser{t: t, h: h}
	dev.do("POST", "auth/login", `{"name":"dev","password":"testing-only-123"}`, 200)
	dev.do("POST", "workspaces", `{"path":"mine","agent":"deepseek"}`, 201)
	dev.do("POST", "workspaces/1/editor", "{}", 404)
	dev.do("PUT", "workspaces/1/editor/trust", `{"trusted":false}`, 404)
	admin.do("PUT", "workspaces/2/editor/trust", `{"trusted":false}`, 404)
	admin.do("PUT", "workspaces/1/editor/trust", `{"trusted":false}`, 204)
	admin.do("POST", "workspaces/1/editor", `{"agents":true}`, 403)
	admin.do("POST", "workspaces/1/editor", `{"agents":true,"workspace":2}`, 400)
	if !strings.Contains(admin.do("GET", "workspaces", "", 200), `"editorTrusted":false`) || !strings.Contains(dev.do("GET", "workspaces", "", 200), `"editorTrusted":true`) {
		t.Fatal("trust not scoped")
	}
	dev.do("PUT", "workspaces/2/editor/trust", `{}`, 400)
	admin.do("POST", "workspaces/2/editor", "{}", 404)
	const viewer = `{"name":"viewer","password":"testing-only-123"}`
	admin.do("POST", "users", viewer, 201)
	reader := &browser{t: t, h: h}
	reader.do("POST", "auth/login", viewer, 200)
	reader.do("POST", "workspaces/1/editor", "{}", 403)
	reader.do("PUT", "workspaces/1/editor/trust", `{"trusted":true}`, 403)
	var result struct{ Ticket string }
	if err := json.Unmarshal([]byte(dev.do("POST", "workspaces/2/editor", `{"agents":true}`, 201)), &result); err != nil || result.Ticket == "" {
		t.Fatal("missing launch grant")
	}
	const origin = "http://127.0.0.2:8787"
	open := func(source string, want int) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", origin+"/open", strings.NewReader(url.Values{"ticket": {result.Ticket}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", source)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("open: %d", w.Code)
		}
		return w
	}
	open("http://foreign.test", 403)
	redirect := open("http://"+addr, 303)
	open("http://"+addr, 403)
	admin.do("PUT", "settings/deepseek", `{"token":"test-key"}`, 204)
	var handle func(editor.Prompt) editor.Reply
	select {
	case handle = <-handlers:
	case <-time.After(2 * time.Second):
		t.Fatal("missing agent handler")
	}
	if info := handle(editor.Prompt{Action: "providers"}); info.Owner || info.ProjectAvailable || len(info.Providers) != 2 || len(info.Models) != 2 || !info.Models[0].Default {
		t.Fatal(info)
	}
	if reply := handle(editor.Prompt{Action: "send", Provider: "codex", Connection: "project", Message: "hello"}); reply.Error == "" || reply.Chat != 0 {
		t.Fatal(reply)
	}
	prompt := editor.Prompt{Action: "send", Provider: "deepseek", Message: "hello"}
	for range 2 {
		reply := handle(prompt)
		if reply.Error != "" || reply.Status != "queued" || reply.Chat == 0 {
			t.Fatal(reply)
		}
		prompt.Chat = reply.Chat
		dev.do("POST", fmt.Sprintf("chats/%d/interrupt", reply.Chat), "{}", 204)
	}
	if chats := dev.do("GET", "chats", "", 200); !strings.Contains(chats, `"model":"deepseek-flash"`) || !strings.Contains(chats, `"effort":"high"`) {
		t.Fatal(chats)
	}
	prompt.Model, prompt.Effort = "deepseek-v4-pro", "low"
	reply := handle(prompt)
	if reply.Error != "" || reply.Chat != prompt.Chat {
		t.Fatal(reply)
	}
	dev.do("POST", fmt.Sprintf("chats/%d/interrupt", reply.Chat), "{}", 204)
	if chats := dev.do("GET", "chats", "", 200); !strings.Contains(chats, `"model":"deepseek-v4-pro"`) || !strings.Contains(chats, `"effort":"low"`) {
		t.Fatal(chats)
	}
	prompt.Effort = "invalid"
	if reply := handle(prompt); reply.Error == "" {
		t.Fatal("invalid effort accepted")
	}
	cookie := redirect.Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.Path == "/" || strings.Contains(redirect.Header().Get("Location"), result.Ticket) {
		t.Fatal("unsafe editor grant")
	}
	view := func(c *http.Cookie, source string, want int) {
		r := httptest.NewRequest("GET", origin+redirect.Header().Get("Location"), nil)
		if c != nil {
			r.AddCookie(c)
		}
		r.Header.Set("Origin", source)
		r.Header.Set("Authorization", "private")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("editor: %d", w.Code)
		}
		if want == 200 && (w.Body.String() != "/?folder=/project" || w.Header().Get("Set-Cookie") != "") {
			t.Fatal("unexpected proxy response")
		}
	}
	view(nil, origin, 403)
	view(cookie, "http://foreign.test", 403)
	view(cookie, origin, 200)
	dev.do("PUT", "workspaces/2/editor/trust", `{"trusted":false}`, 409)
	view(cookie, origin, 200)
	dev.do("PUT", "workspaces/2/editor/trust", `{"trusted":false,"confirm":true}`, 204)
	dev.do("POST", "auth/logout", "{}", 204)
	dev.do("POST", "auth/login", `{"name":"dev","password":"testing-only-123"}`, 200)
	if !strings.Contains(dev.do("GET", "workspaces", "", 200), `"editorTrusted":false`) {
		t.Fatal("trust was not preserved")
	}
	view(cookie, origin, 403)
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("worker retained after revocation")
	}
}
