package catalog

import (
	"strconv"
	"strings"

	chatagent "github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/editor"
)

// The worker serves requests sequentially. A conversation belongs to this
// editor instance even if the same account has other chats in the project.
func (g *editorGateway) agentHandler(s *editorSession) func(editor.Prompt) editor.Reply {
	chats := map[int64]bool{}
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
			reply := editor.Reply{Providers: []string{"codex", "deepseek"}, Owner: s.user.Owner}
			if reply.Owner {
				key, _, err := jobs.accounts.providerKey(true)
				reply.ProjectAvailable = err == nil && key != "" && jobs.projectReady(false)
			}
			return reply
		case "send":
			if p.Provider != "codex" && p.Provider != "deepseek" {
				return editor.Reply{Error: "Choose an agent."}
			}
			id := ""
			if p.Chat != 0 {
				id = strconv.FormatInt(p.Chat, 10)
			}
			input := turnInput{Workspace: s.workspace, Message: p.Message, Provider: p.Provider}
			if p.Connection != "" && (p.Provider != "codex" || p.Chat != 0) {
				return editor.Reply{Error: "Choose a connection only for a new Codex chat."}
			}
			if p.Provider == "codex" && p.Chat == 0 {
				input.editorConnection = p.Connection
				if input.editorConnection == "" {
					input.editorConnection = "subscription"
				}
			}
			if p.Provider == "deepseek" {
				// Match the web chat defaults for DeepSeek.
				input.Model, input.Effort = "deepseek-flash", "high"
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
