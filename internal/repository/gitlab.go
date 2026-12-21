package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var gitlabSecret = regexp.MustCompile(`glpat-[a-zA-Z0-9._-]{12,}`)

func (p Probe) gitlabAccess(ctx context.Context, c *http.Client) Access {
	a := unknown
	client := forgeClient{ctx: ctx, client: c, root: GitLab + "/api/v4", gitlab: true, auth: p.Token}
	var identity struct{ Username string }
	switch e := client.get("/user", &identity); e {
	case nil:
		if identity.Username != "" {
			a.Token = "valid"
		}
	case statusError(401):
		a.Token = "invalid"
		return a
	}
	if p.Repository == "" {
		return a
	}
	a.Read = p.discover(ctx, c, "git-upload-pack")
	a.Write = p.discover(ctx, c, "git-receive-pack")
	if a.Token != "valid" {
		return a
	}
	var token struct{ Scopes []string }
	_ = client.get("/personal_access_tokens/self", &token)
	f := newForge(ctx, c, p)
	type membership struct {
		Level int `json:"access_level"`
	}
	var project struct {
		Permissions struct {
			Project membership `json:"project_access"`
			Group   membership `json:"group_access"`
		}
	}
	_ = f.get("", &project)
	role := max(project.Permissions.Project.Level, project.Permissions.Group.Level)
	probe := func(path string, level int) Permission {
		v := Permission{"unknown", "unknown"}
		var list []json.RawMessage
		switch e := f.get(path+"?per_page=1", &list); e {
		case nil:
			v.Read = "allowed"
		case statusError(401), statusError(403), statusError(404):
			v.Read = "denied"
		}
		if len(token.Scopes) > 0 && !slices.Contains(token.Scopes, "api") {
			v.Write = "denied"
		} else if role >= level && v.Read == "allowed" && slices.Contains(token.Scopes, "api") {
			v.Write = "allowed"
		}
		return v
	}
	pulls := probe("/merge_requests", 30)
	comments := probe("/merge_requests", 20)
	actions := probe("/pipelines", 30)
	branches := probe("/repository/branches", 30)
	a.Groups = &Permissions{pulls, comments, actions, branches, pulls}
	return a
}

type labBranch struct {
	Name               string
	Protected, Default bool
	Commit             struct{ ID string }
}
type labPipeline struct {
	ID               int64
	Status, SHA, Ref string
	URL              string `json:"web_url"`
}
type labMR struct {
	IID                            int64
	Title, Description, State, SHA string
	URL                            string `json:"web_url"`
	Source                         string `json:"source_branch"`
	Target                         string `json:"target_branch"`
	SourceID                       int64  `json:"source_project_id"`
	TargetID                       int64  `json:"target_project_id"`
	Draft                          bool
	Conflicts                      bool         `json:"has_conflicts"`
	Status                         string       `json:"detailed_merge_status"`
	Pipeline                       *labPipeline `json:"head_pipeline"`
	MergeSHA                       string       `json:"merge_commit_sha"`
	SquashSHA                      string       `json:"squash_commit_sha"`
}

