package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestForgeBoundaries(t *testing.T) {
	for _, name := range []string{"..", "a/../b", "x?y", "//other", "/x", "x%2fy", "x.lock", "a#b"} {
		if validRef(name) {
			t.Fatalf("unsafe ref %q", name)
		}
	}
	for _, action := range []string{"approve", "merge", "delete", "request_changes"} {
		q := ForgeRequest{Args: ForgeArgs{Action: action}}
		if q.Policy() != "always" {
			t.Fatal("missing confirmation")
		}
	}
	req := httptest.NewRequest("POST", "/agentgate/forge", strings.NewReader(`{"tool":"workspace_branch","args":{"remote":"origin","action":"delete","branch":"topic"}}`))
	req.SetBasicAuth("test", "saved-secret")
	req.Header.Set("X-AgentGate-Origin", "https://example.test")
	req.Header.Set("X-AgentGate-Repository", "org/demo")
	if got, ok := RelayForge(t.Context(), "https://example.test", req, false); !ok || got.OK || !strings.Contains(got.Text, "blocked") {
		t.Fatal(got)
	}
}
func TestForgeUsesBoundRevision(t *testing.T) {
	sha := strings.Repeat("a", 40)
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token saved-secret" {
			t.Error("wrong credential")
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/repos/org/demo/branches/main":
			fmt.Fprintf(w, `{"name":"main","commit":{"id":"%s"}}`, sha)
		case "POST /api/v1/repos/org/demo/branches":
			writes++
			var body map[string]string
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["old_ref_name"] != sha || body["new_branch_name"] != "feature/test" {
				t.Error("branch")
			}
			io.WriteString(w, `{"html_url":"saved-secret"}`)
		case "GET /api/v1/repos/org/demo":
			io.WriteString(w, `{"default_branch":"main"}`)
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(403)
		}
	}))
	defer server.Close()
	cfg := Config{Gitea: server.URL}
	p := Probe{server.URL, "org/demo.git", "user", "saved-secret"}
	q := ForgeRequest{Tool: "workspace_branch", Args: ForgeArgs{Action: "create", Remote: "origin", Branch: "feature/test", Base: "main"}}
	exec := func() ForgeResult { return cfg.Forge(t.Context(), p, q) }
	pre := exec()
	if !pre.OK || writes != 0 {
		t.Fatal(pre)
	}
	q.Expected = pre.Revision
	sha = strings.Repeat("b", 40)
	if exec().OK || writes != 0 {
		t.Fatal("stale revision accepted")
	}
	q.Expected = ""
	q.Expected = exec().Revision
	if got := exec(); !got.OK || writes != 1 || strings.Contains(got.Text, p.Token) {
		t.Fatal(got)
	}
	q.Args.Action = "delete"
	q.Args.Branch = "main"
	q.Expected = ""
	if exec().OK {
		t.Fatal("default branch")
	}
}

