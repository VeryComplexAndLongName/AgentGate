package catalog

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	chatagent "github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

func (s *chats) fileDiff(folder, path string) string {
	if filepath.IsAbs(path) {
		path, _ = filepath.Rel(folder, path)
	}
	if !filepath.IsLocal(path) || !s.valid(folder) {
		return ""
	}
	cfg := s.accounts.gitConfig()
	state := cfg.Run(repository.Operation{Action: "status", Directory: folder})
	if state.Error != "" {
		return ""
	}
	return cfg.Run(repository.Operation{Action: "diff", Directory: folder, Head: state.Head, Branch: state.Branch, Paths: []string{filepath.ToSlash(filepath.Clean(path))}}).Diff
}

func (s *chats) withGit(ctx context.Context, run *active, r chatagent.Request, invoke func(chatagent.Request) error) error {
	var enabled bool
	if err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM git_credentials WHERE automatic=1)").Scan(&enabled); err != nil {
		return errors.New("Cannot check Git settings.")
	}
	if !enabled {
		return invoke(r)
	}
	original := r
	url, closeTool, err := chatagent.GitTool(ctx, func(c context.Context, action, remote string) (string, bool) {
		return s.agentGit(c, run, original, action, remote)
	}, func(c context.Context, q repository.ForgeRequest) (string, bool) {
		return s.agentForge(c, run, original, q)
	})
	if err != nil {
		return errors.New("Cannot start the private Git tool.")
	}
	defer closeTool()
	r.GitURL = url
	event := r.Event
	r.Event = func(kind, body string) error { return event(kind, strings.ReplaceAll(body, url, "[private Git tool]")) }
	return invoke(r)
}

func (s *chats) agentGit(ctx context.Context, run *active, r chatagent.Request, action, remote string) (string, bool) {
	if ctx.Err() != nil || !repository.ValidName(remote) || (action != "check" && action != "push" && action != "pull") || !s.valid(r.Folder) {
		return "Choose check, pull or push and an existing remote name.", false
	}
	cfg := s.accounts.gitConfig()
	state := cfg.Run(repository.Operation{Action: "status", Directory: r.Folder})
	if state.Error != "" || state.Head == "" {
		return "Open a cleanly configured checkout with an existing branch and commit.", false
	}
	var auth repository.Request
	for _, v := range state.Remotes {
		if v.Name == remote {
			auth.Source = v.URL
		}
	}
	url := auth.Source
	if url == "" || s.accounts.apply(cfg, &auth) != nil || auth.Token == "" {
		return "Check the remote and enable automatic use for the matching saved Git account.", false
	}
	detail := fmt.Sprintf("%s %s\n%s\nBranch: %s\nCommit: %s", action, remote, url, state.Branch, state.Head)
	if ctx.Err() != nil || r.Event("git", detail) != nil {
		return "Git request cancelled.", false
	}
	finish := func(text string, ok bool) (string, bool) {
		status := "completed"
		if !ok {
			status = "failed"
		}
		_ = r.Event("output", status+"\n"+text)
		return text, ok
	}
	if action == "check" {
		origin := cfg.Gitea
		if strings.HasPrefix(auth.Source, repository.GitHub+"/") {
			origin = repository.GitHub
		}
		access := cfg.CheckAccess(ctx, repository.Probe{Origin: origin, Repository: strings.TrimPrefix(auth.Source, origin+"/"), Username: auth.Username, Token: auth.Token})
		return finish(fmt.Sprintf("%s: token %s, read %s, write %s. No changes made. Branch rules still apply.", remote, access.Token, access.Read, access.Write), true)
	}
	if action == "pull" && len(state.Files) > 0 {
		return finish("Commit or move local changes before pulling.", false)
	}
	if action == "push" {
		detail += "\nPublish committed history to this branch?"
	} else {
		detail += "\nFast-forward this checkout from the remote branch?"
	}
	if strings.HasPrefix(url, "http://") {
		detail += "\nThe last connection to Gitea uses unencrypted HTTP."
	}
	if !s.confirmGit(ctx, run, detail) {
		return finish("Transfer denied or expired. Do not retry.", false)
	}
	op := repository.Operation{Directory: r.Folder, Action: action, Remote: remote, URL: url, Branch: state.Branch, Head: state.Head, Confirm: true}
	fresh := repository.Request{Source: url}
	if ctx.Err() != nil || !s.valid(r.Folder) || cfg != s.accounts.gitConfig() || s.accounts.apply(cfg, &fresh) != nil || fresh != auth {
		return finish("Settings or workspace changed. Request a new check.", false)
	}
	op.Username, op.Token = fresh.Username, fresh.Token
	if ctx.Err() != nil {
		return finish("Transfer cancelled.", false)
	}
	result := cfg.Run(op)
	if result.Error != "" {
		return finish(result.Error, false)
	}
	return finish(result.Notice+" HEAD "+result.Head, true)
}

func (s *chats) confirmGit(ctx context.Context, run *active, detail string) bool {
	a := &chatagent.Approval{ID: rand.Text(), Kind: "Git transfer", Detail: detail}
	ch := make(chan bool, 1)
	s.mu.Lock()
	if s.run != run || run.gitPending != nil || ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}
	run.gitPending, run.gitDecision = a, ch
	s.mu.Unlock()
	defer func() { s.mu.Lock(); run.gitPending = nil; run.gitDecision = nil; s.mu.Unlock() }()
	select {
	case <-ctx.Done():
		return false
	case <-time.After(2 * time.Minute):
		return false
	case accept := <-ch:
		return accept
	}
}
