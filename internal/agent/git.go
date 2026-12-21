package agent

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type GitCall func(context.Context, string, string) (string, bool)
type object = map[string]any

// GitTool serves stateless Streamable HTTP MCP. The unguessable route is
// valid for this turn only. No provider credentials cross this boundary.
func GitTool(ctx context.Context, call GitCall, forge ...ForgeCall) (string, func(), error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	path := "/" + rand.Text()
	ctx, cancel := context.WithCancel(ctx)
	var gate sync.Mutex
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI != path || r.Header.Get("Origin") != "" || ctx.Err() != nil {
			w.WriteHeader(404)
			return
		}
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		var msg struct {
			JSONRPC, Method string
			ID              json.RawMessage
			Params          struct {
				ProtocolVersion, Name string
				Arguments             json.RawMessage
			}
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&msg) != nil || msg.JSONRPC != "2.0" {
			w.WriteHeader(400)
			return
		}
		if len(msg.ID) == 0 {
			w.WriteHeader(202)
			return
		}
		result := object{}
		response := object{"jsonrpc": "2.0", "id": msg.ID, "result": result}
		switch msg.Method {
		case "initialize":
			version := msg.Params.ProtocolVersion
			switch version {
			case "2025-03-26", "2025-06-18", "2025-11-25":
			default:
				version = "2025-06-18"
			}
			result["protocolVersion"] = version
			result["serverInfo"] = object{"name": "agentgate", "version": "1"}
			result["capabilities"] = object{"tools": object{}}
			result["instructions"] = GitInstructions
		case "ping":
		case "tools/list":
			result["tools"] = []object{{"name": "workspace_git", "description": "Use saved GitHub, GitLab.com or Gitea access on an existing remote of this workspace. Check access without writing, pull fast-forward only, or push the current branch after owner approval. No tokens or URLs.",
				"inputSchema": object{"type": "object", "additionalProperties": false, "required": []string{"action", "remote"}, "properties": object{"action": object{"type": "string", "enum": []string{"check", "pull", "push"}}, "remote": object{"type": "string", "description": "Existing Git remote name such as origin"}}}}}
			if len(forge) == 1 {
				result["tools"] = append(result["tools"].([]object), forgeTools()...)
			}
		case "tools/call":
			var args struct{ Action, Remote string }
			d := json.NewDecoder(strings.NewReader(string(msg.Params.Arguments)))
			d.DisallowUnknownFields()
			text, ok := "Invalid or busy Git tool.", false
			if msg.Params.Name == "workspace_git" && d.Decode(&args) == nil && d.Decode(new(any)) == io.EOF {
				gate.Lock()
				defer gate.Unlock()
				if ctx.Err() == nil {
					text, ok = call(r.Context(), args.Action, args.Remote)
				}
			}
			if len(forge) == 1 && repository.ForgeActions[msg.Params.Name] != nil {
				var q repository.ForgeRequest
				q.Tool = msg.Params.Name
				if d.Decode(&q.Args) == nil && d.Decode(new(any)) == io.EOF && q.Valid() {
					gate.Lock()
					defer gate.Unlock()
					if ctx.Err() == nil {
						text, ok = forge[0](r.Context(), q)
					}
				} else {
					text = "Check action, remote and required parameters in the tool description."
				}
			}
			result["content"] = []object{{"type": "text", "text": text}}
			result["isError"] = !ok
		default:
			delete(response, "result")
			response["error"] = object{"code": -32601, "message": "Unsupported method"}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(response)
	})
	server := &http.Server{Handler: handler, BaseContext: func(net.Listener) context.Context { return ctx }, ReadTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	go server.Serve(l)
	return "http://" + l.Addr().String() + path, func() { cancel(); server.Close(); gate.Lock(); gate.Unlock() }, nil
}
