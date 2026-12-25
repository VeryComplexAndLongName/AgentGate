package catalog

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/deepseek"
)

const deepBinding = "agentgate/deepseek/v1/https://api.deepseek.com"
const deepKeyError = "Check the DeepSeek API key in Settings and the server encryption key."

const projectBinding = "agentgate/openai/v1/https://api.openai.com"
const projectKeyError = "Ask the owner to configure the OpenAI project key and isolated Codex worker."

func (g *gitAccounts) deepKey() (string, int64, error) { return g.providerKey(false) }
func (g *gitAccounts) providerKey(project bool) (string, int64, error) {
	var encrypted []byte
	var updated int64
	table, binding := "deepseek_key", deepBinding
	if project {
		table, binding = "openai_key", projectBinding
	}
	err := g.db.QueryRow("SELECT encrypted, updated FROM "+table+" WHERE id=1").Scan(&encrypted, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, nil
	}
	if err != nil {
		return "", 0, err
	}
	k, err := g.key(false)
	if err != nil {
		return "", updated, err
	}
	data, err := k.Open(nil, nil, encrypted, []byte(binding))
	return string(data), updated, err
}

func (g *gitAccounts) deepRejected(key string) bool {
	rejected, _ := g.rejectedDeepSeek.Load(0)
	return rejected == sha256.Sum256([]byte(key))
}

func (g *gitAccounts) keyRoutes(m *http.ServeMux, project bool) {
	path, table, binding := "/api/v1/settings/deepseek", "deepseek_key", deepBinding
	if project {
		path, table, binding = "/api/v1/settings/openai", "openai_key", projectBinding
	}
	m.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		token, updated, err := g.providerKey(project)
		enabled := g.cfg.isolationReady()
		if project {
			enabled = g.cfg.codexReady()
			if !actor(r).Developer {
				enabled = deepseek.OwnerProjectReady()
			}
		} else if !actor(r).Developer {
			info, e := os.Stat(g.cfg.DeepSocket)
			enabled = e == nil && info.Mode()&os.ModeSocket != 0
		}
		respond(w, 200, map[string]any{"saved": token != "" || updated > 0, "updated": updated, "unavailable": err != nil, "enabled": enabled, "invalid": !project && g.deepRejected(token)})
	})
	m.HandleFunc("PUT "+path, func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Token string }
		if !decode(w, r, &in) {
			return
		}
		if len(in.Token) < 1 || len(in.Token) > 1024 || strings.IndexFunc(in.Token, func(c rune) bool { return c < 33 || c > 126 }) >= 0 {
			fail(w, 400, "Enter a valid API key.")
			return
		}
		k, err := g.key(true)
		if err != nil {
			fail(w, 500, "Cannot open the server encryption key.")
			return
		}
		encrypted := k.Seal(nil, nil, []byte(in.Token), []byte(binding))
		if _, err = g.db.Exec("INSERT OR REPLACE INTO "+table+" VALUES(1,?,unixepoch())", encrypted); err != nil {
			dbError(w)
			return
		}
		w.WriteHeader(204)
	})
	m.HandleFunc("DELETE "+path, func(w http.ResponseWriter, r *http.Request) {
		if _, err := g.db.Exec("DELETE FROM " + table); err != nil {
			dbError(w)
			return
		}
		w.WriteHeader(204)
	})
}

func (g *gitAccounts) deepseekRoutes(m *http.ServeMux, auth *access) {
	m.HandleFunc("POST /api/v1/settings/deepseek/check", g.probeDeepSeek)
	g.keyRoutes(m, false)
	g.keyRoutes(m, true)
	m.HandleFunc("POST /api/v1/settings/deepseek/copy", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Password string }
		if !decode(w, r, &in) || !auth.recheckOwner(w, r, in.Password) {
			return
		}
		token, _, err := g.deepKey()
		if err != nil || token == "" {
			fail(w, 409, deepKeyError)
			return
		}
		respond(w, 200, map[string]string{"token": token})
	})
}

func (g *gitAccounts) probeDeepSeek(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token string }
	if !decode(w, r, &in) {
		return
	}
	key := in.Token
	if key == "" {
		var err error
		key, _, err = g.deepKey()
		if err != nil || key == "" {
			fail(w, 409, deepKeyError)
			return
		}
	}
	if len(key) > 1024 || strings.IndexFunc(key, func(c rune) bool { return c < 33 || c > 126 }) >= 0 {
		fail(w, 400, "Enter a valid DeepSeek API key.")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://api.deepseek.com/user/balance", nil)
	if err != nil {
		fail(w, 502, "Cannot reach DeepSeek.")
		return
	}
	req.Header.Set("Authorization", "Bearer "+key)
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		fail(w, 502, "Cannot reach DeepSeek.")
		return
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		if in.Token == "" {
			g.rejectedDeepSeek.Store(0, sha256.Sum256([]byte(key)))
		}
		respond(w, 200, map[string]bool{"valid": false, "available": false})
		return
	}
	var status struct {
		Available *bool `json:"is_available"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&status) != nil || status.Available == nil {
		fail(w, 502, "DeepSeek could not verify this key.")
		return
	}
	if in.Token == "" {
		g.rejectedDeepSeek.Delete(0)
	}
	respond(w, 200, map[string]bool{"valid": true, "available": *status.Available})
}
