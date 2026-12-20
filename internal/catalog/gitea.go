package catalog

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

func (g *gitAccounts) loadGitea() error {
	err := g.db.QueryRow("SELECT origin FROM gitea_settings WHERE id=1").Scan(&g.override)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return g.gitConfig().Check()
}

// Capture one config for normalization, credential selection and execution.
func (g *gitAccounts) gitConfig() repository.Config {
	g.originMu.RLock()
	defer g.originMu.RUnlock()
	if g.override == "" {
		return g.cfg.Git
	}
	return g.cfg.Git.WithGitea(g.override)
}

func (g *gitAccounts) setGitea(w http.ResponseWriter, r *http.Request) {
	var in struct{ Previous, Origin *string }
	if !decode(w, r, &in) {
		return
	}
	if in.Previous == nil || in.Origin == nil || g.cfg.Git.WithGitea(*in.Origin).Check() != nil {
		fail(w, 400, "Enter an HTTP or HTTPS server with a valid host and optional port (1-65535).")
		return
	}
	g.originMu.Lock()
	defer g.originMu.Unlock()
	current := g.override
	if current == "" {
		current = g.cfg.Git.Gitea
	}
	if *in.Previous != current {
		fail(w, 409, "The Gitea server changed. Reload Settings and try again.")
		return
	}
	origin := *in.Origin
	var err error
	if origin == "" || origin == g.cfg.Git.Gitea {
		origin = ""
		_, err = g.db.Exec("DELETE FROM gitea_settings WHERE id=1")
	} else {
		_, err = g.db.Exec("INSERT INTO gitea_settings(id,origin) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET origin=excluded.origin", origin)
	}
	if err != nil {
		dbError(w)
		return
	}
	g.override = origin
	w.WriteHeader(http.StatusNoContent)
}