func labPath(a ForgeArgs) string { return "/merge_requests/" + strconv.FormatInt(a.Number, 10) }
func labRun(a ForgeArgs) string  { return "/pipelines/" + strconv.FormatInt(a.Run, 10) }
func (f *forgeClient) labMR(a ForgeArgs) (labMR, error) {
	var mr labMR
	err := f.get(labPath(a), &mr)
	if err == nil && (mr.IID != a.Number || !shaPattern.MatchString(mr.SHA)) {
		err = badAPI
	}
	return mr, err
}
func (f *forgeClient) labBranch(name string) (labBranch, error) {
	var branch labBranch
	if !validRef(name) {
		return branch, badAPI
	}
	err := f.get("/repository/branches/"+url.PathEscape(name), &branch)
	if err == nil && (branch.Name != name || !shaPattern.MatchString(branch.Commit.ID)) {
		err = badAPI
	}
	return branch, err
}
func (f *forgeClient) labRead(q ForgeRequest) ForgeResult {
	a := q.Args
	path := labPath(a)
	switch q.Tool {
	case "workspace_pr":
		if a.Action == "list" {
			var list []labMR
			err := f.get("/merge_requests?state=opened&per_page=50", &list)
			for i := range list {
				list[i].Description = ""
			}
			return output(list, err)
		}
		return output(f.labMR(a))
	case "workspace_branch":
		if a.Action == "get" {
			return output(f.labBranch(a.Branch))
		}
		var list []labBranch
		err := f.get("/repository/branches?per_page=100", &list)
		return output(list, err)
	case "workspace_review":
		switch a.Action {
		case "changes":
			var diffs []struct {
				Old       string `json:"old_path"`
				New       string `json:"new_path"`
				Diff      string
				Collapsed bool
				TooLarge  bool `json:"too_large"`
			}
			err := f.get(path+"/diffs?per_page=100", &diffs)
			return output(diffs, err)
		case "comments":
			var notes []struct {
				ID     int64
				Body   string
				Author struct{ Username string }
				System bool
			}
			err := f.get(path+"/notes?per_page=100", &notes)
			return output(notes, err)
		case "reviews":
			var reviews []struct {
				User  struct{ Username string }
				State string
			}
			err := f.get(path+"/reviewers", &reviews)
			return output(reviews, err)
		}
	case "workspace_merge":
		rev, err := f.labRevision(q)
		return output(fields{"ready": err == nil, "target": rev}, err)
	case "workspace_ci":
		switch a.Action {
		case "jobs":
			var jobs []struct {
				ID                  int64
				Name, Status, Stage string
				URL                 string `json:"web_url"`
			}
			err := f.get(labRun(a)+"/jobs?per_page=100", &jobs)
			return output(jobs, err)
		case "logs":
			b, e := f.request("GET", fmt.Sprintf("/jobs/%d/trace", a.Job), nil)
			if e != nil {
				return refused(e.Error())
			}
			if len(b) > 15000 {
				b = append([]byte("[log tail]\n"), b[len(b)-15000:]...)
			}
			return ForgeResult{Text: string(b), OK: true}
		default:
			return f.labCI(a)
		}
	}
	return refused("Unsupported GitLab action.")
}

func (f *forgeClient) labCI(a ForgeArgs) ForgeResult {
	until := time.Now().Add(35 * time.Second)
	sha := a.SHA
	for {
		var runs []labPipeline
		if a.Number > 0 {
			mr, e := f.labMR(a)
			if e != nil {
				return refused(e.Error())
			}
			if sha != "" && mr.SHA != sha {
				return refused("Merge request head moved. Check CI again.")
			}
			sha = mr.SHA
			if mr.Pipeline != nil && mr.Pipeline.SHA == sha {
				runs = append(runs, *mr.Pipeline)
			}
		}
		if len(runs) == 0 {
			if e := f.get("/pipelines?sha="+sha+"&order_by=id&sort=desc&per_page=20", &runs); e != nil {
				return refused(e.Error())
			}
		}
		state := "none"
		if len(runs) > 0 {
			if runs[0].SHA != sha || runs[0].ID <= 0 {
				return unavailableAPI
			}
			state = runs[0].Status
		}
		if a.Action != "wait" || time.Now().After(until) || slices.Contains([]string{"success", "failed", "canceled", "skipped", "manual"}, state) {
			return output(fields{"sha": sha, "state": state, "pipelines": runs}, nil)
		}
		select {
		case <-f.ctx.Done():
			return unavailableAPI
		case <-time.After(4 * time.Second):
		}
	}
}

