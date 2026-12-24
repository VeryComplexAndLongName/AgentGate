package repository

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const planSocket = "/plan.sock"
const planLimit = 128 << 10

// Only an explicitly selected change's planning documents may cross the boundary.
func planContext(dir, change string) (string, error) {
	if !ValidName(change) || change == "archive" {
		return "", errors.New("Invalid change")
	}
	root, err := os.OpenRoot(filepath.Join(dir, "openspec", "changes", change))
	if err != nil {
		return "", err
	}
	defer root.Close()
	var documents strings.Builder
	for _, name := range []string{"proposal.md", "design.md", "tasks.md"} {
		info, err := root.Lstat(name)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() || info.Size() > planLimit {
			return "", errors.New("Invalid planning document")
		}
		f, err := root.Open(name)
		if err != nil {
			return "", err
		}
		documents.WriteString("\n" + name + "\n")
		_, err = io.Copy(&documents, io.LimitReader(f, planLimit))
		f.Close()
		if err != nil || documents.Len() > planLimit {
			return "", errors.New("Planning context too large")
		}
	}
	if documents.Len() == 0 {
		return "", errors.New("No planning documents")
	}
	return documents.String(), nil
}

func planAdapters(codex, deepseek bool) []string {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	var flags []string
	if codex {
		flags = append(flags, "--ro-bind", exe, "/agents/codex-acp")
	}
	if deepseek {
		flags = append(flags, "--ro-bind", exe, "/agents/dsh")
	}
	return flags
}

type stageReply struct {
	answer string
	err    error
}

func startBroker(ctx context.Context, socket string, agent PlanAgent, replies chan<- stageReply) (func(), error) {
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return nil, err
	}
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		stop := context.AfterFunc(ctx, func() { conn.Close() })
		defer stop()
		var prompt string
		if json.NewDecoder(io.LimitReader(conn, planLimit)).Decode(&prompt) != nil || prompt == "" {
			return
		}
		answer, err := agent(ctx, prompt)
		if err != nil || strings.TrimSpace(answer) == "" || len(answer) > planLimit {
			replies <- stageReply{err: err}
			return
		}
		replies <- stageReply{answer: answer}
		json.NewEncoder(conn).Encode(answer)
	}()
	return func() { listener.Close() }, nil
}

func PreviewPlan(ctx context.Context, op Operation, state Result, agent PlanAgent) Result {
	if state.Error != "" {
		return state
	}
	if !op.Confirm || (op.Agent != "codex" && op.Agent != "deepseek") {
		return failure("Confirm the selected planning agent.")
	}
	p := state.Project
	if p == nil || p.State != "ready" || state.Head != op.Head || state.Branch != op.Branch || !slices.Contains(p.Changes, op.Change) || p.Author == "" {
		return failure("Check the active change, branch, revision and local Git identity.")
	}
	docs, err := planContext(op.Directory, op.Change)
	if err != nil {
		return failure("Check the planning documents. Use regular files up to 128 KiB in total.")
	}
	tmp, err := os.MkdirTemp("", "ag-plan-")
	if err != nil {
		return failure("Cannot prepare the private plan broker.")
	}
	defer os.RemoveAll(tmp)
	socket := filepath.Join(tmp, "broker")
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	replies := make(chan stageReply, 1)
	closeBroker, err := startBroker(ctx, socket, func(ctx context.Context, prompt string) (string, error) {
		return agent(ctx, prompt+"\n\nPlanning documents:\n"+docs)
	}, replies)
	if err != nil {
		return failure("Cannot start the private plan broker.")
	}
	defer closeBroker()
	flags := []string{"--unshare-all", "--new-session", "--die-with-parent", "--cap-drop", "ALL", "--clearenv",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
		"--ro-bind", "/opt/agentgate/node", "/opt/agentgate/node", "--ro-bind", "/opt/agentgate/workbench", "/opt/agentgate/workbench",
		"--tmpfs", "/project", "--ro-bind", filepath.Join(op.Directory, "openspec"), "/project/openspec",
		"--ro-bind", filepath.Join(op.Directory, ".git"), "/project/.git", "--ro-bind", socket, planSocket,
		"--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--dir", "/home", "--chdir", "/project",
		"--setenv", "PATH", "/agents:/opt/agentgate/node/bin:" + runtimeRoot + ":/usr/bin", "--setenv", "HOME", "/home",
		"--setenv", "GIT_CONFIG_COUNT", "1", "--setenv", "GIT_CONFIG_KEY_0", "safe.directory", "--setenv", "GIT_CONFIG_VALUE_0", "/project",
		"--setenv", "NO_COLOR", "1", "--setenv", "OPENSPEC_TELEMETRY", "0"}
	flags = append(flags, planAdapters(op.Agent == "codex", op.Agent == "deepseek")...)
	flags = append(flags, runtimeRoot+"openspec-ui-cli", "update", "plan", op.Change, "--agent", op.Agent+"-cli-acp", "--cwd", "/project", "--note", op.Note)
	cmd := exec.CommandContext(ctx, "/usr/bin/bwrap", flags...)
	var output limited
	cmd.Stdout = &output
	cmd.Stderr = &output
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil || output.overflow {
		state.Error = "Workbench could not complete the plan preview. Check the selected agent and project."
		state.Notice = strings.TrimSpace(output.data.String())
		select {
		case r := <-replies:
			if r.err != nil {
				state.Notice = r.err.Error()
			}
		default:
		}
		if ctx.Err() != nil {
			state.Notice = "The plan operation was interrupted or timed out."
		}
		return state
	}
	select {
	case r := <-replies:
		state.Notice = r.answer
		if r.answer == "" {
			state.Error = "The selected agent did not return a plan."
		}
	default:
		state.Error = "The agent did not return a plan."
	}
	return state
}

