package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

// ForgeArgs is the complete public argument surface. The server supplies
// the account, origin, repository, tool name and approved revision separately.
type ForgeArgs struct {
	Action, Remote, Branch, Base, Title, Body, SHA string
	Number, Job, Run                               int64
}

var ForgeActions = map[string][]string{
	"workspace_pr":     {"list", "get", "create", "update", "close"},
	"workspace_review": {"changes", "comments", "reviews", "comment", "review", "request_changes", "approve"},
	"workspace_ci":     {"status", "wait", "jobs", "logs", "rerun"},
	"workspace_merge":  {"check", "merge"},
	"workspace_branch": {"list", "get", "create", "delete"},
}

type ForgeRequest struct {
	Tool     string
	Args     ForgeArgs
	Expected string
}
type ForgeResult struct {
	Text     string
	OK       bool
	Revision string
}

func refused(reason string) ForgeResult { return ForgeResult{Text: reason} }

var unavailableAPI = refused("Repository API unavailable. Check access, relay version and target before retrying.")
var shaPattern = regexp.MustCompile("^[0-9a-f]{40}$")

func validRef(s string) bool {
	if len(s) > 220 || strings.Contains(s, "..") {
		return false
	}
	for _, part := range strings.Split(s, "/") {
		if !ValidName(part) || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}

func (q ForgeRequest) Valid() bool {
	a := q.Args
	if len(a.Body)+len(a.Title) > 12000 || !slices.Contains(ForgeActions[q.Tool], a.Action) || !ValidName(a.Remote) || len(a.Title) > 240 || strings.ContainsAny(a.Title, "\r\n\x00") || strings.ContainsRune(a.Body, 0) {
		return false
	}
	if a.Branch != "" && !validRef(a.Branch) || a.Base != "" && !validRef(a.Base) || a.SHA != "" && !shaPattern.MatchString(a.SHA) {
		return false
	}
	switch q.Tool {
	case "workspace_branch":
		return a.Action == "list" || a.Branch != "" && (a.Action != "create" || a.Base != "" && a.Base != a.Branch)
	case "workspace_pr":
		switch a.Action {
		case "list":
			return true
		case "create":
			return a.Base != "" && a.Branch != "" && a.Base != a.Branch && strings.TrimSpace(a.Title) != ""
		case "update":
			return a.Number > 0 && (a.Title != "" || a.Body != "")
		}
	case "workspace_ci":
		switch a.Action {
		case "logs":
			return a.Job > 0
		case "jobs", "rerun":
			return a.Run > 0
		default:
			return (a.Number > 0) != (a.SHA != "")
		}
	case "workspace_review":
		if slices.Contains([]string{"comment", "review", "request_changes"}, a.Action) && strings.TrimSpace(a.Body) == "" {
			return false
		}
	}
	return a.Number > 0
}

// Policy keys also define which operations can ever skip the owner prompt.
func (q ForgeRequest) Policy() string {
	switch q.Args.Action {
	case "create", "update", "close":
		if q.Tool == "workspace_pr" {
			return "pulls"
		}
		return "always"
	case "comment", "review":
		return "comments"
	case "rerun":
		return "reruns"
	case "approve", "request_changes", "merge", "delete":
		return "always"
	}
	return ""
}

func (cfg Config) Forge(ctx context.Context, p Probe, q ForgeRequest) ForgeResult {
	if cfg.Check() != nil || p.Origin == "" || (p.Origin != GitHub && p.Origin != GitLab && p.Origin != cfg.Gitea) || !p.ValidRepository() || p.Token == "" || ValidateCredentials(p.Origin, p.Username, p.Token) != nil || !q.Valid() {
		return refused("Invalid repository operation. Check the tool parameters.")
	}
	ctx, cancel := context.WithTimeout(ctx, 85*time.Second)
	defer cancel()
	if cfg.Socket != "" {
		c, e := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "unix", cfg.Socket)
		if e != nil {
			return unavailableAPI
		}
		defer c.Close()
		deadline, _ := ctx.Deadline()
		c.SetDeadline(deadline)
		if json.NewEncoder(c).Encode(workerRequest{Probe: &p, Forge: &q, Gitea: cfg.Gitea}) != nil {
			return unavailableAPI
		}
		return readForge(c, p)
	}
	if q.Tool == "workspace_merge" && q.Args.Action == "merge" && q.Expected != "" {
		if !cfg.fetchMerge(ctx, p, q.Expected) {
			return refused("Fresh fetch failed or the reviewed head no longer contains the current base. Sync and recheck.")
		}
	}
	if p.Origin == cfg.Gitea && cfg.Relay != "" {
		t := cfg.relayTransport()
		if t == nil {
			return unavailableAPI
		}
		defer t.CloseIdleConnections()
		b, _ := json.Marshal(q)
		req, e := http.NewRequestWithContext(ctx, "POST", cfg.Relay+"/agentgate/forge", bytes.NewReader(b))
		if e != nil {
			return unavailableAPI
		}
		req.SetBasicAuth(p.Username, p.Token)
		req.Header.Set("X-AgentGate-Origin", p.Origin)
		req.Header.Set("X-AgentGate-Repository", p.Repository)
		client := clientForCheck(t)
		client.Timeout = 80 * time.Second
		res, e := client.Do(req)
		if e != nil {
			return unavailableAPI
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return unavailableAPI
		}
		return readForge(res.Body, p)
	}
	return p.forge(ctx, clientForCheck(http.DefaultTransport), q)
}

