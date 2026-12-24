package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

func TestTaskAdmissionAndRestart(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var blocked atomic.Bool
	blocked.Store(true)
	cfg := Config{Data: dir, Root: dir, Socket: filepath.Join(dir, "missing"), admission: func(string, string) string {
		if blocked.Load() {
			return "Waiting for resources."
		}
		return ""
	}}
	h, err := Handler(db, fstest.MapFS{}, addr, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b := owner(t, h, dir)
	folder := filepath.Join(dir, "project")
	if err = os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	b.do("POST", "workspaces", fmt.Sprintf(`{"path":%q,"agent":"codex"}`, folder), 201)
	const body = `{"workspace":1,"message":"private prompt","model":"test","effort":"high"}`
	b.do("POST", "chats", body, 202)
	b.do("POST", "chats", body, 202)
	b.do("POST", "chats", body, 202)
	history := b.do("GET", "tasks", "", 200)
	if !strings.Contains(history, "Waiting for resources.") || strings.Contains(history, "private prompt") {
		t.Fatal(history)
	}
	b.do("POST", "tasks/stop", `{"ids":[2,3]}`, 204)
	if strings.Count(b.do("GET", "tasks?status=canceled", "", 200), `"status":"canceled"`) != 2 {
		t.Fatal("bulk stop")
	}
	blocked.Store(false)
	deadline := time.Now().Add(10 * time.Second)
	for {
		if strings.Contains(b.do("GET", "tasks?status=failed", "", 200), `"id":1`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("queued task never reached the missing worker")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if _, err = db.Exec("UPDATE tasks SET status='running',finished=0 WHERE id=1; UPDATE chats SET status='running' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var status, chatStatus string
	if err = reopened.QueryRow("SELECT t.status,c.status FROM tasks t JOIN chats c ON c.id=t.chat WHERE t.id=1").Scan(&status, &chatStatus); err != nil || status != "interrupted" || chatStatus != status {
		t.Fatal(status, chatStatus, err)
	}
}
