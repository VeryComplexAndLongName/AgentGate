package catalog

import (
	"context"
	"encoding/json"
	"strings"

	chatagent "github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

type forgePolicy struct {
	Pulls    bool `json:"pulls"`
	Comments bool `json:"comments"`
	Reruns   bool `json:"reruns"`
}

func (p forgePolicy) allows(group string) bool {
	return group == "pulls" && p.Pulls || group == "comments" && p.Comments || group == "reruns" && p.Reruns
}

type target struct {
	cfg    repository.Config
	probe  repository.Probe
	policy forgePolicy
	url    string
}

func (s *chats) forgeTarget(folder, remote string) (target, bool) {
	if !s.valid(folder) {
		return target{}, false
	}
	cfg := s.accounts.gitConfig()
	state := cfg.Run(repository.Operation{Action: "status", Directory: folder})
	if state.Error != "" || state.Head == "" {
		return target{}, false
	}
	for _, v := range state.Remotes {
		if v.Name != remote {
			continue
		}
		r := repository.Request{Source: v.URL}
		if cfg.Normalize(&r) != nil {
			return target{}, false
		}
		a := gitAccount{Provider: "gitea", Origin: cfg.Gitea}
		if strings.HasPrefix(r.Source, repository.GitHub+"/") {
			a = gitAccount{Provider: "github", Origin: repository.GitHub}
		}
		a, secret, e := s.accounts.read(a)
		if e != nil || !a.Saved || !a.Automatic || a.Unavailable || secret.Token == "" {
			return target{}, false
		}
		p := repository.Probe{Origin: a.Origin, Repository: strings.TrimPrefix(r.Source, a.Origin+"/"), Username: secret.Username, Token: secret.Token}
		return target{cfg, p, a.Policy, r.Source}, true
	}
	return target{}, false
}

func (s *chats) agentForge(ctx context.Context, run *active, r chatagent.Request, q repository.ForgeRequest) (string, bool) {
	if !q.Valid() || q.Expected != "" || ctx.Err() != nil {
		return "Invalid or expired request.", false
	}
	t, ok := s.forgeTarget(r.Folder, q.Args.Remote)
	if !ok {
		return "Check workspace remote and enable automatic use of the matching saved account.", false
	}
	args, _ := json.MarshalIndent(q.Args, "", "  ")
	detail := q.Tool + " " + q.Args.Action + "\n" + t.url + "\n" + string(args)
	if r.Event("git", detail) != nil || ctx.Err() != nil {
		return "Cancelled.", false
	}
	finish := func(result repository.ForgeResult) (string, bool) {
		status := "failed"
		if result.OK {
			status = "completed"
		}
		_ = r.Event("output", status+"\n"+result.Text)
		return result.Text, result.OK
	}
	res := t.cfg.Forge(ctx, t.probe, q)
	if !res.OK || q.Policy() == "" {
		return finish(res)
	}
	if res.Revision == "" {
		return finish(repository.ForgeResult{Text: "Missing revision. Update the worker and relay."})
	}
	detail += "\n" + res.Text
	if strings.HasPrefix(t.url, "http://") {
		detail += "\nThe last connection to Gitea uses unencrypted HTTP."
	}
	if !t.policy.allows(q.Policy()) && !s.confirmGit(ctx, run, detail) {
		return finish(repository.ForgeResult{Text: "Denied or expired. Do not retry."})
	}
	fresh, ok := s.forgeTarget(r.Folder, q.Args.Remote)
	if !ok || fresh != t || ctx.Err() != nil {
		return finish(repository.ForgeResult{Text: "Workspace, credential or permissions changed."})
	}
	q.Expected = res.Revision
	return finish(t.cfg.Forge(ctx, t.probe, q))
}