func readForge(r io.Reader, p Probe) ForgeResult {
	var result ForgeResult
	if json.NewDecoder(io.LimitReader(r, 128<<10)).Decode(&result) != nil {
		return unavailableAPI
	}
	return p.cleanResult(result)
}

func RelayForge(ctx context.Context, origin string, r *http.Request, allowPush bool) (ForgeResult, bool) {
	user, token, ok := r.BasicAuth()
	p := Probe{origin, r.Header.Get("X-AgentGate-Repository"), user, token}
	var q ForgeRequest
	d := json.NewDecoder(io.LimitReader(r.Body, 32768))
	d.DisallowUnknownFields()
	if !ok || token == "" || origin == GitHub || origin == GitLab || r.Header.Get("X-AgentGate-Origin") != origin || ValidateCredentials(origin, user, token) != nil || !p.ValidRepository() || d.Decode(&q) != nil || d.Decode(new(any)) != io.EOF || !q.Valid() {
		return unavailableAPI, false
	}
	if !allowPush && q.Policy() != "" {
		return refused("Writes blocked by the Gitea relay."), true
	}
	return p.forge(ctx, clientForCheck(http.DefaultTransport), q), true
}

func (p Probe) cleanResult(r ForgeResult) ForgeResult {
	r.Text = strings.ReplaceAll(r.Text, p.Token, "[redacted]")
	if p.Origin == GitLab {
		r.Text = gitlabSecret.ReplaceAllString(r.Text, "[redacted]")
	}
	if strings.Contains(r.Revision, p.Token) {
		return unavailableAPI
	}
	if len(r.Text) > 16000 {
		r.Text = r.Text[:16000] + "\n[truncated]"
	}
	return r
}

func (p Probe) forge(ctx context.Context, client *http.Client, q ForgeRequest) ForgeResult {
	f := newForge(ctx, client, p)
	if q.Policy() == "" {
		return p.cleanResult(f.read(q))
	}
	rev, err := f.revision(q)
	if err != nil {
		return refused(err.Error())
	}
	if q.Expected == "" {
		return p.cleanResult(ForgeResult{Text: fmt.Sprintf("Target: %s", rev), Revision: rev, OK: true})
	}
	if rev == "" || q.Expected != rev {
		return refused("Target changed. Review the new revision first.")
	}
	return p.cleanResult(f.write(q))
}
