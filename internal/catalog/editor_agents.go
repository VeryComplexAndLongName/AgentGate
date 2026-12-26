package catalog

import (
	"strconv"
	"strings"

	chatagent "github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
	"github.com/VeryComplexAndLongName/AgentGate/internal/deepseek"
	"github.com/VeryComplexAndLongName/AgentGate/internal/editor"
)

// The worker serves requests sequentially. A conversation belongs to this
// editor instance even if the same account has other chats in the project.
func (g *editorGateway) agentHandler(s *editorSession) func(editor.Prompt) editor.Reply {
	chats := map[int64]bool{}
	available := map[string][]codex.Model{}
	return func(p editor.Prompt) editor.Reply {
		if s.ctx.Err() != nil || !s.agents || !s.project.Trusted || !g.authorized(s.editorGrant) {
			s.cancel()
			return editor.Reply{Error: "Editor access expired."}
		}
		if p.Chat != 0 && !chats[p.Chat] {
			return editor.Reply{Error: "Conversation unavailable."}
		}
		jobs := g.jobs
		switch p.Action {
		case "providers":
			reply := editor.Reply{Providers: []string{"codex", "deepseek"}, Owner: s.user.Owner, Models: deepseek.Models()}
			if reply.Owner {
				key, _, err := jobs.accounts.providerKey(true)
				reply.ProjectAvailable = err == nil && key != "" && jobs.projectReady(false)
			}
			available["deepseek"] = reply.Models
			reply.Preferences = jobs.editorPreferences(s.user.ID)
			return reply
		case "models":
			reply := g.editorCodexModels(s)
			available["codex"] = reply.Models
			return reply
		case "preference":
			if !supportsPreference(available[p.Provider], p.Model, p.Effort) {
				return editor.Reply{Error: "Model or effort unavailable."}
			}
			_, err := jobs.db.Exec(`INSERT INTO editor_preferences(uid,provider,model,effort) VALUES(?,?,?,?)
				ON CONFLICT(uid,provider) DO UPDATE SET model=excluded.model,effort=excluded.effort`, s.user.ID, p.Provider, p.Model, p.Effort)
			if err != nil {
				return editor.Reply{Error: "Cannot save model preferences."}
			}
			return editor.Reply{Saved: true}
		case "send":
			if p.Provider != "codex" && p.Provider != "deepseek" {
				return editor.Reply{Error: "Choose an agent."}
			}
			id := ""
			if p.Chat != 0 {
				id = strconv.FormatInt(p.Chat, 10)
			}
			input := turnInput{
				Workspace: s.workspace, Message: p.Message, Provider: p.Provider,
				Connection: p.Connection, Model: p.Model, Effort: p.Effort,
			}
			if p.Provider == "deepseek" && p.Model == "" && p.Effort == "" {
				// Older panels omit both settings.
				defaults := deepseek.Models()[0]
				input.Model, input.Effort = defaults.Model, defaults.Effort
			}
			result, err := jobs.submit(s.login, id, input)
			if err != nil {
				return editor.Reply{Error: err.message}
			}
			chats[result.ID] = true
			return editor.Reply{Chat: result.ID, Status: result.Status}
		case "stop":
			jobs.mu.Lock()
			defer jobs.mu.Unlock()
			if jobs.interrupt(p.Chat) {
				return editor.Reply{Status: "stopping"}
			}
		case "feed":
			if p.Chat == 0 || p.After < 0 {
				break
			}
			feed, err := jobs.readFeed(p.Chat, p.After)
			if err != nil {
				break
			}
			pending, _ := feed["pending"].(*chatagent.Approval)
			result := editor.Reply{Status: feed["status"].(string), Pending: pending != nil, More: feed["more"].(bool), After: p.After}
			var text strings.Builder
			for _, e := range feed["events"].([]event) {
				result.After = e.ID
				switch e.Kind {
				case "delta":
					text.WriteString(e.Body)
				case "assistant":
					result.Replace = true
					text.Reset()
					text.WriteString(e.Body)
				case "error":
					result.Error = e.Body
				}
			}
			result.Text = text.String()
			return result
		}
		return editor.Reply{Error: "Conversation unavailable."}
	}
}

func (g *editorGateway) editorCodexModels(s *editorSession) editor.Reply {
	jobs := g.jobs
	jobs.accountMu.Lock()
	defer jobs.accountMu.Unlock()
	jobs.mu.Lock()
	busy := jobs.login != nil || (s.user.Developer && (jobs.run != nil || len(jobs.queue) > 0))
	jobs.mu.Unlock()
	if busy {
		return editor.Reply{Error: "Wait for sign-in or the current task to finish, then retry."}
	}
	client, err := jobs.connectCodex(s.user)
	if err != nil {
		return editor.Reply{Error: "Cannot connect to Codex. Check Agents in AgentGate."}
	}
	defer client.Close()
	account, err := client.Account()
	if err != nil || account.Type != "chatgpt" {
		return editor.Reply{Error: "Sign in with ChatGPT under Agents in AgentGate."}
	}
	models, err := client.Models()
	if err != nil || len(models) == 0 {
		return editor.Reply{Error: "No Codex models available. Check Agents in AgentGate."}
	}
	if s.ctx.Err() != nil || !g.authorized(s.editorGrant) {
		return editor.Reply{Error: "Editor access expired."}
	}
	return editor.Reply{Models: models}
}

func (s *chats) editorPreferences(uid int64) map[string]editor.Preference {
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
