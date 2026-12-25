package catalog

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

type cloneStatus struct {
	State     string     `json:"state"`
	Folder    string     `json:"folder,omitempty"`
	Error     string     `json:"error,omitempty"`
	Workspace *workspace `json:"workspace,omitempty"`
}

func (s *chats) cloneRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/clone", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		status := s.clone
		s.mu.Unlock()
		cfg := s.accounts.gitConfig()
		respond(w, 200, map[string]any{"job": status, "gitea": cfg.Gitea, "relay": cfg.Relay != "", "enabled": s.cfg.Root != ""})
	})
	m.HandleFunc("POST /api/v1/clone", func(w http.ResponseWriter, r *http.Request) {
		var in repository.Request
		if !decode(w, r, &in) {
			return
		}
		cfg := s.accounts.gitConfig()
		if e := s.accounts.apply(cfg, &in); e != nil {
			fail(w, 400, e.Error())
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.gitBusy || s.clone.State == "running" || s.run != nil || len(s.queue) > 0 {
			fail(w, 409, "Wait for the current clone or coding task to finish.")
			return
		}
		dest := filepath.Join(s.cfg.Root, in.Folder)
		var exists bool
		if err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM workspaces WHERE path_key=?)", pathKey(dest)).Scan(&exists); err != nil {
			dbError(w)
			return
		}
		if _, err := os.Lstat(dest); exists || !os.IsNotExist(err) {
			fail(w, 409, "Folder already exists or is inaccessible. Choose another name.")
			return
		}
		owner, err := s.auth.current(r)
		if err != nil {
			fail(w, 401, "Sign in to continue.")
			return
		}
		id, err := insertTask(s.db, owner.ID, task{Project: in.Folder, Kind: "git", Action: "clone", Status: "running"})
		if err != nil {
			dbError(w)
			return
		}
		s.clone = cloneStatus{State: "running", Folder: in.Folder}
		go s.finishClone(cfg, in, dest, id)
		respond(w, 202, s.clone)
	})
}
func pathKey(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}
func (s *chats) finishClone(cfg repository.Config, in repository.Request, dest string, id int64) {
	err := cfg.Clone(in)
	s.mu.Lock()
	defer s.mu.Unlock()
	defer func() {
		_, _ = s.db.Exec("UPDATE tasks SET status=?,finished=? WHERE id=?", s.clone.State, time.Now().UnixMilli(), id)
		s.dispatch()
	}()
	s.clone.State = "failed"
	if err != nil {
		s.clone.Error = err.Error()
		return
	}
	s.clone.Error = "Files were cloned but registration failed. Try Add workspace."
	if !s.valid(dest) {
		return
	}
	w := workspace{Path: dest, Agent: "codex", EditorTrusted: true}
	if err = s.db.QueryRow("INSERT INTO workspaces(path,agent,path_key) VALUES(?,?,?) RETURNING id", dest, w.Agent, pathKey(dest)).Scan(&w.ID); err != nil {
		return
	}
	s.clone = cloneStatus{State: "completed", Folder: in.Folder, Workspace: &w}
}

func (s *chats) git(w http.ResponseWriter, r *http.Request) {
	var op repository.Operation
	if !decode(w, r, &op) {
		return
	}
	if strings.HasPrefix(op.Action, "openspec-") || op.Stage != nil {
		fail(w, 400, "Unknown Git action.")
		return
	}
	s.runProjectOperation(w, r, op)
}

func (s *chats) openSpec(w http.ResponseWriter, r *http.Request) {
	tools := repository.WorkbenchTools()
	if !tools["OpenSpec CLI"] || !tools["Workbench CLI"] || !tools["Node.js"] || !tools["Bubblewrap"] {
		fail(w, 409, "Install the Workbench runtime first.")
		return
	}
	op := repository.Operation{Action: "openspec-status"}
	if r.Method == http.MethodPost {
		var in struct {
			Action, Branch, Head, Agent, Change, Note string
			Confirm, Reviewed                         bool
			Paths                                     []string
			Task                                      int64
		}
		if !decode(w, r, &in) {
			return
		}
		switch in.Action {
		case "plan":
			if (in.Agent != "codex" && in.Agent != "deepseek") || !repository.ValidName(in.Change) || strings.TrimSpace(in.Note) == "" || len(in.Note) > 4000 || strings.ContainsRune(in.Note, 0) {
				fail(w, 400, "Select an agent, an active change and a note of up to 4000 bytes.")
				return
			}
		case "propose", "update", "review", "apply", "verify", "archive":
			requiresReview := in.Action == "apply" || in.Action == "archive"
			requiresPaths := in.Action == "apply" || in.Action == "verify"
			agentOK := in.Agent == "codex" || in.Agent == "deepseek"
			if in.Action == "archive" {
				agentOK = in.Agent == ""
			}
			if !repository.ValidName(in.Change) || len(in.Note) > 4000 || strings.ContainsRune(in.Note, 0) || len(in.Paths) > 12 || !agentOK || (requiresReview && !in.Reviewed) || (requiresPaths && len(in.Paths) == 0) || (!requiresPaths && len(in.Paths) != 0) {
				fail(w, 400, "Check the stage, agent, files and review confirmation.")
				return
			}
		case "write":
			if in.Task < 1 || !in.Reviewed {
				fail(w, 400, "Approve the preview before applying.")
				return
			}
		case "new":
			if !repository.ValidName(in.Change) || in.Change == "archive" {
				fail(w, 400, "Choose a new change name.")
				return
			}
		case "init", "validate", "diagnose", "prepare", "identity":
		default:
			fail(w, 400, "Unknown Workbench action.")
			return
		}
		if !in.Confirm || in.Head == "" || in.Branch == "" {
			fail(w, 400, "Confirm the current branch and operation.")
			return
		}
		op = repository.Operation{Action: "openspec-" + in.Action, Head: in.Head, Branch: in.Branch, Confirm: true, Agent: in.Agent, Change: in.Change, Note: in.Note}
		switch in.Action {
		case "propose", "update", "review", "apply", "verify", "archive":
			kind := in.Action
			if kind == "update" {
				kind = "plan"
			}
			op.Stage = &repository.Stage{Kind: kind, Change: in.Change, Paths: in.Paths, Head: in.Head}
			op.Action = "openspec-stage"
		case "new":
			op.Name = in.Change
		case "write":
			op.PreviewID = in.Task
		}
	}
	s.runProjectOperation(w, r, op)
}

