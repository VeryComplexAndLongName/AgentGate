package catalog

import (
	"context"
	"crypto/subtle"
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
	"github.com/VeryComplexAndLongName/AgentGate/internal/editor"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

type Config struct {
	editorReady                            func() bool
	startEditor                            func(context.Context, editor.Project, bool) (*editor.Worker, error)
	admission                              func(string, string) string
	isolationReady                         func() bool
	codexReady, ownerProjectReady          func() bool
	personalAvailable                      func(int64) bool
	Git                                    repository.Config
	Data, Root, Socket, DeepSocket, GitKey string
}
type active struct {
	projectAPI     bool
	provider       string
	actor, private int64
	taskID         int64
	id             int64
	cancel         context.CancelFunc
	decisions      chan chatagent.Decision
	pending        *chatagent.Approval
	gitPending     *chatagent.Approval
	gitDecision    chan bool
	preview        strings.Builder
}
type chats struct {
	lastActor    int64
	auth         *access
	queue        []queuedTurn
	retry        *time.Timer
	accounts     *gitAccounts
	gitBusy      bool
	clone        cloneStatus
	db           *sql.DB
	cfg          Config
	mu           sync.Mutex
	run          *active
	login        *codex.Device
	loginUser    int64
	loginSession []byte
	loginCancel  context.CancelFunc
	accountMu    sync.Mutex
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
	m.HandleFunc("PUT /api/v1/preferences/agent", s.agentPreference)
	m.HandleFunc("GET /api/v1/preferences/models", s.preferences)
	m.HandleFunc("PUT /api/v1/preferences/models", s.preferences)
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
func (s *chats) connectCodex(user account) (*codex.Client, error) {
	if user.Developer {
		return s.personalClient(user.ID)
	}
	return codex.Connect(s.cfg.Socket)
}

func (s *chats) provider(w http.ResponseWriter, r *http.Request) {
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	user, authErr := s.auth.current(r)
	if authErr != nil || (!user.Owner && !user.Developer) {
		fail(w, 403, "Coding access required.")
		return
	}
	if s.cfg.Root == "" {
		fail(w, 409, "Start AgentGate with -root to enable server coding.")
		return
	}
	s.mu.Lock()
	login := s.login
	sameLogin := s.loginUser == user.ID && subtle.ConstantTimeCompare(s.loginSession, sessionID(r)) == 1
	busy := s.run != nil || len(s.queue) > 0
	s.mu.Unlock()
	if login != nil {
		if !sameLogin {
			fail(w, 409, "Another sign-in is in progress.")
			return
		}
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
	if user.Developer && busy {
		fail(w, 409, "Wait for the current coding task to finish.")
		return
	}
	client, err := s.connectCodex(user)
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
	s.loginUser = user.ID
	s.loginSession = sessionID(r)
	s.loginCancel = cancel
	s.mu.Unlock()
	keep = true
	go func() {
		defer cancel()
		defer client.Close()
		client.WaitLogin(ctx, device.LoginID)
		s.mu.Lock()
		s.login = nil
		s.loginSession = nil
		s.loginUser = 0
		s.mu.Unlock()
	}()
	respond(w, 200, codex.Object{"device": device})
}

type chat struct {
	ProjectAPI bool   `json:"projectAPI,omitempty"`
	Actor      int64  `json:"actor"`
	Project    string `json:"project,omitempty"`
	Provider   string `json:"provider"`
	ID         int64  `json:"id"`
	Workspace  int64  `json:"workspace"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	Model      string `json:"model"`
	Effort     string `json:"effort"`
	Updated    int64  `json:"updated"`
}

func (s *chats) list(w http.ResponseWriter, r *http.Request) {
	u := actor(r)
	rows, err := s.db.Query(`SELECT c.id,c.workspace,c.title,c.status,c.model,c.effort,c.updated,
 CASE WHEN EXISTS(SELECT 1 FROM deepseek_chats WHERE chat=c.id) THEN 'deepseek' ELSE 'codex' END,
 coalesce(d.uid,(SELECT id FROM users WHERE owner=1)),w.path,EXISTS(SELECT 1 FROM project_chats WHERE chat=c.id)
 FROM chats c JOIN workspaces w ON w.id=c.workspace LEFT JOIN developer_workspaces d ON d.workspace=c.workspace
 WHERE ?=0 OR d.uid=? ORDER BY c.updated DESC,c.id DESC`, u.scope(), u.ID)
	if err != nil {
		dbError(w)
		return
	}
	defer rows.Close()
	list := []chat{}
	for rows.Next() {
		var c chat
		var path string
		if rows.Scan(&c.ID, &c.Workspace, &c.Title, &c.Status, &c.Model, &c.Effort, &c.Updated, &c.Provider, &c.Actor, &path, &c.ProjectAPI) != nil {
			dbError(w)
			return
		}
		if c.Actor != u.ID || u.Developer {
			c.Project = filepath.Base(filepath.Dir(path))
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

type turnInput struct {
	Connection                       string `json:"connection,omitempty"`
	Workspace                        int64
	Message, Model, Effort, Provider string
}
type turnResult struct {
	ID     int64  `json:"id"`
	Task   int64  `json:"task"`
	Status string `json:"status"`
}
type turnError struct {
	code    int
	message string
}

func (s *chats) start(w http.ResponseWriter, r *http.Request) {
	var in turnInput
	if !decode(w, r, &in) {
		return
	}
	result, err := s.submit(sessionID(r), r.PathValue("id"), in)
	if err != nil {
		fail(w, err.code, err.message)
		return
	}
	respond(w, 202, result)
}

func (s *chats) submit(login []byte, chatID string, in turnInput) (turnResult, *turnError) {
	in.Message = strings.TrimSpace(in.Message)
	if in.Message == "" || len(in.Message) > 64000 || len(in.Model) > 128 || len(in.Effort) > 32 || (in.Model == "" && in.Effort != "") {
		return turnResult{}, &turnError{400, "Invalid message, model or effort."}
	}
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.login != nil || len(s.queue) >= 32 {
		return turnResult{}, &turnError{409, "Finish sign-in or wait for a queue slot."}
	}
	owner, err := s.auth.currentDigest(login)
	if err != nil || (!owner.Owner && !owner.Developer) {
		return turnResult{}, &turnError{401, "Sign in to continue."}
	}
	var id int64
	var remote, folder string
	var projectAPI bool
	if chatID != "" {
		var deep bool
		var status string
		if s.db.QueryRow("SELECT id,workspace,remote,status,EXISTS(SELECT 1 FROM deepseek_chats WHERE chat=chats.id),EXISTS(SELECT 1 FROM project_chats WHERE chat=chats.id) FROM chats WHERE id=?", chatID).Scan(&id, &in.Workspace, &remote, &status, &deep, &projectAPI) != nil {
			return turnResult{}, &turnError{404, "Conversation not found."}
		}
		uid, err := s.chatActor(id)
		if err != nil || uid != owner.ID {
			return turnResult{}, &turnError{404, "Conversation not found."}
		}
		if status == "running" || status == "queued" {
			return turnResult{}, &turnError{409, "This conversation already has an active turn."}
		}
		expected := "codex"
		if deep {
			expected = "deepseek"
		}
		if in.Provider != "" && in.Provider != expected {
			return turnResult{}, &turnError{409, "Start a new chat to switch agents."}
		}
		in.Provider = expected
	}

	if in.Connection != "" && (id != 0 || (in.Provider != "" && in.Provider != "codex")) {
		return turnResult{}, &turnError{400, "Choose a connection only for a new Codex chat."}
	}
	switch in.Provider {
	case "", "codex":
		in.Provider = "codex"
		switch in.Connection {
		case "", "subscription":
		case "project":
			if !owner.Owner {
				return turnResult{}, &turnError{403, "Only the owner can select the project connection."}
			}
			projectAPI = true
		default:
			return turnResult{}, &turnError{400, "Unknown Codex connection."}
		}
		if projectAPI {
			key, _, err := s.accounts.providerKey(true)
			if err != nil || key == "" || !s.projectReady(owner.Developer) {
				return turnResult{}, &turnError{409, projectKeyError}
			}
		}
		if owner.Developer && !projectAPI && !s.personalReady(owner.ID) {
			return turnResult{}, &turnError{409, "Sign in with your own ChatGPT account under Agents before using Codex."}
		}
	case "deepseek":
		if (!owner.Developer && s.cfg.DeepSocket == "") || (owner.Developer && !s.cfg.isolationReady()) || !deepseek.Valid(in.Model, in.Effort) {
			return turnResult{}, &turnError{400, "Check the DeepSeek worker, model and reasoning effort."}
		}
		key, _, e := s.accounts.deepKey()
		if e != nil || key == "" || s.accounts.deepRejected(key) {
			return turnResult{}, &turnError{409, deepKeyError}
		}
	default:
		return turnResult{}, &turnError{400, "Unknown coding agent."}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return turnResult{}, &turnError{500, "Database unavailable."}
	}
	defer tx.Rollback()
	var project string
	agentID := "codex"
	if owner.Developer {
		agentID = "deepseek"
	}
	if tx.QueryRow(`SELECT w.path FROM workspaces w LEFT JOIN developer_workspaces d ON d.workspace=w.id
 WHERE w.id=? AND coalesce(d.uid,0)=? AND w.agent=?`, in.Workspace, owner.privateID(), agentID).Scan(&folder) != nil {
		return turnResult{}, &turnError{400, "Select a registered coding folder under the configured root."}
	}
	project = filepath.Base(folder)
	if owner.Developer {
		project = filepath.Base(filepath.Dir(folder))
	}
	if !s.validFor(folder, owner.privateID()) {
		return turnResult{}, &turnError{400, "Select a registered coding folder under the configured root."}
	}
	if id == 0 {
		err = tx.QueryRow("INSERT INTO chats(workspace,title,status,model,effort,updated) VALUES(?,?,'queued',?,?,unixepoch()) RETURNING id", in.Workspace, cut(in.Message, 80), in.Model, in.Effort).Scan(&id)
		if err == nil && projectAPI {
			_, err = tx.Exec("INSERT INTO project_chats(chat) VALUES(?)", id)
		}
		if err == nil && in.Provider == "deepseek" {
			_, err = tx.Exec("INSERT INTO deepseek_chats(chat) VALUES(?)", id)
		}
	} else {
		_, err = tx.Exec("UPDATE chats SET status='queued',model=?,effort=?,updated=unixepoch() WHERE id=?", in.Model, in.Effort, id)
	}
	if err != nil {
		return turnResult{}, &turnError{500, "Database unavailable."}
	}
	turn := queuedTurn{projectAPI: projectAPI, actor: owner.ID, private: owner.privateID(), chat: id, folder: folder, provider: in.Provider, remote: remote, message: in.Message, model: in.Model, effort: in.Effort}
	turn.task, err = insertTask(tx, owner.ID, task{Chat: id, Workspace: in.Workspace, Project: project, Kind: in.Provider, Action: "turn", Model: in.Model, Effort: in.Effort, Status: "queued"})
	if err != nil {
		return turnResult{}, &turnError{500, "Database unavailable."}
	}
	if _, err = tx.Exec("INSERT INTO events(chat,kind,body,created) VALUES(?,'user',?,unixepoch())", id, in.Message); err != nil || tx.Commit() != nil {
		return turnResult{}, &turnError{500, "Database unavailable."}
	}
	s.queue = append(s.queue, turn)
	s.dispatch()
	var status string
	if err := s.db.QueryRow("SELECT status FROM tasks WHERE id=?", turn.task).Scan(&status); err != nil {
		return turnResult{}, &turnError{500, "Database unavailable."}
	}
	return turnResult{id, turn.task, status}, nil
}
func (s *chats) launch(turn queuedTurn, key string) {
	id, folder := turn.chat, turn.folder
	ctx, cancel := context.WithCancel(context.Background())
	run := &active{projectAPI: turn.projectAPI, provider: turn.provider, actor: turn.actor, private: turn.private, id: id, taskID: turn.task, cancel: cancel, decisions: make(chan chatagent.Decision, 1)}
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
	if !s.validFor(req.Folder, run.private) {
		err = errors.New("Workspace changed before start")
	} else if run.private != 0 {
		if run.provider == "codex" {
			if run.projectAPI {
				err = deepseek.RunCodex(ctx, key, req, run.decisions)
			} else {
				err = deepseek.RunSubscription(ctx, s.personalPath(run.private), req, run.decisions)
			}
		} else {
			err = deepseek.RunIsolated(ctx, key, req, run.decisions)
		}
	} else {
		err = s.withGit(ctx, run, req, func(req chatagent.Request) error {
			if run.projectAPI {
				return deepseek.RunOwnerProject(ctx, key, req, run.decisions)
			}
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
	uid, e := s.chatActor(id)
	if e != nil || !actor(r).canSee(uid) {
		fail(w, 404, "Conversation not found.")
		return
	}
	feed, err := s.readFeed(id, after)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, 404, "Conversation not found.")
		return
	}
	if err != nil {
		dbError(w)
		return
	}
	if actor(r).ID != uid {
		feed["pending"] = nil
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
	uid, e := s.chatActor(id)
	if e != nil || !actor(r).canSee(uid) || (!stop && actor(r).ID != uid) {
		fail(w, 404, "Conversation not found.")
		return
	}
	if stop && s.interrupt(id) {
		w.WriteHeader(204)
		return
	}
	if s.run == nil || s.run.id != id {
		fail(w, 409, "No active turn.")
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

// Caller holds s.mu.
func (s *chats) interrupt(id int64) bool {
	if s.cancelQueued(id, 0) {
		return true
	}
	if s.run != nil && s.run.id == id {
		s.run.cancel()
		return true
	}
	return false
}

func (s *chats) projectReady(developer bool) bool {
	if developer {
		return s.cfg.codexReady()
	}
	return s.cfg.ownerProjectReady()
}
