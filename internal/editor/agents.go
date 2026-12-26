package editor

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
)

// Only the private worker connection carries chat requests. It has no
// credentials or client-controlled account, workspace or destination.
type Prompt struct {
	Action, Provider, Message, Connection, Model, Effort string
	Chat, After                                          int64
}
type Preference struct {
	Model  string `json:"model"`
	Effort string `json:"effort"`
}
type Reply struct {
	Agent            string                `json:"agent,omitempty"`
	Preferences      map[string]Preference `json:"preferences,omitempty"`
	Saved            bool                  `json:"saved,omitempty"`
	Models           []codex.Model         `json:"models,omitempty"`
	Providers        []string              `json:"providers,omitempty"`
	Owner            bool                  `json:"owner,omitempty"`
	ProjectAvailable bool                  `json:"projectAvailable,omitempty"`
	Error            string                `json:"error,omitempty"`
	Chat             int64                 `json:"chat,omitempty"`
	Status           string                `json:"status,omitempty"`
	Text             string                `json:"text,omitempty"`
	After            int64                 `json:"after,omitempty"`
	Pending          bool                  `json:"pending,omitempty"`
	Replace          bool                  `json:"replace,omitempty"`
	More             bool                  `json:"more,omitempty"`
}

func agentSocket(ctx context.Context, cancel context.CancelFunc, control io.Reader, ready io.Writer) (string, func(), error) {
	dir, err := os.MkdirTemp("", "ag-editor-agents-")
	if err != nil {
		return "", nil, err
	}
	name := filepath.Join(dir, "agents.sock")
	listener, err := net.Listen("unix", name)
	if err != nil {
		os.Remove(dir)
		return "", nil, err
	}
	// A single response reader also detects revocation when the editor is idle.
	replies := make(chan Reply)
	go func() {
		defer cancel()
		input := json.NewDecoder(control)
		for {
			var reply Reply
			if input.Decode(&reply) != nil {
				return
			}
			select {
			case replies <- reply:
			case <-ctx.Done():
				return
			}
		}
	}()
	output := json.NewEncoder(ready)
	var mu sync.Mutex
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/" || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Invalid agent request.", 400)
			return
		}
		var prompt Prompt
		reader := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
		reader.DisallowUnknownFields()
		if reader.Decode(&prompt) != nil || reader.Decode(new(any)) != io.EOF {
			http.Error(w, "Invalid agent request.", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if !mu.TryLock() {
			http.Error(w, "Agent busy.", 429)
			return
		}
		defer mu.Unlock()
		if ctx.Err() != nil || output.Encode(prompt) != nil {
			cancel()
			http.Error(w, "Agent unavailable.", 503)
			return
		}
		select {
		case reply := <-replies:
			json.NewEncoder(w).Encode(reply)
		case <-ctx.Done():
			http.Error(w, "Agent unavailable.", 503)
		}
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
	go server.Serve(listener)
	return name, func() { server.Close(); os.Remove(dir) }, nil
}
