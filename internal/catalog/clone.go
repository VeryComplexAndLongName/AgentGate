package catalog

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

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
		respond(w, 200, map[string]any{"job": status, "gitea": s.cfg.Git.Gitea, "relay": s.cfg.Git.Relay != "", "enabled": s.cfg.Root != ""})
	})
	m.HandleFunc("POST /api/v1/clone", func(w http.ResponseWriter, r *http.Request) {
		var in repository.Request
		if !decode(w, r, &in) {
			return
		}
		if e := s.cfg.Git.Normalize(&in); e != nil {
			fail(w, 400, e.Error())
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.clone.State == "running" || s.run != nil {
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
		s.clone = cloneStatus{State: "running", Folder: in.Folder}
		go s.finishClone(in, dest)
		respond(w, 202, s.clone)
	})
}
func pathKey(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}
func (s *chats) finishClone(in repository.Request, dest string) {
	err := s.cfg.Git.Clone(in)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clone.State = "failed"
	if err != nil {
		s.clone.Error = err.Error()
		return
	}
	s.clone.Error = "Files were cloned but registration failed. Try Add workspace."
	if !s.valid(dest) {
		return
	}
	w := workspace{Path: dest, Agent: "codex"}
	if err = s.db.QueryRow("INSERT INTO workspaces(path,agent,path_key) VALUES(?,?,?) RETURNING id", dest, w.Agent, pathKey(dest)).Scan(&w.ID); err != nil {
		return
	}
	s.clone = cloneStatus{State: "completed", Folder: in.Folder, Workspace: &w}
}