func TestForgeMergeChecks(t *testing.T) {
	for _, gh := range []bool{false, true} {
		p := Probe{"https://example.test", "team/demo", "user", "saved-secret"}
		prefix := "/api/v1/repos/team/demo"
		if gh {
			p.Origin = GitHub
			prefix = "/repos/team/demo"
		}
		a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
		state := "pending"
		review := "[]"
		writes := 0
		client := clientForCheck(checkRoundTrip(func(r *http.Request) *http.Response {
			w := httptest.NewRecorder()
			path := strings.TrimPrefix(r.URL.Path, prefix)
			switch path {
			case "/pulls/7":
				if writes > 0 {
					fmt.Fprintf(w, `{"number":7,"merged":true,"merge_commit_sha":"%s"}`, b)
					break
				}
				fmt.Fprintf(w, `{"number":7,"state":"open","mergeable":true,"mergeable_state":"clean","merge_base":"%s","head":{"ref":"topic","label":"topic","sha":"%s","repo":{"full_name":"team/demo"}},"base":{"ref":"main","sha":"%s","repo":{"full_name":"team/demo"}}}`, a, b, a)
			case "/branches/main":
				fmt.Fprintf(w, `{"name":"main","commit":{"id":"%s","sha":"%s"},"protected":true,"user_can_merge":true,"required_approvals":1,"status_check_contexts":["quality"]}`, a, a)
			case "/branches/topic":
				fmt.Fprintf(w, `{"name":"topic","commit":{"id":"%s","sha":"%s"}}`, b, b)
			case "/branches/main/protection":
				io.WriteString(w, `{"required_pull_request_reviews":{"required_approving_review_count":1},"required_status_checks":{"contexts":["quality"]}}`)
			case "/compare/" + a + "..." + b:
				io.WriteString(w, `{"status":"ahead"}`)
			case "/pulls/7/reviews":
				io.WriteString(w, review)
			case "/commits/" + b + "/status":
				fmt.Fprintf(w, `{"sha":"%s","state":"%s","statuses":[{"context":"quality","state":"%s"}]}`, b, state, state)
			case "/actions/runs":
				io.WriteString(w, `{"workflow_runs":[]}`)
			case "/commits/" + b + "/check-runs":
				io.WriteString(w, `{"check_runs":[]}`)
			case "/pulls/7/merge":
				writes++
				var data fields
				_ = json.NewDecoder(r.Body).Decode(&data)
				if gh && (r.Method != "PUT" || data["sha"] != b) || !gh && (r.Method != "POST" || data["head_commit_id"] != b) {
					t.Error("merge without head")
				}
				if gh {
					fmt.Fprintf(w, `{"merged":true,"sha":"%s"}`, b)
				} else {
					w.WriteHeader(200)
				}
			default:
				t.Error(path)
				w.WriteHeader(404)
			}
			return w.Result()
		}))
		q := ForgeRequest{Tool: "workspace_merge", Args: ForgeArgs{Action: "merge", Number: 7, Remote: "origin"}}
		run := func() ForgeResult { return p.forge(context.Background(), client, q) }
		if run().OK {
			t.Fatal("missing review")
		}
		review = fmt.Sprintf(`[{"user":{"login":"reviewer"},"state":"APPROVED","commit_id":"%s","official":true}]`, b)
		if run().OK {
			t.Fatal("pending CI")
		}
		state = "success"
		pre := run()
		if !pre.OK || writes != 0 {
			t.Fatal(pre)
		}
		q.Expected = pre.Revision
		state = "failure"
		if run().OK || writes != 0 {
			t.Fatal("CI changed")
		}
		state = "success"
		if got := run(); !got.OK || writes != 1 || !strings.Contains(got.Text, `"number":7`) || !strings.Contains(got.Text, `"merged":true`) || !strings.Contains(got.Text, b) {
			t.Fatal(got)
		}
	}
}
func TestJobRedirectDropsAuthorization(t *testing.T) {
	p := Probe{GitHub, "org/demo", "", "saved-secret"}
	client := clientForCheck(checkRoundTrip(func(r *http.Request) *http.Response {
		w := httptest.NewRecorder()
		if r.URL.Host == "api.github.com" {
			w.Header().Set("Location", "https://logs.blob.core.windows.net/download")
			w.WriteHeader(302)
		} else {
			if r.Header.Get("Authorization") != "" {
				t.Error("credential forwarded")
			}
			io.WriteString(w, "log saved-secret")
		}
		return w.Result()
	}))
	got := p.forge(t.Context(), client, ForgeRequest{Tool: "workspace_ci", Args: ForgeArgs{Action: "logs", Job: 42}})
	if !got.OK || got.Text != "log [redacted]" {
		t.Fatal(got)
	}
}

func TestUnverifiedMergeNeverRepeatsWrite(t *testing.T) {
	writes, reads := 0, 0
	client := clientForCheck(checkRoundTrip(func(r *http.Request) *http.Response {
		w := httptest.NewRecorder()
		if r.Method == "POST" {
			writes++
			w.WriteHeader(204)
		} else {
			reads++
			w.WriteHeader(503)
		}
		return w.Result()
	}))
	f := newForge(t.Context(), client, Probe{"https://example.test", "team/demo", "user", "saved-secret"})
	got := f.write(ForgeRequest{Tool: "workspace_merge", Args: ForgeArgs{Number: 9, Action: "merge"}, Expected: "topic " + strings.Repeat("a", 40) + " -> main " + strings.Repeat("b", 40)})
	if got.OK || !strings.Contains(got.Text, "Inspect PR 9") || writes != 1 || reads != 1 {
		t.Fatal(got)
	}
}
