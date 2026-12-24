package catalog

import (
	"database/sql"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"
)

// Release builds stamp the checked revision. Local Go builds use VCS metadata.
const Version = "0.5.0-preview"

var Build = ""

func init() {
	if Build != "" {
		return
	}
	Build = "local"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && len(setting.Value) >= 12 {
				Build = setting.Value[:12]
			}
			if setting.Key == "vcs.modified" && setting.Value == "true" {
				Build += "-dirty"
			}
		}
	}
}

func initializeTasks(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
 CREATE TABLE IF NOT EXISTS tasks(
 id INTEGER PRIMARY KEY AUTOINCREMENT, actor INTEGER NOT NULL REFERENCES users(id),
 workspace INTEGER REFERENCES workspaces(id) ON DELETE CASCADE,
 chat INTEGER REFERENCES chats(id) ON DELETE CASCADE,
 project TEXT NOT NULL, kind TEXT NOT NULL, action TEXT NOT NULL,
 model TEXT NOT NULL, effort TEXT NOT NULL, branch TEXT NOT NULL,
 status TEXT NOT NULL, submitted INTEGER NOT NULL, started INTEGER NOT NULL, finished INTEGER NOT NULL
 );
 CREATE TABLE IF NOT EXISTS workbench_stages(
 task INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
 result BLOB NOT NULL, changes BLOB NOT NULL, used INTEGER NOT NULL DEFAULT 0
 );
 CREATE INDEX IF NOT EXISTS task_chat ON tasks(chat);
 CREATE INDEX IF NOT EXISTS task_workspace ON tasks(workspace);
 CREATE INDEX IF NOT EXISTS task_status ON tasks(status,id);
 INSERT INTO events(chat,kind,body,created)
 SELECT id,'error','Server restarted. Check the working tree before continuing.',unixepoch()
 FROM chats WHERE status IN ('queued','running');
 UPDATE chats SET status='interrupted' WHERE status IN ('queued','running');
 UPDATE tasks SET status='interrupted',finished=unixepoch()*1000 WHERE status IN ('queued','running');
 `)
	if err != nil {
		return err
	}
	return tx.Commit()
}

type task struct {
	ID        int64  `json:"id"`
	Actor     string `json:"actor"`
	Chat      int64  `json:"chat,omitempty"`
	Workspace int64  `json:"workspace,omitempty"`
	Project   string `json:"project"`
	Kind      string `json:"kind"`
	Action    string `json:"action"`
	Model     string `json:"model,omitempty"`
	Effort    string `json:"effort,omitempty"`
	Branch    string `json:"branch,omitempty"`
	Status    string `json:"status"`
	Submitted int64  `json:"submitted"`
	Started   int64  `json:"started,omitempty"`
	Finished  int64  `json:"finished,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Stoppable bool   `json:"stoppable,omitempty"`
}

type taskWriter interface {
	QueryRow(string, ...any) *sql.Row
}

func insertTask(db taskWriter, actor int64, t task) (int64, error) {
	var id int64
	now := time.Now().UnixMilli()
	if t.Status == "running" {
		t.Started = now
	}
	err := db.QueryRow(`INSERT INTO tasks(actor,workspace,chat,project,kind,action,model,effort,branch,status,submitted,started,finished)
 VALUES(?,nullif(?,0),nullif(?,0),?,?,?,?,?,?,?,?,?,0) RETURNING id`,
		actor, t.Workspace, t.Chat, t.Project, t.Kind, t.Action, t.Model, t.Effort, t.Branch, t.Status, now, t.Started).Scan(&id)
	return id, err
}

