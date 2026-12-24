package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestPlanEvents(t *testing.T) {
	for _, kind := range []string{"agentMessage", "commandExecution"} {
		t.Run(kind, func(t *testing.T) {
			var sent bytes.Buffer
			c := &Client{write: json.NewEncoder(&sent), inbox: make(chan packet, 8)}
			c.inbox <- packet{ID: json.RawMessage("1"), Result: json.RawMessage(`{"account":{"type":"chatgpt"}}`)}
			c.inbox <- packet{ID: json.RawMessage("2"), Result: json.RawMessage(`{"data":[{"model":"test","isDefault":true}]}`)}
			c.inbox <- packet{ID: json.RawMessage("3"), Result: json.RawMessage(`{"thread":{"id":"t"},"modelProvider":"openai","approvalPolicy":"never","sandbox":{"type":"readOnly"}}`)}
			c.inbox <- packet{ID: json.RawMessage("4"), Result: json.RawMessage(`{"turn":{"id":"turn"}}`)}
			c.inbox <- packet{Method: "item/started", Params: json.RawMessage(`{"item":{"type":"userMessage"}}`)}
			c.inbox <- packet{Method: "item/started", Params: json.RawMessage(`{"item":{"type":"` + kind + `"}}`)}
			c.inbox <- packet{Method: "item/agentMessage/delta", Params: json.RawMessage(`{"delta":"plan"}`)}
			c.inbox <- packet{Method: "turn/completed", Params: json.RawMessage(`{"turn":{"id":"turn","status":"completed"}}`)}
			var answer string
			err := c.Plan(t.Context(), Request{SaveThread: func(string) error { return nil }, Pending: func(*Approval) {}, Event: func(k, v string) error {
				if k == "delta" {
					answer += v
				}
				return nil
			}})
			if kind == "agentMessage" && (err != nil || answer != "plan") {
				t.Fatal(err, answer)
			}
			if kind == "commandExecution" && (err == nil || answer != "") {
				t.Fatal(err, answer)
			}
		})
	}
}

func TestNoPaidFallback(t *testing.T) {
	for _, response := range []packet{{ID: json.RawMessage("1"), Result: json.RawMessage(`{"account":{"type":"apiKey"}}`)}, {ID: json.RawMessage("1"), Result: json.RawMessage(`{"account":null}`)}, {ID: json.RawMessage("1"), Result: json.RawMessage("invalid")}} {
		var sent bytes.Buffer
		c := &Client{write: json.NewEncoder(&sent), inbox: make(chan packet, 1)}
		c.inbox <- response
		if err := c.Run(context.Background(), Request{}, nil); err == nil || strings.Contains(sent.String(), "thread/") {
			t.Fatal("must stop before inference")
		}
	}
}
