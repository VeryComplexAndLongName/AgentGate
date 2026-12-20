package deepseek

import (
	"encoding/json"
	"strings"

	"github.com/VeryComplexAndLongName/AgentGate/internal/agent"
)

type entry = agent.Step
type activity struct {
	title, path string
	edit        bool
}

func (t *turn) activity(p packet) error {
	u := p.Params.Update
	emit := func(k, b string) error {
		if strings.TrimSpace(b) == "" {
			return nil
		}
		return t.req.Event(k, t.clean(b))
	}
	if u.SessionUpdate == "plan" {
		return emit("plan", agent.Plan(u.Entries))
	}
	if t.tools == nil {
		t.tools = map[string]activity{}
	}
	a := t.tools[u.ToolCallID]
	if u.SessionUpdate == "tool_call" {
		var args struct {
			Command           string
			File              string `json:"file_path"`
			Path, Description string
			Todos             []entry
		}
		_ = json.Unmarshal(u.RawInput, &args)
		if args.File == "" {
			args.File = args.Path
		}
		a = activity{title: u.Title, path: args.File}
		kind, body := "tool", strings.TrimSpace(u.Title+" "+args.Description)
		switch {
		case len(args.Todos) > 0:
			kind, body = "plan", agent.Plan(args.Todos)
		case args.Command != "":
			kind, body = "command", args.Command
		case u.Kind == "edit" || u.Title == "write" || u.Title == "edit" || u.Title == "apply_patch":
			a.edit = true
			kind, body = "files", strings.TrimSpace(u.Title+" "+args.File)
		case args.File != "":
			body = u.Title + " " + args.File
		case len(u.RawInput) > 0:
			body += "\n" + string(u.RawInput)
		}
		t.tools[u.ToolCallID] = a
		if a.title == "mcp__agentgate__workspace_git" {
			return nil
		}
		if err := emit(kind, body); err != nil {
			return err
		}
	}
	var parts []struct {
		Type, Path, OldText, NewText string
		Content                      struct{ Text string }
	}
	_ = json.Unmarshal(u.Content, &parts)
	var output strings.Builder
	hasDiff := false
	for _, part := range parts {
		if part.Type == "diff" {
			hasDiff = true
			diff := part.Path + "\n-" + strings.ReplaceAll(part.OldText, "\n", "\n-") + "\n+" + strings.ReplaceAll(part.NewText, "\n", "\n+")
			if err := emit("diff", diff); err != nil {
				return err
			}
		} else if part.Content.Text != "" {
			output.WriteString("\n" + part.Content.Text)
		}
	}
	done := u.Status == "completed" || u.Status == "failed"
	if done {
		delete(t.tools, u.ToolCallID)
		if a.title == "mcp__agentgate__workspace_git" && (u.Status == "completed" || strings.Contains(output.String(), "Transfer denied or expired.")) {
			return nil
		}
		if a.edit && a.path != "" && !hasDiff && u.Status == "completed" && t.req.FileDiff != nil {
			if err := emit("diff", t.req.FileDiff(a.path)); err != nil {
				return err
			}
		}
	}
	if done || output.Len() > 0 {
		status := u.Status
		if strings.Contains(output.String(), "[exit code: ") && !strings.Contains(output.String(), "[exit code: 0]") {
			status = "failed"
		}
		return emit("output", strings.TrimSpace(status+" "+a.title)+output.String())
	}
	return nil
}
