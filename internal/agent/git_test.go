package agent

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGitToolScope(t *testing.T) {
	calls := 0
	url, stop, err := GitTool(t.Context(), func(_ context.Context, a, r string) (string, bool) {
		calls++
		if a != "check" || r != "origin" {
			t.Error("wrong args")
		}
		return "valid", true
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	call := func(target, origin, args string, code int) string {
		body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"workspace_git","arguments":` + args + `}}`
		r, _ := http.NewRequest("POST", target, strings.NewReader(body))
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		res, e := http.DefaultClient.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if res.StatusCode != code {
			t.Fatal(res.StatusCode)
		}
		b, _ := io.ReadAll(res.Body)
		return string(b)
	}
	const args = `{"action":"check","remote":"origin"}`
	call(url+"/bad", "", args, 404)
	call(url, "https://other.example", args, 404)
	call(url, "", `{"action":"push","remote":"origin","url":"https://other.example"}`, 200)
	if !strings.Contains(call(url, "", args, 200), "valid") || calls != 1 {
		t.Fatal("scope")
	}
	stop()
	if res, e := http.Get(url); e == nil {
		res.Body.Close()
		t.Fatal("tool still active")
	}
}
