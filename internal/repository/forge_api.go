package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type forgeClient struct {
	ctx        context.Context
	client     *http.Client
	root, auth string
	github     bool
	gitlab     bool
	project    string
}

func newForge(ctx context.Context, c *http.Client, p Probe) *forgeClient {
	f := &forgeClient{ctx: ctx, client: c, root: p.Origin + "/api/v1", auth: "token " + p.Token}
	if p.Origin == GitLab {
		f.gitlab = true
		f.auth = p.Token
		f.project = strings.TrimSuffix(p.Repository, ".git")
		f.root = GitLab + "/api/v4/projects/" + url.PathEscape(f.project)
		return f
	}
	if p.Origin == GitHub {
		f.github = true
		f.root = "https://api.github.com"
		f.auth = "Bearer " + p.Token
	}
	f.root += "/repos/" + strings.TrimSuffix(p.Repository, ".git")
	return f
}

type fields = map[string]any

var badAPI = errors.New("Provider response unavailable, too large or incomplete. Verify state before retrying.")

type statusError int

func (e statusError) Error() string {
	return fmt.Sprintf("Provider HTTP %d. Check repository, permissions, policy and current state.", e)
}

func (f *forgeClient) request(method, path string, data fields) ([]byte, error) {
	var body io.Reader
	if data != nil {
		b, _ := json.Marshal(data)
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(f.ctx, method, f.root+path, body)
	if e != nil {
		return nil, badAPI
	}
	if f.gitlab {
		req.Header.Set("PRIVATE-TOKEN", f.auth)
	} else {
		req.Header.Set("Authorization", f.auth)
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, e := f.client.Do(req)
	if e != nil {
		return nil, badAPI
	}
	defer res.Body.Close()
	// GitHub serves a short-lived log download. Never forward the API header.
	if f.github && res.StatusCode == 302 && strings.HasSuffix(path, "/logs") {
		u, err := res.Location()
		if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || !(strings.HasSuffix(u.Hostname(), ".blob.core.windows.net") || strings.HasSuffix(u.Hostname(), ".actions.githubusercontent.com")) {
			return nil, badAPI
		}
		get, err := http.NewRequestWithContext(f.ctx, "GET", u.String(), nil)
		if err != nil {
			return nil, badAPI
		}
		res, e = f.client.Do(get)
		if e != nil {
			return nil, badAPI
		}
		defer res.Body.Close()
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, statusError(res.StatusCode)
	}
	const limit = 4 << 20
	b, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if e != nil || len(b) > limit {
		return nil, badAPI
	}
	return b, nil
}
func (f *forgeClient) get(path string, out any) error {
	b, e := f.request("GET", path, nil)
	if e != nil {
		return e
	}
	if json.Unmarshal(b, out) != nil || string(b) == "null" {
		return badAPI
	}
	return nil
}
func output(data any, e error) ForgeResult {
	if e != nil {
		return refused(e.Error())
	}
	b, _ := json.Marshal(data)
	return ForgeResult{Text: string(b), OK: true}
}

type actor struct{ Login string }
type side struct {
	Ref, Label, SHA string
	Repo            struct {
		FullName string `json:"full_name"`
	}
}
type pull struct {
	Number             int64
	Title, Body, State string
	URL                string `json:"html_url"`
	Draft, Merged      bool
	Mergeable          *bool
	MergeState         string `json:"mergeable_state"`
	MergeBase          string `json:"merge_base"`
	Head, Base         side
	User               actor
}
type branchInfo struct {
	Name      string
	Commit    struct{ ID, SHA string }
	Protected bool
	Required  int      `json:"required_approvals"`
	CanMerge  *bool    `json:"user_can_merge"`
	Check     bool     `json:"enable_status_check"`
	Contexts  []string `json:"status_check_contexts"`
}

func (f *forgeClient) branch(name string) (branchInfo, error) {
	var b branchInfo
	if !validRef(name) {
		return b, badAPI
	}
	e := f.get("/branches/"+url.PathEscape(name), &b)
	if !f.github {
		b.Commit.SHA = b.Commit.ID
	}
	if e == nil && (b.Name != name || !shaPattern.MatchString(b.Commit.SHA)) {
		return b, badAPI
	}
	return b, e
}
func prPath(a ForgeArgs) string { return "/pulls/" + strconv.FormatInt(a.Number, 10) }
func (f *forgeClient) pr(a ForgeArgs) (pull, error) {
	var p pull
	e := f.get(prPath(a), &p)
	if !f.github {
		p.Head.Ref = p.Head.Label
	}
	if e == nil && (p.Number != a.Number || !shaPattern.MatchString(p.Head.SHA) || !shaPattern.MatchString(p.Base.SHA)) {
		return p, badAPI
	}
	return p, e
}

type runInfo struct {
	ID                       int64
	Status, Conclusion, Name string
	SHA                      string `json:"head_sha"`
	Attempt                  int    `json:"run_attempt"`
	URL                      string `json:"html_url"`
}

func runPath(a ForgeArgs) string { return "/actions/runs/" + strconv.FormatInt(a.Run, 10) }

func (f *forgeClient) read(q ForgeRequest) ForgeResult {
	if f.gitlab {
		return f.labRead(q)
	}
	a := q.Args
	path := prPath(a)
	switch q.Tool {
	case "workspace_merge":
		rev, e := f.revision(q)
		if e != nil {
			return refused(e.Error())
		}
		return output(fields{"ready": true, "target": rev}, nil)
	case "workspace_ci":
		switch a.Action {
		case "logs":
			b, e := f.request("GET", fmt.Sprintf("/actions/jobs/%d/logs", a.Job), nil)
			if e != nil {
				return refused(e.Error())
			}
			if len(b) > 15000 {
				b = append([]byte("[log tail]\n"), b[len(b)-15000:]...)
			}
			return ForgeResult{Text: string(b), OK: true}
		case "jobs":
			var list struct{ Jobs []runInfo }
			e := f.get(runPath(a)+"/jobs", &list)
			return output(list.Jobs, e)
		default:
			return f.ci(a)
		}
	case "workspace_pr":
		if a.Action == "list" {
			var ps []pull
			e := f.get("/pulls?state=open", &ps)
			for i := range ps {
				ps[i].Body = ""
			}
			return output(ps, e)
		}
		p, e := f.pr(a)
		return output(p, e)
	case "workspace_branch":
		if a.Action == "list" {
			var bs []branchInfo
			e := f.get("/branches", &bs)
			return output(bs, e)
		}
		b, e := f.branch(a.Branch)
		return output(b, e)
	case "workspace_review":
		switch a.Action {
		case "changes":
			if !f.github {
				b, e := f.request("GET", path+".diff", nil)
				if e != nil {
					return refused(e.Error())
				}
				return ForgeResult{Text: string(b), OK: true}
			}
			var files []struct {
				Filename, Status, Patch string
				Additions, Deletions    int
			}
			e := f.get(path+"/files?per_page=100", &files)
			return output(files, e)
		case "comments":
			var comments []struct {
				ID   int64
				Body string
				User actor
			}
			e := f.get(fmt.Sprintf("/issues/%d/comments", a.Number), &comments)
			return output(comments, e)
		case "reviews":
			var reviews []review
			e := f.get(path+"/reviews", &reviews)
			return output(reviews, e)
		}
	}
	return refused("Unsupported action.")
}

func (f *forgeClient) revision(q ForgeRequest) (string, error) {
	if f.gitlab {
		return f.labRevision(q)
	}
	a := q.Args
	switch q.Tool {
	case "workspace_ci":
		var run runInfo
		if e := f.get(runPath(a), &run); e != nil {
			return "", e
		}
		if run.ID != a.Run || !shaPattern.MatchString(run.SHA) {
			return "", badAPI
		}
		return fmt.Sprintf("run %d attempt %d %s", a.Run, run.Attempt, run.SHA), nil
	case "workspace_branch":
		name := a.Base
		if a.Action == "delete" {
			name = a.Branch
			var repo struct {
				Default string `json:"default_branch"`
			}
			if e := f.get("", &repo); e != nil {
				return "", e
			}
			if repo.Default == "" || name == repo.Default || name == "main" || name == "master" {
				return "", errors.New("Default or primary branch deletion is forbidden.")
			}
		}
		b, e := f.branch(name)
		if e != nil {
			return "", e
		}
		if a.Action == "delete" && b.Protected {
			return "", errors.New("Protected branch deletion is forbidden.")
		}
		return name + " " + b.Commit.SHA, nil
	case "workspace_pr":
		if a.Action == "create" {
			head, e := f.branch(a.Branch)
			if e != nil {
				return "", e
			}
			base, e := f.branch(a.Base)
			if e != nil {
				return "", e
			}
			return a.Branch + " " + head.Commit.SHA + " -> " + a.Base + " " + base.Commit.SHA, nil
		}
	}
	p, e := f.pr(a)
	if e != nil {
		return "", e
	}
	if p.State != "open" || p.Merged {
		return "", errors.New("An open PR is required.")
	}
	if !validRef(p.Head.Ref) || !validRef(p.Base.Ref) {
		return "", badAPI
	}
	if q.Tool == "workspace_merge" {
		if e = f.ready(p); e != nil {
			return "", e
		}
	}
	return p.Head.Ref + " " + p.Head.SHA + " -> " + p.Base.Ref + " " + p.Base.SHA, nil
}

func (f *forgeClient) write(q ForgeRequest) ForgeResult {
	if f.gitlab {
		return f.labWrite(q)
	}
	a := q.Args
	method, path, data := "POST", prPath(a), fields{}
	sha := strings.Fields(q.Expected)[1]
	switch q.Tool {
	case "workspace_ci":
		path = runPath(a) + "/rerun"
	case "workspace_branch":
		path = "/branches"
		if a.Action == "delete" {
			method = "DELETE"
			path += "/" + url.PathEscape(a.Branch)
			data = nil
			if f.github {
				path = "/git/refs/heads/" + a.Branch
			}
		} else if f.github {
			path = "/git/refs"
			data = fields{"ref": "refs/heads/" + a.Branch, "sha": sha}
		} else {
			data = fields{"old_ref_name": sha, "new_branch_name": a.Branch}
		}
	case "workspace_pr":
		switch a.Action {
		case "create":
			path = "/pulls"
			data = fields{"base": a.Base, "head": a.Branch, "title": a.Title, "body": a.Body}
		case "update":
			method = "PATCH"
			if a.Title != "" {
				data["title"] = a.Title
			}
			if a.Body != "" {
				data["body"] = a.Body
			}
		case "close":
			method = "PATCH"
			data["state"] = "closed"
		}
	case "workspace_review":
		data["body"] = a.Body
		if a.Action == "comment" {
			path = fmt.Sprintf("/issues/%d/comments", a.Number)
		} else {
			path += "/reviews"
			data["commit_id"] = sha
			data["event"] = map[string]string{"review": "COMMENT", "approve": "APPROVE", "request_changes": "REQUEST_CHANGES"}[a.Action]
			if !f.github && a.Action == "approve" {
				data["event"] = "APPROVED"
			}
		}
	case "workspace_merge":
		path += "/merge"
		data = fields{"Do": "merge", "head_commit_id": sha, "delete_branch_after_merge": false}
		if f.github {
			method = "PUT"
			data = fields{"merge_method": "merge", "sha": sha}
		}
	default:
		return refused("Unsupported action.")
	}
	b, e := f.request(method, path, data)
	if e != nil {
		return refused(e.Error())
	}
	var result struct {
		Number int64  `json:"number,omitempty"`
		ID     int64  `json:"id,omitempty"`
		SHA    string `json:"sha,omitempty"`
		Merged bool   `json:"merged,omitempty"`
		URL    string `json:"html_url,omitempty"`
	}
	if len(b) > 0 {
		_ = json.Unmarshal(b, &result)
	}
	if q.Tool == "workspace_merge" {
		result.Number = a.Number
		if !f.github {
			// A successful Gitea merge can have an empty body. Only retry
			// the read manually, never the mutation.
			var receipt struct {
				Number int64
				Merged bool
				SHA    string `json:"merge_commit_sha"`
				URL    string `json:"html_url"`
			}
			if err := f.get(prPath(a), &receipt); err != nil || receipt.Number != a.Number || !receipt.Merged {
				return unverifiedMerge(a.Number)
			}
			result.Merged, result.SHA, result.URL = true, receipt.SHA, receipt.URL
		}
		if !result.Merged {
			return unverifiedMerge(a.Number)
		}
	}
	return output(fields{"accepted": a.Action, "result": result}, nil)
}

func unverifiedMerge(number int64) ForgeResult {
	return refused(fmt.Sprintf("Merge request accepted but result unverified. Inspect PR %d. Do not retry the merge.", number))
}