// Workbench starts this executable as its ACP agent. It has no provider key,
// file tools or access to the host. One prompt is permitted per preview.
func PlanAdapter(in io.Reader, out io.Writer) error {
	scan := bufio.NewScanner(in)
	scan.Buffer(nil, planLimit)
	enc := json.NewEncoder(out)
	type object = map[string]any
	const session = "plan"
	options := []object{{"id": "mode", "name": "Mode", "type": "select", "currentValue": "read-only", "options": []object{{"value": "read-only", "name": "Read only"}, {"value": "workspace-write", "name": "Review edits"}}}}
	for scan.Scan() {
		var request struct {
			ID     json.RawMessage
			Method string
			Params struct {
				SessionID, ConfigID, Value string
				Prompt                     []struct{ Type, Text string }
			}
		}
		if json.Unmarshal(scan.Bytes(), &request) != nil {
			return errors.New("Invalid ACP request")
		}
		var result object
		switch request.Method {
		case "initialize":
			result = object{"protocolVersion": 1, "agentCapabilities": object{}, "authMethods": []string{}}
		case "session/new":
			result = object{"sessionId": session, "configOptions": options}
		case "session/set_config_option":
			if request.Params.SessionID != session || request.Params.ConfigID != "mode" || (request.Params.Value != "workspace-write" && request.Params.Value != "read-only") {
				return errors.New("Unsupported option")
			}
			options[0]["currentValue"] = request.Params.Value
			result = object{"configOptions": options}
		case "session/prompt":
			if request.Params.SessionID != session || len(request.Params.Prompt) != 1 || request.Params.Prompt[0].Type != "text" {
				return errors.New("Invalid planning prompt")
			}
			conn, err := net.DialTimeout("unix", planSocket, time.Second)
			if err != nil {
				return err
			}
			defer conn.Close()
			if err = json.NewEncoder(conn).Encode(request.Params.Prompt[0].Text); err != nil {
				return err
			}
			var answer string
			if err = json.NewDecoder(io.LimitReader(conn, 2*planLimit)).Decode(&answer); err != nil {
				return err
			}
			update := object{"sessionUpdate": "agent_message_chunk", "content": object{"type": "text", "text": answer}}
			if err = enc.Encode(object{"jsonrpc": "2.0", "method": "session/update", "params": object{"sessionId": session, "update": update}}); err != nil {
				return err
			}
			result = object{"stopReason": "end_turn"}
		default:
			if request.ID == nil {
				continue
			}
			return errors.New("Unsupported ACP request")
		}
		if err := enc.Encode(object{"jsonrpc": "2.0", "id": request.ID, "result": result}); err != nil {
			return err
		}
	}
	return scan.Err()
}
