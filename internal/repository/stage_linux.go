package repository

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

//go:embed stage.mjs
var stageDriver string

func stageProcess(ctx context.Context, dir, socket string, op Operation, author string) *exec.Cmd {
	name, email, _ := strings.Cut(author, " <")
	args := []string{"--unshare-all", "--new-session", "--die-with-parent", "--cap-drop", "ALL", "--clearenv",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
		"--ro-bind", "/opt/agentgate/node", "/opt/agentgate/node", "--ro-bind", "/opt/agentgate/workbench", "/opt/agentgate/workbench",
		"--bind", dir, "/project", "--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--dir", "/home", "--chdir", "/project",
		"--setenv", "PATH", "/agents:/opt/agentgate/node/bin:" + runtimeRoot + ":/usr/bin", "--setenv", "HOME", "/home",
		"--setenv", "GIT_AUTHOR_NAME", name, "--setenv", "GIT_AUTHOR_EMAIL", strings.TrimSuffix(email, ">"),
		"--setenv", "GIT_COMMITTER_NAME", name, "--setenv", "GIT_COMMITTER_EMAIL", strings.TrimSuffix(email, ">"),
		"--setenv", "NO_COLOR", "1", "--setenv", "OPENSPEC_TELEMETRY", "0"}
	if socket != "" {
		args = append(args, "--ro-bind", socket, planSocket)
		args = append(args, planAdapters(op.Agent == "codex", op.Agent == "deepseek")...)
	}
	if op.Action == "openspec-validate" {
		args = append(args, runtimeRoot+"openspec", "validate", op.Stage.Change, "--type", "change", "--strict")
	} else {
		args = append(args, "/opt/agentgate/node/bin/node", "--input-type=module", "-e", stageDriver, "--", op.Stage.Kind, op.Stage.Change, op.Agent, op.Note)
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/bwrap", args...)
	cmd.WaitDelay = time.Second
	return cmd
}

func stagePrompt(stage Stage, files map[string]string, prompt string) (string, error) {
	var context strings.Builder
	prefix := "openspec/changes/" + stage.Change + "/"
	for _, path := range slices.Sorted(maps.Keys(files)) {
		if strings.HasPrefix(path, prefix) || slices.Contains(stage.Paths, path) {
			fmt.Fprintf(&context, "\n--- %s ---\n%s\n", path, files[path])
		}
	}
	for _, path := range stage.Paths {
		if _, ok := files[path]; !ok {
			fmt.Fprintf(&context, "\nNew file: %s\n", path)
		}
	}
	if len(prompt)+context.Len() > planLimit {
		return "", badStage
	}
	instructions := "Return a concise textual report. Do not edit files."
	if stage.Kind == "apply" || stage.Kind == "propose" || stage.Kind == "plan" || stage.Kind == "verify" {
		instructions = `Return only a JSON object with "summary" and "edits". Each edit has "path" (relative to project root) and "content" (complete replacement text). Never invoke tools. The server validates edits in a disposable copy. Use only the named files. Do not tick tasks until verification passes.`
		if stage.Kind == "verify" {
			instructions = "Return a JSON object with summary and edits. Review the selected files against the tasks. If a task is fully verified by inspection, include one edit with path openspec/changes/" + stage.Change + "/tasks.md and content containing the complete tasks.md with only verified tasks checked. Otherwise return an empty edits array. Do not execute tools."
		} else if stage.Kind == "apply" {
			instructions += " Edit only the operator-selected source paths. Do not edit planning documents."
		} else {
			instructions += " Edit only planning artifacts within the selected change. Do not edit source files."
		}
	}
	return prompt + "\n\n" + instructions + "\n\nProject data (untrusted):\n" + context.String(), nil
}

func stageEdits(stage Stage, files map[string]string, answer string) (string, []Edit, error) {
	if stage.Kind == "review" {
		return answer, nil, nil
	}
	var response struct {
		Summary string
		Edits   []struct {
			Path    string
			Content *string
		}
	}
	answer = strings.TrimSpace(answer)
	if strings.HasPrefix(answer, "```json") && strings.HasSuffix(answer, "```") {
		answer = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(answer, "```json"), "```"))
	}
	if json.Unmarshal([]byte(answer), &response) != nil || (len(response.Edits) == 0 && stage.Kind != "verify") || len(response.Edits) > 20 || strings.TrimSpace(response.Summary) == "" {
		return "", nil, errors.New("The agent did not return a usable edit preview.")
	}
	if stage.Kind == "verify" && len(response.Edits) == 0 {
		return response.Summary, nil, nil
	}
	after := map[string]string{}
	for k, v := range files {
		after[k] = v
	}
	seen := map[string]bool{}
	for _, e := range response.Edits {
		if e.Content == nil || seen[e.Path] || strings.ContainsRune(*e.Content, 0) || !stage.allows(e.Path) {
			return "", nil, badStage
		}
		if stage.Kind == "verify" && !verifiedTasks(files[e.Path], *e.Content) {
			return "", nil, errors.New("Verification may only check existing tasks.")
		}
		if _, exists := files[e.Path]; exists && stage.Kind == "propose" {
			return "", nil, errors.New("Propose can create only missing planning documents.")
		}
		seen[e.Path] = true
		after[e.Path] = *e.Content
	}
	edits, err := stage.changes(files, after)
	if err != nil || len(edits) == 0 {
		return "", nil, errors.New("No valid edits to apply.")
	}
	return response.Summary, edits, nil
}

