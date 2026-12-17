package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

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
