package deepseek

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
)

type object = map[string]any

func Models() []codex.Model {
	levels := []codex.Level{{Effort: "off"}, {Effort: "low"}, {Effort: "high"}, {Effort: "max"}}
	return []codex.Model{
		{Model: "deepseek-flash", Name: "DeepSeek V4.1 Flash", Default: true, Effort: "high", Levels: levels},
		{Model: "deepseek-v4-pro", Name: "DeepSeek V4 Pro", Effort: "high", Levels: levels},
	}
}

func Valid(model, effort string) bool {
	for _, m := range Models() {
		if m.Model == model {
			for _, level := range m.Levels {
				if level.Effort == effort {
					return true
				}
			}
		}
	}
	return false
}

type callInfo struct {
	Title    string
	RawInput json.RawMessage
}
type packet struct {
	ID     json.RawMessage
	Method string
	Error  json.RawMessage
	Result struct {
		SessionID, StopReason string
		ProtocolVersion       int
	}
	Params struct {
		SessionID string
		Update    struct {
			SessionUpdate, Title, Status, ToolCallID, Kind string
			Entries                                        []entry
			RawInput                                       json.RawMessage
			Content                                        json.RawMessage
		}
		ToolCall callInfo
		Options  []struct{ Kind, OptionID string }
	}
}

var failed = errors.New("DeepSeek did not complete the request. Check the API key, balance and worker configuration.")

type turn struct {
	ctx       context.Context
	writer    *json.Encoder
	lines     *bufio.Scanner
	req       agent.Request
	decisions <-chan agent.Decision
	ticket    string
	id        int
	tools     map[string]activity
}

func Run(ctx context.Context, socket, key string, r agent.Request, decisions <-chan agent.Decision) error {
	conn, err := net.DialTimeout("unix", socket, 5*time.Second)
	if err != nil {
		return errors.New("DeepSeek worker unavailable. Check the server socket.")
	}
	defer conn.Close()
	hello, closeBroker, err := serve(ctx, key, r.Preview)
	if err != nil {
		return failed
	}
	defer closeBroker()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	conn.SetDeadline(time.Now().Add(60 * time.Second))
	if _, err = conn.Write([]byte(hello)); err != nil {
		return failed
	}
	return run(ctx, conn, strings.Fields(hello)[1], r, decisions)
}

func run(ctx context.Context, conn net.Conn, ticket string, r agent.Request, decisions <-chan agent.Decision) error {
	t := turn{ctx: ctx, ticket: ticket, req: r, decisions: decisions, writer: json.NewEncoder(conn), lines: bufio.NewScanner(conn)}
	t.lines.Buffer(nil, 8<<20)
	init, err := t.call("initialize", object{"protocolVersion": 1, "clientCapabilities": object{}, "clientInfo": object{"name": "AgentGate", "version": "1"}})
	if err != nil || init.Result.ProtocolVersion != 1 {
		return failed
	}
	args := object{"cwd": r.Folder, "mcpServers": []object{}}
	if r.GitURL != "" {
		args["mcpServers"] = []object{{"type": "http", "name": "agentgate", "url": r.GitURL, "headers": []object{}}}
		r.Prompt = agent.GitInstructions + "\n\n" + r.Prompt
	}
	method := "session/new"
	if r.Remote != "" {
		method = "session/resume"
		args["sessionId"] = r.Remote
	}
	opened, err := t.call(method, args)
	if err != nil {
		return failed
	}
	if r.Remote == "" {
		t.req.Remote = opened.Result.SessionID
		if t.req.Remote == "" || r.SaveThread(t.req.Remote) != nil {
			return failed
		}
	}
	model, _ := json.Marshal([]string{"deepseek-official", r.Model})
	for _, option := range [][2]string{{"model", string(model)}, {"reasoning_effort", r.Effort}} {
		if _, err = t.call("session/set_config_option", object{"sessionId": t.req.Remote, "configId": option[0], "value": option[1]}); err != nil {
			return errors.New("DeepSeek rejected this model or reasoning effort. Check the installed dsh version.")
		}
	}
	conn.SetDeadline(time.Time{})
	result, err := t.call("session/prompt", object{"sessionId": t.req.Remote, "prompt": []object{{"type": "text", "text": r.Prompt}}})
	if err != nil {
		return failed
	}
	switch result.Result.StopReason {
	case "end_turn":
		return nil
	case "cancelled":
		return context.Canceled
	default:
		return errors.New("DeepSeek stopped early. Check the task and working tree before continuing.")
	}
}

func (t *turn) clean(s string) string {
	return strings.ReplaceAll(s, t.ticket, "[redacted]")
}
func (t *turn) call(method string, params object) (packet, error) {
	t.id++
	if err := t.writer.Encode(object{"jsonrpc": "2.0", "id": t.id, "method": method, "params": params}); err != nil {
		return packet{}, failed
	}
	for t.lines.Scan() {
		var p packet
		if json.Unmarshal(t.lines.Bytes(), &p) != nil {
			return packet{}, failed
		}
		if p.Method == "" {
			if string(p.ID) != strconv.Itoa(t.id) || len(p.Error) > 0 {
				return packet{}, failed
			}
			return p, nil
		}
		if p.Params.SessionID != "" && p.Params.SessionID != t.req.Remote {
			return packet{}, failed
		}
		if p.Method == "session/request_permission" && len(p.ID) > 0 {
			if err := t.permission(p); err != nil {
				return packet{}, err
			}
		} else if len(p.ID) > 0 {
			if t.writer.Encode(object{"jsonrpc": "2.0", "id": p.ID, "error": object{"code": -32601, "message": "Unsupported client capability"}}) != nil {
				return packet{}, failed
			}
		} else if p.Method == "session/update" {
			u := p.Params.Update
			switch u.SessionUpdate {
			case "agent_message_chunk":
				var c struct{ Type, Text string }
				if json.Unmarshal(u.Content, &c) == nil && c.Type == "text" && c.Text != "" {
					if t.req.Event("delta", t.clean(c.Text)) != nil {
						return packet{}, failed
					}
				}
			case "tool_call", "tool_call_update", "plan":
				if err := t.activity(p); err != nil {
					return packet{}, failed
				}
			}
		}
	}
	return packet{}, failed
}

func (t *turn) permission(p packet) error {
	tool := p.Params.ToolCall
	detail := t.clean(strings.TrimSpace(tool.Title + "\n" + string(tool.RawInput)))
	var allow, deny string
	for _, o := range p.Params.Options {
		switch o.Kind {
		case "allow_once":
			allow = o.OptionID
		case "reject_once":
			deny = o.OptionID
		}
	}
	outcome := object{"outcome": "cancelled"}
	if detail != "" && len(detail) <= 64000 && allow != "" && deny != "" {
		if t.req.Event("request", detail) != nil {
			return failed
		}
		approval := &agent.Approval{ID: nonce(), Kind: "DeepSeek tool", Detail: detail}
		t.req.Pending(approval)
		defer t.req.Pending(nil)
		select {
		case <-t.ctx.Done():
			return t.ctx.Err()
		case d := <-t.decisions:
			if d.ID != approval.ID {
				return failed
			}
			choice, label := deny, "Denied"
			if d.Accept {
				choice, label = allow, "Allowed once"
			}
			if t.req.Event("decision", label) != nil {
				return failed
			}
			outcome = object{"outcome": "selected", "optionId": choice}
		}
	}
	return t.writer.Encode(object{"jsonrpc": "2.0", "id": p.ID, "result": object{"outcome": outcome}})
}
