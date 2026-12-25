package catalog

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
	"github.com/VeryComplexAndLongName/AgentGate/internal/deepseek"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

// Developers supply a single folder name, never a path on the host. The
// scheduler mounts just this project's content and its private session home.
func (s *chats) privateFolder(uid int64, name string) string {
	return filepath.Join(s.cfg.Data, "developers", fmt.Sprint(uid), name, "project")
}

func (s *chats) validFor(folder string, private int64) bool {
	if private == 0 {
		return s.valid(folder)
	}
	name := filepath.Base(filepath.Dir(folder))
	if !repository.ValidName(name) || s.privateFolder(private, name) != folder {
		return false
	}
	resolved, err := filepath.EvalSymlinks(folder)
	if err != nil || resolved != folder {
		return false
	}
	info, err := os.Stat(folder)
	return err == nil && info.IsDir()
}

func (s *chats) createPrivateWorkspace(w http.ResponseWriter, r *http.Request, name, agent string) {
	if !repository.ValidName(name) || (agent != "deepseek" && agent != "codex") {
		fail(w, 400, "Choose a folder name and a coding agent.")
		return
	}
	// Preserve the existing registration type for private projects.
	agent = "deepseek"
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.auth.current(r)
	if err != nil || !u.Developer {
		fail(w, 403, "Developer access required.")
		return
	}
	path := s.privateFolder(u.ID, name)
	if err = os.MkdirAll(path, 0700); err != nil {
		dbError(w)
		return
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		fail(w, 400, "Invalid private workspace.")
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		dbError(w)
		return
	}
	defer tx.Rollback()
	var id int64
	if err = tx.QueryRow("INSERT INTO workspaces(path,agent,path_key) VALUES(?,?,?) RETURNING id", path, agent, pathKey(path)).Scan(&id); err != nil {
		fail(w, 409, "Workspace unavailable or already registered.")
		return
	}
	if _, err = tx.Exec("INSERT INTO developer_workspaces(workspace,uid) VALUES(?,?)", id, u.ID); err != nil || tx.Commit() != nil {
		dbError(w)
		return
	}
	respond(w, 201, workspace{id, name, agent, true})
}

// Legacy conversations and all unassigned registrations belong to the owner.
func (s *chats) chatActor(id int64) (int64, error) {
	var uid int64
	err := s.db.QueryRow(`SELECT coalesce(d.uid,(SELECT id FROM users WHERE owner=1))
 FROM chats c LEFT JOIN developer_workspaces d ON d.workspace=c.workspace WHERE c.id=?`, id).Scan(&uid)
	return uid, err
}

func (s *chats) personalPath(uid int64) string {
	return filepath.Join(s.cfg.Data, "codex-profiles", fmt.Sprint(uid))
}

func (s *chats) personalClient(uid int64) (*codex.Client, error) {
	if !s.cfg.codexReady() {
		return nil, deepseek.SubscriptionUnavailable
	}
	return deepseek.ConnectSubscription(s.personalPath(uid))
}

func (s *chats) personalReady(uid int64) bool {
	if s.cfg.personalAvailable != nil {
		return s.cfg.personalAvailable(uid)
	}
	if !s.cfg.codexReady() {
		return false
	}
	info, err := os.Lstat(filepath.Join(s.personalPath(uid), "auth.json"))
	return err == nil && info.Mode().IsRegular()
}
