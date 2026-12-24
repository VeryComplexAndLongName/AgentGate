package catalog

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestDeepSeekSettings(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h, err := Handler(db, fstest.MapFS{}, addr, Config{Data: dir, Root: dir, DeepSocket: filepath.Join(dir, "missing"), admission: func(string, string) string { return "" }})
	if err != nil {
		t.Fatal(err)
	}
	b := owner(t, h, dir)
	folder := filepath.Join(dir, "sample")
	if err = os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	b.do("POST", "workspaces", fmt.Sprintf(`{"path":%q,"agent":"codex"}`, folder), 201)
	const path = "settings/deepseek"
	const msg = `{"workspace":1,"provider":"deepseek","model":"deepseek-flash","effort":"high","message":"demo"}`
	b.do("POST", "chats", msg, 409)
	b.do("PUT", path, `{"token":"bad key"}`, 400)
	b.do("PUT", path, `{"token":"fake-demo-key"}`, 204)
	var raw []byte
	if db.QueryRow("SELECT encrypted FROM deepseek_key").Scan(&raw) != nil || bytes.Contains(raw, []byte("fake-demo-key")) {
		t.Fatal("storage")
	}
	if strings.Contains(b.do("GET", path, "", 200), "fake-demo-key") {
		t.Fatal("metadata leak")
	}
	b.do("POST", path+"/copy", `{"password":"wrong"}`, 403)
	b.do("PUT", path, `{"token":"replacement-demo"}`, 204)
	if !strings.Contains(b.do("POST", path+"/copy", `{"password":"testing-only-123"}`, 200), "replacement-demo") {
		t.Fatal("copy")
	}
	b.do("POST", "chats", msg, 202)
	for range 100 {
		if strings.Contains(b.do("GET", "chats", "", 200), "failed") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	list := b.do("GET", "chats", "", 200)
	if !strings.Contains(list, `"provider":"deepseek"`) || !strings.Contains(list, "failed") {
		t.Fatal("worker failure not recorded")
	}
	b.do("POST", "chats/1/messages", `{"provider":"codex","message":"test"}`, 409)
	b.do("DELETE", path, "", 204)
	b.do("POST", "chats/1/messages", msg, 409)
}
