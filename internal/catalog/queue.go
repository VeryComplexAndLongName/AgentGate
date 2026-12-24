package catalog

import (
	"database/sql"
	"time"
)

type queuedTurn struct {
	task, chat                                       int64
	folder, provider, remote, message, model, effort string
}

// All queue changes happen under the same lock as Git, cloning and approvals.
func (s *chats) waitReason(id int64) string {
	if s.run != nil || s.gitBusy || s.clone.State == "running" || s.login != nil {
		return "Waiting for the current operation to finish."
	}
	if len(s.queue) == 0 || s.queue[0].task != id {
		return "Waiting for an earlier task."
	}
	check := s.cfg.admission
	if check == nil {
		check = capacity
	}
	return check(s.queue[0].folder, s.queue[0].provider)
}

func (s *chats) dispatch() {
	if s.retry != nil {
		s.retry.Stop()
		s.retry = nil
	}
	for len(s.queue) > 0 {
		turn := s.queue[0]
		if s.run != nil || s.gitBusy || s.clone.State == "running" || s.login != nil {
			return
		}
		if !s.valid(turn.folder) {
			if s.setTurnStatus(turn.task, turn.chat, "failed", "Workspace changed before launch.") != nil {
				return
			}
			s.queue = s.queue[1:]
			continue
		}
		var key, problem string
		if turn.provider == "deepseek" {
			var err error
			key, _, err = s.accounts.deepKey()
			if err != nil || key == "" {
				problem = deepKeyError
			}
		}
		if problem != "" {
			if s.setTurnStatus(turn.task, turn.chat, "failed", problem) != nil {
				return
			}
			s.queue = s.queue[1:]
			continue
		}
		if s.waitReason(turn.task) != "" {
			s.retry = time.AfterFunc(5*time.Second, func() { s.mu.Lock(); defer s.mu.Unlock(); s.dispatch() })
			return
		}
		if s.setTurnStatus(turn.task, turn.chat, "running", "") != nil {
			return
		}
		s.queue = s.queue[1:]
		s.launch(turn, key)
		return
	}
	s.queue = nil
}

func (s *chats) setTurnStatus(taskID, chatID int64, status, notice string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := updateTurn(tx, taskID, chatID, status, notice); err != nil {
		return err
	}
	return tx.Commit()
}

func updateTurn(tx *sql.Tx, taskID, chatID int64, status, notice string) error {
	var err error
	now := time.Now().UnixMilli()
	if status == "running" {
		_, err = tx.Exec("UPDATE tasks SET status=?,started=? WHERE id=?", status, now, taskID)
	} else {
		_, err = tx.Exec("UPDATE tasks SET status=?,finished=? WHERE id=?", status, now, taskID)
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec("UPDATE chats SET status=?,updated=unixepoch() WHERE id=?", status, chatID); err != nil {
		return err
	}
	if notice != "" {
		if _, err = tx.Exec("INSERT INTO events(chat,kind,body,created) VALUES(?,'error',?,unixepoch())", chatID, notice); err != nil {
			return err
		}
	}
	return nil
}

func (s *chats) cancelQueued(chatID, taskID int64) bool {
	for i, turn := range s.queue {
		if turn.chat != chatID && turn.task != taskID {
			continue
		}
		if s.setTurnStatus(turn.task, turn.chat, "canceled", "Canceled before launch.") != nil {
			return false
		}
		s.queue = append(s.queue[:i], s.queue[i+1:]...)
		s.dispatch()
		return true
	}
	return false
}