func (s *chats) tasks(w http.ResponseWriter, r *http.Request) {
	u := actor(r)
	q := r.URL.Query()
	before := int64(1<<63 - 1)
	if q.Has("before") {
		value, err := strconv.ParseInt(q.Get("before"), 10, 64)
		if err != nil || value < 1 {
			fail(w, 400, "Invalid task cursor.")
			return
		}
		before = value
	}
	status := q.Get("status")
	switch status {
	case "", "queued", "running", "completed", "failed", "interrupted", "canceled":
	default:
		fail(w, 400, "Unknown task status.")
		return
	}
	const limit = 25
	rows, err := s.db.Query(`SELECT t.id,u.name,coalesce(t.chat,0),coalesce(t.workspace,0),t.project,t.kind,t.action,t.model,t.effort,t.branch,t.status,t.submitted,t.started,t.finished
 FROM tasks t JOIN users u ON u.id=t.actor WHERE t.id<? AND (?=0 OR t.actor=?) AND (?='' OR t.status=?) ORDER BY t.id DESC LIMIT ?`, before, u.scope(), u.ID, status, status, limit+1)
	if err != nil {
		dbError(w)
		return
	}
	defer rows.Close()
	items := []task{}
	for rows.Next() {
		var t task
		if rows.Scan(&t.ID, &t.Actor, &t.Chat, &t.Workspace, &t.Project, &t.Kind, &t.Action, &t.Model, &t.Effort, &t.Branch, &t.Status, &t.Submitted, &t.Started, &t.Finished) != nil {
			dbError(w)
			return
		}
		items = append(items, t)
	}
	if rows.Err() != nil {
		dbError(w)
		return
	}
	rows.Close()
	var next int64
	if len(items) > limit {
		items = items[:limit]
		next = items[limit-1].ID
	}
	s.mu.Lock()
	for i := range items {
		t := &items[i]
		t.Stoppable = s.run != nil && t.ID == s.run.taskID && t.Status == "running"
		if t.Status == "queued" {
			t.Reason = s.waitReason(t.ID)
		}
		if t.Status == "running" && s.run != nil && t.ID == s.run.taskID && (s.run.pending != nil || s.run.gitPending != nil) {
			t.Reason = "Waiting for your approval."
		}
	}
	active := []int64{}
	if s.run != nil && u.canSee(s.run.actor) {
		active = append(active, s.run.taskID)
	}
	for _, turn := range s.queue {
		if u.canSee(turn.actor) {
			active = append(active, turn.task)
		}
	}
	s.mu.Unlock()
	respond(w, 200, map[string]any{"items": items, "next": next, "active": active})
}

// Stop only the launches present in the confirmed snapshot, including queued
// turns beyond the current page. Never start the next turn during cancellation.
func (s *chats) stopTasks(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if !decode(w, r, &body) {
		return
	}
	if len(body.IDs) == 0 || len(body.IDs) > 33 {
		fail(w, 400, "Select active coding tasks.")
		return
	}
	ids := map[int64]bool{}
	for _, id := range body.IDs {
		if id < 1 {
			fail(w, 400, "Invalid task ID.")
			return
		}
		ids[id] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		dbError(w)
		return
	}
	defer tx.Rollback()
	remaining := make([]queuedTurn, 0, len(s.queue))
	for _, turn := range s.queue {
		if !ids[turn.task] || !actor(r).canSee(turn.actor) {
			remaining = append(remaining, turn)
			continue
		}
		if err := updateTurn(tx, turn.task, turn.chat, "canceled", "Canceled before launch."); err != nil {
			dbError(w)
			return
		}
	}
	if tx.Commit() != nil {
		dbError(w)
		return
	}
	s.queue = remaining
	if s.run != nil && ids[s.run.taskID] && actor(r).canSee(s.run.actor) {
		s.run.cancel()
	}
	s.dispatch()
	w.WriteHeader(204)
}

func (s *chats) stopTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		fail(w, 400, "Invalid task ID.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var uid int64
	if err := s.db.QueryRow("SELECT actor FROM tasks WHERE id=?", id).Scan(&uid); err != nil || !actor(r).canSee(uid) {
		fail(w, 404, "Task not found.")
		return
	}
	if s.run != nil && s.run.taskID == id {
		s.run.cancel()
	} else if !s.cancelQueued(0, id) {
		fail(w, 409, "This task is no longer active or cannot be stopped.")
		return
	}
	w.WriteHeader(204)
}
