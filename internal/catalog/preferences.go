package catalog

import (
	"net/http"

	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
	"github.com/VeryComplexAndLongName/AgentGate/internal/deepseek"
	"github.com/VeryComplexAndLongName/AgentGate/internal/editor"
)

func (s *chats) savePreference(uid int64, provider string, choice editor.Preference) error {
	_, err := s.db.Exec(`INSERT INTO editor_preferences(uid,provider,model,effort) VALUES(?,?,?,?)
 ON CONFLICT(uid,provider) DO UPDATE SET model=excluded.model,effort=excluded.effort`, uid, provider, choice.Model, choice.Effort)
	return err
}

func (s *chats) preferences(w http.ResponseWriter, r *http.Request) {
	user := actor(r)
	if r.Method == "GET" {
		prefs := s.modelPreferences(user.ID)
		if prefs == nil {
			dbError(w)
			return
		}
		respond(w, 200, prefs)
		return
	}
	var in struct {
		Provider string `json:"provider"`
		editor.Preference
	}
	if !decode(w, r, &in) {
		return
	}
	var models []codex.Model
	switch in.Provider {
	case "deepseek":
		models = deepseek.Models()
	case "codex":
		reply := s.subscriptionModels(user)
		if reply.Error != "" {
			fail(w, 409, reply.Error)
			return
		}
		models = reply.Models
	default:
		fail(w, 400, "Unknown coding agent.")
		return
	}
	if !supportsPreference(models, in.Model, in.Effort) {
		fail(w, 400, "Model or effort unavailable.")
		return
	}
	if current, err := s.auth.current(r); err != nil || current != user {
		fail(w, 401, "Sign in to continue.")
		return
	}
	if s.savePreference(user.ID, in.Provider, in.Preference) != nil {
		dbError(w)
		return
	}
	w.WriteHeader(204)
}

func (s *chats) modelPreferences(uid int64) map[string]editor.Preference {
	rows, err := s.db.Query("SELECT provider,model,effort FROM editor_preferences WHERE uid=?", uid)
	if err != nil {
		return nil
	}
	defer rows.Close()
	result := map[string]editor.Preference{}
	for rows.Next() {
		var provider string
		var choice editor.Preference
		if err := rows.Scan(&provider, &choice.Model, &choice.Effort); err != nil {
			return nil
		}
		result[provider] = choice
	}
	if rows.Err() != nil {
		return nil
	}
	return result
}

func supportsPreference(models []codex.Model, model, effort string) bool {
	for _, m := range models {
		if m.Model != model || model == "" {
			continue
		}
		if len(m.Levels) == 0 {
			return effort == ""
		}
		for _, level := range m.Levels {
			if level.Effort == effort {
				return true
			}
		}
	}
	return false
}
