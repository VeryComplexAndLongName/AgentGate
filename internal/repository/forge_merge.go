package repository

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Fetch into an isolated repository. Never update the user's checkout or
// execute hooks from it while validating a proposed remote merge.
func (cfg Config) fetchMerge(ctx context.Context, p Probe, expected string) bool {
	v := strings.Fields(expected)
	if len(v) != 5 || v[2] != "->" || !validRef(v[0]) || !validRef(v[3]) || !shaPattern.MatchString(v[1]) || !shaPattern.MatchString(v[4]) {
		return false
	}
	dir, e := os.MkdirTemp("", "agentgate-fetch-")
	if e != nil {
		return false
	}
	defer os.RemoveAll(dir)
	r := Request{Source: p.Origin + "/" + strings.TrimSuffix(p.Repository, ".git") + ".git", Username: p.Username, Token: p.Token}
	args, env, _, closeTransport, e := cfg.transport(ctx, r, false)
	if e != nil {
		return false
	}
	defer closeTransport()
	git := func(want string, params ...string) bool {
		cmd := exec.CommandContext(ctx, "git", append(args, params...)...)
		cmd.Env = env
		cmd.Dir = dir
		cmd.WaitDelay = 2 * time.Second
		out, err := cmd.Output()
		return err == nil && strings.TrimSpace(string(out)) == want
	}
	return git("", "init", "--bare", "--quiet", "--template=") &&
		git("", "fetch", "--quiet", "--no-tags", "--no-recurse-submodules", "--", r.Source, "refs/heads/"+v[0]+":refs/heads/topic", "refs/heads/"+v[3]+":refs/heads/target") &&
		git(v[1], "rev-parse", "refs/heads/topic") && git(v[4], "rev-parse", "refs/heads/target") && git("", "merge-base", "--is-ancestor", v[4], v[1])
}

type check struct{ Name, Context, State, Status, Conclusion string }
type report struct {
	SHA, State       string
	Statuses, Checks []check
	Runs             []runInfo
}

func (f *forgeClient) status(sha string) (report, error) {
	var s struct {
		SHA, State string
		Total      int `json:"total_count"`
		Statuses   []check
	}
	var runs struct {
		Runs  []runInfo `json:"workflow_runs"`
		Total int       `json:"total_count"`
	}
	var checks struct {
		Checks []check `json:"check_runs"`
		Total  int     `json:"total_count"`
	}
	if !shaPattern.MatchString(sha) {
		return report{}, badAPI
	}
	prefix := "/commits/" + sha
	if e := f.get(prefix+"/status?per_page=100&limit=100", &s); e != nil {
		return report{}, e
	}
	if e := f.get("/actions/runs?head_sha="+sha+"&per_page=100&limit=100", &runs); e != nil {
		return report{}, e
	}
	if f.github {
		if e := f.get(prefix+"/check-runs?per_page=100", &checks); e != nil {
			return report{}, e
		}
	}
	if s.SHA != sha || s.Total > len(s.Statuses) || runs.Total > len(runs.Runs) || checks.Total > len(checks.Checks) {
		return report{}, badAPI
	}
	r := report{sha, "none", s.Statuses, checks.Checks, runs.Runs}
	apply := func(state string) {
		switch state {
		case "success":
			if r.State == "none" {
				r.State = "success"
			}
		case "pending", "queued", "waiting", "in_progress", "requested", "running", "":
			if r.State != "failure" {
				r.State = "pending"
			}
		default:
			r.State = "failure"
		}
	}
	if len(s.Statuses) > 0 && s.State != "success" {
		apply(s.State)
	}
	for _, v := range s.Statuses {
		if v.State != "" {
			apply(v.State)
		} else {
			apply(v.Status)
		}
	}
	for _, v := range checks.Checks {
		if v.Status == "completed" {
			apply(v.Conclusion)
		} else {
			apply("pending")
		}
	}
	for _, v := range runs.Runs {
		if v.SHA != sha {
			return report{}, badAPI
		}
		if v.Status == "completed" {
			apply(v.Conclusion)
		} else {
			apply("pending")
		}
	}
	return r, nil
}
func (f *forgeClient) ci(a ForgeArgs) ForgeResult {
	sha := a.SHA
	if a.Number > 0 {
		p, e := f.pr(a)
		if e != nil {
			return refused(e.Error())
		}
		sha = p.Head.SHA
	}
	until := time.Now().Add(35 * time.Second)
	for {
		r, e := f.status(sha)
		if e != nil || a.Action != "wait" || time.Now().After(until) || r.State != "pending" && r.State != "none" {
			return output(r, e)
		}
		select {
		case <-f.ctx.Done():
			return unavailableAPI
		case <-time.After(4 * time.Second):
		}
	}
}

