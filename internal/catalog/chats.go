package catalog

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	chatagent "github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
	"github.com/VeryComplexAndLongName/AgentGate/internal/deepseek"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

type Config struct {
	admission                              func(string, string) string
	Git                                    repository.Config
	Data, Root, Socket, DeepSocket, GitKey string
}
type active struct {
	taskID      int64
	id          int64
	cancel      context.CancelFunc
	decisions   chan chatagent.Decision
	pending     *chatagent.Approval
	gitPending  *chatagent.Approval
	gitDecision chan bool
	preview     strings.Builder
}
type chats struct {
	auth        *access
	queue       []queuedTurn
	retry       *time.Timer
	accounts    *gitAccounts
	gitBusy     bool
	clone       cloneStatus
	db          *sql.DB
	cfg         Config
	mu          sync.Mutex
	run         *active
	login       *codex.Device
	loginCancel context.CancelFunc
	accountMu   sync.Mutex
}

func (s *chats) valid(path string) bool {
	if s.cfg.Root == "" {
		return false
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return false
	}
	rel, err := filepath.Rel(s.cfg.Root, path)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
func (s *chats) routes(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/codex", s.provider)
	m.HandleFunc("POST /api/v1/codex/login", s.provider)
	m.HandleFunc("POST /api/v1/codex/logout", s.provider)
	m.HandleFunc("GET /api/v1/folders", s.folders)
	m.HandleFunc("GET /api/v1/chats", s.list)
	m.HandleFunc("POST /api/v1/chats", s.start)
	m.HandleFunc("POST /api/v1/chats/{id}/messages", s.start)
	m.HandleFunc("GET /api/v1/chats/{id}/events", s.events)
	m.HandleFunc("POST /api/v1/chats/{id}/interrupt", s.control)
	m.HandleFunc("POST /api/v1/chats/{id}/decision", s.control)
}
func (s *chats) folders(w http.ResponseWriter, r *http.Request) {
	paths := []string{}
	if s.cfg.Root != "" {
		entries, err := os.ReadDir(s.cfg.Root)
		if err != nil {
			fail(w, 500, "Cannot list the workspace root.")
			return
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			p := filepath.Join(s.cfg.Root, e.Name())
			if s.valid(p) {
				paths = append(paths, p)
			}
		}
	}
	respond(w, 200, codex.Object{"root": s.cfg.Root, "folders": paths})
}
func (s *chats) provider(w http.ResponseWriter, r *http.Request) {
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	if s.cfg.Root == "" {
		fail(w, 409, "Start AgentGate with -root to enable server coding.")
		return
	}
	s.mu.Lock()
	login := s.login
	busy := s.run != nil || len(s.queue) > 0
	s.mu.Unlock()
	if login != nil {
		if r.URL.Path == "/api/v1/codex/logout" {
			s.loginCancel()
			w.WriteHeader(204)
			return
		}
		respond(w, 200, codex.Object{"device": login})
		return
	}
	if busy && r.Method != "GET" {
		fail(w, 409, "Stop the current task before changing accounts.")
		return
	}
	client, err := codex.Connect(s.cfg.Socket)
	if err != nil {
		fail(w, 503, err.Error())
		return
	}
	keep := false
	defer func() {
		if !keep {
			client.Close()
		}
	}()
	if r.URL.Path == "/api/v1/codex/logout" {
		if err = client.Logout(); err != nil {
			fail(w, 502, err.Error())
			return
		}
		w.WriteHeader(204)
		return
	}
	acc, err := client.Account()
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	if acc.Type == "chatgpt" {
		models, err := client.Models()
		if err != nil {
			fail(w, 502, err.Error())
			return
		}
		respond(w, 200, codex.Object{"account": acc, "models": models})
		return
	}
	if r.Method == "GET" {
		respond(w, 200, codex.Object{"account": acc})
		return
	}
	device, err := client.Login()
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	s.mu.Lock()
	s.login = &device
	s.loginCancel = cancel
	s.mu.Unlock()
	keep = true
	go func() {
		defer cancel()
		defer client.Close()
		client.WaitLogin(ctx, device.LoginID)
		s.mu.Lock()
		s.login = nil
		s.mu.Unlock()
	}()
	respond(w, 200, codex.Object{"device": device})
}

type chat struct {
	Provider  string `json:"provider"`
	ID        int64  `json:"id"`
	Workspace int64  `json:"workspace"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	Model     string `json:"model"`
	Effort    string `json:"effort"`
	Updated   int64  `json:"updated"`
}

func (s *chats) list(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query("SELECT id,workspace,title,status,model,effort,updated, CASE WHEN EXISTS(SELECT 1 FROM deepseek_chats WHERE chat=chats.id) THEN 'deepseek' ELSE 'codex' END FROM chats ORDER BY updated DESC,id DESC")
	if err != nil {
		dbError(w)
		return
	}
	defer rows.Close()
	list := []chat{}
	for rows.Next() {
		var c chat
		if rows.Scan(&c.ID, &c.Workspace, &c.Title, &c.Status, &c.Model, &c.Effort, &c.Updated, &c.Provider) != nil {
			dbError(w)
			return
		}
		list = append(list, c)
	}
	if rows.Err() != nil {
		dbError(w)
		return
	}
	respond(w, 200, list)
}
func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "") + "\n[truncated]"
}
func (s *chats) start(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Workspace                        int64
		Message, Model, Effort, Provider string
	}
	if !decode(w, r, &in) {
		return
	}
	in.Message = strings.TrimSpace(in.Message)
	if in.Message == "" || len(in.Message) > 64000 || len(in.Model) > 128 || len(in.Effort) > 32 || (in.Model == "" && in.Effort != "") {
		fail(w, 400, "Invalid message, model or effort.")
		return
	}
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.login != nil || len(s.queue) >= 32 {
		fail(w, 409, "Finish sign-in or wait for a queue slot.")
		return
	}
	owner, err := s.auth.current(r)
	if err != nil {
		fail(w, 401, "Sign in to continue.")
		return
	}
	var id int64
	var remote, folder string
	if r.PathValue("id") != "" {
		var deep bool
		var status string
		if s.db.QueryRow("SELECT id,workspace,remote,status,EXISTS(SELECT 1 FROM deepseek_chats WHERE chat=chats.id) FROM chats WHERE id=?", r.PathValue("id")).Scan(&id, &in.Workspace, &remote, &status, &deep) != nil {
			fail(w, 404, "Conversation not found.")
			return
		}
		if status == "running" || status == "queued" {
			fail(w, 409, "This conversation already has an active turn.")
			return
		}
		expected := "codex"
		if deep {
			expected = "deepseek"
		}
		if in.Provider != "" && in.Provider != expected {
			fail(w, 409, "Start a new chat to switch agents.")
			return
		}
		in.Provider = expected
	}
	switch in.Provider {
	case "", "codex":
		in.Provider = "codex"
	case "deepseek":
		if s.cfg.DeepSocket == "" || !deepseek.Valid(in.Model, in.Effort) {
			fail(w, 400, "Check the DeepSeek worker, model and reasoning effort.")
			return
		}
		key, _, e := s.accounts.deepKey()
		if e != nil || key == "" {
			fail(w, 409, deepKeyError)
			return
		}
	default:
		fail(w, 400, "Unknown coding agent.")
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		dbError(w)
		return
	}
	defer tx.Rollback()
	if tx.QueryRow("SELECT path FROM workspaces WHERE id=? AND agent='codex'", in.Workspace).Scan(&folder) != nil || !s.valid(folder) {
		fail(w, 400, "Select a registered coding folder under the configured root.")
		return
	}
	if id == 0 {
		err = tx.QueryRow("INSERT INTO chats(workspace,title,status,model,effort,updated) VALUES(?,?,'queued',?,?,unixepoch()) RETURNING id", in.Workspace, cut(in.Message, 80), in.Model, in.Effort).Scan(&id)
		if err == nil && in.Provider == "deepseek" {
			_, err = tx.Exec("INSERT INTO deepseek_chats(chat) VALUES(?)", id)
		}
	} else {
		_, err = tx.Exec("UPDATE chats SET status='queued',model=?,effort=?,updated=unixepoch() WHERE id=?", in.Model, in.Effort, id)
	}
	if err != nil {
		dbError(w)
		return
	}
	turn := queuedTurn{chat: id, folder: folder, provider: in.Provider, remote: remote, message: in.Message, model: in.Model, effort: in.Effort}
	turn.task, err = insertTask(tx, owner.ID, task{Chat: id, Workspace: in.Workspace, Project: filepath.Base(folder), Kind: in.Provider, Action: "turn", Model: in.Model, Effort: in.Effort, Status: "queued"})
	if err != nil {
		dbError(w)
		return
	}
	if _, err = tx.Exec("INSERT INTO events(chat,kind,body,created) VALUES(?,'user',?,unixepoch())", id, in.Message); err != nil || tx.Commit() != nil {
		dbError(w)
		return
	}
	s.queue = append(s.queue, turn)
	s.dispatch()
	var status string
	if err := s.db.QueryRow("SELECT status FROM tasks WHERE id=?", turn.task).Scan(&status); err != nil {
		dbError(w)
		return
	}
	respond(w, 202, codex.Object{"id": id, "task": turn.task, "status": status})
}
func (s *chats) launch(turn queuedTurn, key string) {
	id, folder := turn.chat, turn.folder
	ctx, cancel := context.WithCancel(context.Background())
	run := &active{id: id, taskID: turn.task, cancel: cancel, decisions: make(chan chatagent.Decision, 1)}
	s.run = run
	req := chatagent.Request{Remote: turn.remote, Folder: folder, Prompt: turn.message, Model: turn.model, Effort: turn.effort,
		SaveThread: func(remote string) error {
			_, err := s.db.Exec("UPDATE chats SET remote=? WHERE id=?", remote, id)
			return err
		},
		Pending: func(a *chatagent.Approval) { s.mu.Lock(); defer s.mu.Unlock(); run.pending = a },
		Preview: func(fragment string) {
			s.mu.Lock()
			defer s.mu.Unlock()
			if fragment == "" {
				run.preview.Reset()
			} else if run.preview.Len() < 65536 {
				run.preview.WriteString(fragment)
			}
		},
		FileDiff: func(path string) string { return s.fileDiff(folder, path) },
		Event: func(kind, body string) error {
			if kind == "delta" || kind == "assistant" {
				s.mu.Lock()
				defer s.mu.Unlock()
				run.preview.Reset()
			}
			_, err := s.db.Exec("INSERT INTO events(chat,kind,body,created) VALUES(?,?,?,unixepoch())", id, kind, cut(body, 65536))
			return err
		},
	}
	go s.execute(ctx, run, req, key)
}
func (s *chats) execute(ctx context.Context, run *active, req chatagent.Request, key string) {
	defer run.cancel()
	var err error
	if !s.valid(req.Folder) {
		err = errors.New("Workspace changed before start")
	} else {
		err = s.withGit(ctx, run, req, func(req chatagent.Request) error {
			if key != "" {
				return deepseek.Run(ctx, s.cfg.DeepSocket, key, req, run.decisions)
			}
			client, err := codex.Connect(s.cfg.Socket)
			if err == nil {
				defer client.Close()
				err = client.Run(ctx, req, run.decisions)
			}
			return err
		})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	status := "completed"
	if errors.Is(err, context.Canceled) || ctx.Err() != nil {
		status = "interrupted"
	} else if err != nil {
		status = "failed"
		_ = req.Event("error", err.Error())
	}
	s.setTurnStatus(run.taskID, run.id, status, "")
	s.run = nil
	s.dispatch()
}

type event struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"`
	Body    string `json:"body"`
	Created int64  `json:"created"`
}

func (s *chats) events(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	feed, err := s.readFeed(id, after)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, 404, "Conversation not found.")
		return
	}
	if err != nil {
		dbError(w)
		return
	}
	respond(w, 200, feed)
}