func (s *chats) runProjectOperation(w http.ResponseWriter, r *http.Request, op repository.Operation) {
	s.mu.Lock()
	if s.gitBusy || s.clone.State == "running" || s.run != nil || len(s.queue) > 0 {
		s.mu.Unlock()
		fail(w, 409, "Wait for the current coding, clone or Git operation to finish.")
		return
	}
	s.gitBusy = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.gitBusy = false; s.dispatch(); s.mu.Unlock() }()
	if s.db.QueryRow("SELECT path FROM workspaces WHERE id=? AND NOT EXISTS(SELECT 1 FROM developer_workspaces WHERE workspace=workspaces.id)", r.PathValue("id")).Scan(&op.Directory) != nil || !s.valid(op.Directory) {
		fail(w, 404, "Choose a registered folder under the project root.")
		return
	}
	cfg := s.accounts.gitConfig()
	if strings.HasPrefix(op.Action, "openspec-") {
		op.CodexReady, op.DeepSeekReady = s.planProviders()
	}
	if op.Action == "openspec-plan" || op.Action == "openspec-stage" {
		if (op.Agent == "codex" && !op.CodexReady) || (op.Agent == "deepseek" && !op.DeepSeekReady) {
			fail(w, 409, "Check the selected agent in Settings.")
			return
		}
		check := s.cfg.admission
		if check == nil {
			check = capacity
		}
		if reason := check(op.Directory, op.Agent); reason != "" {
			fail(w, 409, reason)
			return
		}
	}
	if op.Action == "openspec-stage" {
		s.launchStage(w, r, op, cfg)
		return
	}
	if op.Action == "openspec-write" {
		if s.approveStage(r, &op, op.PreviewID) != nil {
			fail(w, 409, "This preview was already applied.")
			return
		}
	}
	if op.Action == "pull" || op.Action == "push" {
		transfer := repository.Request{Source: op.URL, Username: op.Username, Token: op.Token}
		if err := s.accounts.apply(cfg, &transfer); err != nil {
			fail(w, 400, err.Error())
			return
		}
		op.Username, op.Token = transfer.Username, transfer.Token
	}
	var id int64
	switch op.Action {
	case "commit", "switch", "branch", "addRemote", "pull", "push", "openspec-init", "openspec-validate", "openspec-diagnose", "openspec-prepare", "openspec-plan", "openspec-write", "openspec-identity", "openspec-new":
		owner, err := s.auth.current(r)
		if err != nil {
			fail(w, 401, "Sign in to continue.")
			return
		}
		workspace, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		kind := "git"
		if strings.HasPrefix(op.Action, "openspec-") {
			kind = "openspec"
		}
		action := strings.TrimPrefix(op.Action, "openspec-")
		if op.Action == "openspec-plan" || op.Action == "openspec-new" {
			action += " " + op.Change
		} else if op.Action == "openspec-write" {
			action += " " + op.Stage.Change
		}
		id, err = insertTask(s.db, owner.ID, task{Workspace: workspace, Project: filepath.Base(op.Directory), Kind: kind, Model: op.Agent, Branch: op.Branch, Action: action, Status: "running"})
		if err != nil {
			dbError(w)
			return
		}
	}
	var result repository.Result
	if op.Action == "openspec-plan" {
		status := cfg.Run(repository.Operation{Action: "openspec-status", Directory: op.Directory})
		result = repository.PreviewPlan(r.Context(), op, status, s.planAgent(op.Agent))
	} else {
		result = cfg.Run(op)
	}
	if op.Action == "openspec-write" && result.Error == "" {
		if _, err := s.db.Exec("UPDATE workbench_stages SET used=1 WHERE task=?", op.PreviewID); err != nil {
			dbError(w)
			return
		}
	}
	if id != 0 {
		if result.Branch == "" {
			result.Branch = op.Branch
		}
		status := "completed"
		if result.Error != "" {
			status = "failed"
		}
		if _, err := s.db.Exec("UPDATE tasks SET status=?,finished=?,branch=? WHERE id=?", status, time.Now().UnixMilli(), result.Branch, id); err != nil {
			dbError(w)
			return
		}
	}
	if op.Action == "openspec-status" && result.Project != nil {
		s.db.QueryRow(`SELECT t.id FROM tasks t JOIN workbench_stages p ON p.task=t.id WHERE t.actor=? AND t.workspace=? AND t.branch=? AND p.used=0 AND t.status='completed' ORDER BY t.id DESC LIMIT 1`, actor(r).ID, r.PathValue("id"), result.Branch).Scan(&result.Task)
	}
	if result.Project != nil {
		result.Project.Agents = []string{}
		if op.CodexReady {
			result.Project.Agents = append(result.Project.Agents, "codex")
		}
		if op.DeepSeekReady {
			result.Project.Agents = append(result.Project.Agents, "deepseek")
		}
	}
	if result.Error != "" {
		if result.Project != nil {
			respond(w, 200, result)
			return
		}
		fail(w, 409, result.Error)
		return
	}
	respond(w, 200, result)
}
