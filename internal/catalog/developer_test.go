package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDeveloperScope(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	signedIn := false
	cfg := Config{Data: dir, Root: dir, admission: func(string, string) string { return "Waiting for capacity." }, codexReady: func() bool { return true }, personalAvailable: func(uid int64) bool { return uid == 2 && signedIn }, isolationReady: func() bool { return true }}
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
	admin.do("POST", "chats", `{"workspace":1,"message":"owner-only"}`, 202)
	const credentials = `{"name":"alice","password":"testing-only-123"}`
	admin.do("POST", "users", credentials, 201)
	dev := &browser{t: t, h: h}
	dev.do("POST", "auth/login", credentials, 200)
	dev.do("GET", "tasks", "", 403)
	admin.do("PATCH", "users/2", `{"role":"developer"}`, 204)
	dev.do("GET", "tasks", "", 401)
	dev.do("POST", "auth/login", credentials, 200)
	for _, path := range []string{"users", "settings/git", "folders", "clone", "resources", "workspaces/1/openspec"} {
		dev.do("GET", path, "", 403)
	}
	dev.do("POST", "workspaces", `{"path":"../other","agent":"deepseek"}`, 400)
	dev.do("POST", "workspaces", `{"path":"mine","agent":"deepseek"}`, 201)
	if got := dev.do("GET", "workspaces", "", 200); strings.Contains(got, dir) || !strings.Contains(got, "mine") {
		t.Fatal(got)
	}
	if strings.Contains(admin.do("GET", "workspaces", "", 200), "mine") {
		t.Fatal("private workspace exposed")
	}
	admin.do("PUT", "preferences/agent", `{"agent":"codex"}`, 204)
	admin.do("PUT", "preferences/models", `{"provider":"deepseek","model":"deepseek-v4-pro","effort":"low"}`, 204)
	if dev.do("GET", "preferences/models", "", 200) != "{}\n" {
		t.Fatal("owner preferences exposed")
	}
	dev.do("PUT", "preferences/agent", `{"agent":"deepseek"}`, 204)
	dev.do("PUT", "preferences/models", `{"provider":"deepseek","model":"deepseek-flash","effort":"max"}`, 204)
	dev.do("PUT", "preferences/models", `{"provider":"deepseek","model":"deepseek-v4-pro","effort":"invalid"}`, 400)
	if !strings.Contains(admin.do("GET", "preferences/models", "", 200), "deepseek-v4-pro") {
		t.Fatal("owner choices overwritten")
	}
	const turn = `{"workspace":2,"message":"private","provider":"deepseek","model":"deepseek-flash","effort":"low"}`
	admin.do("PUT", "settings/deepseek", `{"token":"owner-key"}`, 204)
	dev.do("PUT", "settings/deepseek", `{"token":"test-personal-key"}`, 403)
	dev.do("DELETE", "settings/deepseek", "", 403)
	dev.do("POST", "settings/deepseek/check", "{}", 403)
	dev.do("PUT", "settings/openai", `{"token":"test-key"}`, 403)
	dev.do("POST", "chats", `{"workspace":2,"provider":"codex","message":"test"}`, 409)
	admin.do("PUT", "settings/openai", `{"token":"project-key"}`, 204)
	if strings.Contains(dev.do("GET", "settings/openai", "", 200), "project-key") {
		t.Fatal("key leak")
	}
	dev.do("DELETE", "settings/openai", "", 403)
	dev.do("POST", "settings/deepseek/copy", "{}", 403)
	dev.do("POST", "chats", strings.Replace(turn, "workspace\":2", "workspace\":1", 1), 400)
	dev.do("POST", "chats", turn, 202)
	dev.do("POST", "chats", turn, 202)
	dev.do("GET", "chats/1/events", "", 404)
	dev.do("POST", "chats/1/interrupt", "{}", 404)
	dev.do("POST", "tasks/1/stop", "{}", 404)
	dev.do("POST", "tasks/stop", `{"ids":[1,2]}`, 204)
	if got := dev.do("GET", "tasks", "", 200); strings.Contains(got, "owner") || !strings.Contains(got, `"active":[3]`) {
		t.Fatal(got)
	}
	if got := dev.do("GET", "chats", "", 200); strings.Contains(got, "owner-only") || !strings.Contains(got, "private") {
		t.Fatal(got)
	}
	if got := admin.do("GET", "tasks", "", 200); !strings.Contains(got, `"active":[1,3]`) {
		t.Fatal(got)
	}
	admin.do("GET", "chats/2/events", "", 200)
	dev.do("POST", "chats", `{"workspace":2,"provider":"codex","message":"test"}`, 409)
	dev.do("GET", "codex", "", 409)
	signedIn = true
	dev.do("POST", "chats", `{"workspace":2,"message":"project","provider":"codex","connection":"project"}`, 403)
	dev.do("POST", "chats", `{"workspace":2,"provider":"codex","message":"personal"}`, 202)
	var project bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM project_chats WHERE chat=4)").Scan(&project); err != nil || project {
		t.Fatal("personal chat used project billing")
	}
	dev.do("POST", "tasks/4/stop", "{}", 204)
	admin.do("DELETE", "settings/openai", "", 204)
	admin.do("POST", "chats/2/messages", turn, 404)
	admin.do("PATCH", "users/2", `{"disabled":true}`, 409)
	admin.do("POST", "tasks/3/stop", "{}", 204)
	admin.do("POST", "tasks/1/stop", "{}", 204)
	admin.do("DELETE", "users/2", "", 409)
	admin.do("PATCH", "users/2", `{"role":"viewer"}`, 204)
	dev.do("GET", "tasks", "", 401)
	dev.do("POST", "auth/login", credentials, 200)
	dev.do("GET", "chats", "", 403)
}

func TestAccountRotation(t *testing.T) {
	s := &chats{lastActor: 1}
	for i, uid := range []int64{1, 1, 2, 2, 3, 1, 3} {
		s.queue = append(s.queue, queuedTurn{actor: uid, task: int64(i + 1)})
	}
	for _, want := range []int64{3, 1, 5, 4, 2, 7, 6} {
		index := s.nextIndex()
		if got := s.queue[index].task; got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
		s.rotate(index)
	}
}