// Take a consistent snapshot so an ACP commit cannot appear together with
// its temporary preview. Release the lock before writing to the browser.
func (s *chats) readFeed(id, after int64) (codex.Object, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var pending *chatagent.Approval
	var preview, status string
	if s.run != nil && s.run.id == id {
		pending = s.run.pending
		preview = s.run.preview.String()
		if s.run.gitPending != nil {
			pending = s.run.gitPending
		}
	}
	if err := s.db.QueryRow("SELECT status FROM chats WHERE id=?", id).Scan(&status); err != nil {
		return nil, err
	}
	rows, err := s.db.Query("SELECT id,kind,body,created FROM events WHERE chat=? AND id>? ORDER BY id LIMIT 100", id, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []event{}
	for rows.Next() {
		var e event
		if err := rows.Scan(&e.ID, &e.Kind, &e.Body, &e.Created); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	feed := codex.Object{"events": events, "pending": pending, "status": status, "more": len(events) == 100, "preview": preview}
	if status == "queued" {
		for _, turn := range s.queue {
			if turn.chat == id {
				feed["reason"] = s.waitReason(turn.task)
				feed["task"] = turn.task
				break
			}
		}
	} else if s.run != nil && s.run.id == id {
		feed["task"] = s.run.taskID
	}
	return feed, rows.Err()
}
func (s *chats) control(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var decision chatagent.Decision
	stop := strings.HasSuffix(r.URL.Path, "/interrupt")
	if !stop && !decode(w, r, &decision) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if stop && s.cancelQueued(id, 0) {
		w.WriteHeader(204)
		return
	}
	if s.run == nil || s.run.id != id {
		fail(w, 409, "No active turn.")
		return
	}
	if stop {
		s.run.cancel()
		w.WriteHeader(204)
		return
	}
	if a := s.run.gitPending; a != nil && a.ID == decision.ID {
		s.run.gitPending = nil
		s.run.gitDecision <- decision.Accept
		w.WriteHeader(204)
		return
	}
	if s.run.pending == nil || s.run.pending.ID != decision.ID {
		fail(w, 409, "Request no longer pending.")
		return
	}
	if s.run.pending.Kind == "question" && strings.TrimSpace(decision.Answer) == "" {
		fail(w, 400, "An answer is required.")
		return
	}
	select {
	case s.run.decisions <- decision:
		s.run.pending = nil
		w.WriteHeader(204)
	default:
		fail(w, 409, "Decision already submitted.")
	}
}