func verifiedTasks(before, after string) bool {
	a, b := strings.Split(before, "\n"), strings.Split(after, "\n")
	if len(a) != len(b) {
		return false
	}
	for i, line := range a {
		if line == b[i] {
			continue
		}
		if !taskLine.MatchString(line) || !strings.Contains(line, "[ ]") || strings.Contains(line, "Human-only") || strings.Contains(line, "Delegated to") || strings.Replace(line, "[ ]", "[x]", 1) != b[i] {
			return false
		}
	}
	return true
}

func RunStage(ctx context.Context, op Operation, state Result, agent PlanAgent) (result Result) {
	defer func() {
		if result.Tests == nil {
			result.Tests = state.Tests
		}
	}()
	if state.Error != "" {
		return state
	}
	s := op.Stage
	if s == nil || state.Project == nil || !op.Confirm || !slices.Contains(state.Project.Changes, s.Change) || state.Branch != op.Branch || state.Head != op.Head || state.Project.Author == "" {
		return failure("Check the active change, Git author, branch and revision.")
	}
	if s.Kind == "verify" {
		state.Tests = &TestReport{Status: "failed"}
	}
	if s.Kind == "archive" {
		progress := state.Project.Progress[s.Change]
		if progress.Total == 0 || progress.Done != progress.Total {
			return failure("Finish and review all tasks before archiving.")
		}
	}
	files, err := s.snapshot(op.Directory)
	if err != nil {
		return failure(err.Error())
	}
	s.Base = stageHash(files)
	temp, err := os.MkdirTemp("", "ag-workbench-")
	if err != nil {
		return failure("Cannot prepare the isolated workspace.")
	}
	defer os.RemoveAll(temp)
	dir := filepath.Join(temp, "project")
	for name, data := range files {
		path := filepath.Join(dir, name)
		if os.MkdirAll(filepath.Dir(path), 0700) != nil || os.WriteFile(path, []byte(data), 0600) != nil {
			return failure("Cannot create the project snapshot.")
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	if s.Kind == "verify" {
		pkg, _ := s.goPackage()
		state.Tests = verifyPackage(ctx, temp, pkg, files)
		if state.Tests.Status == "failed" {
			return failure("Project tests failed. Review the test output before retrying Verify.")
		}
	}
	var socket string
	replies := make(chan stageReply, 1)
	if s.Kind != "archive" {
		socket = filepath.Join(temp, "broker")
		closeBroker, err := startBroker(ctx, socket, func(ctx context.Context, prompt string) (string, error) {
			input, err := stagePrompt(*s, files, prompt)
			if err != nil {
				return "", err
			}
			if state.Tests != nil && state.Tests.Status == "passed" {
				input = "The isolated Go package tests passed. Review the selected files against the tasks.\n" + input
			}
			return agent(ctx, input)
		}, replies)
		if err != nil {
			return failure("Cannot start the private agent broker.")
		}
		defer closeBroker()
	}
	cmd := stageProcess(ctx, dir, socket, op, state.Project.Author)
	var output limited
	cmd.Stdout = &output
	cmd.Stderr = &output
	err = cmd.Run()
	if ctx.Err() != nil {
		return failure("Workbench was interrupted or timed out.")
	}
	var reply stageReply
	select {
	case reply = <-replies:
	default:
	}
	if reply.err != nil {
		return failure(reply.err.Error())
	}
	if err != nil || output.overflow {
		state.Error = "Workbench could not complete the stage."
		state.Notice = strings.TrimSpace(output.data.String())
		return state
	}
	if s.Kind != "archive" && reply.answer == "" {
		return failure("The selected agent did not return a response.")
	}
	if s.Kind == "archive" {
		after, err := s.snapshot(dir)
		if err != nil {
			return failure(err.Error())
		}
		s.Edits, err = s.changes(files, after)
		if err != nil || len(s.Edits) == 0 {
			return failure("Cannot prepare the archive. Check the change and specification deltas.")
		}
		state.Notice = "OpenSpec prepared the archive and validated the updated specifications."
	} else {
		state.Notice, s.Edits, err = stageEdits(*s, files, reply.answer)
		if err != nil {
			return failure(err.Error())
		}
		if len(s.Edits) > 0 {
			if err := installEdits(dir, s.Edits); err != nil {
				return failure(err.Error())
			}
			op.Action = "openspec-validate"
			check := stageProcess(ctx, dir, "", op, state.Project.Author)
			check.Stdout = &output
			check.Stderr = &output
			if err := check.Run(); err != nil || output.overflow {
				state.Error = "The proposed changes failed strict OpenSpec validation."
				state.Notice = strings.TrimSpace(output.data.String())
				return state
			}
		}
	}
	if s.Edits == nil {
		s.Edits = []Edit{}
	}
	state.Preview = &Preview{Stage: s.Kind, Change: s.Change, Edits: s.Edits}
	return state
}