func (f *forgeClient) labRevision(q ForgeRequest) (string, error) {
	a := q.Args
	// GitLab executes slash commands in descriptions and notes, including
	// privileged actions which must go through separate confirmation.
	for _, line := range strings.Split(strings.ReplaceAll(a.Body, "\r", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "/") {
			return "", errors.New("GitLab quick actions are not permitted in submitted text.")
		}
	}
	switch q.Tool {
	case "workspace_ci":
		var run labPipeline
		if e := f.get(labRun(a), &run); e != nil {
			return "", e
		}
		if run.ID != a.Run || !shaPattern.MatchString(run.SHA) {
			return "", badAPI
		}
		return fmt.Sprintf("pipeline %d %s %s", a.Run, run.Status, run.SHA), nil
	case "workspace_branch":
		name := a.Base
		if a.Action == "delete" {
			name = a.Branch
		}
		branch, e := f.labBranch(name)
		if e != nil {
			return "", e
		}
		if a.Action == "delete" && (branch.Default || branch.Protected || name == "main" || name == "master") {
			return "", errors.New("Cannot delete the default or a protected branch.")
		}
		return name + " " + branch.Commit.ID, nil
	case "workspace_pr":
		if a.Action == "create" {
			head, e := f.labBranch(a.Branch)
			if e != nil {
				return "", e
			}
			base, e := f.labBranch(a.Base)
			if e != nil {
				return "", e
			}
			return a.Branch + " " + head.Commit.ID + " -> " + a.Base + " " + base.Commit.ID, nil
		}
	}
	mr, e := f.labMR(a)
	if e != nil {
		return "", e
	}
	if mr.State != "opened" || !validRef(mr.Source) || !validRef(mr.Target) {
		return "", errors.New("An open MR with valid branch names is required.")
	}
	base, e := f.labBranch(mr.Target)
	if e != nil {
		return "", e
	}
	if q.Tool == "workspace_merge" {
		if e = f.labReady(mr, base); e != nil {
			return "", e
		}
	}
	return mr.Source + " " + mr.SHA + " -> " + mr.Target + " " + base.Commit.ID, nil
}
func (f *forgeClient) labReady(mr labMR, base labBranch) error {
	if mr.Draft || mr.Conflicts || mr.Status != "mergeable" || mr.SourceID == 0 || mr.SourceID != mr.TargetID {
		return errors.New("Require a non-draft mergeable MR within this project. Check conflicts, approvals and GitLab policies.")
	}
	head, e := f.labBranch(mr.Source)
	if e != nil {
		return e
	}
	var ancestor struct{ ID string }
	if e = f.get("/repository/merge_base?refs[]="+base.Commit.ID+"&refs[]="+mr.SHA, &ancestor); e != nil {
		return e
	}
	if head.Commit.ID != mr.SHA || ancestor.ID != base.Commit.ID {
		return errors.New("Source or target moved. Sync and recheck.")
	}
	path := labPath(ForgeArgs{Number: mr.IID})
	var approval struct {
		Rules []struct {
			Required int `json:"approvals_required"`
			Approved bool
		}
	}
	if e = f.get(path+"/approval_state", &approval); e != nil || approval.Rules == nil {
		return errors.New("Cannot verify GitLab approval requirements.")
	}
	for _, rule := range approval.Rules {
		if rule.Required > 0 && !rule.Approved {
			return errors.New("Missing required GitLab approvals.")
		}
	}
	if mr.Pipeline == nil || mr.Pipeline.ID <= 0 || mr.Pipeline.SHA != mr.SHA || mr.Pipeline.Status != "success" {
		return errors.New("A successful GitLab pipeline on this exact head is required.")
	}
	fresh, e := f.labMR(ForgeArgs{Number: mr.IID})
	if e != nil || fresh.SHA != mr.SHA || fresh.Source != mr.Source || fresh.Target != mr.Target || fresh.Status != "mergeable" || fresh.State != "opened" || fresh.Conflicts || fresh.Draft || fresh.Pipeline == nil || *fresh.Pipeline != *mr.Pipeline {
		return errors.New("MR changed during verification.")
	}
	current, e := f.labBranch(mr.Target)
	if e != nil || current.Commit.ID != base.Commit.ID {
		return errors.New("Target branch changed during verification.")
	}
	return nil
}
