package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

func (s *chats) launchStage(w http.ResponseWriter, r *http.Request, op repository.Operation, cfg repository.Config) {
	owner := actor(r)
	workspace, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if !owner.Owner {
		fail(w, 403, "Owner access required.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := insertTask(s.db, owner.ID, task{Workspace: workspace, Project: filepath.Base(op.Directory), Kind: "openspec", Model: op.Agent, Branch: op.Branch, Action: op.Stage.Kind + " " + op.Stage.Change, Status: "running"})
	if err != nil {
		dbError(w)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.run = &active{actor: owner.ID, taskID: id, cancel: cancel}
	go func() {
		defer cancel()
		state := cfg.Run(repository.Operation{Action: "openspec-status", Directory: op.Directory})
		result := repository.RunStage(ctx, op, state, s.planAgent(op.Agent))
		result.Task = id
		result.Branch = op.Branch
		result.Head = op.Head
		status := "completed"
		if result.Error != "" {
			status = "failed"
		}
		if ctx.Err() != nil {
			status = "interrupted"
			result.Error = "Stage interrupted."
			result.Preview = nil
			op.Stage.Edits = nil
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		defer func() { s.run = nil; s.dispatch() }()
		tx, err := s.db.Begin()
		if err != nil {
			return
		}
		defer tx.Rollback()
		if _, err = tx.Exec("UPDATE tasks SET status=?,finished=? WHERE id=?", status, time.Now().UnixMilli(), id); err != nil {
			return
		}
		data, err := json.Marshal(result)
		if err != nil {
			return
		}
		changes, err := json.Marshal(op.Stage)
		if err != nil {
			return
		}
		if _, err = tx.Exec("INSERT INTO workbench_stages(task,result,changes) VALUES(?,?,?)", id, data, changes); err != nil {
			return
		}
		tx.Commit()
	}()
	respond(w, 202, map[string]any{"task": id, "status": "running"})
}

func (s *chats) stageStatus(w http.ResponseWriter, r *http.Request) {
	var status string
	var data []byte
	var used bool
	err := s.db.QueryRow(`SELECT t.status,coalesce(p.result,''),coalesce(p.used,0) FROM tasks t LEFT JOIN workbench_stages p ON p.task=t.id
 WHERE t.id=? AND t.workspace=? AND t.actor=? AND t.kind='openspec'`, r.PathValue("task"), r.PathValue("id"), actor(r).ID).Scan(&status, &data, &used)
	if err != nil {
		fail(w, 404, "Stage not found.")
		return
	}
	if len(data) == 0 {
		respond(w, 200, map[string]string{"status": status})
		return
	}
	var result repository.Result
	if json.Unmarshal(data, &result) != nil {
		dbError(w)
		return
	}
	if result.Preview != nil {
		result.Preview.Applied = used
		if result.Preview.Edits == nil {
			result.Preview.Edits = []repository.Edit{}
		}
	}
	respond(w, 200, map[string]any{"status": status, "result": result})
}

// Only a completed preview belonging to this owner and checkout can be
// consumed. No file content from the approval request reaches the worker.
func (s *chats) approveStage(r *http.Request, op *repository.Operation, taskID int64) error {
	var changes []byte
	err := s.db.QueryRow(`SELECT p.changes FROM workbench_stages p JOIN tasks t ON t.id=p.task WHERE t.id=? AND t.workspace=? AND t.actor=? AND t.branch=? AND t.status='completed' AND p.used=0`, taskID, r.PathValue("id"), actor(r).ID, op.Branch).Scan(&changes)
	if err != nil {
		return err
	}
	var stage repository.Stage
	if json.Unmarshal(changes, &stage) != nil || len(stage.Edits) == 0 || stage.Head != op.Head {
		return sql.ErrNoRows
	}
	op.Stage = &stage
	return nil
}
