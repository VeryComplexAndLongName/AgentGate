package catalog

import (
	"database/sql"
	"errors"
	"net/http"
	"os"
	"strings"
)

const deepBinding = "agentgate/deepseek/v1/https://api.deepseek.com"
const deepKeyError = "Check the DeepSeek API key in Settings and the server encryption key."

func (g *gitAccounts) deepKey() (string, int64, error) {
	var encrypted []byte
	var updated int64
	err := g.db.QueryRow("SELECT encrypted, updated FROM deepseek_key WHERE id=1").Scan(&encrypted, &updated)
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
	data, err := k.Open(nil, nil, encrypted, []byte(deepBinding))
	return string(data), updated, err
}

func (g *gitAccounts) deepseekRoutes(m *http.ServeMux, auth *access) {
	m.HandleFunc("GET /api/v1/settings/deepseek", func(w http.ResponseWriter, r *http.Request) {
		token, updated, err := g.deepKey()
		info, e := os.Stat(g.cfg.DeepSocket)
		respond(w, 200, map[string]any{"saved": token != "" || updated > 0, "updated": updated, "unavailable": err != nil, "enabled": e == nil && info.Mode()&os.ModeSocket != 0})
	})
	m.HandleFunc("PUT /api/v1/settings/deepseek", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Token string }
		if !decode(w, r, &in) {
			return
		}
		if len(in.Token) < 1 || len(in.Token) > 1024 || strings.IndexFunc(in.Token, func(c rune) bool { return c < 33 || c > 126 }) >= 0 {
			fail(w, 400, "Enter a valid DeepSeek API key.")
			return
		}
		k, err := g.key(true)
		if err != nil {
			fail(w, 500, deepKeyError)
			return
		}
		encrypted := k.Seal(nil, nil, []byte(in.Token), []byte(deepBinding))
		if _, err = g.db.Exec("INSERT OR REPLACE INTO deepseek_key VALUES(1,?,unixepoch())", encrypted); err != nil {
			dbError(w)
			return
		}
		w.WriteHeader(204)
	})
	m.HandleFunc("DELETE /api/v1/settings/deepseek", func(w http.ResponseWriter, r *http.Request) {
		if _, err := g.db.Exec("DELETE FROM deepseek_key"); err != nil {
			dbError(w)
			return
		}
		w.WriteHeader(204)
	})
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
