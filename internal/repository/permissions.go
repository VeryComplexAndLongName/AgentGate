package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

type Permission struct {
	Read  string `json:"read"`
	Write string `json:"write"`
}
type Permissions struct {
	Pulls    Permission `json:"pulls"`
	Reviews  Permission `json:"reviews"`
	Actions  Permission `json:"actions"`
	Branches Permission `json:"branches"`
	Merge    Permission `json:"merge"`
}

func (p Permissions) valid() bool {
	for _, v := range []Permission{p.Pulls, p.Reviews, p.Actions, p.Branches, p.Merge} {
		if !slices.Contains([]string{"allowed", "denied", "unknown"}, v.Read) || !slices.Contains([]string{"allowed", "denied", "unknown", "blocked"}, v.Write) {
			return false
		}
	}
	return true
}

// Probe read endpoints only. A repository role alone cannot establish
// fine-grained token scopes or branch-specific permission to merge.
func (p Probe) permissions(ctx context.Context, c *http.Client, scopes string, allow bool) *Permissions {
	f := newForge(ctx, c, p)
	var repo struct{ Permissions struct{ Push *bool } }
	_ = f.get("", &repo)
	probe := func(path string) Permission {
		v := Permission{"unknown", "unknown"}
		b, e := f.request("GET", path+"?limit=1&per_page=1", nil)
		if e == nil && json.Valid(b) {
			v.Read = "allowed"
		} else if e == statusError(403) || e == statusError(401) || e == statusError(404) {
			v.Read = "denied"
		}
		switch {
		case !allow:
			v.Write = "blocked"
		case repo.Permissions.Push != nil && *repo.Permissions.Push && f.github && slices.Contains(strings.Split(strings.ReplaceAll(scopes, " ", ""), ","), "repo") && v.Read == "allowed":
			v.Write = "allowed"
		}
		return v
	}
	pulls := probe("/pulls")
	comments := probe("/issues/comments")
	actions := probe("/actions/runs")
	branches := probe("/branches")
	merge := pulls
	if allow && repo.Permissions.Push != nil && !*repo.Permissions.Push {
		branches.Write = "denied"
		merge.Write = "denied"
		actions.Write = "denied"
	}
	return &Permissions{pulls, comments, actions, branches, merge}
}
