package repository

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLabSources(t *testing.T) {
	cfg := Config{Root: t.TempDir(), Gitea: "https://other.example.test"}
	r := Request{Source: "https://gitlab.com/team/tools/project", Token: "sample"}
	if cfg.Normalize(&r) != nil || r.Source != "https://gitlab.com/team/tools/project.git" || r.Folder != "project" {
		t.Fatal("subgroup")
	}
	for _, s := range []string{"https://gitlab.com/../app", "https://gitlab.com/x/%2e/y", "https://gitlab.com/x//y", "https://gitlab.com/org/project?access_token=x", "https://gitlab.com/owner/project/-/tree/main", "https://gitlab.com.invalid/org/project", "https://user@gitlab.com/org/project", "http://gitlab.com/org/project", "https://github.com/x/y/z"} {
		if cfg.Normalize(&Request{Source: s}) == nil {
			t.Error("accepted invalid source", s)
		}
	}
	if (Config{Gitea: GitLab}).Check() == nil {
		t.Fatal("conflicting origin")
	}
}
func TestLabAccess(t *testing.T) {
	p := Probe{GitLab, "team/sub/demo.git", "", "sample-only"}
	rt := checkRoundTrip(func(r *http.Request) *http.Response {
		w := httptest.NewRecorder()
		if r.Host != "gitlab.com" || r.Method != "GET" {
			t.Fatal("unexpected target")
		}
		if r.URL.Path == "/team/sub/demo.git/info/refs" {
			u, pw, ok := r.BasicAuth()
			if !ok || u != "oauth2" || pw != p.Token {
				t.Fatal("Git credential")
			}
			w.Header().Set("Content-Type", "application/x-"+r.URL.Query().Get("service")+"-advertisement")
			return w.Result()
		}
		if r.Header.Get("PRIVATE-TOKEN") != p.Token {
			t.Fatal("API credential")
		}
		switch r.URL.EscapedPath() {
		case "/api/v4/user":
			io.WriteString(w, `{"username":"dev"}`)
		case "/api/v4/personal_access_tokens/self":
			io.WriteString(w, `{"scopes":["api"]}`)
		case "/api/v4/projects/team%2Fsub%2Fdemo":
			io.WriteString(w, `{"permissions":{"group_access":{"access_level":30}}}`)
		default:
			io.WriteString(w, "[]")
		}
		return w.Result()
	})
	got := p.direct(t.Context(), rt)
	if got.Token != "valid" || got.Read != "allowed" || got.Write != "allowed" || got.Groups == nil || got.Groups.Pulls.Write != "allowed" || !got.Groups.valid() {
		t.Fatal(got)
	}
}
func TestLabOperations(t *testing.T) {
	const root = "/api/v4/projects/team%2Fsub%2Fdemo"
	p := Probe{GitLab, "team/sub/demo.git", "", "sample-only"}
	sha, base := strings.Repeat("a", 40), strings.Repeat("b", 40)
	pipeline := "failed"
	approved := false
	writes := 0
	client := clientForCheck(checkRoundTrip(func(r *http.Request) *http.Response {
		w := httptest.NewRecorder()
		path, ok := strings.CutPrefix(r.URL.EscapedPath(), root)
		if !ok || r.URL.Host != "gitlab.com" || r.Header.Get("PRIVATE-TOKEN") != p.Token {
			t.Fatal("target")
		}
		if r.Method != "GET" {
			writes++
		}
		switch r.Method + " " + path {
		case "GET /merge_requests/8":
			fmt.Fprintf(w, `{"iid":8,"state":"opened","source_branch":"feat/x","target_branch":"main","source_project_id":7,"target_project_id":7,"sha":"%s","detailed_merge_status":"mergeable","head_pipeline":{"id":33,"sha":"%s","status":"%s"}}`, sha, sha, pipeline)
		case "GET /repository/branches/main":
			fmt.Fprintf(w, `{"name":"main","default":true,"commit":{"id":"%s"}}`, base)
		case "GET /repository/branches/feat%2Fx":
			fmt.Fprintf(w, `{"name":"feat/x","commit":{"id":"%s"}}`, sha)
		case "GET /repository/merge_base":
			fmt.Fprintf(w, `{"id":"%s"}`, base)
		case "GET /merge_requests/8/approval_state":
			fmt.Fprintf(w, `{"rules":[{"approvals_required":1,"approved":%t}]}`, approved)
		case "PUT /merge_requests/8/merge":
			var data fields
			if json.NewDecoder(r.Body).Decode(&data) != nil || data["sha"] != sha || data["should_remove_source_branch"] != false {
				t.Fatal("unsafe merge")
			}
			fmt.Fprintf(w, `{"iid":8,"state":"merged","sha":"%s","merge_commit_sha":"%s"}`, sha, sha)
		case "POST /merge_requests/8/notes":
			io.WriteString(w, `{"id":321}`)
		case "GET /jobs/3/trace":
			io.WriteString(w, "start sample-only glpat-0123456789test")
		case "GET /pipelines/33":
			fmt.Fprintf(w, `{"id":33,"status":"failed","sha":"%s"}`, sha)
		case "POST /pipelines/33/retry":
			io.WriteString(w, `{"id":33,"status":"running"}`)
		default:
			t.Error(r.Method, path)
			w.WriteHeader(404)
		}
		return w.Result()
	}))
	run := func(q ForgeRequest) ForgeResult {
		if !q.Valid() {
			t.Fatal("invalid fixture")
		}
		return p.forge(t.Context(), client, q)
	}
	q := ForgeRequest{Tool: "workspace_merge", Args: ForgeArgs{Action: "merge", Remote: "origin", Number: 8}}
	if run(q).OK {
		t.Fatal("missing approval")
	}
	approved = true
	if run(q).OK {
		t.Fatal("unsuccessful CI")
	}
	pipeline = "success"
	q.Expected = run(q).Revision
	if q.Expected == "" || writes != 0 {
		t.Fatal("missing preflight")
	}
	sha = strings.Repeat("c", 40)
	if run(q).OK || writes != 0 {
		t.Fatal("head changed")
	}
	sha = strings.Repeat("a", 40)
	if got := run(q); !got.OK || !strings.Contains(got.Text, `"merged":true`) || writes != 1 {
		t.Fatal(got)
	}
	q = ForgeRequest{Tool: "workspace_review", Args: ForgeArgs{Action: "comment", Remote: "origin", Number: 8, Body: "text\n /merge"}}
	if run(q).OK {
		t.Fatal("quick action")
	}
	q.Args.Body = "Review note"
	q.Expected = run(q).Revision
	if !run(q).OK || writes != 2 {
		t.Fatal("comment")
	}
	q = ForgeRequest{Tool: "workspace_ci", Args: ForgeArgs{Action: "logs", Remote: "origin", Job: 3}}
	if got := run(q); !got.OK || strings.Contains(got.Text, p.Token) || strings.Contains(got.Text, "glpat-") {
		t.Fatal("unsafe log")
	}
	q.Args = ForgeArgs{Action: "rerun", Remote: "origin", Run: 33}
	q.Expected = run(q).Revision
	if !run(q).OK || writes != 3 {
		t.Fatal("retry")
	}
	q = ForgeRequest{Tool: "workspace_branch", Args: ForgeArgs{Action: "delete", Remote: "origin", Branch: "main"}}
	if run(q).OK {
		t.Fatal("default branch")
	}
}