type review struct {
	User                       actor
	State, Body                string
	Commit                     string `json:"commit_id"`
	Stale, Dismissed, Official bool
}

func (f *forgeClient) ready(p pull) error {
	if p.Draft || p.Mergeable == nil || !*p.Mergeable || p.Head.Repo.FullName == "" || p.Head.Repo.FullName != p.Base.Repo.FullName {
		return errors.New("Require a non-draft, mergeable PR within this repository. Resolve conflicts or wait for provider checks.")
	}
	base, e := f.branch(p.Base.Ref)
	if e != nil {
		return e
	}
	head, e := f.branch(p.Head.Ref)
	if e != nil {
		return e
	}
	if head.Commit.SHA != p.Head.SHA || base.Commit.SHA != p.Base.SHA || (!f.github && p.MergeBase != p.Base.SHA) {
		return errors.New("Head or base moved. Sync with the target branch and recheck.")
	}
	if f.github {
		if p.MergeState != "clean" {
			return errors.New("GitHub does not report a clean, current, unblocked merge.")
		}
		var comparison struct{ Status string }
		if e = f.get("/compare/"+p.Base.SHA+"..."+p.Head.SHA, &comparison); e != nil {
			return e
		}
		if comparison.Status != "ahead" {
			return errors.New("Update the PR from the target branch.")
		}
		if base.Protected {
			var protection struct {
				Reviews struct {
					Required int `json:"required_approving_review_count"`
				} `json:"required_pull_request_reviews"`
				Status struct{ Contexts []string } `json:"required_status_checks"`
			}
			if e = f.get("/branches/"+url.PathEscape(base.Name)+"/protection", &protection); e != nil {
				return errors.New("Cannot verify GitHub branch protection.")
			}
			base.Required = protection.Reviews.Required
			base.Contexts = protection.Status.Contexts
		}
	} else if base.CanMerge == nil || !*base.CanMerge {
		return errors.New("Gitea merge permission unavailable.")
	}
	var reviews []review
	if e = f.get(fmt.Sprintf("/pulls/%d/reviews?per_page=100&limit=100", p.Number), &reviews); e != nil {
		return e
	}
	if reviews == nil || len(reviews) >= 100 {
		return badAPI
	}
	decisions := map[string]bool{}
	for _, v := range reviews {
		if v.User.Login == "" || v.User.Login == p.User.Login {
			continue
		}
		switch v.State {
		case "CHANGES_REQUESTED", "REQUEST_CHANGES":
			if !v.Dismissed {
				decisions[v.User.Login] = false
			}
		case "APPROVED":
			if !v.Stale && !v.Dismissed && v.Commit == p.Head.SHA && (f.github || v.Official) {
				decisions[v.User.Login] = true
			}
		}
	}
	for _, ok := range decisions {
		if !ok {
			return errors.New("A reviewer requested changes.")
		}
	}
	if len(decisions) < base.Required {
		return errors.New("Required reviews missing on this revision.")
	}
	r, e := f.status(p.Head.SHA)
	if e != nil {
		return e
	}
	if r.State != "success" {
		return errors.New("Successful CI required on the exact head. State: " + r.State)
	}
	passed := map[string]bool{}
	for _, c := range r.Statuses {
		passed[c.Context] = true
	}
	for _, c := range r.Checks {
		passed[c.Name] = true
	}
	for _, name := range base.Contexts {
		if !passed[name] {
			return errors.New("Missing required CI context.")
		}
	}
	// Re-read both refs and mergeability immediately before submission.
	fresh, e := f.pr(ForgeArgs{Number: p.Number})
	if e != nil {
		return e
	}
	if fresh.State != "open" || fresh.Draft || fresh.Merged || fresh.Head != p.Head || fresh.Base != p.Base || fresh.Mergeable == nil || !*fresh.Mergeable || fresh.MergeState != p.MergeState || fresh.MergeBase != p.MergeBase {
		return errors.New("PR changed during verification.")
	}
	return nil
}
