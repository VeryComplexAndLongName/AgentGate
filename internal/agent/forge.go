package agent

import (
	"context"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
	"strings"
)

type ForgeCall func(context.Context, repository.ForgeRequest) (string, bool)

func ManagedToolPrompt(message string) bool {
	if strings.Contains(message, `"workspace_git"`) {
		return true
	}
	for name := range repository.ForgeActions {
		if strings.Contains(message, `"`+name+`"`) {
			return true
		}
	}
	return false
}
func ManagedActivity(title string) bool {
	name, ok := strings.CutPrefix(title, "mcp__agentgate__")
	return ok && (name == "workspace_git" || repository.ForgeActions[name] != nil)
}
func forgeTools() []object {
	var tools []object
	for _, spec := range []struct{ name, desc, params string }{
		{"workspace_pr", "List open PRs or get/update/close by number. Create with branch (head), base, title and optional body. Update title or body.", "number branch base title body"},
		{"workspace_review", "Use PR number. Read changes, comments or reviews. Supply body for comment, review (non-binding) or request_changes. Approve only with owner consent.", "number body"},
		{"workspace_ci", "Status or wait up to 35 seconds by PR number or full commit sha. Use run ID for jobs or rerun, job ID for logs. Wait again if pending.", "number sha run job"},
		{"workspace_merge", "Check readiness or request a confirmed merge by PR number. Requires a current branch, successful CI and satisfied review rules.", "number"},
		{"workspace_branch", "List branches or get/delete by branch. Create branch from existing base branch. Deletion requires owner consent.", "branch base"},
	} {
		props := object{"action": object{"type": "string", "enum": repository.ForgeActions[spec.name]}, "remote": object{"type": "string", "description": "Existing Git remote name, e.g. origin"}}
		for _, param := range strings.Fields(spec.params) {
			kind := "string"
			if param == "number" || param == "job" || param == "run" {
				kind = "integer"
			}
			props[param] = object{"type": kind}
		}
		tools = append(tools, object{"name": spec.name, "description": spec.desc, "inputSchema": object{"type": "object", "additionalProperties": false, "required": []string{"action", "remote"}, "properties": props}})
	}
	return tools
}
