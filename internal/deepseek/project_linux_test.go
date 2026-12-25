package deepseek

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/agent"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "-developer-worker" {
		if err := IsolatedWorker(); err != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

type fakeProjectAPI struct{ t *testing.T }

func (f fakeProjectAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.String() != "https://api.openai.com/v1/responses" || req.Header.Get("Authorization") != "Bearer test-key" {
		f.t.Error("unexpected provider request")
	}
	f.t.Log("project broker called")
	body := `data: {"type":"response.created","response":{"id":"resp_test","status":"in_progress","output":[]}}

data: {"type":"response.output_item.added","item":{"type":"message","id":"msg_test","role":"assistant","content":[]}}

data: {"type":"response.output_text.delta","delta":"OK"}

data: {"type":"response.output_item.done","item":{"type":"message","id":"msg_test","role":"assistant","content":[{"type":"output_text","text":"OK"}]}}

data: {"type":"response.completed","response":{"id":"resp_test","status":"completed","output":[]}}

`
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestIsolatedProjectCodex(t *testing.T) {
	if os.Getenv("AG_TEST_PROJECT") != "1" {
		t.Skip("requires isolated Linux runtime")
	}
	if !CodexAvailable() {
		t.Fatal("runtime missing")
	}
	old := http.DefaultTransport
	http.DefaultTransport = fakeProjectAPI{t}
	defer func() { http.DefaultTransport = old }()
	folder := filepath.Join(t.TempDir(), "project")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	req := agent.Request{Folder: folder, Prompt: "Return OK", Pending: func(a *agent.Approval) {}}
	replies := 0
	req.Event = func(kind, body string) error {
		if kind == "assistant" && body == "OK" {
			replies++
		}
		return nil
	}
	req.SaveThread = func(id string) error { req.Remote = id; return nil }
	for range 2 {
		if err := RunCodex(ctx, "test-key", req, nil); err != nil {
			t.Fatal(err)
		}
	}
	if replies != 2 || req.Remote == "" {
		t.Fatal("missing developer replies")
	}
	req.Remote = ""
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", home)
	socket := filepath.Join(home, "test.sock")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		ownerProjectWorker(conn, conn)
	}()
	if err := runOwnerProject(ctx, "test-key", req, nil, socket); err != nil {
		t.Fatal(err)
	}
	<-done
	if replies != 3 {
		t.Fatal("missing owner reply")
	}
}
