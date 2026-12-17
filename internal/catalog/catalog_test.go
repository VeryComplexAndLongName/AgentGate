package catalog

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const addr = "127.0.0.1:8787"

func signed(t *testing.T, db *sql.DB) http.Handler {
	h, err := Handler(db, fstest.MapFS{}, addr, Config{Data: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("INSERT OR IGNORE INTO users(id,name,salt,hash,owner) VALUES(1,'owner','s','h',1)")
	if err != nil {
		t.Fatal(err)
	}
	cookie := &http.Cookie{Name: cookieName, Value: token()}
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(cookie)
	if _, err = db.Exec("INSERT INTO sessions VALUES(?,1,unixepoch()+60)", sessionID(r)); err != nil {
		t.Fatal(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.AddCookie(cookie)
		r.Header.Set("X-AgentGate", "1")
		h.ServeHTTP(w, r)
	})
}
func call(t *testing.T, h http.Handler, method, path, body string, code int) string {
	t.Helper()
	r := httptest.NewRequest(method, "http://"+addr+"/api/v1/"+path, strings.NewReader(body))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != code {
		t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
	}
	return w.Body.String()
}

func TestLifecycle(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(file, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	database := filepath.Join(t.TempDir(), "state.db")
	db, err := Open(database)
	if err != nil {
		t.Fatal(err)
	}
	h := signed(t, db)
	create := func(path, agent string, want int) {
		data, _ := json.Marshal(map[string]string{"path": path, "agent": agent})
		call(t, h, "POST", "workspaces", string(data), want)
	}
	create("relative", "codex", 400)
	create(dir, "other", 400)
	create(file, "codex", 400)
	create(dir, "claude", 201)
	create(dir+string(filepath.Separator)+".", "codex", 409)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(database)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h = signed(t, db)
	var list []workspace
	if json.Unmarshal([]byte(call(t, h, "GET", "workspaces", "", 200)), &list) != nil || len(list) != 1 || list[0].Agent != "claude" {
		t.Fatal(list)
	}
	call(t, h, "DELETE", "workspaces/1", "", 204)
	call(t, h, "DELETE", "workspaces/1", "", 404)
	if strings.TrimSpace(call(t, h, "GET", "workspaces", "", 200)) != "[]" {
		t.Fatal("expected empty list")
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != "original" {
		t.Fatal("project files changed")
	}
}

func TestBoundaries(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := signed(t, db)
	if strings.Count(call(t, h, "GET", "agents", "", 200), `"available":false`) != 2 {
		t.Fatal("unexpected agents")
	}
	call(t, h, "GET", "health", "", 200)
	for _, key := range []string{"Host", "Origin", "Sec-Fetch-Site"} {
		r := httptest.NewRequest("POST", "http://"+addr+"/api/v1/workspaces", nil)
		switch key {
		case "Host":
			r.Host = "evil.example"
		case "Origin":
			r.Header.Set(key, "https://evil.example")
		default:
			r.Header.Set(key, "cross-site")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("%s accepted", key)
		}
	}
}
