package catalog

import (
	"database/sql"
	"time"
)

type queuedTurn struct {
	projectAPI                                       bool
	actor, private                                   int64
	task, chat                                       int64
	folder, provider, remote, message, model, effort string
}

// All queue changes happen under the same lock as Git, cloning and approvals.
// Retain a place in the rotation for every waiting account. An account with
// a backlog goes to the tail after dispatch, behind all other waiting users.
func (s *chats) nextIndex() int {
	for i, turn := range s.queue {
		if turn.actor != s.lastActor {
			return i
		}
	}
	return 0
}

func (s *chats) waitReason(id int64) string {
	if s.run != nil || s.gitBusy || s.clone.State == "running" || s.login != nil {
		return "Waiting for the current operation to finish."
	}
	if len(s.queue) == 0 || s.queue[s.nextIndex()].task != id {
		return "Waiting for another turn in the shared queue."
	}
	check := s.cfg.admission
	if check == nil {
		check = capacity
	}
	turn := s.queue[s.nextIndex()]
	return check(turn.folder, turn.provider)
}

func (s *chats) dispatch() {
	if s.retry != nil {
		s.retry.Stop()
		s.retry = nil
	}
	for len(s.queue) > 0 {
		index := s.nextIndex()
		turn := s.queue[index]
		if s.run != nil || s.gitBusy || s.clone.State == "running" || s.login != nil {
			return
		}
		if !s.validFor(turn.folder, turn.private) {
			if s.setTurnStatus(turn.task, turn.chat, "failed", "Workspace changed before launch.") != nil {
				return
			}
			s.queue = append(s.queue[:index], s.queue[index+1:]...)
			continue
		}
		var key, problem string
		if turn.provider == "deepseek" {
			var err error
			key, _, err = s.accounts.deepKey()
			if err != nil || key == "" || s.accounts.deepRejected(key) {
				problem = deepKeyError
			}
		}
		if turn.projectAPI {
			var err error
			key, _, err = s.accounts.providerKey(true)
			if err != nil || key == "" || !s.projectReady(turn.private != 0) {
				problem = projectKeyError
			}
		}
		if problem != "" {
			if s.setTurnStatus(turn.task, turn.chat, "failed", problem) != nil {
				return
			}
			s.queue = append(s.queue[:index], s.queue[index+1:]...)
			continue
		}
		if s.waitReason(turn.task) != "" {
			s.retry = time.AfterFunc(5*time.Second, func() { s.mu.Lock(); defer s.mu.Unlock(); s.dispatch() })
			return
		}
		if s.setTurnStatus(turn.task, turn.chat, "running", "") != nil {
			return
		}
		s.rotate(index)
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

func (s *chats) rotate(index int) {
	turn := s.queue[index]
	s.queue = append(s.queue[:index], s.queue[index+1:]...)
	s.lastActor = turn.actor
	// Rotate one account as a group. Keep that account's own order intact.
	var next []queuedTurn
	for _, queued := range s.queue {
		if queued.actor != turn.actor {
			next = append(next, queued)
		}
	}
	for _, queued := range s.queue {
		if queued.actor == turn.actor {
			next = append(next, queued)
		}
	}
	s.queue = next
}
