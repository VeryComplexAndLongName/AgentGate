package deepseek

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (fn roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func TestBroker(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	h := broker(ctx, "persistent", "temporary", &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() != endpoint || req.Header.Get("x-api-key") != "persistent" || req.Header.Get("Cookie") != "" || req.Header.Get("Authorization") != "" {
			t.Fatal("incorrect upstream request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("streamed event")), Header: make(http.Header)}, nil
	})}, nil)
	call := func(path, ticket string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", path, nil)
		r.Header.Set("X-Api-Key", ticket)
		r.Header.Set("Cookie", "ignore")
		r.Header.Set("Authorization", "ignore")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || want == 200 && w.Body.String() != "streamed event" {
			t.Fatal(w.Code)
		}
	}
	const path = "/anthropic/v1/messages"
	call(path, "bad", 403)
	call("/elsewhere", "temporary", 403)
	call(path, "temporary", 200)
	cancel()
	call(path, "temporary", 403)
	if calls != 1 {
		t.Fatal("unexpected network activity")
	}
}
func TestACP(t *testing.T) {
	for _, resume := range []bool{false, true} {
		client, worker := net.Pipe()
		defer client.Close()
		defer worker.Close()
		worker.SetDeadline(time.Now().Add(5 * time.Second))
		decisions := make(chan codex.Decision, 1)
		var events strings.Builder
		id := ""
		start := "session/new"
		if resume {
			id = "chat"
			start = "session/resume"
		}
		r := codex.Request{Remote: id, Folder: "/tmp", Prompt: "hello", Model: "deepseek-v4-pro", Effort: "high",
			SaveThread: func(v string) error { id = v; return nil },
			Pending: func(a *codex.Approval) {
				if a != nil {
					decisions <- codex.Decision{ID: a.ID, Accept: !resume}
				}
			},
			Event: func(k, v string) error { events.WriteString(k + " " + v); return nil }}
		done := make(chan error, 1)
		go func() { done <- run(t.Context(), client, "private-ticket", r, decisions) }()
		dec, enc := json.NewDecoder(worker), json.NewEncoder(worker)
		for i, method := range []string{"initialize", start, "session/set_config_option", "session/set_config_option", "session/prompt"} {
			var q struct {
				ID     int
				Method string
				Params object
			}
			if dec.Decode(&q) != nil || method != q.Method {
				t.Fatal("method", method)
			}
			if i > 1 && q.Params["sessionId"] != "chat" {
				t.Fatal("session")
			}
			result := object{}
			switch i {
			case 0:
				result["protocolVersion"] = 1
			case 1:
				if !resume {
					result["sessionId"] = "chat"
				}
			case 2:
				if q.Params["value"] != `["deepseek-official","deepseek-v4-pro"]` {
					t.Fatal("model")
				}
			case 3:
				if q.Params["value"] != "high" {
					t.Fatal("effort")
				}
			case 4:
				enc.Encode(object{"method": "session/request_permission", "id": "p", "params": object{"sessionId": "chat", "toolCall": object{"title": "test"}, "options": []object{{"optionId": "y", "kind": "allow_once"}, {"optionId": "n", "kind": "reject_once"}}}})
				var reply struct {
					Result struct{ Outcome struct{ OptionID string } }
				}
				if dec.Decode(&reply) != nil || reply.Result.Outcome.OptionID != map[bool]string{true: "n", false: "y"}[resume] {
					t.Fatal("permission")
				}
				enc.Encode(object{"method": "session/update", "params": object{"sessionId": "chat", "update": object{"sessionUpdate": "agent_message_chunk", "content": object{"type": "text", "text": "done private-ticket"}}}})
				result["stopReason"] = "end_turn"
			}
			if err := enc.Encode(object{"id": q.ID, "result": result}); err != nil {
				t.Fatal(err)
			}
		}
		if err := <-done; err != nil || id != "chat" || !strings.Contains(events.String(), "delta done [redacted]") {
			t.Fatal(err, events.String())
		}
	}
}
