package codex

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// This test consumes subscription allowance only when explicitly selected.
func TestChatGPTIntegration(t *testing.T) {
	if os.Getenv("AGENTGATE_TEST_CHATGPT") != "1" {
		t.Skip("requires personal CLI sign-in")
	}
	folder := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	var remote string
	for _, prompt := range []string{"In this empty test folder, create check.txt containing only agentgate-ok and verify it locally. Reply briefly. No network or other actions.", "What text did you put in the file? Answer from this conversation only, without using tools."} {
		c, e := Connect("")
		if e != nil {
			t.Fatal(e)
		}
		a, e := c.Account()
		if e != nil || a.Type != "chatgpt" {
			c.Close()
			t.Fatalf("ChatGPT sign-in required: %v", e)
		}
		models, e := c.Models()
		if e != nil || len(models) == 0 {
			c.Close()
			t.Fatal("model discovery failed")
		}
		decisions := make(chan Decision, 1)
		var reply string
		err := c.Run(ctx, Request{Folder: folder, Remote: remote, Prompt: prompt,
			SaveThread: func(id string) error { remote = id; return nil },
			Event: func(k, v string) error {
				if k == "assistant" {
					reply += v
				}
				return nil
			},
			Pending: func(a *Approval) {
				if a != nil {
					decisions <- Decision{ID: a.ID}
				}
			}}, decisions)
		c.Close()
		if err != nil {
			t.Fatal(err)
		}
		if reply == "" {
			t.Fatal("missing response")
		}
		data, e := os.ReadFile(filepath.Join(folder, "check.txt"))
		if e != nil || strings.TrimSpace(string(data)) != "agentgate-ok" {
			t.Fatal("wrong workspace result")
		}
	}
}
